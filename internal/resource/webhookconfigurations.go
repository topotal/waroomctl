package resource

import (
	"context"
	"fmt"
	"net/url"

	"github.com/google/uuid"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// webhookConfigurations is read-only: the API has no create / update / delete.
var webhookConfigurations = Resource{
	Name:    "webhookconfigurations",
	Aliases: []string{"webhookconfiguration", "whc"},
	List:    listWebhookConfigurations,
	Get:     getWebhookConfiguration,
}

var webhookConfigurationHeaders = []string{"UUID", "NAME", "HOST", "STATE", "CREATED"}

func requireWebhookConfigurationService(service string) error {
	if service == "" {
		return fmt.Errorf("--service is required for webhookconfigurations (or set a service in the context)")
	}
	return nil
}

func listWebhookConfigurations(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if err := requireWebhookConfigurationService(o.Service); err != nil {
		return printer.Table{}, err
	}
	items, err := c.WebhookConfigurations.List(ctx, waroom.ListServiceWebhookConfigurationsParams{Name: o.Service, Page: optPage(o.Page), PerPage: optPage(o.PerPage)})
	if err != nil {
		return printer.Table{}, err
	}
	t := printer.Table{Headers: webhookConfigurationHeaders, Raw: items}
	for _, w := range items {
		t.Rows = append(t.Rows, []string{w.UUID.String(), w.Name, webhookURLHost(w.URL), string(w.State), formatTime(w.CreatedAt)})
	}
	return t, nil
}

func getWebhookConfiguration(ctx context.Context, c *waroom.Client, o GetOptions, name string) (printer.Table, error) {
	if err := requireWebhookConfigurationService(o.Service); err != nil {
		return printer.Table{}, err
	}
	id, err := uuid.Parse(name)
	if err != nil {
		return printer.Table{}, fmt.Errorf("invalid webhook configuration UUID %q: %w", name, err)
	}
	w, err := c.WebhookConfigurations.Get(ctx, waroom.GetServiceWebhookConfigurationParams{Name: o.Service, UUID: id})
	if err != nil {
		return printer.Table{}, err
	}
	return printer.Table{
		Headers: webhookConfigurationHeaders,
		Rows:    [][]string{{w.UUID.String(), w.Name, webhookURLHost(w.URL), string(w.State), formatTime(w.CreatedAt)}},
		Raw:     w,
	}, nil
}

// webhookURLHost reduces a webhook URL to scheme://host for the table. Webhook URLs can carry
// tokens in userinfo, path or query; -o json|yaml still prints the full URL.
func webhookURLHost(u url.URL) string {
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
}
