package resource

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// incidentDocumentTemplates is a singleton per service: `-s/--service` picks
// it, so there is no NAME and no single-item Get.
var incidentDocumentTemplates = Resource{
	Name:    "incidentdocumenttemplates",
	Aliases: []string{"incidentdocumenttemplate", "idoc"},
	List:    listIncidentDocumentTemplates,
}

// templatePreviewWidth caps the PREVIEW column so a long first line does not stretch the table.
const templatePreviewWidth = 50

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
		Rows:    [][]string{{o.Service, strconv.Itoa(templateLines(tpl.Blob)), templatePreview(tpl.Blob, templatePreviewWidth)}},
		Raw:     tpl,
	}, nil
}

func templateLines(s string) int {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// templatePreview returns the first non-blank line of s with tabs replaced (they would
// break the table layout), truncated to width runes.
func templatePreview(s string, width int) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, "\t", " "))
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > width {
			return string(r[:width-3]) + "..."
		}
		return line
	}
	return ""
}
