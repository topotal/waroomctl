package resource

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var runbookRules = Resource{
	Name:    "runbookrules",
	Aliases: []string{"runbookrule", "rbr"},
	List:    listRunbookRules,
	Get:     getRunbookRule,
	Create:  newCreateRunbookRule,
	// The API assigns the rule's UUID, so `create runbookrule` takes no NAME.
	CreateWithoutName: true,
	Delete:            deleteRunbookRule,
}

var runbookRuleHeaders = []string{"UUID", "PATTERN", "TARGET", "PRIORITY", "RUNBOOK", "CREATED"}

// runbookRulePageSize is the largest per_page the API accepts, used when
// scanning every page for a single rule.
const runbookRulePageSize = 100

func runbookRuleRow(r waroom.RunbookRuleListItem) []string {
	return []string{r.UUID.String(), r.Pattern, string(r.Target), fmt.Sprint(r.Priority), r.RunbookNamespace, formatTime(r.CreatedAt)}
}

func listRunbookRules(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if err := requireService("runbookrules", o.Service); err != nil {
		return printer.Table{}, err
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
	if err := requireService("runbookrules", o.Service); err != nil {
		return printer.Table{}, err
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

type runbookRuleCreateOptions struct {
	service  string
	pattern  string
	target   string
	priority int
	// prioritySet is false when --priority was not given; 0 is a valid priority.
	prioritySet bool
	runbook     string
}

func newCreateRunbookRule(fs *pflag.FlagSet, s *Scope) CreateFunc {
	var o runbookRuleCreateOptions
	addServiceFlag(fs, s)
	fs.StringVar(&o.pattern, "pattern", "", "Regular expression matched against the incident's title or description (required)")
	fs.StringVar(&o.target, "target", "title", "What --pattern is matched against: title or description")
	fs.IntVar(&o.priority, "priority", 0, "Priority among the service's rules; lower values are evaluated first (required)")
	fs.StringVar(&o.runbook, "runbook", "", "Namespace of the runbook the rule links to, with or without the leading / (required)")
	return func(ctx context.Context, c *waroom.Client, _ string) (printer.Table, error) {
		o.service = s.Service
		o.prioritySet = fs.Changed("priority")
		return createRunbookRule(ctx, c, o)
	}
}

func createRunbookRule(ctx context.Context, c *waroom.Client, o runbookRuleCreateOptions) (printer.Table, error) {
	if err := requireService("runbookrules", o.service); err != nil {
		return printer.Table{}, err
	}
	if o.pattern == "" {
		return printer.Table{}, fmt.Errorf("--pattern is required for runbookrules")
	}
	req := waroom.CreateRunbookRuleReq{Pattern: o.pattern, Priority: o.priority}
	// UnmarshalText rejects targets other than title and description.
	if err := req.Target.UnmarshalText([]byte(o.target)); err != nil {
		return printer.Table{}, fmt.Errorf("invalid --target %q: want title or description", o.target)
	}
	if !o.prioritySet {
		return printer.Table{}, fmt.Errorf("--priority is required for runbookrules")
	}
	if o.priority < 0 {
		return printer.Table{}, fmt.Errorf("invalid --priority %d: want 0 or more", o.priority)
	}
	if strings.TrimPrefix(o.runbook, "/") == "" {
		return printer.Table{}, fmt.Errorf("--runbook is required for runbookrules")
	}
	// The API looks the runbook up by its exact namespace, which starts with "/".
	req.RunbookNamespace = "/" + strings.TrimPrefix(o.runbook, "/")
	r, err := c.RunbookRules.Create(ctx, req, waroom.CreateServiceRunbookRuleParams{Name: o.service})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: runbookRuleHeaders,
		Rows:    [][]string{{r.UUID.String(), r.Pattern, string(r.Target), fmt.Sprint(r.Priority), r.RunbookNamespace, formatTime(r.CreatedAt)}},
		Raw:     r,
	}, nil
}

// deleteRunbookRule deletes the rule named by its UUID; rules have no name.
func deleteRunbookRule(ctx context.Context, c *waroom.Client, s Scope, name string) error {
	if err := requireService("runbookrules", s.Service); err != nil {
		return err
	}
	id, err := uuid.Parse(name)
	if err != nil {
		return fmt.Errorf("invalid runbook rule UUID %q: %w", name, err)
	}
	return c.RunbookRules.Delete(ctx, waroom.DeleteServiceRunbookRuleParams{Name: s.Service, UUID: id})
}
