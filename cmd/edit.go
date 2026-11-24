package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/spf13/cobra"
	"github.com/topotal/waroomctl/internal/editor"
	"github.com/topotal/waroomctl/internal/printer"
	"github.com/topotal/waroomctl/internal/resource"
	"sigs.k8s.io/yaml"
)

// editResourceNames lists the singular names of the resources that support
// `edit`, like `kubectl edit deployment`.
func editResourceNames() []string {
	var names []string
	for _, r := range resource.All() {
		if r.Edit != nil {
			names = append(names, r.Singular())
		}
	}
	return names
}

// errEditCancelled ends an edit that changed nothing; it is not a failure.
var errEditCancelled = errors.New("edit cancelled")

func newEditCmd() *cobra.Command {
	var scope resource.Scope

	cmd := &cobra.Command{
		Use:   "edit RESOURCE [NAME]",
		Short: "Edit a resource in your editor",
		Long: `Edit a resource in your editor.

The resource's writable fields open as YAML in the editor named by
$WAROOMCTL_EDITOR or $EDITOR (default: vi). Saving and closing the editor
sends the changed fields. Leaving the file unchanged or emptying it cancels the
edit. If the update fails, the editor reopens with the error at the top; save
it unchanged to give up.

NAME is required, except for resources there is only one of per scope (e.g. a
service's incident document template).

Available resources: ` + strings.Join(editResourceNames(), ", "),
		Args: cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return editResourceNames(), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r, ok := resource.Lookup(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(editResourceNames(), ", "))
			}
			if r.Edit == nil {
				return fmt.Errorf("editing %s is not supported (available: %s)", args[0], strings.Join(editResourceNames(), ", "))
			}
			name, err := r.ItemName(args[1:])
			if err != nil {
				return err
			}

			s, err := factory.Settings()
			if err != nil {
				return err
			}
			if scope.Service == "" {
				scope.Service = s.Service
			}
			ctx := cmd.Context()
			c, err := factory.Client(ctx, s)
			if err != nil {
				return err
			}

			doc, err := r.Edit.Fetch(ctx, c, scope, name)
			if err != nil {
				return err
			}
			orig, err := json.Marshal(doc)
			if err != nil {
				return err
			}
			t, err := editDocument(cmd, r.Singular(), orig, func(edited []byte) (printer.Table, error) {
				return r.Edit.Update(ctx, c, scope, name, orig, edited)
			})
			if errors.Is(err, errEditCancelled) {
				_, err = fmt.Fprintln(cmd.ErrOrStderr(), "Edit cancelled, no changes made.")
				return err
			}
			if err != nil {
				return err
			}
			if globals.output == "" || globals.output == "table" {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s edited\n", itemLabel(r, name))
				return err
			}
			return printer.Print(cmd.OutOrStdout(), globals.output, t)
		},
	}

	resource.AddScopeFlags(cmd.Flags(), &scope)
	return cmd
}

// editDocument opens orig (JSON) as YAML in the editor and calls update with
// the edited document as JSON, reopening the editor with the error until
// update succeeds. It returns errEditCancelled when the document is saved
// unchanged or empty, and gives up, keeping a copy of the file, when it is
// saved unchanged after an error.
func editDocument(cmd *cobra.Command, kind string, orig []byte, update func([]byte) (printer.Table, error)) (printer.Table, error) {
	body, err := yaml.JSONToYAML(orig)
	if err != nil {
		return printer.Table{}, err
	}
	f, err := os.CreateTemp("", "waroomctl-edit-*.yaml")
	if err != nil {
		return printer.Table{}, err
	}
	path := f.Name()
	if err := f.Close(); err != nil {
		return printer.Table{}, err
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(path)
		}
	}()

	var lastErr error
	for {
		if err := os.WriteFile(path, append(editHeader(kind, lastErr), body...), 0o600); err != nil {
			return printer.Table{}, err
		}
		if err := editor.Launch(cmd.Context(), factory.Editor(), path, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()); err != nil {
			return printer.Table{}, err
		}
		saved, err := os.ReadFile(path)
		if err != nil {
			return printer.Table{}, err
		}
		saved = stripHeader(saved)
		if lastErr != nil && bytes.Equal(saved, body) {
			keep = true
			return printer.Table{}, fmt.Errorf("edit cancelled, no valid changes were saved (a copy of your changes is in %s): %w", path, lastErr)
		}
		body = saved

		edited, err := yaml.YAMLToJSON(body)
		if err != nil {
			lastErr = fmt.Errorf("invalid YAML: %w", err)
			continue
		}
		if same, err := sameJSON(orig, edited); err != nil {
			return printer.Table{}, err
		} else if same || bytes.Equal(bytes.TrimSpace(edited), []byte("null")) {
			return printer.Table{}, errEditCancelled
		}
		t, err := update(edited)
		if errors.Is(err, resource.ErrNoChanges) {
			return printer.Table{}, errEditCancelled
		}
		if err != nil {
			lastErr = err
			continue
		}
		return t, nil
	}
}

// editHeader is the comment block written above the document; it carries the
// error from the last attempt, if any.
func editHeader(kind string, lastErr error) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# Please edit the %s below. Comments are ignored, and an empty file\n", kind)
	b.WriteString("# cancels the edit. If an error occurs while saving, this file is reopened\n")
	b.WriteString("# with the error.\n#\n")
	if lastErr != nil {
		for _, line := range strings.Split(lastErr.Error(), "\n") {
			fmt.Fprintf(&b, "# error: %s\n", line)
		}
		b.WriteString("#\n")
	}
	return []byte(b.String())
}

// stripHeader drops the leading comment lines, so the header written by
// editHeader does not pile up across attempts.
func stripHeader(b []byte) []byte {
	for len(b) > 0 && b[0] == '#' {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			return nil
		}
		b = b[i+1:]
	}
	return b
}

func sameJSON(a, b []byte) (bool, error) {
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, &y); err != nil {
		return false, err
	}
	return reflect.DeepEqual(x, y), nil
}

func init() {
	rootCmd.AddCommand(newEditCmd())
}
