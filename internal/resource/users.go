package resource

import (
	"context"
	"errors"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

var users = Resource{
	Name:    "users",
	Aliases: []string{"user"},
	List:    listUsers,
	Get:     getUser,
}

var userHeaders = []string{"SUB", "NICKNAME", "STATUS", "CREATED"}

func listUsers(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	items, err := c.Users.List(ctx, waroom.ListUsersParams{Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: userHeaders, Raw: items}
	for _, u := range items {
		t.Rows = append(t.Rows, []string{u.Sub, u.Nickname, string(u.Status), formatTime(u.CreatedAt)})
	}
	return t, nil
}

// getUser gets one user by sub. A sub can contain characters such as `|`; the
// client escapes it in the path.
func getUser(ctx context.Context, c *waroom.Client, _ GetOptions, name string) (printer.Table, error) {
	if name == "" {
		return printer.Table{}, errors.New("user sub must not be empty")
	}
	u, err := c.Users.Get(ctx, waroom.GetUserParams{Sub: name})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: userHeaders,
		Rows:    [][]string{{u.Sub, u.Nickname, string(u.Status), formatTime(u.CreatedAt)}},
		Raw:     u,
	}, nil
}
