package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/pflag"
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
	// The API assigns the UUID; the title is optional and not unique.
	Create:            newCreatePostmortemTemplate,
	CreateWithoutName: true,
	Delete:            deletePostmortemTemplate,
	Edit:              &Editor{Fetch: fetchPostmortemTemplateEdit, Update: updatePostmortemTemplate},
	Describe:          describePostmortemTemplate,
	DescribeAll:       describeAllPostmortemTemplates,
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

type postmortemTemplateCreateOptions struct {
	title    string
	filename string
	// stdin is read when filename is "-".
	stdin io.Reader
}

func newCreatePostmortemTemplate(fs *pflag.FlagSet, _ *Scope) CreateFunc {
	o := postmortemTemplateCreateOptions{stdin: os.Stdin}
	fs.StringVar(&o.title, "title", "", "Title of the template")
	fs.StringVarP(&o.filename, "filename", "f", "", `Markdown file with the template's content ("-" for stdin) (required)`)
	return func(ctx context.Context, c *waroom.Client, _ string) (printer.Table, error) {
		return createPostmortemTemplate(ctx, c, o)
	}
}

func createPostmortemTemplate(ctx context.Context, c *waroom.Client, o postmortemTemplateCreateOptions) (printer.Table, error) {
	if o.filename == "" {
		return printer.Table{}, fmt.Errorf("-f/--filename is required for postmortemtemplates")
	}
	blob, err := readFilename(o.filename, o.stdin)
	if err != nil {
		return printer.Table{}, err
	}
	if strings.TrimSpace(string(blob)) == "" {
		return printer.Table{}, fmt.Errorf("postmortem template content in %s is empty", o.filename)
	}
	req := waroom.CreatePostmortemTemplateReq{Blob: string(blob)}
	if o.title != "" {
		req.Title.SetTo(o.title)
	}
	p, err := c.PostmortemTemplates.Create(ctx, req)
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

func deletePostmortemTemplate(ctx context.Context, c *waroom.Client, _ Scope, name string) error {
	id, err := uuid.Parse(name)
	if err != nil {
		return fmt.Errorf("invalid postmortem template UUID %q: %w", name, err)
	}
	return c.PostmortemTemplates.Delete(ctx, waroom.DeletePostmortemTemplateByUuidParams{UUID: id})
}

// postmortemTemplateEdit is what `edit postmortemtemplate` opens: the fields
// the update API takes. A null title clears it.
type postmortemTemplateEdit struct {
	Title *string `json:"title"`
	Blob  string  `json:"blob"`
}

func fetchPostmortemTemplateEdit(ctx context.Context, c *waroom.Client, _ Scope, name string) (any, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return nil, fmt.Errorf("invalid postmortem template UUID %q: %w", name, err)
	}
	p, err := c.PostmortemTemplates.Get(ctx, waroom.GetPostmortemTemplateByUuidParams{UUID: id})
	if err != nil {
		return nil, err
	}
	e := postmortemTemplateEdit{Blob: p.Blob}
	if title, ok := p.Title.Get(); ok {
		e.Title = &title
	}
	return e, nil
}

// updatePostmortemTemplate sends the fields that differ between orig and
// edited.
func updatePostmortemTemplate(ctx context.Context, c *waroom.Client, _ Scope, name string, orig, edited []byte) (printer.Table, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid postmortem template UUID %q: %w", name, err)
	}
	var before, after postmortemTemplateEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}

	var req waroom.UpdatePostmortemTemplateByUuidReq
	switch {
	case after.Title == nil && before.Title != nil:
		req.Title.SetToNull()
	case after.Title != nil && (before.Title == nil || *after.Title != *before.Title):
		req.Title.SetTo(*after.Title)
	}
	if after.Blob != before.Blob {
		// The API rejects a blank blob; removing the template is a delete.
		if err := requireBlob(after.Blob, "delete postmortemtemplate "+name); err != nil {
			return printer.Table{}, err
		}
		req.Blob.SetTo(after.Blob)
	}
	if !req.Title.Set && !req.Blob.Set {
		return printer.Table{}, ErrNoChanges
	}
	p, err := c.PostmortemTemplates.Update(ctx, req, waroom.UpdatePostmortemTemplateByUuidParams{UUID: id})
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

func describePostmortemTemplate(ctx context.Context, c *waroom.Client, _ Scope, name string) (printer.Description, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return nil, fmt.Errorf("invalid postmortem template UUID %q: %w", name, err)
	}
	p, err := c.PostmortemTemplates.Get(ctx, waroom.GetPostmortemTemplateByUuidParams{UUID: id})
	if err != nil {
		return nil, err
	}
	return postmortemTemplateDescription(p.UUID, p.Title, p.CreatedAt, p.UpdatedAt, p.Blob), nil
}

// describePostmortemTemplatesPerPage is the API's maximum per_page, so
// describing every template takes as few requests as possible.
const describePostmortemTemplatesPerPage = 100

// describeAllPostmortemTemplates describes every template, reading all pages
// of List, which returns the blobs too.
func describeAllPostmortemTemplates(ctx context.Context, c *waroom.Client, _ Scope) ([]printer.Description, error) {
	var ds []printer.Description
	for page := 1; ; page++ {
		items, err := c.PostmortemTemplates.List(ctx, waroom.ListPostmortemTemplatesParams{
			Page:    waroom.NewOptInt(page),
			PerPage: waroom.NewOptInt(describePostmortemTemplatesPerPage),
		})
		if err != nil {
			return nil, err
		}
		for _, p := range items {
			ds = append(ds, postmortemTemplateDescription(p.UUID, p.Title, p.CreatedAt, p.UpdatedAt, p.Blob))
		}
		if len(items) < describePostmortemTemplatesPerPage {
			return ds, nil
		}
	}
}

func postmortemTemplateDescription(id uuid.UUID, title waroom.OptNilString, created, updated time.Time, blob string) printer.Description {
	t, _ := title.Get()
	return printer.Description{
		{Name: "UUID", Value: id.String()},
		{Name: "Title", Value: t},
		{Name: "Created", Value: formatTime(created)},
		{Name: "Updated", Value: formatTime(updated)},
		blobField(blob),
	}
}
