package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListNotificationSlackChannels(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"name": "example-channel", "key": "C0000000000"}`)
	})

	tbl, err := listNotificationSlackChannels(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/service_notification_slack_channel", gotPath)
	assert.Equal(t, []string{"SERVICE", "CHANNEL", "CHANNEL ID"}, tbl.Headers)
	assert.Equal(t, [][]string{{"example-service", "example-channel", "C0000000000"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

// notFoundThenServices serves a 404 for the channel and services for the list.
func notFoundThenServices(t *testing.T, services string, requests *[]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v0/services/example-service/service_notification_slack_channel":
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"error": "Not found"}`)
		case "/api/v0/services":
			io.WriteString(w, `{"services": `+services+`, "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 1}}`)
		default:
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		}
	}
}

func TestListNotificationSlackChannelsNotConfigured(t *testing.T) {
	var requests []string
	c := newTestClient(t, notFoundThenServices(t, `[{"name": "example-service"}]`, &requests))

	tbl, err := listNotificationSlackChannels(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
	require.NoError(t, err)

	assert.Equal(t, []string{
		"GET /api/v0/services/example-service/service_notification_slack_channel",
		"GET /api/v0/services",
	}, requests)
	assert.Equal(t, []string{"SERVICE", "CHANNEL", "CHANNEL ID"}, tbl.Headers)
	assert.Empty(t, tbl.Rows)
	assert.Nil(t, tbl.Raw)
}

func TestListNotificationSlackChannelsServiceNotFound(t *testing.T) {
	var requests []string
	c := newTestClient(t, notFoundThenServices(t, `[{"name": "other-service"}]`, &requests))

	_, err := listNotificationSlackChannels(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
	assert.EqualError(t, err, `service "example-service" not found`)
}

func TestListNotificationSlackChannelsRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})

	_, err := listNotificationSlackChannels(context.Background(), c, GetOptions{})
	assert.ErrorContains(t, err, "--service is required for notificationslackchannels")
}
