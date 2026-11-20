package cmd

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/clientutil"
	"github.com/topotal/waroomctl/internal/config"
)

func TestDeleteCmd(t *testing.T) {
	var gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	// Point the shared factory at the fake server, ignoring the user's config.
	configPath := filepath.Join(t.TempDir(), "config.yaml")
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

	var out bytes.Buffer
	cmd := newDeleteCmd()
	cmd.SetArgs([]string{"ai", testActionItemUUID, "--incident", testIncidentUUID})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/incidents/"+testIncidentUUID+"/action_items/"+testActionItemUUID, gotPath)
	assert.Equal(t, `actionitem "`+testActionItemUUID+`" deleted`+"\n", out.String())
}

func TestDeleteCmdUnsupportedResource(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"incidents", "x"}, `deleting incidents is not supported`},
		{[]string{"nope", "x"}, `unknown resource "nope"`},
	}
	for _, tt := range tests {
		t.Run(tt.args[0], func(t *testing.T) {
			cmd := newDeleteCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			assert.ErrorContains(t, cmd.Execute(), tt.wantErr)
		})
	}
}

func TestDeleteResourceNames(t *testing.T) {
	got := deleteResourceNames()
	assert.Contains(t, got, "actionitem")
	assert.NotContains(t, got, "incident")
}
