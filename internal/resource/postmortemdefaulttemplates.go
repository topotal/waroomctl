package resource

import (
	"context"
	"strconv"
	"strings"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// postmortemDefaultTemplates is the organization's default postmortem
// template, a singleton: it takes no NAME and no scope flag. Not to be
// confused with postmortem templates (PostmortemTemplateService).
var postmortemDefaultTemplates = Resource{
	Name:    "postmortemdefaulttemplates",
	Aliases: []string{"postmortemdefaulttemplate", "pmdt"},
	List:    listPostmortemDefaultTemplates,
}

// previewWidth caps the PREVIEW column so the markdown blob does not flood the
// table; -o json|yaml prints the whole blob.
const previewWidth = 60

func listPostmortemDefaultTemplates(ctx context.Context, c *waroom.Client, _ GetOptions) (printer.Table, error) {
	tmpl, err := c.Postmortems.GetTemplate(ctx)
	if err != nil {
		return printer.Table{}, err
	}
	lines := 0
	if tmpl.Blob != "" {
		lines = strings.Count(strings.TrimSuffix(tmpl.Blob, "\n"), "\n") + 1
	}
	return printer.Table{
		Headers: []string{"LINES", "PREVIEW"},
		Rows:    [][]string{{strconv.Itoa(lines), blobPreview(tmpl.Blob)}},
		Raw:     tmpl,
	}, nil
}

// blobPreview returns the first non-blank line of s, truncated to previewWidth
// runes.
func blobPreview(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > previewWidth {
			return string(r[:previewWidth-3]) + "..."
		}
		return line
	}
	return ""
}
