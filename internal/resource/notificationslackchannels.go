package resource

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// notificationSlackChannels is a singleton per service: the service identifies
// it, so it has no NAME and no Get.
var notificationSlackChannels = Resource{
	Name:    "notificationslackchannels",
	Aliases: []string{"notificationslackchannel", "nsc"},
	List:    listNotificationSlackChannels,
}

func listNotificationSlackChannels(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for notificationslackchannels (or set a service in the context)")
	}
	headers := []string{"SERVICE", "CHANNEL", "CHANNEL ID"}
	ch, err := c.Services.GetNotificationSlackChannel(ctx, waroom.GetServiceNotificationSlackChannelParams{Name: o.Service})
	if err != nil {
		// The API returns 404 both when the service has no channel set and
		// when the service does not exist, so tell the two apart by listing
		// services. No channel is a normal state: show an empty table.
		var apiErr *waroom.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
			return printer.Table{}, err
		}
		svcs, lerr := c.Services.List(ctx, waroom.ListServicesParams{})
		if lerr != nil {
			return printer.Table{}, lerr
		}
		if !slices.ContainsFunc(svcs, func(s waroom.Service) bool { return s.Name == o.Service }) {
			return printer.Table{}, fmt.Errorf("service %q not found", o.Service)
		}
		return printer.Table{Headers: headers}, nil
	}
	return printer.Table{
		Headers: headers,
		Rows:    [][]string{{o.Service, ch.Name.Or(""), ch.Key}},
		Raw:     ch,
	}, nil
}
