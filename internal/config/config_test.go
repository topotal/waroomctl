package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPath(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"override", map[string]string{EnvConfig: "/tmp/x.yaml", "XDG_CONFIG_HOME": "/xdg"}, "/tmp/x.yaml"},
		{"xdg", map[string]string{"XDG_CONFIG_HOME": "/xdg"}, filepath.Join("/xdg", "waroomctl", "config.yaml")},
		{"home", nil, filepath.Join(home, ".config", "waroomctl", "config.yaml")},
		{"relative xdg is ignored", map[string]string{"XDG_CONFIG_HOME": "rel/xdg"}, filepath.Join(home, ".config", "waroomctl", "config.yaml")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Path(env(tt.env))
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Path() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if c.CurrentContext != "" || len(c.Contexts) != 0 {
		t.Errorf("Load() = %+v, want empty config", c)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.yaml")
	want := &Config{
		CurrentContext: "local",
		Contexts: []Context{
			{Name: "local", BaseURL: "http://localhost:3001", APIKeyEnv: "WAROOM_API_KEY_LOCAL", Service: "my-service"},
			{Name: "prod", APIKeyCommand: "op read op://vault/item/api-key"},
		},
	}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("permission = %o, want 600", perm)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentContext != want.CurrentContext || len(got.Contexts) != 2 || got.Contexts[0] != want.Contexts[0] || got.Contexts[1] != want.Contexts[1] {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadRejects(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"plain api key", "contexts:\n- name: a\n  api-key: secret\n", "plain-text api-key is not supported"},
		{"both key sources", "contexts:\n- name: a\n  api-key-env: X\n  api-key-command: echo x\n", "mutually exclusive"},
		{"api prefix in base url", "contexts:\n- name: a\n  base-url: http://localhost:3001/api/v0\n", "must not contain /api/v0"},
		{"duplicate", "contexts:\n- name: a\n- name: a\n", "duplicate context"},
		{"no name", "contexts:\n- service: s\n", "without a name"},
		{"unknown field", "contexts:\n- name: a\n  token: x\n", "unknown field"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(path)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load() error = %v, want containing %q", err, tt.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Errorf("error leaks the API key: %v", err)
			}
		})
	}
}

func TestDeleteContext(t *testing.T) {
	c := &Config{Contexts: []Context{{Name: "a"}, {Name: "b"}, {Name: "c"}}}
	if !c.DeleteContext("b") {
		t.Fatal("DeleteContext(b) = false")
	}
	if c.DeleteContext("b") {
		t.Error("DeleteContext(b) twice = true")
	}
	if got := strings.Join(c.ContextNames(), ","); got != "a,c" {
		t.Errorf("ContextNames() = %q, want a,c", got)
	}
}
