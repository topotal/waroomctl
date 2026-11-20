package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/topotal/waroom-client-go/waroom"
)

// newTestClient returns a client that sends every request to handler.
func newTestClient(t *testing.T, handler http.HandlerFunc) *waroom.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := waroom.NewClient(context.Background(), waroom.WithBaseURL(srv.URL), waroom.WithAPIKey("test"))
	if err != nil {
		t.Fatalf("create client: %v", err)
	}
	return c
}

// unexpectedRequest fails the test if the API is called at all.
func unexpectedRequest(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusInternalServerError)
	}
}
