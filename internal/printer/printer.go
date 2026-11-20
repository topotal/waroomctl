// Package printer renders API responses in the formats selected by -o.
package printer

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"sigs.k8s.io/yaml"
)

// Table is the tabular view of a resource. Raw is what json/yaml print, so
// those formats show the full API response rather than the table columns.
type Table struct {
	Headers []string
	Rows    [][]string
	Raw     any
}

func Print(w io.Writer, format string, t Table) error {
	switch format {
	case "", "table":
		return printTable(w, t)
	case "json":
		b, err := json.MarshalIndent(t.Raw, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(b))
		return err
	case "yaml":
		// Go through JSON so the API's json tags (and ogen's MarshalJSON) decide the field names.
		j, err := json.Marshal(t.Raw)
		if err != nil {
			return err
		}
		b, err := yaml.JSONToYAML(j)
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	default:
		return fmt.Errorf("unknown output format %q (want table, json or yaml)", format)
	}
}

func printTable(w io.Writer, t Table) error {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, strings.Join(t.Headers, "\t"))
	for _, row := range t.Rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	return tw.Flush()
}
