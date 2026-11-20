package cmd

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

type createOptions struct {
	service  string
	color    string
	incident string
	status   string
}

// createResourceNames lists the singular names of the resources that support
// `create`, like `kubectl create deployment`.
func createResourceNames() []string {
	var names []string
	for _, r := range resources {
		if r.create != nil {
			names = append(names, r.aliases[0])
		}
	}
	sort.Strings(names)
	return names
}

func newCreateCmd() *cobra.Command {
	var o createOptions

	cmd := &cobra.Command{
		Use:   "create RESOURCE NAME",
		Short: "Create a resource",
		Long:  "Create a resource.\n\nAvailable resources: " + strings.Join(createResourceNames(), ", "),
		Args:  cobra.ExactArgs(2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return createResourceNames(), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			r, ok := lookupResource(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(createResourceNames(), ", "))
			}
			if r.create == nil {
				return fmt.Errorf("creating %s is not supported (available: %s)", args[0], strings.Join(createResourceNames(), ", "))
			}

			s, err := factory.Settings()
			if err != nil {
				return err
			}
			if o.service == "" {
				o.service = s.Service
			}
			ctx := cmd.Context()
			c, err := factory.Client(ctx, s)
			if err != nil {
				return err
			}

			t, err := r.create(ctx, c, o, args[1])
			if err != nil {
				return err
			}
			return printer.Print(cmd.OutOrStdout(), globals.output, t)
		},
	}

	cmd.Flags().StringVarP(&o.service, "service", "s", "", "Service name (required for labels; default: the context's service)")
	cmd.Flags().StringVar(&o.color, "color", "", "Label color as a 6-digit hex code, with or without a leading # (required for labels)")
	cmd.Flags().StringVar(&o.incident, "incident", "", "Incident UUID (required for actionitems)")
	cmd.Flags().StringVar(&o.status, "status", "", "Action item status: open|closed|skipped (default: the API's default)")
	return cmd
}

func init() {
	rootCmd.AddCommand(newCreateCmd())
}

var hexColor = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

func createLabel(ctx context.Context, c *waroom.Client, o createOptions, name string) (printer.Table, error) {
	if o.service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	// The API takes the color without "#", but `get labels` prints it with one.
	color := strings.TrimPrefix(o.color, "#")
	if color == "" {
		return printer.Table{}, fmt.Errorf("--color is required for labels")
	}
	if !hexColor.MatchString(color) {
		return printer.Table{}, fmt.Errorf("invalid --color %q: want a 6-digit hex code such as #ff0000", o.color)
	}
	l, err := c.Labels.Create(ctx, waroom.CreateServiceLabelReq{Name: name, Color: color}, waroom.CreateServiceLabelParams{Name: o.service})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"UUID", "NAME", "COLOR", "CREATED"},
		Rows:    [][]string{{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)}},
		Raw:     l,
	}, nil
}

func createService(ctx context.Context, c *waroom.Client, _ createOptions, name string) (printer.Table, error) {
	s, err := c.Services.Create(ctx, waroom.CreateServiceReq{Name: name})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"NAME"},
		Rows:    [][]string{{s.Name}},
		Raw:     s,
	}, nil
}
