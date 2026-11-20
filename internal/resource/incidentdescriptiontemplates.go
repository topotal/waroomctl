package resource

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// incidentDescriptionTemplates is an organization-wide singleton: `get` takes
// no NAME and no scope flag.
var incidentDescriptionTemplates = Resource{
	Name:    "incidentdescriptiontemplates",
	Aliases: []string{"incidentdescriptiontemplate", "idt"},
	List:    listIncidentDescriptionTemplates,
}

// templatePreviewLen caps the PREVIEW column; -o json|yaml prints the full blob.
const templatePreviewLen = 60

func listIncidentDescriptionTemplates(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	tmpl, err := c.IncidentDescriptionTemplate.Get(ctx)
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"LINES", "PREVIEW"},
		Rows:    [][]string{{strconv.Itoa(countLines(tmpl.Blob)), previewBlob(tmpl.Blob)}},
		Raw:     tmpl,
	}, nil
}

func countLines(s string) int {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// previewBlob returns the first non-blank line of s, truncated to
// templatePreviewLen runes, or "<none>" when s is blank (like kubectl).
func previewBlob(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if utf8.RuneCountInString(line) > templatePreviewLen {
			line = string([]rune(line)[:templatePreviewLen]) + "..."
		}
		return line
	}
	return "<none>"
}
