package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const userJSON = `{
	"sub": "auth0|000000000000000000000001",
	"nickname": "example-user",
	"picture": "https://example.com/picture.png",
	"status": "active",
	"slack_user": null,
	"phone_verified": false,
	"created_at": "2025-01-01T00:00:00Z"
}`

func TestListUsers(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"users": [`+userJSON+`], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 1}}`)
	})

	tbl, err := listUsers(context.Background(), c, GetOptions{PerPage: 1})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/users", gotPath)
	assert.Equal(t, "per_page=1", gotQuery)
	assert.Equal(t, []string{"SUB", "NICKNAME", "STATUS", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{"auth0|000000000000000000000001", "example-user", "active"}, tbl.Rows[0][:3])
	assert.NotEmpty(t, tbl.Rows[0][3], "CREATED")
	assert.NotNil(t, tbl.Raw)
}

func TestGetUser(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"user": `+userJSON+`}`)
	})

	tbl, err := getUser(context.Background(), c, GetOptions{}, "auth0|000000000000000000000001")
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/users/auth0%7C000000000000000000000001", gotPath)
	assert.Equal(t, []string{"SUB", "NICKNAME", "STATUS", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{"auth0|000000000000000000000001", "example-user", "active"}, tbl.Rows[0][:3])
	assert.NotEmpty(t, tbl.Rows[0][3], "CREATED")
	assert.NotNil(t, tbl.Raw)
}

func TestGetUserNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error": "User not found"}`)
	})

	_, err := getUser(context.Background(), c, GetOptions{}, "auth0|000000000000000000000002")
	assert.ErrorContains(t, err, "User not found")
}

func TestGetUserEmptySub(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	_, err := getUser(context.Background(), c, GetOptions{}, "")
	assert.ErrorContains(t, err, "user sub must not be empty")
}
