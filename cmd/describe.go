package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/topotal/waroomctl/internal/printer"
	"github.com/topotal/waroomctl/internal/resource"
)

// describeResourceNames lists the singular names of the resources that support
// `describe`, like `kubectl describe pod`.
func describeResourceNames() []string {
	var names []string
	for _, r := range resource.All() {
		if r.Describe != nil {
			names = append(names, r.Singular())
		}
	}
	return names
}

func newDescribeCmd() *cobra.Command {
	var scope resource.Scope

	cmd := &cobra.Command{
		Use:   "describe RESOURCE [NAME]",
		Short: "Show details of a resource",
		Long: "Show details of a resource, such as the full content of a template.\n\n" +
			"Without NAME, every item is described where supported (e.g. postmortem\n" +
			"templates); resources there is only one of per scope (e.g. a service's\n" +
			"incident document template) take no NAME. Like kubectl describe, the\n" +
			"output is for humans; use `get -o json|yaml` for machine-readable output.\n\n" +
			"Available resources: " + strings.Join(describeResourceNames(), ", "),
		Args: cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return describeResourceNames(), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if o := globals.output; o != "" && o != "table" {
				return fmt.Errorf("describe does not support -o %s; use `get -o %s` instead", o, o)
			}
			r, ok := resource.Lookup(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(describeResourceNames(), ", "))
			}
			if r.Describe == nil {
				return fmt.Errorf("describing %s is not supported (available: %s)", args[0], strings.Join(describeResourceNames(), ", "))
			}
			// Without NAME, describe every item, like `kubectl describe pods`.
			all := !r.Singleton && len(args) == 1 && r.DescribeAll != nil
			var name string
			if !all {
				var err error
				if name, err = r.ItemName(args[1:]); err != nil {
					return err
				}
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

			if all {
				ds, err := r.DescribeAll(ctx, c, scope)
				if err != nil {
					return err
				}
				if len(ds) == 0 {
					_, err = fmt.Fprintf(cmd.ErrOrStderr(), "No %s found.\n", r.Name)
					return err
				}
				return printer.PrintDescriptions(cmd.OutOrStdout(), ds)
			}
			d, err := r.Describe(ctx, c, scope, name)
			if err != nil {
				return err
			}
			return printer.PrintDescription(cmd.OutOrStdout(), d)
		},
	}

	resource.AddScopeFlags(cmd.Flags(), &scope)
	return cmd
}

func init() {
	rootCmd.AddCommand(newDescribeCmd())
}
