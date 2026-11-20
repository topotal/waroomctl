package resource

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// postmortemTemplates are the organization's postmortem templates, not the
// organization default template (PostmortemService.GetTemplate).
var postmortemTemplates = Resource{
	Name:    "postmortemtemplates",
	Aliases: []string{"postmortemtemplate", "pmtmpl"},
	List:    listPostmortemTemplates,
	Get:     getPostmortemTemplate,
}

// postmortemTemplateHeaders leave out the markdown blob; -o json|yaml prints it.
var postmortemTemplateHeaders = []string{"UUID", "TITLE", "CREATED", "UPDATED"}

func listPostmortemTemplates(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.PostmortemTemplates.List(ctx, waroom.ListPostmortemTemplatesParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: postmortemTemplateHeaders, Raw: items}
	for _, p := range items {
		title, _ := p.Title.Get()
		t.Rows = append(t.Rows, []string{p.UUID.String(), title, formatTime(p.CreatedAt), formatTime(p.UpdatedAt)})
	}
	return t, nil
}

func getPostmortemTemplate(ctx context.Context, c *waroom.Client, _ GetOptions, name string) (printer.Table, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid postmortem template UUID %q: %w", name, err)
	}
	p, err := c.PostmortemTemplates.Get(ctx, waroom.GetPostmortemTemplateByUuidParams{UUID: id})
	if err != nil {
		return printer.Table{}, err
	}
	title, _ := p.Title.Get()
	return printer.Table{
		Headers: postmortemTemplateHeaders,
		Rows:    [][]string{{p.UUID.String(), title, formatTime(p.CreatedAt), formatTime(p.UpdatedAt)}},
		Raw:     p,
	}, nil
}
