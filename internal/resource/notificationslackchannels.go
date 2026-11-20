package resource

import (
	"context"
	"fmt"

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
	// The API returns 404 when the service has no channel configured.
	ch, err := c.Services.GetNotificationSlackChannel(ctx, waroom.GetServiceNotificationSlackChannelParams{Name: o.Service})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: []string{"SERVICE", "CHANNEL", "CHANNEL ID"},
		Rows:    [][]string{{o.Service, ch.Name.Or(""), ch.Key}},
		Raw:     ch,
	}, nil
}
