package cmd

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const createdLabelJSON = `{"label": {
	"uuid": "00000000-0000-0000-0000-000000000001",
	"name": "example-label",
	"color": "ff0000",
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-01T00:00:00Z"
}}`

// TestCreateCmd checks that a resource's own flags and the context's service
// reach its create func through the generated subcommand.
func TestCreateCmd(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		configYAML string
		wantPath   string
	}{
		{
			name:     "service flag",
			args:     []string{"label", "example-label", "--service", "flag-service", "--color", "#ff0000"},
			wantPath: "/api/v0/services/flag-service/labels",
		},
		{
			name:       "context service",
			args:       []string{"labels", "example-label", "--color", "ff0000"},
			configYAML: "current-context: test\ncontexts:\n- name: test\n  service: context-service\n",
			wantPath:   "/api/v0/services/context-service/labels",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, createdLabelJSON)
			}, tt.configYAML)

			var out bytes.Buffer
			cmd := newCreateCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(&out)
			cmd.SetErr(io.Discard)
			require.NoError(t, cmd.Execute())

			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, tt.wantPath, gotPath)
			assert.Contains(t, out.String(), "example-label")
		})
	}
}

func TestCreateCmdOwnFlagsOnly(t *testing.T) {
	cmd := newCreateCmd()
	label, _, err := cmd.Find([]string{"label"})
	require.NoError(t, err)
	assert.NotNil(t, label.Flags().Lookup("color"))
	assert.Nil(t, label.Flags().Lookup("incident"))
	assert.Nil(t, label.Flags().Lookup("status"))
}

func TestCreateCmdUnsupportedResource(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"incidents", "x"}, `creating incidents is not supported`},
		{[]string{"nope", "x"}, `unknown resource "nope"`},
	}
	for _, tt := range tests {
		t.Run(tt.args[0], func(t *testing.T) {
			cmd := newCreateCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			assert.ErrorContains(t, cmd.Execute(), tt.wantErr)
		})
	}
}

func TestCreateResourceNames(t *testing.T) {
	got := createResourceNames()
	assert.Contains(t, got, "label")
	assert.Contains(t, got, "service")
	assert.NotContains(t, got, "incident")
}

// TestCreateCmdWithoutName checks a resource whose API assigns the key: its
// subcommand takes no NAME and its flags reach the create func.
func TestCreateCmdWithoutName(t *testing.T) {
	var gotPath string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"uuid": "00000000-0000-0000-0000-000000000001", "pattern": "^example", "target": "title", "priority": 1, "runbook_namespace": "/default", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}`)
	}, "")

	var out bytes.Buffer
	cmd := newCreateCmd()
	cmd.SetArgs([]string{"runbookrule", "-s", "example-service", "--pattern", "^example", "--priority", "1", "--runbook", "default"})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "/api/v0/services/example-service/runbook_rules", gotPath)
	assert.Contains(t, out.String(), "^example")

	cmd = newCreateCmd()
	cmd.SetArgs([]string{"runbookrule", "extra", "-s", "example-service"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	assert.ErrorContains(t, cmd.Execute(), `unknown command "extra"`)
}
