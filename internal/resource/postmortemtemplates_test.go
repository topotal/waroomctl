package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
