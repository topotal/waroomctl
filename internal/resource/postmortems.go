package resource

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var postmortems = Resource{
	Name:        "postmortems",
	Aliases:     []string{"postmortem", "pm"},
	List:        listPostmortems,
	Get:         getPostmortem,
	Describe:    describePostmortem,
	DescribeAll: describeAllPostmortems,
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

func describePostmortem(ctx context.Context, c *waroom.Client, _ Scope, name string) (printer.Description, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return nil, fmt.Errorf("invalid postmortem UUID %q: %w", name, err)
	}
	p, err := c.Postmortems.Get(ctx, waroom.GetPostmortemParams{UUID: id})
	if err != nil {
		return nil, err
	}
	incidents := make([]uuid.UUID, len(p.Incidents))
	for i, inc := range p.Incidents {
		incidents[i] = inc.UUID
	}
	return postmortemDescription(p.UUID, p.Title, string(p.Status), p.Author, incidents, p.CreatedAt, p.UpdatedAt, p.Blob), nil
}

// describePostmortemsPerPage is the API's maximum per_page, so describing
// every postmortem takes as few requests as possible.
const describePostmortemsPerPage = 100

// describeAllPostmortems describes every postmortem, reading all pages of
// List, which returns the blobs too.
func describeAllPostmortems(ctx context.Context, c *waroom.Client, _ Scope) ([]printer.Description, error) {
	var ds []printer.Description
	for page := 1; ; page++ {
		items, err := c.Postmortems.List(ctx, waroom.ListPostmortemsParams{
			Page:    waroom.NewOptInt(page),
			PerPage: waroom.NewOptInt(describePostmortemsPerPage),
		})
		if err != nil {
			return nil, err
		}
		for _, p := range items {
			incidents := make([]uuid.UUID, len(p.Incidents))
			for i, inc := range p.Incidents {
				incidents[i] = inc.UUID
			}
			ds = append(ds, postmortemDescription(p.UUID, p.Title, string(p.Status), p.Author, incidents, p.CreatedAt, p.UpdatedAt, p.Blob))
		}
		if len(items) < describePostmortemsPerPage {
			return ds, nil
		}
	}
}

func postmortemDescription(id uuid.UUID, title, status, author string, incidents []uuid.UUID, created time.Time, updated waroom.OptDateTime, blob string) printer.Description {
	ids := make([]string, len(incidents))
	for i, inc := range incidents {
		ids[i] = inc.String()
	}
	return printer.Description{
		{Name: "UUID", Value: id.String()},
		{Name: "Title", Value: title},
		{Name: "Status", Value: status},
		{Name: "Author", Value: author},
		{Name: "Incidents", Value: strings.Join(ids, ", ")},
		{Name: "Created", Value: formatTime(created)},
		{Name: "Updated", Value: formatOptTime(updated)},
		blobField(blob),
	}
}
