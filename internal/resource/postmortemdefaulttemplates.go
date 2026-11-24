package resource

import (
	"context"
	"encoding/json"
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
	Edit:      &Editor{Fetch: fetchPostmortemDefaultTemplateEdit, Update: updatePostmortemDefaultTemplate},
	Describe:  describePostmortemDefaultTemplate,
}

var postmortemDefaultTemplateHeaders = []string{"LINES", "PREVIEW"}

func postmortemDefaultTemplateRow(blob string) []string {
	return []string{strconv.Itoa(blobLines(blob)), blobPreview(blob)}
}

func listPostmortemDefaultTemplates(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	tmpl, err := c.Postmortems.GetTemplate(ctx)
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: postmortemDefaultTemplateHeaders,
		Rows:    [][]string{postmortemDefaultTemplateRow(tmpl.Blob)},
		Raw:     tmpl,
	}, nil
}

// postmortemDefaultTemplateEdit is what `edit postmortemdefaulttemplate`
// opens: the template's markdown, the only field the update API takes.
type postmortemDefaultTemplateEdit struct {
	Blob string `json:"blob"`
}

func fetchPostmortemDefaultTemplateEdit(ctx context.Context, c *waroom.Client, _ Scope, _ string) (any, error) {
	tmpl, err := c.Postmortems.GetTemplate(ctx)
	if err != nil {
		return nil, err
	}
	return postmortemDefaultTemplateEdit{Blob: tmpl.Blob}, nil
}

// updatePostmortemDefaultTemplate sends the edited blob when it changed.
func updatePostmortemDefaultTemplate(ctx context.Context, c *waroom.Client, _ Scope, _ string, orig, edited []byte) (printer.Table, error) {
	var before, after postmortemDefaultTemplateEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}
	// The API requires a non-empty blob but drops the reason from its 422.
	// waroomctl cannot delete the default template, so there is no hint.
	if err := requireBlob(after.Blob, ""); err != nil {
		return printer.Table{}, err
	}
	if after.Blob == before.Blob {
		return printer.Table{}, ErrNoChanges
	}
	tmpl, err := c.Postmortems.UpdateTemplate(ctx, waroom.UpdatePostmortemTemplateReq{Blob: after.Blob})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: postmortemDefaultTemplateHeaders,
		Rows:    [][]string{postmortemDefaultTemplateRow(tmpl.Blob)},
		Raw:     tmpl,
	}, nil
}

func describePostmortemDefaultTemplate(ctx context.Context, c *waroom.Client, _ Scope, _ string) (printer.Description, error) {
	tmpl, err := c.Postmortems.GetTemplate(ctx)
	if err != nil {
		return nil, err
	}
	return printer.Description{blobField(tmpl.Blob)}, nil
}
