package resource

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var incidents = Resource{
	Name:    "incidents",
	Aliases: []string{"incident", "inc"},
	List:    listIncidents,
	Get:     getIncident,
}

func listIncidents(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.Incidents.List(ctx, waroom.ListIncidentsParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"UUID", "TITLE", "SEVERITY", "STATUS", "SERVICE", "CREATED"}, Raw: items}
	for _, i := range items {
		t.Rows = append(t.Rows, []string{i.UUID.String(), i.Title, i.Severity, i.Status, i.Service.Name, formatTime(i.CreatedAt)})
	}
	return t, nil
}

func getIncident(ctx context.Context, c *waroom.Client, _ GetOptions, name string) (printer.Table, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid incident UUID %q: %w", name, err)
	}
	i, err := c.Incidents.Get(ctx, id)
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"UUID", "TITLE", "SEVERITY", "STATUS", "SERVICE", "CREATED"},
		Rows:    [][]string{{i.UUID.String(), i.Title, i.Severity, i.Status, i.Service.Name, formatTime(i.CreatedAt)}},
		Raw:     i,
	}, nil
}
