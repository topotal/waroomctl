package cmd

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestListRunbookRules(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v0/services/my-service/runbook_rules" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("page = %q, want 2", got)
		}
		if got := r.URL.Query().Get("per_page"); got != "10" {
			t.Errorf("per_page = %q, want 10", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
  "runbook_rules": [
    {
      "uuid": "11111111-1111-1111-1111-111111111111",
      "pattern": "^database",
      "target": "title",
      "priority": 1,
      "runbook_namespace": "/example",
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-02T00:00:00Z"
    }
  ],
  "response_metadata": {"current_page": 2, "next_page": null, "prev_page": 1, "total_pages": 2, "total_count": 11}
}`))
	})

	got, err := listRunbookRules(context.Background(), c, getOptions{service: "my-service", page: 2, perPage: 10})
	if err != nil {
		t.Fatalf("listRunbookRules: %v", err)
	}
	wantHeaders := []string{"UUID", "PATTERN", "TARGET", "PRIORITY", "RUNBOOK", "CREATED"}
	if !reflect.DeepEqual(got.Headers, wantHeaders) {
		t.Errorf("Headers = %v, want %v", got.Headers, wantHeaders)
	}
	if len(got.Rows) != 1 {
		t.Fatalf("len(Rows) = %d, want 1", len(got.Rows))
	}
	row := got.Rows[0]
	wantRow := []string{"11111111-1111-1111-1111-111111111111", "^database", "title", "1", "/example"}
	if !reflect.DeepEqual(row[:5], wantRow) {
		t.Errorf("Rows[0] = %v, want prefix %v", row, wantRow)
	}
	if row[5] == "" {
		t.Errorf("CREATED is empty")
	}
	if got.Raw == nil {
		t.Errorf("Raw is nil")
	}
}

func TestListRunbookRulesRequiresService(t *testing.T) {
	c := newTestClient(t, unexpectedRequest(t))

	_, err := listRunbookRules(context.Background(), c, getOptions{})
	if err == nil || !strings.Contains(err.Error(), "--service is required") {
		t.Errorf("err = %v, want --service is required", err)
	}
}

func TestLookupRunbookRules(t *testing.T) {
	for _, name := range []string{"runbookrules", "runbookrule", "rbr"} {
		r, ok := lookupResource(name)
		if !ok {
			t.Errorf("lookupResource(%q) not found", name)
			continue
		}
		if r.list == nil {
			t.Errorf("lookupResource(%q).list is nil", name)
		}
		if r.get != nil {
			t.Errorf("lookupResource(%q).get should be nil (no single-item API)", name)
		}
	}
}
