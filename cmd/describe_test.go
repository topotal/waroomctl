package cmd

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDescribeCmdIncidentDocumentTemplate checks that a service-scoped
// singleton is described without NAME, with the context's service.
func TestDescribeCmdIncidentDocumentTemplate(t *testing.T) {
	var gotMethod, gotPath string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# Example template\n"}`)
	}, "current-context: test\ncontexts:\n- name: test\n  service: context-service\n")

	var out bytes.Buffer
	cmd := newDescribeCmd()
	cmd.SetArgs([]string{"incdoctmpl"})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/context-service/incident_document_template", gotPath)
	assert.Equal(t, "Service:  context-service\n\nBlob:\n-----\n# Example template\n", out.String())
}

func TestDescribeCmdErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		output  string
		wantErr string
	}{
		{"unknown resource", []string{"nope"}, "", `unknown resource "nope"`},
		{"unsupported resource", []string{"labels"}, "", "describing labels is not supported (available: "},
		{"NAME for a singleton", []string{"postmortemdefaulttemplate", "x"}, "", "postmortemdefaulttemplates takes no NAME"},
		{"-o json", []string{"postmortemdefaulttemplate"}, "json", "describe does not support -o json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			}, "")
			orig := globals.output
			globals.output = tt.output
			t.Cleanup(func() { globals.output = orig })

			cmd := newDescribeCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			assert.ErrorContains(t, cmd.Execute(), tt.wantErr)
		})
	}
}

// TestDescribeCmdAll checks that NAME can be omitted to describe every item,
// and that an empty list prints a notice to stderr.
func TestDescribeCmdAll(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantOut string
		wantErr string
	}{
		{
			name: "two templates",
			body: `{"postmortem_templates": [
				{"uuid": "00000000-0000-0000-0000-000000000010", "title": "First", "blob": "# First\n", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"},
				{"uuid": "00000000-0000-0000-0000-000000000011", "title": null, "blob": "# Second\n", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}
			], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 0}}`,
			wantOut: "UUID:     00000000-0000-0000-0000-000000000010\n",
		},
		{name: "none", body: `{"postmortem_templates": [], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 0}}`, wantErr: "No postmortemtemplates found.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath string
			useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, tt.body)
			}, "")

			var out, errOut bytes.Buffer
			cmd := newDescribeCmd()
			cmd.SetArgs([]string{"postmortemtemplates"})
			cmd.SetOut(&out)
			cmd.SetErr(&errOut)
			require.NoError(t, cmd.Execute())

			assert.Equal(t, "/api/v0/postmortem_templates", gotPath)
			assert.Equal(t, tt.wantErr, errOut.String())
			if tt.wantOut == "" {
				assert.Empty(t, out.String())
				return
			}
			assert.True(t, strings.HasPrefix(out.String(), tt.wantOut), out.String())
			assert.Contains(t, out.String(), "# First\n\n\nUUID:     00000000-0000-0000-0000-000000000011\n")
			assert.Contains(t, out.String(), "Title:    <none>\n")
		})
	}
}
