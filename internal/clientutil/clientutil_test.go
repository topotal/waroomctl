package clientutil

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/config"
)

// newFactory returns a Factory reading a config file with the given contexts
// and the given environment.
func newFactory(t *testing.T, cfg *config.Config, env map[string]string) *Factory {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if cfg != nil {
		if err := cfg.Save(path); err != nil {
			t.Fatal(err)
		}
	}
	e := map[string]string{config.EnvConfig: path}
	for k, v := range env {
		e[k] = v
	}
	return &Factory{
		Getenv: func(k string) string { return e[k] },
		RunCommand: func(_ context.Context, command string) (string, error) {
			if command == "fail" {
				return "", errors.New("exit status 1")
			}
			return "from-command:" + command + "\n", nil
		},
	}
}

var testConfig = &config.Config{
	CurrentContext: "local",
	Contexts: []config.Context{
		{Name: "local", BaseURL: "http://localhost:3001", APIKeyEnv: "KEY_LOCAL", Service: "svc-local"},
		{Name: "prod", BaseURL: "https://prod.example.com", APIKeyCommand: "get-key", Service: "svc-prod"},
		{Name: "bare"},
		{Name: "broken-cmd", APIKeyCommand: "fail"},
	},
}

func TestSettingsPrecedence(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		env         map[string]string
		flags       Factory
		wantContext string
		wantBaseURL string
		wantService string
	}{
		{"no config", nil, nil, Factory{}, "", waroom.DefaultBaseURL, ""},
		{"current context", testConfig, nil, Factory{}, "local", "http://localhost:3001", "svc-local"},
		{"--context", testConfig, nil, Factory{Context: "prod"}, "prod", "https://prod.example.com", "svc-prod"},
		{"context without base url", testConfig, nil, Factory{Context: "bare"}, "bare", waroom.DefaultBaseURL, ""},
		{"env beats context", testConfig, map[string]string{EnvBaseURL: "http://env"}, Factory{}, "local", "http://env", "svc-local"},
		{"flag beats env", testConfig, map[string]string{EnvBaseURL: "http://env"}, Factory{BaseURL: "http://flag"}, "local", "http://flag", "svc-local"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFactory(t, tt.cfg, tt.env)
			f.BaseURL, f.Context = tt.flags.BaseURL, tt.flags.Context
			s, err := f.Settings()
			if err != nil {
				t.Fatal(err)
			}
			if s.ContextName != tt.wantContext || s.BaseURL != tt.wantBaseURL || s.Service != tt.wantService {
				t.Errorf("Settings() = {%q %q %q}, want {%q %q %q}", s.ContextName, s.BaseURL, s.Service, tt.wantContext, tt.wantBaseURL, tt.wantService)
			}
		})
	}
}

func TestSettingsUnknownContext(t *testing.T) {
	f := newFactory(t, testConfig, nil)
	f.Context = "nope"
	if _, err := f.Settings(); err == nil || !strings.Contains(err.Error(), `context "nope" not found`) {
		t.Errorf("Settings() error = %v, want context not found", err)
	}
}

func TestResolveAPIKey(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		flags   Factory
		want    string
		wantErr string
	}{
		{"api-key-env", map[string]string{"KEY_LOCAL": "local-key"}, Factory{}, "local-key", ""},
		{"api-key-env unset", nil, Factory{}, "", "KEY_LOCAL (api-key-env) is empty"},
		{"api-key-command", nil, Factory{Context: "prod"}, "from-command:get-key", ""},
		{"api-key-command fails", nil, Factory{Context: "broken-cmd"}, "", "api-key-command failed"},
		{"no source", nil, Factory{Context: "bare"}, "", ""},
		{"env beats context", map[string]string{EnvAPIKey: "env-key"}, Factory{Context: "prod"}, "env-key", ""},
		{"flag beats env", map[string]string{EnvAPIKey: "env-key"}, Factory{APIKey: "flag-key"}, "flag-key", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFactory(t, testConfig, tt.env)
			f.APIKey, f.Context = tt.flags.APIKey, tt.flags.Context
			s, err := f.Settings()
			if err != nil {
				t.Fatal(err)
			}
			got, err := f.ResolveAPIKey(context.Background(), s)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("ResolveAPIKey() error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("ResolveAPIKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunShell(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a shell")
	}
	got, err := runShell(context.Background(), "echo key")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got) != "key" {
		t.Errorf("runShell() = %q, want key", got)
	}
	if _, err := runShell(context.Background(), "echo secret; exit 3"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("runShell() error = %v, want exit error without output", err)
	}
}
