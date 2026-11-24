package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/printer"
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

func TestIncidentDocumentTemplatesHasNoGet(t *testing.T) {
	for _, name := range []string{"incidentdocumenttemplates", "incidentdocumenttemplate", "incdoctmpl"} {
		r, ok := Lookup(name)
		require.True(t, ok, name)
		assert.Equal(t, "incidentdocumenttemplates", r.Name)
		assert.Nil(t, r.Get, "singleton: no single-item get")
	}
}

func TestDeleteIncidentDocumentTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, deleteIncidentDocumentTemplate(context.Background(), c, Scope{Service: "example-service"}, ""))
	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/incident_document_template", gotPath)
}

func TestDeleteIncidentDocumentTemplateRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	err := deleteIncidentDocumentTemplate(context.Background(), c, Scope{}, "")
	assert.ErrorContains(t, err, "--service is required for incidentdocumenttemplates")
}

func TestFetchIncidentDocumentTemplateEdit(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# Example template\n"}`)
	})

	doc, err := fetchIncidentDocumentTemplateEdit(context.Background(), c, Scope{Service: "example-service"}, "")
	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/incident_document_template", gotPath)
	assert.Equal(t, incidentDocumentTemplateEdit{Blob: "# Example template\n"}, doc)
}

func TestUpdateIncidentDocumentTemplate(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# New template\n\n## Timeline\n"}`)
	})

	tbl, err := updateIncidentDocumentTemplate(context.Background(), c, Scope{Service: "example-service"}, "",
		[]byte(`{"blob": "# Example template\n"}`),
		[]byte(`{"blob": "# New template\n\n## Timeline\n"}`))
	require.NoError(t, err)

	assert.Equal(t, http.MethodPatch, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/incident_document_template", gotPath)
	assert.JSONEq(t, `{"incident_document_template": {"blob": "# New template\n\n## Timeline\n"}}`, gotBody)
	assert.Equal(t, []string{"SERVICE", "LINES", "PREVIEW"}, tbl.Headers)
	assert.Equal(t, [][]string{{"example-service", "3", "# New template"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestUpdateIncidentDocumentTemplateErrors(t *testing.T) {
	const orig = `{"blob": "# Example template\n"}`
	tests := []struct {
		name    string
		service string
		edited  string
		wantErr string
		noChg   bool
	}{
		{"no service", "", `{"blob": "x"}`, "--service is required for incidentdocumenttemplates", false},
		{"unknown field", "example-service", `{"blob": "x", "title": "x"}`, `unknown field "title"`, false},
		{"empty blob", "example-service", `{"blob": "  \n"}`, "blob must not be blank (to remove the template, run `waroomctl delete incidentdocumenttemplate --service example-service`)", false},
		{"unchanged", "example-service", orig, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := updateIncidentDocumentTemplate(context.Background(), c, Scope{Service: tt.service}, "", []byte(orig), []byte(tt.edited))
			if tt.noChg {
				assert.ErrorIs(t, err, ErrNoChanges)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestDescribeIncidentDocumentTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# Example template\n"}`)
	})

	d, err := describeIncidentDocumentTemplate(context.Background(), c, Scope{Service: "example-service"}, "")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/incident_document_template", gotPath)
	assert.Equal(t, printer.Description{
		{Name: "Service", Value: "example-service"},
		{Name: "Blob", Value: "# Example template\n", Block: true},
	}, d)
}

func TestDescribeIncidentDocumentTemplateRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	_, err := describeIncidentDocumentTemplate(context.Background(), c, Scope{}, "")
	assert.ErrorContains(t, err, "--service is required for incidentdocumenttemplates")
}
