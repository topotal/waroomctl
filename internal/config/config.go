// Package config reads and writes the waroomctl config file, which holds named
// contexts like a kubeconfig.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"sigs.k8s.io/yaml"
)

// EnvConfig overrides the config file path.
const EnvConfig = "WAROOMCTL_CONFIG"

// Config is the content of the config file.
type Config struct {
	CurrentContext string    `json:"current-context,omitempty"`
	Contexts       []Context `json:"contexts"`
}

// Context is one Waroom to talk to: base URL, where to get the API key from
// and the default service. The API key itself is never stored in the file.
type Context struct {
	Name          string `json:"name"`
	BaseURL       string `json:"base-url,omitempty"`
	APIKeyEnv     string `json:"api-key-env,omitempty"`
	APIKeyCommand string `json:"api-key-command,omitempty"`
	Service       string `json:"service,omitempty"`

	// APIKey only exists to reject a plain-text key with a helpful error.
	APIKey string `json:"api-key,omitempty"`
}

// Template returns the starter config written by "waroomctl config init". It
// has no comments because Save rewrites the whole file, like kubectl does.
func Template() *Config {
	return &Config{
		CurrentContext: "default",
		Contexts:       []Context{{Name: "default", APIKeyEnv: "WAROOM_API_KEY"}},
	}
}

// Path returns the config file path: $WAROOMCTL_CONFIG, else
// $XDG_CONFIG_HOME/waroomctl/config.yaml, else ~/.config/waroomctl/config.yaml.
// A relative XDG_CONFIG_HOME is ignored, as the XDG Base Directory spec says.
func Path(getenv func(string) string) (string, error) {
	if p := getenv(EnvConfig); p != "" {
		return p, nil
	}
	dir := getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("finding the config file: %w", err)
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "waroomctl", "config.yaml"), nil
}

// Load reads the config file at path. A missing file is an empty config.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.UnmarshalStrict(b, &c); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return &c, nil
}

// Save writes the config to path, readable by the owner only.
func (c *Config) Save(path string) error {
	if err := c.Validate(); err != nil {
		return err
	}
	b, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// WriteTemplate writes Template to path, readable by the owner only. It fails
// if the file already exists unless force is set.
func WriteTemplate(path string, force bool) error {
	b, err := yaml.Marshal(Template())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	flag := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	file, err := os.OpenFile(path, flag, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists (use --force to overwrite)", path)
	}
	if err != nil {
		return err
	}
	if _, err := file.Write(b); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// Validate checks every context.
func (c *Config) Validate() error {
	seen := map[string]bool{}
	for _, ctx := range c.Contexts {
		if ctx.Name == "" {
			return errors.New("context without a name")
		}
		if seen[ctx.Name] {
			return fmt.Errorf("duplicate context %q", ctx.Name)
		}
		seen[ctx.Name] = true
		if err := ctx.Validate(); err != nil {
			return fmt.Errorf("context %q: %w", ctx.Name, err)
		}
	}
	return nil
}

// Validate checks one context.
func (c *Context) Validate() error {
	if c.APIKey != "" {
		return errors.New("plain-text api-key is not supported; use api-key-env or api-key-command")
	}
	if c.APIKeyEnv != "" && c.APIKeyCommand != "" {
		return errors.New("api-key-env and api-key-command are mutually exclusive")
	}
	return ValidateBaseURL(c.BaseURL)
}

// ValidateBaseURL rejects a base URL that already contains the API prefix:
// the client adds /api/v0 itself, so such a URL only returns 404s.
func ValidateBaseURL(u string) error {
	if strings.Contains(strings.TrimRight(u, "/"), "/api/v0") {
		return fmt.Errorf("base URL %q must not contain /api/v0 (use the scheme and host only)", u)
	}
	return nil
}

// Context returns the context named name, or nil.
func (c *Config) Context(name string) *Context {
	for i := range c.Contexts {
		if c.Contexts[i].Name == name {
			return &c.Contexts[i]
		}
	}
	return nil
}

// DeleteContext removes the context named name and reports whether it existed.
func (c *Config) DeleteContext(name string) bool {
	for i := range c.Contexts {
		if c.Contexts[i].Name == name {
			c.Contexts = append(c.Contexts[:i], c.Contexts[i+1:]...)
			return true
		}
	}
	return false
}

// ContextNames returns the context names in file order.
func (c *Config) ContextNames() []string {
	names := make([]string, 0, len(c.Contexts))
	for _, ctx := range c.Contexts {
		names = append(names, ctx.Name)
	}
	return names
}
