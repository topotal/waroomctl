package resource

import (
	"context"
	"fmt"
	"strconv"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// architectureContexts is a singleton per service: `-s/--service` identifies
// it and NAME is not used, so there is no Get.
var architectureContexts = Resource{
	Name:    "architecturecontexts",
	Aliases: []string{"architecturecontext", "ac"},
	List:    listArchitectureContexts,
}

func listArchitectureContexts(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if o.Service == "" {
		return printer.Table{}, fmt.Errorf("--service is required for architecturecontexts (or set a service in the context)")
	}
	ac, err := c.Services.GetArchitectureContext(ctx, waroom.GetServiceArchitectureContextParams{Name: o.Service})
	if err != nil {
		return printer.Table{}, err
	}
	updated := ""
	if v, ok := ac.UpdatedAt.Get(); ok {
		updated = formatTime(v)
	}
	return printer.Table{
		Headers: []string{"SERVICE", "LINES", "PREVIEW", "UPDATED"},
		Rows:    [][]string{{ac.Service.Name, strconv.Itoa(blobLines(ac.Blob)), blobPreview(ac.Blob), updated}},
		Raw:     ac,
	}, nil
}
