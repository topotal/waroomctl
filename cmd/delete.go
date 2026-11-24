package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/topotal/waroomctl/internal/resource"
)

// deleteResourceNames lists the singular names of the resources that support
// `delete`, like `kubectl delete pod`.
func deleteResourceNames() []string {
	var names []string
	for _, r := range resource.All() {
		if r.Delete != nil {
			names = append(names, r.Singular())
		}
	}
	return names
}

// itemLabel names one item in the "deleted" / "edited" lines, like kubectl's
// `label "<uuid>" deleted`; a Singleton has no NAME, so only its kind is shown.
func itemLabel(r resource.Resource, name string) string {
	if r.Singleton {
		return r.Singular()
	}
	return fmt.Sprintf("%s %q", r.Singular(), name)
}

func newDeleteCmd() *cobra.Command {
	var scope resource.Scope

	cmd := &cobra.Command{
		Use:   "delete RESOURCE [NAME]",
		Short: "Delete a resource",
		Long:  "Delete a resource.\n\nNAME is required, except for resources there is only one of per scope\n(e.g. a service's incident document template).\n\nAvailable resources: " + strings.Join(deleteResourceNames(), ", "),
		Args:  cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return deleteResourceNames(), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r, ok := resource.Lookup(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(deleteResourceNames(), ", "))
			}
			if r.Delete == nil {
				return fmt.Errorf("deleting %s is not supported (available: %s)", args[0], strings.Join(deleteResourceNames(), ", "))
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

			if err := r.Delete(ctx, c, scope, name); err != nil {
				return err
			}
			// The API returns no body, so there is nothing for -o json|yaml to print.
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s deleted\n", itemLabel(r, name))
			return err
		},
	}

	resource.AddScopeFlags(cmd.Flags(), &scope)
	return cmd
}

func init() {
	rootCmd.AddCommand(newDeleteCmd())
}
