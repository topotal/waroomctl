package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateService(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"service": {"name": "example-service"}}`)
	})

	tbl, err := createService(context.Background(), c, "example-service")
	require.NoError(t, err)

	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/api/v0/services", gotPath)
	assert.JSONEq(t, `{"service": {"name": "example-service"}}`, gotBody)
	assert.Equal(t, []string{"NAME"}, tbl.Headers)
	assert.Equal(t, [][]string{{"example-service"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestCreateServiceAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		// The server returns "errors", not the "error" in the spec
		// (topotal/waroom-backend#3849), so the client drops the message for now.
		io.WriteString(w, `{"errors": ["Name has already been taken"]}`)
	})

	_, err := createService(context.Background(), c, "example-service")
	assert.ErrorContains(t, err, "422")
}
