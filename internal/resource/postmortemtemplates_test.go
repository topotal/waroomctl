package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/printer"
)

const testPostmortemTemplateUUID = "00000000-0000-0000-0000-000000000010"

const postmortemTemplateJSON = `{
	"uuid": "00000000-0000-0000-0000-000000000010",
	"title": "Example template",
	"blob": "# Summary\n",
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-02T00:00:00Z"
}`

func TestListPostmortemTemplates(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"postmortem_templates": [`+postmortemTemplateJSON+`, {
			"uuid": "00000000-0000-0000-0000-000000000011",
			"title": null,
			"blob": "",
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-01T00:00:00Z"
		}], "response_metadata": {"current_page": 2, "next_page": null, "prev_page": 1, "total_pages": 2, "total_count": 2}}`)
	})

	tbl, err := listPostmortemTemplates(context.Background(), c, GetOptions{Page: 2, PerPage: 1})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_templates", gotPath)
	assert.Contains(t, gotQuery, "page=2")
	assert.Contains(t, gotQuery, "per_page=1")
	assert.Equal(t, []string{"UUID", "TITLE", "CREATED", "UPDATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 2)
	assert.Equal(t, []string{testPostmortemTemplateUUID, "Example template"}, tbl.Rows[0][:2])
	assert.NotEmpty(t, tbl.Rows[0][2], "CREATED")
	assert.NotEmpty(t, tbl.Rows[0][3], "UPDATED")
	assert.Equal(t, []string{"00000000-0000-0000-0000-000000000011", ""}, tbl.Rows[1][:2])
	assert.NotNil(t, tbl.Raw)
}

func TestGetPostmortemTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"postmortem_template": `+postmortemTemplateJSON+`}`)
	})

	tbl, err := getPostmortemTemplate(context.Background(), c, GetOptions{}, testPostmortemTemplateUUID)
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_templates/"+testPostmortemTemplateUUID, gotPath)
	assert.Equal(t, []string{"UUID", "TITLE", "CREATED", "UPDATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{testPostmortemTemplateUUID, "Example template"}, tbl.Rows[0][:2])
	assert.NotNil(t, tbl.Raw)
}

func TestGetPostmortemTemplateInvalidUUID(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
	})

	_, err := getPostmortemTemplate(context.Background(), c, GetOptions{}, "not-a-uuid")
	assert.ErrorContains(t, err, `invalid postmortem template UUID "not-a-uuid"`)
}

func TestCreatePostmortemTemplate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "template.md")
	require.NoError(t, os.WriteFile(file, []byte("# Summary\n"), 0o600))

	tests := []struct {
		name     string
		opts     postmortemTemplateCreateOptions
		wantBody string
	}{
		{"file with title", postmortemTemplateCreateOptions{title: "Example template", filename: file}, `{"title": "Example template", "blob": "# Summary\n"}`},
		{"stdin without title", postmortemTemplateCreateOptions{filename: "-", stdin: strings.NewReader("# Summary\n")}, `{"blob": "# Summary\n"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotBody struct {
				PostmortemTemplate map[string]any `json:"postmortem_template"`
			}
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, `{"postmortem_template": `+postmortemTemplateJSON+`}`)
			})

			tbl, err := createPostmortemTemplate(context.Background(), c, tt.opts)
			require.NoError(t, err)

			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, "/api/v0/postmortem_templates", gotPath)
			// The spec marks the read-only uuid and timestamps as required in the
			// request, so the client sends zero values that the API ignores.
			got := map[string]any{}
			for _, k := range []string{"title", "blob"} {
				if v, ok := gotBody.PostmortemTemplate[k]; ok {
					got[k] = v
				}
			}
			gotJSON, _ := json.Marshal(got)
			assert.JSONEq(t, tt.wantBody, string(gotJSON))
			assert.Equal(t, []string{"UUID", "TITLE", "CREATED", "UPDATED"}, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			assert.Equal(t, []string{testPostmortemTemplateUUID, "Example template"}, tbl.Rows[0][:2])
			assert.NotEmpty(t, tbl.Rows[0][2], "CREATED")
			assert.NotEmpty(t, tbl.Rows[0][3], "UPDATED")
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestCreatePostmortemTemplateErrors(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.md")
	require.NoError(t, os.WriteFile(empty, []byte(" \n"), 0o600))

	tests := []struct {
		name    string
		opts    postmortemTemplateCreateOptions
		wantErr string
	}{
		{"no filename", postmortemTemplateCreateOptions{}, "-f/--filename is required for postmortemtemplates"},
		{"missing file", postmortemTemplateCreateOptions{filename: filepath.Join(t.TempDir(), "missing.md")}, "no such file"},
		{"empty content", postmortemTemplateCreateOptions{filename: empty}, "postmortem template content in " + empty + " is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := createPostmortemTemplate(context.Background(), c, tt.opts)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestDeletePostmortemTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, deletePostmortemTemplate(context.Background(), c, Scope{}, testPostmortemTemplateUUID))
	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_templates/"+testPostmortemTemplateUUID, gotPath)
}

func TestDeletePostmortemTemplateErrors(t *testing.T) {
	t.Run("invalid UUID", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		})
		assert.ErrorContains(t, deletePostmortemTemplate(context.Background(), c, Scope{}, "Example template"), `invalid postmortem template UUID "Example template"`)
	})
	t.Run("not found", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"error": "Not found"}`)
		})
		assert.ErrorContains(t, deletePostmortemTemplate(context.Background(), c, Scope{}, testPostmortemTemplateUUID), "404")
	})
}

func TestFetchPostmortemTemplateEdit(t *testing.T) {
	var gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"postmortem_template": `+postmortemTemplateJSON+`}`)
	})

	doc, err := fetchPostmortemTemplateEdit(context.Background(), c, Scope{}, testPostmortemTemplateUUID)
	require.NoError(t, err)
	assert.Equal(t, "/api/v0/postmortem_templates/"+testPostmortemTemplateUUID, gotPath)
	b, err := json.Marshal(doc)
	require.NoError(t, err)
	assert.JSONEq(t, `{"title": "Example template", "blob": "# Summary\n"}`, string(b))

	_, err = fetchPostmortemTemplateEdit(context.Background(), c, Scope{}, "not-a-uuid")
	assert.ErrorContains(t, err, `invalid postmortem template UUID "not-a-uuid"`)
}

func TestUpdatePostmortemTemplate(t *testing.T) {
	const orig = `{"title": "Example template", "blob": "# Summary\n"}`
	tests := []struct {
		name     string
		edited   string
		wantBody string
	}{
		{"blob", `{"title": "Example template", "blob": "# Summary\n\n## Impact\n"}`, `{"postmortem_template": {"blob": "# Summary\n\n## Impact\n"}}`},
		{"title", `{"title": "Renamed", "blob": "# Summary\n"}`, `{"postmortem_template": {"title": "Renamed"}}`},
		{"clear title", `{"title": null, "blob": "# Summary\n"}`, `{"postmortem_template": {"title": null}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"postmortem_template": `+postmortemTemplateJSON+`}`)
			})

			tbl, err := updatePostmortemTemplate(context.Background(), c, Scope{}, testPostmortemTemplateUUID, []byte(orig), []byte(tt.edited))
			require.NoError(t, err)
			assert.Equal(t, http.MethodPatch, gotMethod)
			assert.Equal(t, "/api/v0/postmortem_templates/"+testPostmortemTemplateUUID, gotPath)
			assert.JSONEq(t, tt.wantBody, gotBody)
			assert.Equal(t, []string{"UUID", "TITLE", "CREATED", "UPDATED"}, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			assert.Equal(t, []string{testPostmortemTemplateUUID, "Example template"}, tbl.Rows[0][:2])
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestUpdatePostmortemTemplateErrors(t *testing.T) {
	const orig = `{"title": "Example template", "blob": "# Summary\n"}`
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	tests := []struct {
		name    string
		uuid    string
		edited  string
		wantErr string
	}{
		{"invalid UUID", "not-a-uuid", orig, `invalid postmortem template UUID "not-a-uuid"`},
		{"unknown field", testPostmortemTemplateUUID, `{"title": "Example template", "blob": "# Summary\n", "uuid": "x"}`, `unknown field "uuid"`},
		{"blank blob", testPostmortemTemplateUUID, `{"title": "Example template", "blob": "  \n"}`, "blob must not be blank (to remove the template, run `waroomctl delete postmortemtemplate " + testPostmortemTemplateUUID + "`)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := updatePostmortemTemplate(context.Background(), c, Scope{}, tt.uuid, []byte(orig), []byte(tt.edited))
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}

	_, err := updatePostmortemTemplate(context.Background(), c, Scope{}, testPostmortemTemplateUUID, []byte(orig), []byte(orig))
	assert.ErrorIs(t, err, ErrNoChanges)
}

func TestDescribePostmortemTemplate(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"postmortem_template": `+postmortemTemplateJSON+`}`)
	})

	d, err := describePostmortemTemplate(context.Background(), c, Scope{}, testPostmortemTemplateUUID)
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortem_templates/"+testPostmortemTemplateUUID, gotPath)
	assert.Equal(t, printer.Description{
		{Name: "UUID", Value: testPostmortemTemplateUUID},
		{Name: "Title", Value: "Example template"},
		{Name: "Created", Value: formatTime(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))},
		{Name: "Updated", Value: formatTime(time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC))},
		{Name: "Blob", Value: "# Summary\n", Block: true},
	}, d)
}

func TestDescribePostmortemTemplateInvalidUUID(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
	})

	_, err := describePostmortemTemplate(context.Background(), c, Scope{}, "not-a-uuid")
	assert.ErrorContains(t, err, `invalid postmortem template UUID "not-a-uuid"`)
}

func TestDescribeAllPostmortemTemplates(t *testing.T) {
	item := func(i int) string {
		return fmt.Sprintf(`{"uuid": "00000000-0000-0000-0000-%012d", "title": "T%d", "blob": "# T%d\n", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}`, i, i, i)
	}
	page := func(from, n int) string {
		var items []string
		for i := from; i < from+n; i++ {
			items = append(items, item(i))
		}
		return `{"postmortem_templates": [` + strings.Join(items, ",") + `], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 0}}`
	}
	var gotQueries []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/postmortem_templates", r.URL.Path)
		gotQueries = append(gotQueries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		// A full first page, then a short second one ends the paging.
		if r.URL.Query().Get("page") == "1" {
			io.WriteString(w, page(0, 100))
			return
		}
		io.WriteString(w, page(100, 2))
	})

	ds, err := describeAllPostmortemTemplates(context.Background(), c, Scope{})
	require.NoError(t, err)

	assert.Equal(t, []string{"page=1&per_page=100", "page=2&per_page=100"}, gotQueries)
	require.Len(t, ds, 102)
	assert.Equal(t, printer.Field{Name: "Title", Value: "T101"}, ds[101][1])
	assert.Equal(t, printer.Field{Name: "Blob", Value: "# T101\n", Block: true}, ds[101][4])
}
