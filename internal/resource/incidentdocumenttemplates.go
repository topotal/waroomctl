package resource

import (
	"context"
	"fmt"
	"strconv"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// incidentDocumentTemplates is a singleton per service: `-s/--service` picks
// it, so there is no NAME and no single-item Get.
var incidentDocumentTemplates = Resource{
	Name:    "incidentdocumenttemplates",
	Aliases: []string{"incidentdocumenttemplate", "incdoctmpl"},
	List:    listIncidentDocumentTemplates,
}

func listIncidentDocumentTemplates(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for incidentdocumenttemplates (or set a service in the context)")
	}
	tpl, err := c.Services.GetIncidentDocumentTemplate(ctx, waroom.GetIncidentDocumentTemplateParams{Name: o.Service})
	if err != nil {
		return printer.Table{}, err
	}
	// The API returns an empty blob when no template is set.
	return printer.Table{
		Headers: []string{"SERVICE", "LINES", "PREVIEW"},
		Rows:    [][]string{{o.Service, strconv.Itoa(blobLines(tpl.Blob)), blobPreview(tpl.Blob)}},
		Raw:     tpl,
	}, nil
}
