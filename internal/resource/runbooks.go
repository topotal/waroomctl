package resource

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var runbooks = Resource{
	Name:    "runbooks",
	Aliases: []string{"runbook", "rb"},
	List:    listRunbooks,
	Get:     getRunbook,
	Create:  newCreateRunbook,
	Delete:  deleteRunbook,
}

var runbookHeaders = []string{"NAMESPACE", "CREATED", "UPDATED"}

func listRunbooks(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.Runbooks.List(ctx, waroom.ListRunbooksParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: runbookHeaders, Raw: items}
	for _, r := range items {
		t.Rows = append(t.Rows, []string{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)})
	}
	return t, nil
}

func getRunbook(ctx context.Context, c *waroom.Client, _ GetOptions, name string) (printer.Table, error) {
	r, err := c.Runbooks.Get(ctx, waroom.GetRunbookParams{Namespace: strings.TrimPrefix(name, "/")})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: runbookHeaders,
		Rows:    [][]string{{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)}},
		Raw:     r,
	}, nil
}

type runbookCreateOptions struct {
	filename string
	// stdin is read when filename is "-".
	stdin io.Reader
}

func newCreateRunbook(fs *pflag.FlagSet, _ *Scope) CreateFunc {
	var filename string
	fs.StringVarP(&filename, "filename", "f", "", `Markdown file with the runbook's content ("-" for stdin)`)
	return func(ctx context.Context, c *waroom.Client, name string) (printer.Table, error) {
		return createRunbook(ctx, c, runbookCreateOptions{filename: filename, stdin: os.Stdin}, name)
	}
}

// createRunbook creates the runbook whose namespace is name, with or without
// the leading "/".
func createRunbook(ctx context.Context, c *waroom.Client, o runbookCreateOptions, name string) (printer.Table, error) {
	if o.filename == "" {
		return printer.Table{}, fmt.Errorf("-f/--filename is required for runbooks")
	}
	var blob []byte
	var err error
	if o.filename == "-" {
		blob, err = io.ReadAll(o.stdin)
	} else {
		blob, err = os.ReadFile(o.filename)
	}
	if err != nil {
		return printer.Table{}, err
	}
	if strings.TrimSpace(string(blob)) == "" {
		return printer.Table{}, fmt.Errorf("runbook content in %s is empty", o.filename)
	}
	r, err := c.Runbooks.Create(ctx, waroom.CreateRunbookReq{Namespace: "/" + strings.TrimPrefix(name, "/"), Blob: string(blob)})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: runbookHeaders,
		Rows:    [][]string{{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)}},
		Raw:     r,
	}, nil
}

// deleteRunbook deletes the runbook whose namespace is name, with or without
// the leading "/".
func deleteRunbook(ctx context.Context, c *waroom.Client, _ Scope, name string) error {
	namespace := strings.TrimPrefix(name, "/")
	if namespace == "" {
		return fmt.Errorf("invalid runbook namespace %q", name)
	}
	return c.Runbooks.Delete(ctx, waroom.DeleteRunbookParams{Namespace: namespace})
}
