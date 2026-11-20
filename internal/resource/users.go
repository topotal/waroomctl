package resource

import (
	"context"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var users = Resource{
	Name:    "users",
	Aliases: []string{"user"},
	List:    listUsers,
}

func listUsers(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.Users.List(ctx, waroom.ListUsersParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: []string{"NICKNAME", "STATUS", "CREATED"}, Raw: items}
	for _, u := range items {
		t.Rows = append(t.Rows, []string{u.Nickname, string(u.Status), formatTime(u.CreatedAt)})
	}
	return t, nil
}
