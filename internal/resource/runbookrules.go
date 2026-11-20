package resource

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var runbookRules = Resource{
	Name:    "runbookrules",
	Aliases: []string{"runbookrule", "rbr"},
	List:    listRunbookRules,
	Get:     getRunbookRule,
}

var runbookRuleHeaders = []string{"UUID", "PATTERN", "TARGET", "PRIORITY", "RUNBOOK", "CREATED"}

// runbookRulePageSize is the largest per_page the API accepts, used when
// scanning every page for a single rule.
const runbookRulePageSize = 100

func runbookRuleRow(r waroom.RunbookRuleListItem) []string {
	return []string{r.UUID.String(), r.Pattern, string(r.Target), fmt.Sprint(r.Priority), r.RunbookNamespace, formatTime(r.CreatedAt)}
}

func listRunbookRules(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for runbookrules (or set a service in the context)")
	}
	items, err := c.RunbookRules.List(ctx, waroom.ListServiceRunbookRulesParams{Name: o.Service, Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: runbookRuleHeaders, Raw: items}
	for _, r := range items {
		t.Rows = append(t.Rows, runbookRuleRow(r))
	}
	return t, nil
}

// getRunbookRule finds one rule by UUID. The API has no single-item endpoint,
// so it pages through List until the rule shows up or a page comes back empty;
// --page and --per-page do not apply.
func getRunbookRule(ctx context.Context, c *waroom.Client, o GetOptions, name string) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for runbookrules (or set a service in the context)")
	}
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid runbook rule UUID %q: %w", name, err)
	}
	for page := 1; ; page++ {
		items, err := c.RunbookRules.List(ctx, waroom.ListServiceRunbookRulesParams{
			Name:    o.Service,
			Page:    waroom.NewOptInt(page),
			PerPage: waroom.NewOptInt(runbookRulePageSize),
		})
		if err != nil {
			return printer.Table{}, err
		}
		for _, r := range items {
			if r.UUID == id {
				return printer.Table{Headers: runbookRuleHeaders, Rows: [][]string{runbookRuleRow(r)}, Raw: r}, nil
			}
		}
		if len(items) == 0 {
			return printer.Table{}, fmt.Errorf("runbook rule %q not found in service %q", name, o.Service)
		}
	}
}
