// Package clientutil resolves waroomctl's settings and builds the Waroom
// client, like kubectl's cmdutil.Factory. Precedence for every setting is
// flag > environment variable > current context > default.
package clientutil

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/config"
)

const (
	EnvAPIKey  = "WAROOM_API_KEY"
	EnvBaseURL = "WAROOM_BASE_URL"
	// EnvEditor names the editor for `edit`, ahead of $EDITOR (like $KUBE_EDITOR).
	EnvEditor = "WAROOMCTL_EDITOR"
)

// Factory holds the global flags. Verbs ask it for settings and clients
// instead of reading flags, environment variables or the config file.
type Factory struct {
	APIKey    string
	BaseURL   string
	Context   string
	Debug     bool
	UserAgent string

	// Getenv and RunCommand default to os.Getenv and running the command
	// through the shell; tests replace them.
	Getenv     func(string) string
	RunCommand func(ctx context.Context, command string) (string, error)
}

// Settings are the resolved settings for one command.
type Settings struct {
	// ContextName is the context in use, empty when there is none.
	ContextName string
	BaseURL     string
	// Service is the context's default service, empty when unset.
	Service string

	context *config.Context
}

func (f *Factory) getenv(key string) string {
	if f.Getenv != nil {
		return f.Getenv(key)
	}
	return os.Getenv(key)
}

// Editor returns the editor command for `edit`: $WAROOMCTL_EDITOR, then
// $EDITOR, then vi (notepad on Windows).
func (f *Factory) Editor() string {
	for _, key := range []string{EnvEditor, "EDITOR"} {
		if v := f.getenv(key); v != "" {
			return v
		}
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "vi"
}

// ConfigPath returns the config file path.
func (f *Factory) ConfigPath() (string, error) {
	return config.Path(f.getenv)
}

// LoadConfig reads the config file, returning an empty config when it does
// not exist.
func (f *Factory) LoadConfig() (*config.Config, string, error) {
	path, err := f.ConfigPath()
	if err != nil {
		return nil, "", err
	}
	cfg, err := config.Load(path)
	return cfg, path, err
}

// Settings resolves the base URL, the context and its default service. The
// API key is resolved separately by ResolveAPIKey, so commands that do not
// call the API never run api-key-command.
func (f *Factory) Settings() (Settings, error) {
	cfg, path, err := f.LoadConfig()
	if err != nil {
		return Settings{}, err
	}

	var s Settings
	name := f.Context
	if name == "" {
		name = cfg.CurrentContext
	}
	if name != "" {
		s.context = cfg.Context(name)
		if s.context == nil {
			return Settings{}, fmt.Errorf("context %q not found in %s", name, path)
		}
		s.ContextName = name
		s.Service = s.context.Service
	}

	switch {
	case f.BaseURL != "":
		s.BaseURL = f.BaseURL
	case f.getenv(EnvBaseURL) != "":
		s.BaseURL = f.getenv(EnvBaseURL)
	case s.context != nil && s.context.BaseURL != "":
		s.BaseURL = s.context.BaseURL
	default:
		s.BaseURL = waroom.DefaultBaseURL
	}
	return s, nil
}

// ResolveAPIKey resolves the API key for s. It returns "" when no source is set.
func (f *Factory) ResolveAPIKey(ctx context.Context, s Settings) (string, error) {
	if f.APIKey != "" {
		return f.APIKey, nil
	}
	if v := f.getenv(EnvAPIKey); v != "" {
		return v, nil
	}
	if s.context == nil {
		return "", nil
	}
	switch {
	case s.context.APIKeyEnv != "":
		v := f.getenv(s.context.APIKeyEnv)
		if v == "" {
			return "", fmt.Errorf("context %q: environment variable %s (api-key-env) is empty", s.ContextName, s.context.APIKeyEnv)
		}
		return v, nil
	case s.context.APIKeyCommand != "":
		run := f.RunCommand
		if run == nil {
			run = runShell
		}
		v, err := run(ctx, s.context.APIKeyCommand)
		if err != nil {
			return "", fmt.Errorf("context %q: api-key-command failed: %w", s.ContextName, err)
		}
		v = strings.TrimSpace(v)
		if v == "" {
			return "", fmt.Errorf("context %q: api-key-command printed nothing", s.ContextName)
		}
		return v, nil
	}
	return "", nil
}

// Client builds a Waroom client from the resolved settings.
func (f *Factory) Client(ctx context.Context, s Settings) (*waroom.Client, error) {
	key, err := f.ResolveAPIKey(ctx, s)
	if err != nil {
		return nil, err
	}
	opts := []waroom.Option{
		waroom.WithBaseURL(s.BaseURL),
		waroom.WithUserAgent(f.UserAgent),
	}
	if key != "" {
		opts = append(opts, waroom.WithAPIKey(key))
	}
	if f.Debug {
		opts = append(opts, waroom.WithRequestDump(), waroom.WithResponseDump())
	}
	return waroom.NewClient(ctx, opts...)
}

// runShell runs command through the shell and returns its stdout. Stdin and
// stderr are passed through so interactive tools (e.g. 1Password CLI) can
// prompt. The output is not included in errors since it may hold the key.
func runShell(ctx context.Context, command string) (string, error) {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		c = exec.CommandContext(ctx, "sh", "-c", command)
	}
	c.Stdin = os.Stdin
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("exit status %d", exitErr.ExitCode())
		}
		return "", err
	}
	return string(out), nil
}
