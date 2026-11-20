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
	assert.Equal(t, [][]string{{"0", "<none>"}}, tbl.Rows)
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

func TestPreviewBlobTruncates(t *testing.T) {
	long := strings.Repeat("あ", templatePreviewLen+5)
	assert.Equal(t, strings.Repeat("あ", templatePreviewLen)+"...", previewBlob(long))
}

func TestIncidentDescriptionTemplatesNoSingleGet(t *testing.T) {
	r, ok := Lookup("idt")
	require.True(t, ok)
	assert.Equal(t, "incidentdescriptiontemplates", r.Name)
	assert.Nil(t, r.Get)
}
