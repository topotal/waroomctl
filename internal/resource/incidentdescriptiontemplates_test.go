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

func TestListIncidentDescriptionTemplates(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "\n## Summary\n\n## Impact\n"}`)
	})

	tbl, err := listIncidentDescriptionTemplates(context.Background(), c, GetOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/incident_description_template", gotPath)
	assert.Equal(t, []string{"LINES", "PREVIEW"}, tbl.Headers)
	assert.Equal(t, [][]string{{"4", "## Summary"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestListIncidentDescriptionTemplatesEmpty(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": ""}`)
	})

	tbl, err := listIncidentDescriptionTemplates(context.Background(), c, GetOptions{})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"0", ""}}, tbl.Rows)
}

func TestListIncidentDescriptionTemplatesAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"errors": ["Not Authenticated"]}`)
	})

	_, err := listIncidentDescriptionTemplates(context.Background(), c, GetOptions{})
	assert.ErrorContains(t, err, "Not Authenticated")
}

func TestIncidentDescriptionTemplatesRegistry(t *testing.T) {
	r, ok := Lookup("incdesctmpl")
	require.True(t, ok)
	assert.Equal(t, "incidentdescriptiontemplates", r.Name)
	assert.True(t, r.Singleton)
	assert.Nil(t, r.Get)
	assert.NotNil(t, r.Delete)
	assert.NotNil(t, r.Edit)
}

func TestFetchIncidentDescriptionTemplateEdit(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "## Summary\n"}`)
	})

	doc, err := fetchIncidentDescriptionTemplateEdit(context.Background(), c, Scope{}, "")
	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/incident_description_template", gotPath)
	assert.Equal(t, incidentDescriptionTemplateEdit{Blob: "## Summary\n"}, doc)
}

func TestUpdateIncidentDescriptionTemplate(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "## Summary\n\n## Impact\n"}`)
	})

	tbl, err := updateIncidentDescriptionTemplate(context.Background(), c, Scope{}, "",
		[]byte(`{"blob": "## Summary\n"}`), []byte(`{"blob": "## Summary\n\n## Impact\n"}`))
	require.NoError(t, err)

	assert.Equal(t, http.MethodPatch, gotMethod)
	assert.Equal(t, "/api/v0/incident_description_template", gotPath)
	assert.JSONEq(t, `{"incident_description_template": {"blob": "## Summary\n\n## Impact\n"}}`, gotBody)
	assert.Equal(t, []string{"LINES", "PREVIEW"}, tbl.Headers)
	assert.Equal(t, [][]string{{"3", "## Summary"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestUpdateIncidentDescriptionTemplateErrors(t *testing.T) {
	tests := []struct {
		name    string
		edited  string
		wantErr error
		wantMsg string
	}{
		{name: "no changes", edited: `{"blob": "## Summary\n"}`, wantErr: ErrNoChanges},
		{name: "unknown field", edited: `{"blob": "x", "title": "x"}`, wantMsg: `unknown field "title"`},
		{name: "empty", edited: `{"blob": ""}`, wantMsg: "blob must not be blank (to remove the template, run `waroomctl delete incidentdescriptiontemplate`)"},
		{name: "blank", edited: `{"blob": " \n"}`, wantMsg: "blob must not be blank (to remove the template, run `waroomctl delete incidentdescriptiontemplate`)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := updateIncidentDescriptionTemplate(context.Background(), c, Scope{}, "",
				[]byte(`{"blob": "## Summary\n"}`), []byte(tt.edited))
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.ErrorContains(t, err, tt.wantMsg)
			}
		})
	}
}

func TestUpdateIncidentDescriptionTemplateAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		io.WriteString(w, `{"error": "Blob is invalid"}`)
	})

	_, err := updateIncidentDescriptionTemplate(context.Background(), c, Scope{}, "",
		[]byte(`{"blob": ""}`), []byte(`{"blob": "x"}`))
	assert.ErrorContains(t, err, "Blob is invalid")
}

func TestDeleteIncidentDescriptionTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, deleteIncidentDescriptionTemplate(context.Background(), c, Scope{}, ""))
	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/incident_description_template", gotPath)
}

func TestDeleteIncidentDescriptionTemplateAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		io.WriteString(w, `{"error": "Pro plan required"}`)
	})

	assert.ErrorContains(t, deleteIncidentDescriptionTemplate(context.Background(), c, Scope{}, ""), "Pro plan required")
}

func TestDescribeIncidentDescriptionTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "## Impact\n\n## Cause\n"}`)
	})

	d, err := describeIncidentDescriptionTemplate(context.Background(), c, Scope{}, "")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/incident_description_template", gotPath)
	assert.Equal(t, printer.Description{{Name: "Blob", Value: "## Impact\n\n## Cause\n", Block: true}}, d)
}
