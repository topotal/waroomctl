package resource

import (
	"context"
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

const createdRunbookJSON = `{"runbook": {
	"namespace": "/example-runbook",
	"blob": "# Example\n",
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-01T00:00:00Z"
}}`

func TestCreateRunbook(t *testing.T) {
	file := filepath.Join(t.TempDir(), "runbook.md")
	require.NoError(t, os.WriteFile(file, []byte("# Example\n"), 0o600))

	tests := []struct {
		name string
		opts runbookCreateOptions
		arg  string
	}{
		{"file", runbookCreateOptions{filename: file}, "example-runbook"},
		{"stdin", runbookCreateOptions{filename: "-", stdin: strings.NewReader("# Example\n")}, "example-runbook"},
		{"leading slash", runbookCreateOptions{filename: file}, "/example-runbook"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, createdRunbookJSON)
			})

			tbl, err := createRunbook(context.Background(), c, tt.opts, tt.arg)
			require.NoError(t, err)

			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, "/api/v0/runbooks", gotPath)
			assert.JSONEq(t, `{"runbook": {"namespace": "/example-runbook", "blob": "# Example\n"}}`, gotBody)
			assert.Equal(t, []string{"NAMESPACE", "CREATED", "UPDATED"}, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			row := tbl.Rows[0]
			assert.Equal(t, "/example-runbook", row[0])
			assert.NotEmpty(t, row[1], "CREATED")
			assert.NotEmpty(t, row[2], "UPDATED")
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestCreateRunbookValidation(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.md")
	require.NoError(t, os.WriteFile(empty, []byte("\n"), 0o600))

	tests := []struct {
		name    string
		opts    runbookCreateOptions
		wantErr string
	}{
		{"missing filename", runbookCreateOptions{}, "-f/--filename is required for runbooks"},
		{"missing file", runbookCreateOptions{filename: filepath.Join(t.TempDir(), "missing.md")}, "no such file"},
		{"empty file", runbookCreateOptions{filename: empty}, "is empty"},
		{"empty stdin", runbookCreateOptions{filename: "-", stdin: strings.NewReader("")}, "is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := createRunbook(context.Background(), c, tt.opts, "example-runbook")
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestDeleteRunbook(t *testing.T) {
	for _, name := range []string{"example/recovery", "/example/recovery"} {
		t.Run(name, func(t *testing.T) {
			var gotMethod, gotPath string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.WriteHeader(http.StatusNoContent)
			})

			require.NoError(t, deleteRunbook(context.Background(), c, Scope{}, name))
			assert.Equal(t, http.MethodDelete, gotMethod)
			assert.Equal(t, "/api/v0/runbooks/example/recovery", gotPath)
		})
	}
}

func TestDeleteRunbookErrors(t *testing.T) {
	t.Run("empty namespace", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		})
		assert.ErrorContains(t, deleteRunbook(context.Background(), c, Scope{}, "/"), "invalid runbook namespace")
	})
	t.Run("not found", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"error": "Not found"}`)
		})
		assert.ErrorContains(t, deleteRunbook(context.Background(), c, Scope{}, "missing"), "404")
	})
}

const runbookJSON = `{"runbook": {
	"namespace": "/example/recovery",
	"blob": "# Example\n",
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-02T00:00:00Z"
}}`

func TestFetchRunbookEdit(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, runbookJSON)
	})

	got, err := fetchRunbookEdit(context.Background(), c, Scope{}, "/example/recovery")
	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/runbooks/example/recovery", gotPath)
	assert.Equal(t, runbookEdit{Namespace: "/example/recovery", Blob: "# Example\n"}, got)
}

func TestUpdateRunbook(t *testing.T) {
	const orig = `{"namespace": "/example/recovery", "blob": "# Example\n"}`
	tests := []struct {
		name     string
		arg      string
		edited   string
		wantBody string
	}{
		{"blob", "example/recovery", `{"namespace": "/example/recovery", "blob": "# Example\n\n## Steps\n"}`, `{"runbook": {"blob": "# Example\n\n## Steps\n"}}`},
		{"namespace", "/example/recovery", `{"namespace": "/example/restore", "blob": "# Example\n"}`, `{"runbook": {"namespace": "/example/restore"}}`},
		{"namespace without slash", "example/recovery", `{"namespace": "example/restore", "blob": "# Example\n"}`, `{"runbook": {"namespace": "/example/restore"}}`},
		{"both", "example/recovery", `{"namespace": "/example/restore", "blob": "# Restore\n"}`, `{"runbook": {"namespace": "/example/restore", "blob": "# Restore\n"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, runbookJSON)
			})

			tbl, err := updateRunbook(context.Background(), c, Scope{}, tt.arg, []byte(orig), []byte(tt.edited))
			require.NoError(t, err)
			assert.Equal(t, http.MethodPatch, gotMethod)
			assert.Equal(t, "/api/v0/runbooks/example/recovery", gotPath)
			assert.JSONEq(t, tt.wantBody, gotBody)
			assert.Equal(t, []string{"NAMESPACE", "CREATED", "UPDATED"}, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			assert.Equal(t, "/example/recovery", tbl.Rows[0][0])
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestUpdateRunbookErrors(t *testing.T) {
	const orig = `{"namespace": "/example/recovery", "blob": "# Example\n"}`
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	tests := []struct {
		name    string
		arg     string
		edited  string
		wantErr string
	}{
		{"empty name", "/", orig, `invalid runbook namespace "/"`},
		{"unknown field", "example/recovery", `{"namespace": "/example/recovery", "blob": "# Example\n", "created_at": "x"}`, `unknown field "created_at"`},
		{"blank namespace", "example/recovery", `{"namespace": "", "blob": "# Example\n"}`, `invalid namespace ""`},
		{"invalid namespace", "example/recovery", `{"namespace": "/example recovery", "blob": "# Example\n"}`, `invalid namespace "/example recovery"`},
		{"blank blob", "example/recovery", `{"namespace": "/example/recovery", "blob": " \n"}`, "blob must not be blank (to remove it, run `waroomctl delete runbook example/recovery`)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := updateRunbook(context.Background(), c, Scope{}, tt.arg, []byte(orig), []byte(tt.edited))
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}

	_, err := updateRunbook(context.Background(), c, Scope{}, "example/recovery", []byte(orig), []byte(orig))
	assert.ErrorIs(t, err, ErrNoChanges)
	_, err = updateRunbook(context.Background(), c, Scope{}, "example/recovery", []byte(orig), []byte(`{"namespace": "example/recovery", "blob": "# Example\n"}`))
	assert.ErrorIs(t, err, ErrNoChanges, "a namespace without the leading slash is unchanged")
}

func TestDescribeRunbook(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, runbookJSON)
	})

	d, err := describeRunbook(context.Background(), c, Scope{}, "/example/recovery")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/runbooks/example/recovery", gotPath)
	assert.Equal(t, printer.Description{
		{Name: "Namespace", Value: "/example/recovery"},
		{Name: "Created", Value: formatTime(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))},
		{Name: "Updated", Value: formatTime(time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC))},
		{Name: "Blob", Value: "# Example\n", Block: true},
	}, d)
}

func TestDescribeRunbookInvalidNamespace(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})

	_, err := describeRunbook(context.Background(), c, Scope{}, "/")
	assert.ErrorContains(t, err, `invalid runbook namespace "/"`)
}

func TestDescribeAllRunbooks(t *testing.T) {
	page := func(from, n int) string {
		var items []string
		for i := from; i < from+n; i++ {
			items = append(items, fmt.Sprintf(`{"namespace": "/rb-%d", "blob": "# RB %d\n", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}`, i, i))
		}
		return `{"runbooks": [` + strings.Join(items, ",") + `], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 0}}`
	}
	var gotQueries []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/runbooks", r.URL.Path)
		gotQueries = append(gotQueries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			io.WriteString(w, page(0, 100))
			return
		}
		io.WriteString(w, page(100, 1))
	})

	ds, err := describeAllRunbooks(context.Background(), c, Scope{})
	require.NoError(t, err)

	assert.Equal(t, []string{"page=1&per_page=100", "page=2&per_page=100"}, gotQueries)
	require.Len(t, ds, 101)
	assert.Equal(t, printer.Field{Name: "Namespace", Value: "/rb-100"}, ds[100][0])
	assert.Equal(t, printer.Field{Name: "Blob", Value: "# RB 100\n", Block: true}, ds[100][3])
}
