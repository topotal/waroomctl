package resource

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var postmortems = Resource{
	Name:    "postmortems",
	Aliases: []string{"postmortem", "pm"},
	List:    listPostmortems,
	Get:     getPostmortem,
}

func listPostmortems(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.Postmortems.List(ctx, waroom.ListPostmortemsParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"UUID", "TITLE", "STATUS", "AUTHOR", "CREATED"}, Raw: items}
	for _, p := range items {
		t.Rows = append(t.Rows, []string{p.UUID.String(), p.Title, string(p.Status), p.Author, formatTime(p.CreatedAt)})
	}
	return t, nil
}

func getPostmortem(ctx context.Context, c *waroom.Client, _ GetOptions, name string) (printer.Table, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid postmortem UUID %q: %w", name, err)
	}
	p, err := c.Postmortems.Get(ctx, waroom.GetPostmortemParams{UUID: id})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"UUID", "TITLE", "STATUS", "AUTHOR", "CREATED"},
		Rows:    [][]string{{p.UUID.String(), p.Title, string(p.Status), p.Author, formatTime(p.CreatedAt)}},
		Raw:     p,
	}, nil
}
