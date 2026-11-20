package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/topotal/waroom-client-go/waroom"
)

// newTestClient returns a client that talks to a fake API server serving handler.
func newTestClient(t *testing.T, handler http.HandlerFunc) *waroom.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := waroom.NewClient(context.Background(), waroom.WithBaseURL(srv.URL), waroom.WithAPIKey("test"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}
