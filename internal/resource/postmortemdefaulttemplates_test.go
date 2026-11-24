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

func TestListPostmortemDefaultTemplates(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "\n# Summary\n\n## Timeline\n"}`)
	})

	tbl, err := listPostmortemDefaultTemplates(context.Background(), c, GetOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_template", gotPath)
	assert.Equal(t, []string{"LINES", "PREVIEW"}, tbl.Headers)
	assert.Equal(t, [][]string{{"4", "# Summary"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestListPostmortemDefaultTemplatesEmpty(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": ""}`)
	})

	tbl, err := listPostmortemDefaultTemplates(context.Background(), c, GetOptions{})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"0", ""}}, tbl.Rows)
}

func TestListPostmortemDefaultTemplatesAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"errors": ["Unauthorized"]}`)
	})

	_, err := listPostmortemDefaultTemplates(context.Background(), c, GetOptions{})
	assert.ErrorContains(t, err, "401")
}

func TestPostmortemDefaultTemplatesHasNoGet(t *testing.T) {
	r, ok := Lookup("pmdefaulttmpl")
	require.True(t, ok)
	assert.Equal(t, "postmortemdefaulttemplates", r.Name)
	assert.Nil(t, r.Get, "singleton: NAME is not supported")
	assert.True(t, r.Singleton)
	assert.NotNil(t, r.Edit)
}

func TestFetchPostmortemDefaultTemplateEdit(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# Summary\n"}`)
	})

	doc, err := fetchPostmortemDefaultTemplateEdit(context.Background(), c, Scope{}, "")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_template", gotPath)
	assert.Equal(t, postmortemDefaultTemplateEdit{Blob: "# Summary\n"}, doc)
}

func TestUpdatePostmortemDefaultTemplate(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# Summary\n\n## Impact\n"}`)
	})

	tbl, err := updatePostmortemDefaultTemplate(context.Background(), c, Scope{}, "",
		[]byte(`{"blob": "# Summary\n"}`),
		[]byte(`{"blob": "# Summary\n\n## Impact\n"}`))
	require.NoError(t, err)

	assert.Equal(t, http.MethodPatch, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_template", gotPath)
	assert.JSONEq(t, `{"blob": "# Summary\n\n## Impact\n"}`, gotBody)
	assert.Equal(t, []string{"LINES", "PREVIEW"}, tbl.Headers)
	assert.Equal(t, [][]string{{"3", "# Summary"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestUpdatePostmortemDefaultTemplateErrors(t *testing.T) {
	const orig = `{"blob": "# Summary\n"}`
	tests := []struct {
		name    string
		edited  string
		wantErr error
		wantMsg string
	}{
		{"no changes", orig, ErrNoChanges, ""},
		{"unknown field", `{"blob": "# Summary\n", "body": "x"}`, nil, `unknown field "body"`},
		{"empty blob", `{"blob": " \n"}`, nil, "blob must not be blank"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := updatePostmortemDefaultTemplate(context.Background(), c, Scope{}, "", []byte(orig), []byte(tt.edited))
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.ErrorContains(t, err, tt.wantMsg)
		})
	}
}

func TestUpdatePostmortemDefaultTemplateAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"errors": ["Unauthorized"]}`)
	})

	_, err := updatePostmortemDefaultTemplate(context.Background(), c, Scope{}, "",
		[]byte(`{"blob": "a"}`), []byte(`{"blob": "b"}`))
	assert.ErrorContains(t, err, "401")
}

func TestDescribePostmortemDefaultTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"blob": "# Summary\n\n## Timeline\n"}`)
	})

	d, err := describePostmortemDefaultTemplate(context.Background(), c, Scope{}, "")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_template", gotPath)
	assert.Equal(t, printer.Description{{Name: "Blob", Value: "# Summary\n\n## Timeline\n", Block: true}}, d)
}
