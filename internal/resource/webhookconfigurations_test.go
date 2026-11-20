package resource

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroom-client-go/waroom"
)

const testWebhookConfigurationUUID = "00000000-0000-0000-0000-000000000010"

func TestListWebhookConfigurations(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"webhook_configurations": [{
			"uuid": "00000000-0000-0000-0000-000000000010",
			"name": "example-webhook",
			"url": "https://example.com/webhook",
			"state": "verified",
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-01T00:00:00Z"
		}], "response_metadata": {"current_page": 2, "next_page": null, "prev_page": 1, "total_pages": 2, "total_count": 2}}`)
	})

	tbl, err := listWebhookConfigurations(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}, Page: 2, PerPage: 1})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/webhook_configurations", gotPath)
	assert.Contains(t, gotQuery, "page=2")
	assert.Contains(t, gotQuery, "per_page=1")
	assert.Equal(t, []string{"UUID", "NAME", "HOST", "STATE", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{testWebhookConfigurationUUID, "example-webhook", "https://example.com", "verified"}, tbl.Rows[0][:4])
	assert.NotEmpty(t, tbl.Rows[0][4], "CREATED")

	// url.URL has no MarshalJSON of its own; the generated type must print it as a string.
	b, err := json.Marshal(tbl.Raw)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"url":"https://example.com/webhook"`)
}

func TestGetWebhookConfiguration(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"webhook_configuration": {
			"uuid": "00000000-0000-0000-0000-000000000010",
			"name": "example-webhook",
			"url": "https://user:secret@example.com/hooks/path-token?token=placeholder-token",
			"state": "unverified",
			"webhook_subscription_events": [
				{"uuid": "00000000-0000-0000-0000-000000000011", "event_type": "incident_created", "event_version": "v1"}
			],
			"created_at": "2025-01-01T00:00:00Z",
			"updated_at": "2025-01-01T00:00:00Z"
		}}`)
	})

	tbl, err := getWebhookConfiguration(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}}, testWebhookConfigurationUUID)
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/webhook_configurations/"+testWebhookConfigurationUUID, gotPath)
	assert.Equal(t, []string{"UUID", "NAME", "HOST", "STATE", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{testWebhookConfigurationUUID, "example-webhook", "https://example.com", "unverified"}, tbl.Rows[0][:4])
	// The table shows only scheme://host: webhook URLs can embed tokens in userinfo, path or query.
	for _, cell := range tbl.Rows[0] {
		assert.NotContains(t, cell, "secret")
		assert.NotContains(t, cell, "token")
	}

	b, err := json.Marshal(tbl.Raw)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"event_type":"incident_created"`)
	assert.Contains(t, string(b), `"url":"https://user:secret@example.com/hooks/path-token?token=placeholder-token"`, "-o json|yaml keeps the full URL")
}

func TestWebhookConfigurationValidation(t *testing.T) {
	tests := []struct {
		name    string
		run     func(ctx context.Context, c *waroom.Client) error
		wantErr string
	}{
		{"list without service", func(ctx context.Context, c *waroom.Client) error {
			_, err := listWebhookConfigurations(ctx, c, GetOptions{})
			return err
		}, "--service is required for webhookconfigurations"},
		{"get without service", func(ctx context.Context, c *waroom.Client) error {
			_, err := getWebhookConfiguration(ctx, c, GetOptions{}, testWebhookConfigurationUUID)
			return err
		}, "--service is required for webhookconfigurations"},
		{"get with invalid UUID", func(ctx context.Context, c *waroom.Client) error {
			_, err := getWebhookConfiguration(ctx, c, GetOptions{Scope: Scope{Service: "example-service"}}, "not-a-uuid")
			return err
		}, `invalid webhook configuration UUID "not-a-uuid"`},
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
