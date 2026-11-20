package resource

import (
	"context"

	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var services = Resource{
	Name:    "services",
	Aliases: []string{"service", "svc"},
	List:    listServices,
	Create:  func(*pflag.FlagSet, *Scope) CreateFunc { return createService },
}

func listServices(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	items, err := c.Services.List(ctx, waroom.ListServicesParams{})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"NAME"}, Raw: items}
	for _, s := range items {
		t.Rows = append(t.Rows, []string{s.Name})
	}
	return t, nil
}

func createService(ctx context.Context, c *waroom.Client, name string) (printer.Table, error) {
	s, err := c.Services.Create(ctx, waroom.CreateServiceReq{Name: name})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"NAME"},
		Rows:    [][]string{{s.Name}},
		Raw:     s,
	}, nil
}
