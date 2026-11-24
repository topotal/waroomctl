package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/topotal/waroomctl/internal/printer"
	"github.com/topotal/waroomctl/internal/resource"
)

// createResourceNames lists the singular names of the resources that support
// `create`, like `kubectl create deployment`.
func createResourceNames() []string {
	var names []string
	for _, r := range resource.All() {
		if r.Create != nil {
			names = append(names, r.Singular())
		}
	}
	return names
}

// newCreateCmd builds `create` with one subcommand per resource, like
// `kubectl create deployment`, so each shows only its own flags.
func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create RESOURCE [NAME]",
		Short: "Create a resource",
		Long:  "Create a resource.\n\nAvailable resources: " + strings.Join(createResourceNames(), ", "),
		// Reached only when args[0] is not a subcommand.
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if _, ok := resource.Lookup(args[0]); ok {
				return fmt.Errorf("creating %s is not supported (available: %s)", args[0], strings.Join(createResourceNames(), ", "))
			}
			return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(createResourceNames(), ", "))
		},
	}

	for _, r := range resource.All() {
		if r.Create != nil {
			cmd.AddCommand(newCreateResourceCmd(r))
		}
	}
	return cmd
}

func newCreateResourceCmd(r resource.Resource) *cobra.Command {
	var scope resource.Scope

	use, nargs := r.Singular()+" NAME", cobra.ExactArgs(1)
	if r.CreateWithoutName {
		use, nargs = r.Singular(), cobra.NoArgs
	}
	cmd := &cobra.Command{
		Use:     use,
		Aliases: append([]string{r.Name}, r.Aliases[1:]...),
		Short:   "Create a " + r.Singular(),
		Args:    nargs,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
	}
	create := r.Create(cmd.Flags(), &scope)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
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

		var name string
		if len(args) > 0 {
			name = args[0]
		}
		t, err := create(ctx, c, name)
		if err != nil {
			return err
		}
		return printer.Print(cmd.OutOrStdout(), globals.output, t)
	}
	return cmd
}

func init() {
	rootCmd.AddCommand(newCreateCmd())
}
