package resource

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// incidentDescriptionTemplates is an organization-wide singleton: no verb
// takes a NAME or a scope flag.
var incidentDescriptionTemplates = Resource{
	Name:      "incidentdescriptiontemplates",
	Aliases:   []string{"incidentdescriptiontemplate", "incdesctmpl"},
	Singleton: true,
	List:      listIncidentDescriptionTemplates,
	Delete:    deleteIncidentDescriptionTemplate,
	Edit:      &Editor{Fetch: fetchIncidentDescriptionTemplateEdit, Update: updateIncidentDescriptionTemplate},
	Describe:  describeIncidentDescriptionTemplate,
}

var incidentDescriptionTemplateHeaders = []string{"LINES", "PREVIEW"}

func incidentDescriptionTemplateTable(blob string, raw any) printer.Table {
	return printer.Table{
		Headers: incidentDescriptionTemplateHeaders,
		Rows:    [][]string{{strconv.Itoa(blobLines(blob)), blobPreview(blob)}},
		Raw:     raw,
	}
}

func listIncidentDescriptionTemplates(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	tmpl, err := c.IncidentDescriptionTemplate.Get(ctx)
	if err != nil {
		return printer.Table{}, err
	}
	return incidentDescriptionTemplateTable(tmpl.Blob, tmpl), nil
}

// incidentDescriptionTemplateEdit is what `edit incidentdescriptiontemplate`
// opens: the fields the update API takes.
type incidentDescriptionTemplateEdit struct {
	Blob string `json:"blob"`
}

func fetchIncidentDescriptionTemplateEdit(ctx context.Context, c *waroom.Client, _ Scope, _ string) (any, error) {
	tmpl, err := c.IncidentDescriptionTemplate.Get(ctx)
	if err != nil {
		return nil, err
	}
	return incidentDescriptionTemplateEdit{Blob: tmpl.Blob}, nil
}

// updateIncidentDescriptionTemplate sends the blob when it differs between
// orig and edited.
func updateIncidentDescriptionTemplate(ctx context.Context, c *waroom.Client, _ Scope, _ string, orig, edited []byte) (printer.Table, error) {
	var before, after incidentDescriptionTemplateEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}
	if after.Blob == before.Blob {
		return printer.Table{}, ErrNoChanges
	}
	// The API rejects a blank blob; deleting the template clears it.
	if err := requireBlob(after.Blob, "delete incidentdescriptiontemplate"); err != nil {
		return printer.Table{}, err
	}
	var req waroom.UpdateIncidentDescriptionTemplateReq
	req.Blob.SetTo(after.Blob)
	tmpl, err := c.IncidentDescriptionTemplate.Update(ctx, req)
	if err != nil {
		return printer.Table{}, err
	}
	return incidentDescriptionTemplateTable(tmpl.Blob, tmpl), nil
}

func deleteIncidentDescriptionTemplate(ctx context.Context, c *waroom.Client, _ Scope, _ string) error {
	return c.IncidentDescriptionTemplate.Delete(ctx)
}

func describeIncidentDescriptionTemplate(ctx context.Context, c *waroom.Client, _ Scope, _ string) (printer.Description, error) {
	tmpl, err := c.IncidentDescriptionTemplate.Get(ctx)
	if err != nil {
		return nil, err
	}
	return printer.Description{blobField(tmpl.Blob)}, nil
}
