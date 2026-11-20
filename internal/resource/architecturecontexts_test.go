package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
