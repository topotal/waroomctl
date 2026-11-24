package resource

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// incidentDocumentTemplates is a singleton per service: `-s/--service` picks
// it, so there is no NAME and no single-item Get.
var incidentDocumentTemplates = Resource{
	Name:      "incidentdocumenttemplates",
	Aliases:   []string{"incidentdocumenttemplate", "incdoctmpl"},
	Singleton: true,
	List:      listIncidentDocumentTemplates,
	Delete:    deleteIncidentDocumentTemplate,
	Edit:      &Editor{Fetch: fetchIncidentDocumentTemplateEdit, Update: updateIncidentDocumentTemplate},
	Describe:  describeIncidentDocumentTemplate,
}

// incidentDocumentTemplateTable is the template of service as `get` shows it.
// The API returns an empty blob when no template is set.
func incidentDocumentTemplateTable(service, blob string, raw any) printer.Table {
	return printer.Table{
		Headers: []string{"SERVICE", "LINES", "PREVIEW"},
		Rows:    [][]string{{service, strconv.Itoa(blobLines(blob)), blobPreview(blob)}},
		Raw:     raw,
	}
}

func listIncidentDocumentTemplates(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if err := requireService("incidentdocumenttemplates", o.Service); err != nil {
		return printer.Table{}, err
	}
	tpl, err := c.Services.GetIncidentDocumentTemplate(ctx, waroom.GetIncidentDocumentTemplateParams{Name: o.Service})
	if err != nil {
		return printer.Table{}, err
	}
	return incidentDocumentTemplateTable(o.Service, tpl.Blob, tpl), nil
}

func deleteIncidentDocumentTemplate(ctx context.Context, c *waroom.Client, s Scope, _ string) error {
	if err := requireService("incidentdocumenttemplates", s.Service); err != nil {
		return err
	}
	return c.Services.DeleteIncidentDocumentTemplate(ctx, waroom.DeleteIncidentDocumentTemplateParams{Name: s.Service})
}

// incidentDocumentTemplateEdit is what `edit incidentdocumenttemplate` opens:
// the fields the update API takes.
type incidentDocumentTemplateEdit struct {
	Blob string `json:"blob"`
}

func fetchIncidentDocumentTemplateEdit(ctx context.Context, c *waroom.Client, s Scope, _ string) (any, error) {
	if err := requireService("incidentdocumenttemplates", s.Service); err != nil {
		return nil, err
	}
	tpl, err := c.Services.GetIncidentDocumentTemplate(ctx, waroom.GetIncidentDocumentTemplateParams{Name: s.Service})
	if err != nil {
		return nil, err
	}
	return incidentDocumentTemplateEdit{Blob: tpl.Blob}, nil
}

// updateIncidentDocumentTemplate sends the edited blob. The API creates the
// template when the service has none, so editing an unset template sets it.
func updateIncidentDocumentTemplate(ctx context.Context, c *waroom.Client, s Scope, _ string, orig, edited []byte) (printer.Table, error) {
	if err := requireService("incidentdocumenttemplates", s.Service); err != nil {
		return printer.Table{}, err
	}
	var before, after incidentDocumentTemplateEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}
	if after.Blob == before.Blob {
		return printer.Table{}, ErrNoChanges
	}
	// The API rejects an empty blob; removing the template is a delete.
	if err := requireBlob(after.Blob, "delete incidentdocumenttemplate --service "+s.Service); err != nil {
		return printer.Table{}, err
	}
	var req waroom.UpdateIncidentDocumentTemplateReq
	req.Blob.SetTo(after.Blob)
	tpl, err := c.Services.UpdateIncidentDocumentTemplate(ctx, req, waroom.UpdateIncidentDocumentTemplateParams{Name: s.Service})
	if err != nil {
		return printer.Table{}, err
	}
	return incidentDocumentTemplateTable(s.Service, tpl.Blob, tpl), nil
}

func describeIncidentDocumentTemplate(ctx context.Context, c *waroom.Client, s Scope, _ string) (printer.Description, error) {
	if err := requireService("incidentdocumenttemplates", s.Service); err != nil {
		return nil, err
	}
	tpl, err := c.Services.GetIncidentDocumentTemplate(ctx, waroom.GetIncidentDocumentTemplateParams{Name: s.Service})
	if err != nil {
		return nil, err
	}
	return printer.Description{{Name: "Service", Value: s.Service}, blobField(tpl.Blob)}, nil
}
