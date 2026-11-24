package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var labels = Resource{
	Name:    "labels",
	Aliases: []string{"label"},
	List:    listLabels,
	Create:  newCreateLabel,
	Delete:  deleteLabel,
	Edit:    &Editor{Fetch: fetchLabelEdit, Update: updateLabel},
}

var labelHeaders = []string{"UUID", "NAME", "COLOR", "CREATED"}

func listLabels(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	items, err := c.Labels.List(ctx, waroom.ListServiceLabelsParams{Name: o.Service, Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: labelHeaders, Raw: items}
	for _, l := range items {
		t.Rows = append(t.Rows, labelRow(l))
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
	fs.StringVar(&color, "color", "", "Label color as a 6-digit hex code, with or without a leading # (random if omitted)")
	return func(ctx context.Context, c *waroom.Client, name string) (printer.Table, error) {
		return createLabel(ctx, c, labelCreateOptions{service: s.Service, color: color}, name)
	}
}

var hexColor = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

// randomColor picks the color for a label created without --color. It is a
// variable so tests can fix it.
var randomColor = func() string {
	return fmt.Sprintf("%06x", rand.IntN(0x1000000))
}

func createLabel(ctx context.Context, c *waroom.Client, o labelCreateOptions, name string) (printer.Table, error) {
	if o.service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	// The API takes the color without "#", but `get labels` prints it with one.
	color := strings.TrimPrefix(o.color, "#")
	if o.color == "" {
		color = randomColor()
	}
	if !hexColor.MatchString(color) {
		return printer.Table{}, fmt.Errorf("invalid --color %q: want a 6-digit hex code such as #ff0000", o.color)
	}
	l, err := c.Labels.Create(ctx, waroom.CreateServiceLabelReq{Name: name, Color: color}, waroom.CreateServiceLabelParams{Name: o.service})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: labelHeaders,
		Rows:    [][]string{{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)}},
		Raw:     l,
	}, nil
}

// labelPageSize is the largest per_page the API accepts, used when scanning
// every page for a single label.
const labelPageSize = 100

func labelRow(l waroom.Label) []string {
	return []string{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)}
}

// findLabel finds one label by NAME, which is either the label's UUID or its
// name (unique within a service). The API has no single-item endpoint or
// lookup by name, so it pages through List until the label shows up or a page
// comes back empty.
func findLabel(ctx context.Context, c *waroom.Client, service, name string) (waroom.Label, error) {
	id, err := uuid.Parse(name)
	byUUID := err == nil
	for page := 1; ; page++ {
		items, err := c.Labels.List(ctx, waroom.ListServiceLabelsParams{
			Name:    service,
			Page:    waroom.NewOptInt(page),
			PerPage: waroom.NewOptInt(labelPageSize),
		})
		if err != nil {
			return waroom.Label{}, err
		}
		for _, l := range items {
			if (byUUID && l.UUID == id) || (!byUUID && l.Name == name) {
				return l, nil
			}
		}
		if len(items) == 0 {
			return waroom.Label{}, fmt.Errorf("label %q not found in service %q", name, service)
		}
	}
}

// labelUUID resolves NAME to a label UUID, listing labels only when NAME is a
// name.
func labelUUID(ctx context.Context, c *waroom.Client, service, name string) (uuid.UUID, error) {
	if id, err := uuid.Parse(name); err == nil {
		return id, nil
	}
	l, err := findLabel(ctx, c, service, name)
	if err != nil {
		return uuid.UUID{}, err
	}
	return l.UUID, nil
}

// labelEdit is what `edit label` opens: the fields the update API takes.
type labelEdit struct {
	Name string `json:"name"`
	// Color has no leading "#", as the API returns it; unquoted, "#" would
	// start a YAML comment.
	Color string `json:"color"`
}

func fetchLabelEdit(ctx context.Context, c *waroom.Client, s Scope, name string) (any, error) {
	if s.Service == "" {
		return nil, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	l, err := findLabel(ctx, c, s.Service, name)
	if err != nil {
		return nil, err
	}
	return labelEdit{Name: l.Name, Color: l.Color}, nil
}

// updateLabel sends the fields that differ between orig and edited.
func updateLabel(ctx context.Context, c *waroom.Client, s Scope, name string, orig, edited []byte) (printer.Table, error) {
	if s.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	var before, after labelEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}
	after.Color = strings.TrimPrefix(after.Color, "#")
	if after.Name == "" {
		return printer.Table{}, fmt.Errorf("name is required")
	}
	if !hexColor.MatchString(after.Color) {
		return printer.Table{}, fmt.Errorf("invalid color %q: want a 6-digit hex code such as ff0000", after.Color)
	}

	var req waroom.UpdateServiceLabelReq
	if after.Name != before.Name {
		req.Name.SetTo(after.Name)
	}
	if after.Color != before.Color {
		req.Color.SetTo(after.Color)
	}
	if !req.Name.Set && !req.Color.Set {
		return printer.Table{}, ErrNoChanges
	}
	id, err := labelUUID(ctx, c, s.Service, name)
	if err != nil {
		return printer.Table{}, err
	}
	l, err := c.Labels.Update(ctx, req, waroom.UpdateServiceLabelParams{Name: s.Service, UUID: id})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: labelHeaders,
		Rows:    [][]string{{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)}},
		Raw:     l,
	}, nil
}

// deleteLabel deletes the label named by its UUID or name.
func deleteLabel(ctx context.Context, c *waroom.Client, s Scope, name string) error {
	if s.Service == "" {
		return fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	id, err := labelUUID(ctx, c, s.Service, name)
	if err != nil {
		return err
	}
	return c.Labels.Delete(ctx, waroom.DeleteServiceLabelParams{Name: s.Service, UUID: id})
}
