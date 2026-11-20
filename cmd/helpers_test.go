package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/clientutil"
	"github.com/topotal/waroomctl/internal/config"
)

// useFakeAPI points the shared factory at a fake API server serving handler.
// configYAML is the config file the commands read; empty means no file, so
// the user's own config is never used.
func useFakeAPI(t *testing.T, handler http.HandlerFunc, configYAML string) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if configYAML != "" {
		require.NoError(t, os.WriteFile(configPath, []byte(configYAML), 0o600))
	}
	orig := factory
	factory = &clientutil.Factory{
		APIKey:  "test",
		BaseURL: srv.URL,
		Getenv: func(key string) string {
			if key == config.EnvConfig {
				return configPath
			}
			return ""
		},
	}
	t.Cleanup(func() { factory = orig })
}
