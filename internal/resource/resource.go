// Package resource holds the resource registry and what each verb does with
// each resource, one file per resource. Verbs in cmd/ look resources up here
// and never switch on resource names.
package resource

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// Scope holds the parent a resource lives under, like kubectl's namespace.
// Only the resources that need a field read it.
type Scope struct {
	Service  string
	Incident string
}

// GetOptions are the flags of `get`.
type GetOptions struct {
	Scope
	Page    int
	PerPage int
}

// CreateFunc creates one item named name, reading the flags its resource
// registered.
type CreateFunc func(ctx context.Context, c *waroom.Client, name string) (printer.Table, error)

// ErrNoChanges is returned by Editor.Update when the edited document changes
// no field, so `edit` cancels instead of calling the API.
var ErrNoChanges = errors.New("no changes")

// Editor is what `edit` does with one item. Fetch returns the item's writable
// fields, which the verb opens as YAML; Update gets the original and edited
// documents as JSON and sends the changed fields.
type Editor struct {
	Fetch  func(ctx context.Context, c *waroom.Client, s Scope, name string) (any, error)
	Update func(ctx context.Context, c *waroom.Client, s Scope, name string, orig, edited []byte) (printer.Table, error)
}

// Resource describes one kind and what each verb does with it. Get, Create,
// Delete, Edit and Describe are nil when waroomctl cannot do that with the
// kind; Get may scan List when the API has no single-item endpoint.
type Resource struct {
	// Name is the plural canonical name.
	Name string
	// Aliases start with the singular name, shown by verbs that act on a
	// single item (e.g. `create label`).
	Aliases []string

	List func(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error)
	Get  func(ctx context.Context, c *waroom.Client, o GetOptions, name string) (printer.Table, error)
	// Create registers the resource's own flags on fs, binding the scope flags
	// it needs to s, and returns the func that creates an item. Each resource
	// declares its flags so `create <resource> --help` shows only those.
	Create func(fs *pflag.FlagSet, s *Scope) CreateFunc
	// CreateWithoutName is true when the API assigns the item's key (e.g. a
	// UUID), so `create` takes no NAME and passes "" to the CreateFunc.
	CreateWithoutName bool
	// Singleton is true when there is one item per scope (the organization or
	// a service), so `delete`, `edit` and `describe` take no NAME and pass ""
	// to the funcs.
	Singleton bool
	Delete    func(ctx context.Context, c *waroom.Client, s Scope, name string) error
	Edit      *Editor
	// Describe returns the detailed view of one item, such as a template's
	// full markdown, which `get` only previews.
	Describe func(ctx context.Context, c *waroom.Client, s Scope, name string) (printer.Description, error)
	// DescribeAll describes every item in the scope, for `describe` without
	// NAME. It is nil when NAME is required; a Singleton never uses it.
	DescribeAll func(ctx context.Context, c *waroom.Client, s Scope) ([]printer.Description, error)
}

// Singular returns the singular name.
func (r Resource) Singular() string {
	return r.Aliases[0]
}

// ItemName returns the NAME a verb acting on one item (`delete`, `edit`,
// `describe`) got in args, the arguments after RESOURCE: exactly one, or none
// for a Singleton, which passes "".
func (r Resource) ItemName(args []string) (string, error) {
	switch {
	case r.Singleton && len(args) > 0:
		return "", fmt.Errorf("%s takes no NAME: there is only one per scope", r.Name)
	case r.Singleton:
		return "", nil
	case len(args) == 0:
		return "", fmt.Errorf("NAME is required for %s", r.Name)
	case len(args) > 1:
		return "", fmt.Errorf("only one NAME is allowed, got %d", len(args))
	}
	return args[0], nil
}

var registry = []Resource{
	actionItems,
	architectureContexts,
	incidentDescriptionTemplates,
	incidentDocumentTemplates,
	incidents,
	labels,
	notificationSlackChannels,
	postmortemDefaultTemplates,
	postmortems,
	postmortemTemplates,
	runbooks,
	runbookRules,
	services,
	users,
	webhookConfigurations,
}

// All returns every resource, sorted by name.
func All() []Resource {
	all := append([]Resource(nil), registry...)
	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
	return all
}

// Lookup finds a resource by its plural name or any alias.
func Lookup(name string) (Resource, bool) {
	for _, r := range registry {
		if r.Name == name {
			return r, true
		}
		for _, a := range r.Aliases {
			if a == name {
				return r, true
			}
		}
	}
	return Resource{}, false
}

// blobField is the Describe field holding a markdown blob in full.
func blobField(blob string) printer.Field {
	return printer.Field{Name: "Blob", Value: blob, Block: true}
}

// AddScopeFlags registers the scope flags shared by every resource of a verb,
// such as `get` and `delete`.
func AddScopeFlags(fs *pflag.FlagSet, s *Scope) {
	fs.StringVarP(&s.Service, "service", "s", "", "Service name (required by service-scoped resources such as labels; default: the context's service)")
	fs.StringVar(&s.Incident, "incident", "", "Incident UUID (required for actionitems)")
}

// requireService returns the error every service-scoped resource gives when
// neither -s/--service nor the context sets a service.
func requireService(resource, service string) error {
	if service == "" {
		return fmt.Errorf("--service is required for %s (or set a service in the context)", resource)
	}
	return nil
}

// requireBlob returns the error every blob edit gives for a blank blob,
// which the API rejects. deleteCmd is the waroomctl command that removes the
// item instead (e.g. "delete postmortemtemplate <uuid>"), or "" when waroomctl
// cannot delete it.
func requireBlob(blob, deleteCmd string) error {
	if strings.TrimSpace(blob) != "" {
		return nil
	}
	if deleteCmd == "" {
		return errors.New("blob must not be blank")
	}
	return fmt.Errorf("blob must not be blank (to remove it, run `waroomctl %s`)", deleteCmd)
}

func addServiceFlag(fs *pflag.FlagSet, s *Scope) {
	fs.StringVarP(&s.Service, "service", "s", "", "Service name (default: the context's service)")
}

func addIncidentFlag(fs *pflag.FlagSet, s *Scope) {
	fs.StringVar(&s.Incident, "incident", "", "Incident UUID")
}

// decodeEdited decodes an edited document into v, rejecting fields v does not
// have so that a misspelled field is not silently dropped.
func decodeEdited(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("invalid document: %w", err)
	}
	return nil
}

func optPage(n int) waroom.OptInt {
	if n <= 0 {
		return waroom.OptInt{}
	}
	return waroom.NewOptInt(n)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format(time.DateTime)
}

func formatOptTime(t waroom.OptDateTime) string {
	if v, ok := t.Get(); ok {
		return formatTime(v)
	}
	return ""
}

// blobPreviewWidth caps the PREVIEW column of markdown-blob resources;
// -o json|yaml prints the full blob.
const blobPreviewWidth = 50

// blobLines counts the lines of s, ignoring one trailing newline.
func blobLines(s string) int {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// blobPreview returns the first non-blank line of s with tabs replaced (they
// would split table cells), cut to blobPreviewWidth runes including "...".
func blobPreview(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, "\t", " "))
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > blobPreviewWidth {
			return string(r[:blobPreviewWidth-3]) + "..."
		}
		return line
	}
	return ""
}

// readFilename reads the content given by -f/--filename, from stdin when
// filename is "-".
func readFilename(filename string, stdin io.Reader) ([]byte, error) {
	if filename == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(filename)
}
