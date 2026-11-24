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

// Field is one line of a Description. A Block field is printed as its own
// section with the value as is (e.g. a markdown blob), so it can be copied.
type Field struct {
	Name  string
	Value string
	Block bool
}

// Description is the detailed view of one item that `describe` prints, like
// `kubectl describe`.
type Description []Field

// PrintDescription prints d as "Name:  value" lines, with Block fields as
// sections, separated from what precedes them by a blank line. Empty values
// are shown as <none>.
func PrintDescription(w io.Writer, d Description) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for i, f := range d {
		v := f.Value
		if strings.TrimSpace(v) == "" {
			v = "<none>"
		}
		if !f.Block {
			fmt.Fprintf(tw, "%s:\t%s\n", f.Name, v)
			continue
		}
		if err := tw.Flush(); err != nil {
			return err
		}
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%s:\n%s\n%s", f.Name, strings.Repeat("-", len(f.Name)+1), v)
		if !strings.HasSuffix(v, "\n") {
			fmt.Fprintln(w)
		}
	}
	return tw.Flush()
}

// PrintDescriptions prints several items, separated by two blank lines like
// `kubectl describe` with no NAME.
func PrintDescriptions(w io.Writer, ds []Description) error {
	for i, d := range ds {
		if i > 0 {
			if _, err := fmt.Fprint(w, "\n\n"); err != nil {
				return err
			}
		}
		if err := PrintDescription(w, d); err != nil {
			return err
		}
	}
	return nil
}
