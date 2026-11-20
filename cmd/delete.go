package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

type deleteOptions struct {
	incident string
}

// deleteResourceNames lists the singular names of the resources that support
// `delete`, like `kubectl delete pod`.
func deleteResourceNames() []string {
	var names []string
	for _, r := range resources {
		if r.delete != nil {
			names = append(names, r.aliases[0])
		}
	}
	sort.Strings(names)
	return names
}

func newDeleteCmd() *cobra.Command {
	var o deleteOptions

	cmd := &cobra.Command{
		Use:   "delete RESOURCE NAME",
		Short: "Delete a resource",
		Long:  "Delete a resource.\n\nAvailable resources: " + strings.Join(deleteResourceNames(), ", "),
		Args:  cobra.ExactArgs(2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return deleteResourceNames(), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r, ok := lookupResource(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(deleteResourceNames(), ", "))
			}
			if r.delete == nil {
				return fmt.Errorf("deleting %s is not supported (available: %s)", args[0], strings.Join(deleteResourceNames(), ", "))
			}

			s, err := factory.Settings()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			c, err := factory.Client(ctx, s)
			if err != nil {
				return err
			}

			if err := r.delete(ctx, c, o, args[1]); err != nil {
				return err
			}
			// The API returns no body, so there is nothing for -o json|yaml to print.
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s %q deleted\n", r.aliases[0], args[1])
			return err
		},
	}

	cmd.Flags().StringVar(&o.incident, "incident", "", "Incident UUID (required for actionitems)")
	return cmd
}

func init() {
	rootCmd.AddCommand(newDeleteCmd())
}
