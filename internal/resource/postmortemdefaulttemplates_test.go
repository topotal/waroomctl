package resource

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestBlobPreview(t *testing.T) {
	long := strings.Repeat("a", previewWidth+10)
	assert.Equal(t, strings.Repeat("a", previewWidth-3)+"...", blobPreview(long))
	assert.Equal(t, "# Title", blobPreview("  \n  # Title  \nbody"))
	assert.Equal(t, "", blobPreview("\n\n"))
}

func TestPostmortemDefaultTemplatesNoGet(t *testing.T) {
	r, ok := Lookup("pmdt")
	require.True(t, ok)
	assert.Equal(t, "postmortemdefaulttemplates", r.Name)
	assert.Nil(t, r.Get, "singleton: NAME is not supported")
}
