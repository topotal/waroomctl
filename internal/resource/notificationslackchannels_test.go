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

func TestListNotificationSlackChannelsNotConfigured(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error": "Not found"}`)
	})

	_, err := listNotificationSlackChannels(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}})
	assert.ErrorContains(t, err, "404")
}

func TestListNotificationSlackChannelsRequiresService(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})

	_, err := listNotificationSlackChannels(context.Background(), c, GetOptions{})
	assert.ErrorContains(t, err, "--service is required for notificationslackchannels")
}
