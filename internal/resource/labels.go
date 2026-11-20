package resource

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var labels = Resource{
	Name:    "labels",
	Aliases: []string{"label"},
	List:    listLabels,
	Create:  newCreateLabel,
}

func listLabels(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	items, err := c.Labels.List(ctx, waroom.ListServiceLabelsParams{Name: o.Service, Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"UUID", "NAME", "COLOR", "CREATED"}, Raw: items}
	for _, l := range items {
		t.Rows = append(t.Rows, []string{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)})
	}
	return t, nil
}

type labelCreateOptions struct {
	service string
	color   string
}

func newCreateLabel(fs *pflag.FlagSet, s *Scope) CreateFunc {
	var color string
	addServiceFlag(fs, s)
	fs.StringVar(&color, "color", "", "Label color as a 6-digit hex code, with or without a leading # (required)")
	return func(ctx context.Context, c *waroom.Client, name string) (printer.Table, error) {
		return createLabel(ctx, c, labelCreateOptions{service: s.Service, color: color}, name)
	}
}

var hexColor = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

func createLabel(ctx context.Context, c *waroom.Client, o labelCreateOptions, name string) (printer.Table, error) {
	if o.service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	// The API takes the color without "#", but `get labels` prints it with one.
	color := strings.TrimPrefix(o.color, "#")
	if color == "" {
		return printer.Table{}, fmt.Errorf("--color is required for labels")
	}
	if !hexColor.MatchString(color) {
		return printer.Table{}, fmt.Errorf("invalid --color %q: want a 6-digit hex code such as #ff0000", o.color)
	}
	l, err := c.Labels.Create(ctx, waroom.CreateServiceLabelReq{Name: name, Color: color}, waroom.CreateServiceLabelParams{Name: o.service})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"UUID", "NAME", "COLOR", "CREATED"},
		Rows:    [][]string{{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)}},
		Raw:     l,
	}, nil
}
