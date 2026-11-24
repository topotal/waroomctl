package resource

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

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
