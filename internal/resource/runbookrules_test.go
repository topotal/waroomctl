package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runbookRuleJSON(id, pattern string) string {
	return fmt.Sprintf(`{
	"uuid": %q,
	"pattern": %q,
	"target": "title",
	"priority": 1,
	"runbook_namespace": "/default",
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-01T00:00:00Z"
}`, id, pattern)
}

func runbookRulesJSON(items ...string) string {
	return fmt.Sprintf(`{"runbook_rules": [%s], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": %d}}`, strings.Join(items, ","), len(items))
}

func TestListRunbookRules(t *testing.T) {
	var gotMethod, gotPath, gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, runbookRulesJSON(runbookRuleJSON("00000000-0000-0000-0000-000000000001", "^example")))
	})

	tbl, err := listRunbookRules(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}, Page: 2, PerPage: 10})
	require.NoError(t, err)

	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/runbook_rules", gotPath)
	assert.Equal(t, "page=2&per_page=10", gotQuery)
	assert.Equal(t, []string{"UUID", "PATTERN", "TARGET", "PRIORITY", "RUNBOOK", "CREATED"}, tbl.Headers)
	require.Len(t, tbl.Rows, 1)
	row := tbl.Rows[0]
	assert.Equal(t, []string{"00000000-0000-0000-0000-000000000001", "^example", "title", "1", "/default"}, row[:5])
	assert.NotEmpty(t, row[5], "CREATED")
	assert.NotNil(t, tbl.Raw)
}

func TestGetRunbookRule(t *testing.T) {
	const want = "00000000-0000-0000-0000-000000000002"
	var gotQueries []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/services/example-service/runbook_rules", r.URL.Path)
		gotQueries = append(gotQueries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("page") {
		case "1":
			io.WriteString(w, runbookRulesJSON(runbookRuleJSON("00000000-0000-0000-0000-000000000001", "^first")))
		case "2":
			io.WriteString(w, runbookRulesJSON(runbookRuleJSON(want, "^second")))
		default:
			io.WriteString(w, runbookRulesJSON())
		}
	})

	tbl, err := getRunbookRule(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}}, want)
	require.NoError(t, err)

	assert.Equal(t, []string{"page=1&per_page=100", "page=2&per_page=100"}, gotQueries)
	require.Len(t, tbl.Rows, 1)
	assert.Equal(t, []string{want, "^second"}, tbl.Rows[0][:2])
	assert.NotNil(t, tbl.Raw)
}

func TestGetRunbookRuleNotFound(t *testing.T) {
	var requests int
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			io.WriteString(w, runbookRulesJSON(runbookRuleJSON("00000000-0000-0000-0000-000000000001", "^first")))
			return
		}
		io.WriteString(w, runbookRulesJSON())
	})

	_, err := getRunbookRule(context.Background(), c, GetOptions{Scope: Scope{Service: "example-service"}}, "00000000-0000-0000-0000-000000000009")
	assert.ErrorContains(t, err, `runbook rule "00000000-0000-0000-0000-000000000009" not found in service "example-service"`)
	assert.Equal(t, 2, requests)
}

func TestRunbookRulesValidation(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
	})
	ctx := context.Background()

	_, err := listRunbookRules(ctx, c, GetOptions{})
	assert.ErrorContains(t, err, "--service is required for runbookrules")

	_, err = getRunbookRule(ctx, c, GetOptions{}, "00000000-0000-0000-0000-000000000001")
	assert.ErrorContains(t, err, "--service is required for runbookrules")

	_, err = getRunbookRule(ctx, c, GetOptions{Scope: Scope{Service: "example-service"}}, "not-a-uuid")
	assert.ErrorContains(t, err, `invalid runbook rule UUID "not-a-uuid"`)
}

func TestCreateRunbookRule(t *testing.T) {
	for _, runbook := range []string{"default", "/default"} {
		t.Run(runbook, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotBody struct {
				RunbookRule map[string]any `json:"runbook_rule"`
			}
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, runbookRuleJSON("00000000-0000-0000-0000-000000000001", "^example"))
			})

			tbl, err := createRunbookRule(context.Background(), c, runbookRuleCreateOptions{
				service: "example-service", pattern: "^example", target: "title", priority: 1, prioritySet: true, runbook: runbook,
			})
			require.NoError(t, err)

			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, "/api/v0/services/example-service/runbook_rules", gotPath)
			assert.Equal(t, "^example", gotBody.RunbookRule["pattern"])
			assert.Equal(t, "title", gotBody.RunbookRule["target"])
			assert.EqualValues(t, 1, gotBody.RunbookRule["priority"])
			assert.Equal(t, "/default", gotBody.RunbookRule["runbook_namespace"])
			assert.Equal(t, runbookRuleHeaders, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			row := tbl.Rows[0]
			assert.Equal(t, []string{"00000000-0000-0000-0000-000000000001", "^example", "title", "1", "/default"}, row[:5])
			assert.NotEmpty(t, row[5], "CREATED")
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestCreateRunbookRuleValidation(t *testing.T) {
	valid := runbookRuleCreateOptions{service: "example-service", pattern: "^example", target: "title", priority: 1, prioritySet: true, runbook: "/default"}
	tests := []struct {
		name    string
		modify  func(o *runbookRuleCreateOptions)
		wantErr string
	}{
		{"missing service", func(o *runbookRuleCreateOptions) { o.service = "" }, "--service is required for runbookrules"},
		{"missing pattern", func(o *runbookRuleCreateOptions) { o.pattern = "" }, "--pattern is required for runbookrules"},
		{"invalid target", func(o *runbookRuleCreateOptions) { o.target = "summary" }, `invalid --target "summary"`},
		{"missing priority", func(o *runbookRuleCreateOptions) { o.prioritySet = false }, "--priority is required for runbookrules"},
		{"negative priority", func(o *runbookRuleCreateOptions) { o.priority = -1 }, "invalid --priority -1"},
		{"missing runbook", func(o *runbookRuleCreateOptions) { o.runbook = "" }, "--runbook is required for runbookrules"},
		{"slash only runbook", func(o *runbookRuleCreateOptions) { o.runbook = "/" }, "--runbook is required for runbookrules"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			o := valid
			tt.modify(&o)
			_, err := createRunbookRule(context.Background(), c, o)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestDeleteRunbookRule(t *testing.T) {
	const id = "00000000-0000-0000-0000-000000000001"
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, deleteRunbookRule(context.Background(), c, Scope{Service: "example-service"}, id))
	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/runbook_rules/"+id, gotPath)
}

func TestDeleteRunbookRuleErrors(t *testing.T) {
	tests := []struct {
		name    string
		scope   Scope
		rule    string
		wantErr string
	}{
		{"missing service", Scope{}, "00000000-0000-0000-0000-000000000001", "--service is required for runbookrules"},
		{"invalid UUID", Scope{Service: "example-service"}, "not-a-uuid", `invalid runbook rule UUID "not-a-uuid"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			assert.ErrorContains(t, deleteRunbookRule(context.Background(), c, tt.scope, tt.rule), tt.wantErr)
		})
	}
}
