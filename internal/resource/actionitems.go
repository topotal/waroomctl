package resource

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var actionItems = Resource{
	Name:    "actionitems",
	Aliases: []string{"actionitem", "ai"},
	List:    listActionItems,
	Get:     getActionItem,
	Create:  newCreateActionItem,
	Delete:  deleteActionItem,
}

var actionItemHeaders = []string{"UUID", "TITLE", "STATUS", "ASSIGNEE", "CREATED"}

// parseIncidentFlag validates --incident, which scopes every action item verb.
func parseIncidentFlag(incident string) (uuid.UUID, error) {
	if incident == "" {
		return uuid.UUID{}, fmt.Errorf("--incident is required for actionitems")
	}
	id, err := uuid.Parse(incident)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid incident UUID %q: %w", incident, err)
	}
	return id, nil
}

func parseActionItemUUID(name string) (uuid.UUID, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid action item UUID %q: %w", name, err)
	}
	return id, nil
}

func listActionItems(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	incident, err := parseIncidentFlag(o.Incident)
	if err != nil {
		return printer.Table{}, err
	}
	items, err := c.ActionItems.List(ctx, waroom.ListIncidentActionItemsParams{UUID: incident, Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: actionItemHeaders, Raw: items}
	for _, i := range items {
		var assignee string
		if a, ok := i.Assignee.Get(); ok {
			assignee = a.Nickname
		}
		t.Rows = append(t.Rows, []string{i.UUID.String(), i.Title, string(i.Status), assignee, formatTime(i.CreatedAt)})
	}
	return t, nil
}

func getActionItem(ctx context.Context, c *waroom.Client, o GetOptions, name string) (printer.Table, error) {
	incident, err := parseIncidentFlag(o.Incident)
	if err != nil {
		return printer.Table{}, err
	}
	id, err := parseActionItemUUID(name)
	if err != nil {
		return printer.Table{}, err
	}
	i, err := c.ActionItems.Get(ctx, waroom.GetIncidentActionItemParams{UUID: incident, ActionItemUUID: id})
	if err != nil {
		return printer.Table{}, err
	}
	var assignee string
	if a, ok := i.Assignee.Get(); ok {
		assignee = a.Nickname
	}
	return printer.Table{
		Headers: actionItemHeaders,
		Rows:    [][]string{{i.UUID.String(), i.Title, string(i.Status), assignee, formatTime(i.CreatedAt)}},
		Raw:     i,
	}, nil
}

type actionItemCreateOptions struct {
	incident string
	status   string
}

func newCreateActionItem(fs *pflag.FlagSet, s *Scope) CreateFunc {
	var status string
	addIncidentFlag(fs, s)
	fs.StringVar(&status, "status", "", "Action item status: open|closed|skipped (default: the API's default)")
	return func(ctx context.Context, c *waroom.Client, name string) (printer.Table, error) {
		return createActionItem(ctx, c, actionItemCreateOptions{incident: s.Incident, status: status}, name)
	}
}

// createActionItem creates an action item titled name.
func createActionItem(ctx context.Context, c *waroom.Client, o actionItemCreateOptions, name string) (printer.Table, error) {
	incident, err := parseIncidentFlag(o.incident)
	if err != nil {
		return printer.Table{}, err
	}
	if name == "" {
		return printer.Table{}, fmt.Errorf("an action item title is required")
	}
	req := waroom.CreateActionItemReq{Title: name}
	// The client does not export the status enum type, so set it from constants.
	switch o.status {
	case "":
	case "open":
		req.Status.SetTo("open")
	case "closed":
		req.Status.SetTo("closed")
	case "skipped":
		req.Status.SetTo("skipped")
	default:
		return printer.Table{}, fmt.Errorf("invalid --status %q: want open, closed or skipped", o.status)
	}
	i, err := c.ActionItems.Create(ctx, req, waroom.CreateIncidentActionItemParams{UUID: incident})
	if err != nil {
		return printer.Table{}, err
	}
	var assignee string
	if a, ok := i.Assignee.Get(); ok {
		assignee = a.Nickname
	}
	return printer.Table{
		Headers: actionItemHeaders,
		Rows:    [][]string{{i.UUID.String(), i.Title, string(i.Status), assignee, formatTime(i.CreatedAt)}},
		Raw:     i,
	}, nil
}

func deleteActionItem(ctx context.Context, c *waroom.Client, s Scope, name string) error {
	incident, err := parseIncidentFlag(s.Incident)
	if err != nil {
		return err
	}
	id, err := parseActionItemUUID(name)
	if err != nil {
		return err
	}
	return c.ActionItems.Delete(ctx, waroom.DeleteIncidentActionItemParams{UUID: incident, ActionItemUUID: id})
}
