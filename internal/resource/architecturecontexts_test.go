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

func TestListArchitectureContexts(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"id": 1,
			"blob": "# Architecture\n\nExample content.\n",
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-02T00:00:00Z",
			"service": {"name": "example-service"}
		}`)
	})

	tbl, err := listArchitectureContexts(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/service_architecture_context", gotPath)
	assert.Equal(t, []string{"SERVICE", "LINES", "PREVIEW", "UPDATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	row := tbl.Rows[0]
	assert.Equal(t, []string{"example-service", "3", "# Architecture"}, row[:3])
	assert.NotEmpty(t, row[3], "UPDATED")
	assert.NotNil(t, tbl.Raw)
}

func TestListArchitectureContextsEmpty(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id": null, "blob": "", "created_at": null, "updated_at": null, "service": {"name": "example-service"}}`)
	})

	tbl, err := listArchitectureContexts(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"example-service", "0", "", ""}}, tbl.Rows)
}

func TestListArchitectureContextsRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	_, err := listArchitectureContexts(context.Background(), c, GetOptions{})
	assert.ErrorContains(t, err, "--service is required for architecturecontexts")
}

func TestArchitectureContextsHasNoGet(t *testing.T) {
	r, ok := Lookup("ac")
	require.True(t, ok)
	assert.Equal(t, "architecturecontexts", r.Name)
	assert.Nil(t, r.Get)
}

func TestFetchArchitectureContextEdit(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id": 1, "blob": "# Architecture\n", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-02T00:00:00Z", "service": {"name": "example-service"}}`)
	})

	doc, err := fetchArchitectureContextEdit(context.Background(), c, Scope{Service: "example-service"}, "")
	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/service_architecture_context", gotPath)
	assert.Equal(t, architectureContextEdit{Blob: "# Architecture\n"}, doc)
}

func TestFetchArchitectureContextEditRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	_, err := fetchArchitectureContextEdit(context.Background(), c, Scope{}, "")
	assert.ErrorContains(t, err, "--service is required for architecturecontexts")
}

func TestUpdateArchitectureContext(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"id": 1,
			"blob": "# New architecture\n\n## Components\n",
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-03T00:00:00Z",
			"service": {"name": "example-service"}
		}`)
	})

	tbl, err := updateArchitectureContext(context.Background(), c, Scope{Service: "example-service"}, "",
		[]byte(`{"blob": "# Architecture\n"}`),
		[]byte(`{"blob": "# New architecture\n\n## Components\n"}`))
	require.NoError(t, err)

	assert.Equal(t, http.MethodPatch, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/service_architecture_context", gotPath)
	assert.JSONEq(t, `{"service_architecture_context": {"blob": "# New architecture\n\n## Components\n"}}`, gotBody)
	assert.Equal(t, []string{"SERVICE", "LINES", "PREVIEW", "UPDATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{"example-service", "3", "# New architecture"}, tbl.Rows[0][:3])
	assert.NotEmpty(t, tbl.Rows[0][3], "UPDATED")
	assert.NotNil(t, tbl.Raw)
}

// Editing a service without an architecture context (empty blob) creates one.
func TestUpdateArchitectureContextUnset(t *testing.T) {
	var gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id": 1, "blob": "# Architecture\n", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z", "service": {"name": "example-service"}}`)
	})

	_, err := updateArchitectureContext(context.Background(), c, Scope{Service: "example-service"}, "",
		[]byte(`{"blob": ""}`), []byte(`{"blob": "# Architecture\n"}`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"service_architecture_context": {"blob": "# Architecture\n"}}`, gotBody)
}

func TestUpdateArchitectureContextErrors(t *testing.T) {
	const orig = `{"blob": "# Architecture\n"}`
	tests := []struct {
		name    string
		service string
		edited  string
		wantErr string
		noChg   bool
	}{
		{"no service", "", `{"blob": "x"}`, "--service is required for architecturecontexts", false},
		{"unknown field", "example-service", `{"blob": "x", "id": 1}`, `unknown field "id"`, false},
		{"empty blob", "example-service", `{"blob": "  \n"}`, "blob must not be blank", false},
		{"unchanged", "example-service", orig, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := updateArchitectureContext(context.Background(), c, Scope{Service: tt.service}, "", []byte(orig), []byte(tt.edited))
			if tt.noChg {
				assert.ErrorIs(t, err, ErrNoChanges)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestDescribeArchitectureContext(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"id": 1,
			"blob": "# Architecture\n\nExample content.\n",
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-02T00:00:00Z",
			"service": {"name": "example-service"}
		}`)
	})

	d, err := describeArchitectureContext(context.Background(), c, Scope{Service: "example-service"}, "")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/service_architecture_context", gotPath)
	require.Len(t, d, 4)
	assert.Equal(t, printer.Field{Name: "Service", Value: "example-service"}, d[0])
	assert.Equal(t, "Created", d[1].Name)
	assert.NotEmpty(t, d[1].Value)
	assert.Equal(t, "Updated", d[2].Name)
	assert.NotEmpty(t, d[2].Value)
	assert.Equal(t, printer.Field{Name: "Blob", Value: "# Architecture\n\nExample content.\n", Block: true}, d[3])
}

func TestDescribeArchitectureContextUnset(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id": null, "blob": "", "created_at": null, "updated_at": null, "service": {"name": "example-service"}}`)
	})

	d, err := describeArchitectureContext(context.Background(), c, Scope{Service: "example-service"}, "")
	require.NoError(t, err)
	assert.Equal(t, printer.Description{
		{Name: "Service", Value: "example-service"},
		{Name: "Created", Value: ""},
		{Name: "Updated", Value: ""},
		{Name: "Blob", Value: "", Block: true},
	}, d)
}

func TestDescribeArchitectureContextRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	_, err := describeArchitectureContext(context.Background(), c, Scope{}, "")
	assert.ErrorContains(t, err, "--service is required for architecturecontexts")
}
