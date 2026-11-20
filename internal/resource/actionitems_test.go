package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroom-client-go/waroom"
)

const (
	testIncidentUUID   = "00000000-0000-0000-0000-000000000001"
	testActionItemUUID = "00000000-0000-0000-0000-000000000002"
)

const actionItemJSON = `{
	"uuid": "00000000-0000-0000-0000-000000000002",
	"title": "Example action item",
	"status": "open",
	"position": 1,
	"assignee": {
		"sub": "auth0|example",
		"nickname": "example-user",
		"picture": "https://example.com/example-user.png",
		"status": "active",
		"slack_user": null,
		"phone_verified": false,
		"created_at": "2025-01-01T00:00:00Z"
	},
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-01T00:00:00Z"
}`

func TestListActionItems(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"action_items": [`+actionItemJSON+`, {
			"uuid": "00000000-0000-0000-0000-000000000003",
			"title": "Unassigned action item",
			"status": "skipped",
			"position": 2,
			"assignee": null,
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-01T00:00:00Z"
		}], "response_metadata": {"current_page": 2, "next_page": null, "prev_page": 1, "total_pages": 2, "total_count": 2}}`)
	})

	tbl, err := listActionItems(context.Background(), c, GetOptions{Scope: Scope{Incident: testIncidentUUID}, Page: 2, PerPage: 1})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/incidents/"+testIncidentUUID+"/action_items", gotPath)
	assert.Contains(t, gotQuery, "page=2")
	assert.Contains(t, gotQuery, "per_page=1")
	assert.Equal(t, []string{"UUID", "TITLE", "STATUS", "ASSIGNEE", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 2)
	assert.Equal(t, []string{testActionItemUUID, "Example action item", "open", "example-user"}, tbl.Rows[0][:4])
	assert.NotEmpty(t, tbl.Rows[0][4], "CREATED")
	assert.Equal(t, []string{"00000000-0000-0000-0000-000000000003", "Unassigned action item", "skipped", ""}, tbl.Rows[1][:4])
	assert.NotNil(t, tbl.Raw)
}

func TestGetActionItem(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"action_item": `+actionItemJSON+`}`)
	})

	tbl, err := getActionItem(context.Background(), c, GetOptions{Scope: Scope{Incident: testIncidentUUID}}, testActionItemUUID)
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/incidents/"+testIncidentUUID+"/action_items/"+testActionItemUUID, gotPath)
	assert.Equal(t, []string{"UUID", "TITLE", "STATUS", "ASSIGNEE", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{testActionItemUUID, "Example action item", "open", "example-user"}, tbl.Rows[0][:4])
	assert.NotNil(t, tbl.Raw)
}

func TestCreateActionItem(t *testing.T) {
	tests := []struct {
		status   string
		wantBody string
	}{
		{"", `{"action_item": {"title": "Example action item"}}`},
		{"closed", `{"action_item": {"title": "Example action item", "status": "closed"}}`},
	}
	for _, tt := range tests {
		t.Run("status="+tt.status, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, `{"action_item": `+actionItemJSON+`}`)
			})

			tbl, err := createActionItem(context.Background(), c, actionItemCreateOptions{incident: testIncidentUUID, status: tt.status}, "Example action item")
			require.NoError(t, err)

			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, "/api/v0/incidents/"+testIncidentUUID+"/action_items", gotPath)
			assert.JSONEq(t, tt.wantBody, gotBody)
			assert.Equal(t, []string{"UUID", "TITLE", "STATUS", "ASSIGNEE", "CREATED"}, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			assert.Equal(t, []string{testActionItemUUID, "Example action item", "open", "example-user"}, tbl.Rows[0][:4])
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestDeleteActionItem(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, deleteActionItem(context.Background(), c, Scope{Incident: testIncidentUUID}, testActionItemUUID))
	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/incidents/"+testIncidentUUID+"/action_items/"+testActionItemUUID, gotPath)
}

func TestActionItemValidation(t *testing.T) {
	tests := []struct {
		name    string
		run     func(ctx context.Context, c *waroom.Client) error
		wantErr string
	}{
		{"list without incident", func(ctx context.Context, c *waroom.Client) error {
			_, err := listActionItems(ctx, c, GetOptions{})
			return err
		}, "--incident is required for actionitems"},
		{"list with invalid incident", func(ctx context.Context, c *waroom.Client) error {
			_, err := listActionItems(ctx, c, GetOptions{Scope: Scope{Incident: "not-a-uuid"}})
			return err
		}, `invalid incident UUID "not-a-uuid"`},
		{"get without incident", func(ctx context.Context, c *waroom.Client) error {
			_, err := getActionItem(ctx, c, GetOptions{}, testActionItemUUID)
			return err
		}, "--incident is required for actionitems"},
		{"get with invalid UUID", func(ctx context.Context, c *waroom.Client) error {
			_, err := getActionItem(ctx, c, GetOptions{Scope: Scope{Incident: testIncidentUUID}}, "not-a-uuid")
			return err
		}, `invalid action item UUID "not-a-uuid"`},
		{"create without incident", func(ctx context.Context, c *waroom.Client) error {
			_, err := createActionItem(ctx, c, actionItemCreateOptions{}, "Example action item")
			return err
		}, "--incident is required for actionitems"},
		{"create with empty title", func(ctx context.Context, c *waroom.Client) error {
			_, err := createActionItem(ctx, c, actionItemCreateOptions{incident: testIncidentUUID}, "")
			return err
		}, "an action item title is required"},
		{"create with invalid status", func(ctx context.Context, c *waroom.Client) error {
			_, err := createActionItem(ctx, c, actionItemCreateOptions{incident: testIncidentUUID, status: "done"}, "Example action item")
			return err
		}, `invalid --status "done"`},
		{"delete without incident", func(ctx context.Context, c *waroom.Client) error {
			return deleteActionItem(ctx, c, Scope{}, testActionItemUUID)
		}, "--incident is required for actionitems"},
		{"delete with invalid UUID", func(ctx context.Context, c *waroom.Client) error {
			return deleteActionItem(ctx, c, Scope{Incident: testIncidentUUID}, "not-a-uuid")
		}, `invalid action item UUID "not-a-uuid"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			assert.ErrorContains(t, tt.run(context.Background(), c), tt.wantErr)
		})
	}
}
