package resource

import (
	"context"
	"strconv"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// postmortemDefaultTemplates is the organization's default postmortem
// template, a singleton: it takes no NAME and no scope flag. Not to be
// confused with postmortem templates (PostmortemTemplateService).
var postmortemDefaultTemplates = Resource{
	Name:      "postmortemdefaulttemplates",
	Aliases:   []string{"postmortemdefaulttemplate", "pmdefaulttmpl"},
	Singleton: true,
	List:      listPostmortemDefaultTemplates,
}

func listPostmortemDefaultTemplates(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	tmpl, err := c.Postmortems.GetTemplate(ctx)
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"LINES", "PREVIEW"},
		Rows:    [][]string{{strconv.Itoa(blobLines(tmpl.Blob)), blobPreview(tmpl.Blob)}},
		Raw:     tmpl,
	}, nil
}
