package resource

import (
	"context"
	"strings"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var runbooks = Resource{
	Name:    "runbooks",
	Aliases: []string{"runbook", "rb"},
	List:    listRunbooks,
	Get:     getRunbook,
}

func listRunbooks(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.Runbooks.List(ctx, waroom.ListRunbooksParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"NAMESPACE", "CREATED", "UPDATED"}, Raw: items}
	for _, r := range items {
		t.Rows = append(t.Rows, []string{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)})
	}
	return t, nil
}

func getRunbook(ctx context.Context, c *waroom.Client, _ GetOptions, name string) (printer.Table, error) {
	r, err := c.Runbooks.Get(ctx, waroom.GetRunbookParams{Namespace: strings.TrimPrefix(name, "/")})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"NAMESPACE", "CREATED", "UPDATED"},
		Rows:    [][]string{{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)}},
		Raw:     r,
	}, nil
}
