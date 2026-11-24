package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var runbooks = Resource{
	Name:        "runbooks",
	Aliases:     []string{"runbook", "rb"},
	List:        listRunbooks,
	Get:         getRunbook,
	Create:      newCreateRunbook,
	Delete:      deleteRunbook,
	Edit:        &Editor{Fetch: fetchRunbookEdit, Update: updateRunbook},
	Describe:    describeRunbook,
	DescribeAll: describeAllRunbooks,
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
	blob, err := readFilename(o.filename, o.stdin)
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

// runbookNamespacePattern is the namespace format the API accepts.
var runbookNamespacePattern = regexp.MustCompile(`^/[\w\-/]*$`)

// runbookEdit is what `edit runbook` opens: the fields the update API takes.
// Changing the namespace renames the runbook.
type runbookEdit struct {
	Namespace string `json:"namespace"`
	Blob      string `json:"blob"`
}

func fetchRunbookEdit(ctx context.Context, c *waroom.Client, _ Scope, name string) (any, error) {
	namespace := strings.TrimPrefix(name, "/")
	if namespace == "" {
		return nil, fmt.Errorf("invalid runbook namespace %q", name)
	}
	r, err := c.Runbooks.Get(ctx, waroom.GetRunbookParams{Namespace: namespace})
	if err != nil {
		return nil, err
	}
	return runbookEdit{Namespace: r.Namespace, Blob: r.Blob}, nil
}

// updateRunbook sends the fields that differ between orig and edited. The
// edited namespace may omit the leading "/".
func updateRunbook(ctx context.Context, c *waroom.Client, _ Scope, name string, orig, edited []byte) (printer.Table, error) {
	namespace := strings.TrimPrefix(name, "/")
	if namespace == "" {
		return printer.Table{}, fmt.Errorf("invalid runbook namespace %q", name)
	}
	var before, after runbookEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}

	var req waroom.UpdateRunbookReq
	if ns := "/" + strings.TrimPrefix(after.Namespace, "/"); ns != before.Namespace {
		if ns == "/" || !runbookNamespacePattern.MatchString(ns) {
			return printer.Table{}, fmt.Errorf("invalid namespace %q: use letters, digits, _, - and / (e.g. /api-server/recovery)", after.Namespace)
		}
		req.Namespace.SetTo(ns)
	}
	if after.Blob != before.Blob {
		// The API rejects a blank blob; removing the runbook is a delete.
		if err := requireBlob(after.Blob, "delete runbook "+namespace); err != nil {
			return printer.Table{}, err
		}
		req.Blob.SetTo(after.Blob)
	}
	if !req.Namespace.Set && !req.Blob.Set {
		return printer.Table{}, ErrNoChanges
	}
	r, err := c.Runbooks.Update(ctx, req, waroom.UpdateRunbookParams{Namespace: namespace})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: runbookHeaders,
		Rows:    [][]string{{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)}},
		Raw:     r,
	}, nil
}

func describeRunbook(ctx context.Context, c *waroom.Client, _ Scope, name string) (printer.Description, error) {
	namespace := strings.TrimPrefix(name, "/")
	if namespace == "" {
		return nil, fmt.Errorf("invalid runbook namespace %q", name)
	}
	r, err := c.Runbooks.Get(ctx, waroom.GetRunbookParams{Namespace: namespace})
	if err != nil {
		return nil, err
	}
	return runbookDescription(r.Namespace, r.CreatedAt, r.UpdatedAt, r.Blob), nil
}

// describeRunbooksPerPage is the API's maximum per_page, so describing every
// runbook takes as few requests as possible.
const describeRunbooksPerPage = 100

// describeAllRunbooks describes every runbook, reading all pages of List,
// which returns the blobs too.
func describeAllRunbooks(ctx context.Context, c *waroom.Client, _ Scope) ([]printer.Description, error) {
	var ds []printer.Description
	for page := 1; ; page++ {
		items, err := c.Runbooks.List(ctx, waroom.ListRunbooksParams{
			Page:    waroom.NewOptInt(page),
			PerPage: waroom.NewOptInt(describeRunbooksPerPage),
		})
		if err != nil {
			return nil, err
		}
		for _, r := range items {
			ds = append(ds, runbookDescription(r.Namespace, r.CreatedAt, r.UpdatedAt, r.Blob))
		}
		if len(items) < describeRunbooksPerPage {
			return ds, nil
		}
	}
}

func runbookDescription(namespace string, created, updated waroom.OptDateTime, blob string) printer.Description {
	return printer.Description{
		{Name: "Namespace", Value: namespace},
		{Name: "Created", Value: formatOptTime(created)},
		{Name: "Updated", Value: formatOptTime(updated)},
		blobField(blob),
	}
}
