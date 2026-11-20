package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/topotal/waroomctl/internal/printer"
	"github.com/topotal/waroomctl/internal/resource"
)

// resourceNames lists the plural names of every resource, like `kubectl get`.
func resourceNames() []string {
	var names []string
	for _, r := range resource.All() {
		names = append(names, r.Name)
	}
	return names
}

func newGetCmd() *cobra.Command {
	var o resource.GetOptions

	cmd := &cobra.Command{
		Use:   "get RESOURCE [NAME]",
		Short: "Display one or many resources",
		Long:  "Display one or many resources.\n\nAvailable resources: " + strings.Join(resourceNames(), ", "),
		Args:  cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return resourceNames(), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r, ok := resource.Lookup(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(resourceNames(), ", "))
			}

			s, err := factory.Settings()
			if err != nil {
				return err
			}
			if o.Service == "" {
				o.Service = s.Service
			}
			ctx := cmd.Context()
			c, err := factory.Client(ctx, s)
			if err != nil {
				return err
			}

			var t printer.Table
			if len(args) == 2 {
				if r.Get == nil {
					return fmt.Errorf("getting a single %s is not supported", args[0])
				}
				t, err = r.Get(ctx, c, o, args[1])
			} else {
				t, err = r.List(ctx, c, o)
			}
			if err != nil {
				return err
			}
			return printer.Print(cmd.OutOrStdout(), globals.output, t)
		},
	}

	resource.AddScopeFlags(cmd.Flags(), &o.Scope)
	cmd.Flags().IntVar(&o.Page, "page", 0, "Page number")
	cmd.Flags().IntVar(&o.PerPage, "per-page", 0, "Number of items per page")
	return cmd
}

func init() {
	rootCmd.AddCommand(newGetCmd())
}
