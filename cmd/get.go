package cmd

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

type getOptions struct {
	service  string
	incident string
	page     int
	perPage  int
}

// resource describes one kind and what each verb does with it. get is nil
// when the API has no single-item endpoint for the kind, and create / delete
// are nil when waroomctl cannot create / delete it. The first alias is the
// singular name, shown by verbs that act on a single item (e.g. `create label`).
type resource struct {
	aliases []string
	list    func(ctx context.Context, c *waroom.Client, o getOptions) (printer.Table, error)
	get     func(ctx context.Context, c *waroom.Client, o getOptions, name string) (printer.Table, error)
	create  func(ctx context.Context, c *waroom.Client, o createOptions, name string) (printer.Table, error)
	delete  func(ctx context.Context, c *waroom.Client, o deleteOptions, name string) error
}

var resources = map[string]resource{
	"incidents": {
		aliases: []string{"incident", "inc"},
		list:    listIncidents,
		get:     getIncident,
	},
	"services": {
		aliases: []string{"service", "svc"},
		list:    listServices,
		create:  createService,
	},
	"labels": {
		aliases: []string{"label"},
		list:    listLabels,
		create:  createLabel,
	},
	"users": {
		aliases: []string{"user"},
		list:    listUsers,
	},
	"runbooks": {
		aliases: []string{"runbook", "rb"},
		list:    listRunbooks,
		get:     getRunbook,
	},
	"postmortems": {
		aliases: []string{"postmortem", "pm"},
		list:    listPostmortems,
		get:     getPostmortem,
	},
	"actionitems": {
		aliases: []string{"actionitem", "ai"},
		list:    listActionItems,
		get:     getActionItem,
		create:  createActionItem,
		delete:  deleteActionItem,
	},
}

func lookupResource(name string) (resource, bool) {
	if r, ok := resources[name]; ok {
		return r, true
	}
	for _, r := range resources {
		for _, a := range r.aliases {
			if a == name {
				return r, true
			}
		}
	}
	return resource{}, false
}

func resourceNames() []string {
	names := make([]string, 0, len(resources))
	for n := range resources {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func newGetCmd() *cobra.Command {
	var o getOptions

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
			r, ok := lookupResource(args[0])
			if !ok {
				return fmt.Errorf("unknown resource %q (available: %s)", args[0], strings.Join(resourceNames(), ", "))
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

			var t printer.Table
			if len(args) == 2 {
				if r.get == nil {
					return fmt.Errorf("getting a single %s is not supported", args[0])
				}
				t, err = r.get(ctx, c, o, args[1])
			} else {
				t, err = r.list(ctx, c, o)
			}
			if err != nil {
				return err
			}
			return printer.Print(cmd.OutOrStdout(), globals.output, t)
		},
	}

	cmd.Flags().StringVarP(&o.service, "service", "s", "", "Service name (required for labels; default: the context's service)")
	cmd.Flags().StringVar(&o.incident, "incident", "", "Incident UUID (required for actionitems)")
	cmd.Flags().IntVar(&o.page, "page", 0, "Page number")
	cmd.Flags().IntVar(&o.perPage, "per-page", 0, "Number of items per page")
	return cmd
}

func init() {
	rootCmd.AddCommand(newGetCmd())
}

func optPage(n int) waroom.OptInt {
	if n <= 0 {
		return waroom.OptInt{}
	}
	return waroom.NewOptInt(n)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format(time.DateTime)
}

func formatOptTime(t waroom.OptDateTime) string {
	if v, ok := t.Get(); ok {
		return formatTime(v)
	}
	return ""
}

func listIncidents(ctx context.Context, c *waroom.Client, o getOptions) (printer.Table, error) {
	items, err := c.Incidents.List(ctx, waroom.ListIncidentsParams{Page: optPage(o.page), PerPage: optPage(o.perPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"UUID", "TITLE", "SEVERITY", "STATUS", "SERVICE", "CREATED"}, Raw: items}
	for _, i := range items {
		t.Rows = append(t.Rows, []string{i.UUID.String(), i.Title, i.Severity, i.Status, i.Service.Name, formatTime(i.CreatedAt)})
	}
	return t, nil
}

func getIncident(ctx context.Context, c *waroom.Client, _ getOptions, name string) (printer.Table, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid incident UUID %q: %w", name, err)
	}
	i, err := c.Incidents.Get(ctx, id)
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"UUID", "TITLE", "SEVERITY", "STATUS", "SERVICE", "CREATED"},
		Rows:    [][]string{{i.UUID.String(), i.Title, i.Severity, i.Status, i.Service.Name, formatTime(i.CreatedAt)}},
		Raw:     i,
	}, nil
}

func listServices(ctx context.Context, c *waroom.Client, _ getOptions) (printer.Table, error) {
	items, err := c.Services.List(ctx, waroom.ListServicesParams{})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"NAME"}, Raw: items}
	for _, s := range items {
		t.Rows = append(t.Rows, []string{s.Name})
	}
	return t, nil
}

func listLabels(ctx context.Context, c *waroom.Client, o getOptions) (printer.Table, error) {
	if o.service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for labels (or set a service in the context)")
	}
	items, err := c.Labels.List(ctx, waroom.ListServiceLabelsParams{Name: o.service, Page: optPage(o.page), PerPage: optPage(o.perPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"UUID", "NAME", "COLOR", "CREATED"}, Raw: items}
	for _, l := range items {
		t.Rows = append(t.Rows, []string{l.UUID.String(), l.Name, "#" + l.Color, formatTime(l.CreatedAt)})
	}
	return t, nil
}

func listUsers(ctx context.Context, c *waroom.Client, o getOptions) (printer.Table, error) {
	items, err := c.Users.List(ctx, waroom.ListUsersParams{Page: optPage(o.page), PerPage: optPage(o.perPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"NICKNAME", "STATUS", "CREATED"}, Raw: items}
	for _, u := range items {
		t.Rows = append(t.Rows, []string{u.Nickname, string(u.Status), formatTime(u.CreatedAt)})
	}
	return t, nil
}

func listRunbooks(ctx context.Context, c *waroom.Client, o getOptions) (printer.Table, error) {
	items, err := c.Runbooks.List(ctx, waroom.ListRunbooksParams{Page: optPage(o.page), PerPage: optPage(o.perPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"NAMESPACE", "CREATED", "UPDATED"}, Raw: items}
	for _, r := range items {
		t.Rows = append(t.Rows, []string{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)})
	}
	return t, nil
}

func getRunbook(ctx context.Context, c *waroom.Client, _ getOptions, name string) (printer.Table, error) {
	r, err := c.Runbooks.Get(ctx, waroom.GetRunbookParams{Namespace: strings.TrimPrefix(name, "/")})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"NAMESPACE", "CREATED", "UPDATED"},
		Rows:    [][]string{{r.Namespace, formatOptTime(r.CreatedAt), formatOptTime(r.UpdatedAt)}},
		Raw:     r,
	}, nil
}

func listPostmortems(ctx context.Context, c *waroom.Client, o getOptions) (printer.Table, error) {
	items, err := c.Postmortems.List(ctx, waroom.ListPostmortemsParams{Page: optPage(o.page), PerPage: optPage(o.perPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"UUID", "TITLE", "STATUS", "AUTHOR", "CREATED"}, Raw: items}
	for _, p := range items {
		t.Rows = append(t.Rows, []string{p.UUID.String(), p.Title, string(p.Status), p.Author, formatTime(p.CreatedAt)})
	}
	return t, nil
}

func getPostmortem(ctx context.Context, c *waroom.Client, _ getOptions, name string) (printer.Table, error) {
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid postmortem UUID %q: %w", name, err)
	}
	p, err := c.Postmortems.Get(ctx, waroom.GetPostmortemParams{UUID: id})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"UUID", "TITLE", "STATUS", "AUTHOR", "CREATED"},
		Rows:    [][]string{{p.UUID.String(), p.Title, string(p.Status), p.Author, formatTime(p.CreatedAt)}},
		Raw:     p,
	}, nil
}
