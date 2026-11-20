package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPath(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	home, err := os.UserHomeDir()
	require.NoError(t, err)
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
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	require.NoError(t, err)
	assert.Empty(t, c.CurrentContext)
	assert.Empty(t, c.Contexts)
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
	require.NoError(t, want.Save(path))
	fi, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), fi.Mode().Perm())

	got, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, want.CurrentContext, got.CurrentContext)
	assert.Equal(t, want.Contexts, got.Contexts)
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
			require.NoError(t, os.WriteFile(path, []byte(tt.content), 0o600))
			_, err := Load(path)
			require.ErrorContains(t, err, tt.wantErr)
			assert.NotContains(t, err.Error(), "secret", "error leaks the API key")
		})
	}
}

func TestDeleteContext(t *testing.T) {
	c := &Config{Contexts: []Context{{Name: "a"}, {Name: "b"}, {Name: "c"}}}
	require.True(t, c.DeleteContext("b"))
	assert.False(t, c.DeleteContext("b"), "DeleteContext(b) twice")
	assert.Equal(t, []string{"a", "c"}, c.ContextNames())
}
