package resource

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/printer"
)

const (
	testPostmortemUUID = "00000000-0000-0000-0000-000000000010"
	testIncidentUUID1  = "00000000-0000-0000-0000-000000000001"
	testIncidentUUID2  = "00000000-0000-0000-0000-000000000002"
)

func postmortemItemJSON(id, title, blob string, incidentUUIDs ...string) string {
	var incidents []string
	for _, u := range incidentUUIDs {
		incidents = append(incidents, fmt.Sprintf(`{"uuid": %q, "title": "Example incident", "severity": "sev1", "status": "resolved", "root_cause": "", "experimental": false, "service": {"name": "example-service"}, "created_at": "2025-01-01T00:00:00Z"}`, u))
	}
	return fmt.Sprintf(`{"uuid": %q, "title": %q, "blob": %q, "author": "example-user", "status": "draft", "incidents": [%s], "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-02T00:00:00Z"}`,
		id, title, blob, strings.Join(incidents, ","))
}

func TestDescribePostmortem(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"postmortem": `+postmortemItemJSON(testPostmortemUUID, "Example postmortem", "# Summary\n", testIncidentUUID1, testIncidentUUID2)+`}`)
	})

	d, err := describePostmortem(context.Background(), c, Scope{}, testPostmortemUUID)
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/postmortems/"+testPostmortemUUID, gotPath)
	assert.Equal(t, printer.Description{
		{Name: "UUID", Value: testPostmortemUUID},
		{Name: "Title", Value: "Example postmortem"},
		{Name: "Status", Value: "draft"},
		{Name: "Author", Value: "example-user"},
		{Name: "Incidents", Value: testIncidentUUID1 + ", " + testIncidentUUID2},
		{Name: "Created", Value: formatTime(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))},
		{Name: "Updated", Value: formatTime(time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC))},
		{Name: "Blob", Value: "# Summary\n", Block: true},
	}, d)
}

func TestDescribePostmortemInvalidUUID(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})

	_, err := describePostmortem(context.Background(), c, Scope{}, "not-a-uuid")
	assert.ErrorContains(t, err, `invalid postmortem UUID "not-a-uuid"`)
}

func TestDescribeAllPostmortems(t *testing.T) {
	page := func(from, n int) string {
		var items []string
		for i := from; i < from+n; i++ {
			items = append(items, postmortemItemJSON(fmt.Sprintf("00000000-0000-0000-0000-%012d", i), fmt.Sprintf("PM %d", i), fmt.Sprintf("# PM %d\n", i)))
		}
		return `{"postmortems": [` + strings.Join(items, ",") + `], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 0}}`
	}
	var gotQueries []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/postmortems", r.URL.Path)
		gotQueries = append(gotQueries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			io.WriteString(w, page(0, 100))
			return
		}
		io.WriteString(w, page(100, 1))
	})

	ds, err := describeAllPostmortems(context.Background(), c, Scope{})
	require.NoError(t, err)

	assert.Equal(t, []string{"page=1&per_page=100", "page=2&per_page=100"}, gotQueries)
	require.Len(t, ds, 101)
	assert.Equal(t, printer.Field{Name: "UUID", Value: "00000000-0000-0000-0000-000000000100"}, ds[100][0])
	assert.Equal(t, printer.Field{Name: "Incidents", Value: ""}, ds[100][4])
	assert.Equal(t, printer.Field{Name: "Blob", Value: "# PM 100\n", Block: true}, ds[100][7])
}
