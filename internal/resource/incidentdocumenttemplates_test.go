package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListIncidentDocumentTemplates(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantRow []string
	}{
		{"set", `{"blob": "\n# Example template\n\n## Timeline\n"}`, []string{"example-service", "4", "# Example template"}},
		{"not set", `{"blob": ""}`, []string{"example-service", "0", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, tt.body)
			})

			tbl, err := listIncidentDocumentTemplates(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
			require.NoError(t, err)

			assert.Equal(t, http.MethodGet, gotMethod)
			assert.Equal(t, "/api/v0/services/example-service/incident_document_template", gotPath)
			assert.Equal(t, []string{"SERVICE", "LINES", "PREVIEW"}, tbl.Headers)
			assert.Equal(t, [][]string{tt.wantRow}, tbl.Rows)
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestListIncidentDocumentTemplatesRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	_, err := listIncidentDocumentTemplates(context.Background(), c, GetOptions{})
	assert.ErrorContains(t, err, "--service is required for incidentdocumenttemplates")
}

func TestIncidentDocumentTemplatesLookup(t *testing.T) {
	for _, name := range []string{"incidentdocumenttemplates", "incidentdocumenttemplate", "idoc"} {
		r, ok := Lookup(name)
		require.True(t, ok, name)
		assert.Equal(t, "incidentdocumenttemplates", r.Name)
		assert.Nil(t, r.Get, "singleton: no single-item get")
	}
}

func TestTemplatePreview(t *testing.T) {
	assert.Equal(t, "", templatePreview("", 10))
	assert.Equal(t, "a b", templatePreview("\n  \n\ta\tb\nc", 10))
	assert.Equal(t, "abcdefg...", templatePreview("abcdefghijklmnop", 10))
	assert.Equal(t, "あいうえお", templatePreview("あいうえお", 10))
}
