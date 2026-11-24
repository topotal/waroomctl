package resource

import (
	"context"
	"strconv"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// incidentDescriptionTemplates is an organization-wide singleton: `get` takes
// no NAME and no scope flag.
var incidentDescriptionTemplates = Resource{
	Name:      "incidentdescriptiontemplates",
	Aliases:   []string{"incidentdescriptiontemplate", "incdesctmpl"},
	Singleton: true,
	List:      listIncidentDescriptionTemplates,
}

func listIncidentDescriptionTemplates(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	tmpl, err := c.IncidentDescriptionTemplate.Get(ctx)
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"LINES", "PREVIEW"},
		Rows:    [][]string{{strconv.Itoa(blobLines(tmpl.Blob)), blobPreview(tmpl.Blob)}},
		Raw:     tmpl,
	}, nil
}
