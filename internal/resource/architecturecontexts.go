package resource

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

// architectureContexts is a singleton per service: `-s/--service` identifies
// it and NAME is not used, so there is no Get.
var architectureContexts = Resource{
	Name:      "architecturecontexts",
	Aliases:   []string{"architecturecontext", "ac"},
	Singleton: true,
	List:      listArchitectureContexts,
	Edit:      &Editor{Fetch: fetchArchitectureContextEdit, Update: updateArchitectureContext},
	Describe:  describeArchitectureContext,
}

// architectureContextTable is the architecture context as `get` shows it. The
// API returns an empty blob and no timestamps (zero updatedAt) when the service
// has none.
func architectureContextTable(service, blob string, updatedAt time.Time, raw any) printer.Table {
	return printer.Table{
		Headers: []string{"SERVICE", "LINES", "PREVIEW", "UPDATED"},
		Rows:    [][]string{{service, strconv.Itoa(blobLines(blob)), blobPreview(blob), formatTime(updatedAt)}},
		Raw:     raw,
	}
}

func listArchitectureContexts(ctx context.Context, c *waroom.Client, o GetOptions) (printer.Table, error) {
	if err := requireService("architecturecontexts", o.Service); err != nil {
		return printer.Table{}, err
	}
	ac, err := c.Services.GetArchitectureContext(ctx, waroom.GetServiceArchitectureContextParams{Name: o.Service})
	if err != nil {
		return printer.Table{}, err
	}
	return architectureContextTable(ac.Service.Name, ac.Blob, ac.UpdatedAt.Or(time.Time{}), ac), nil
}

// architectureContextEdit is what `edit architecturecontext` opens: the
// fields the update API takes.
type architectureContextEdit struct {
	Blob string `json:"blob"`
}

func fetchArchitectureContextEdit(ctx context.Context, c *waroom.Client, s Scope, _ string) (any, error) {
	if err := requireService("architecturecontexts", s.Service); err != nil {
		return nil, err
	}
	ac, err := c.Services.GetArchitectureContext(ctx, waroom.GetServiceArchitectureContextParams{Name: s.Service})
	if err != nil {
		return nil, err
	}
	return architectureContextEdit{Blob: ac.Blob}, nil
}

// updateArchitectureContext sends the edited blob. The API creates the
// context when the service has none, so editing an unset context sets it.
func updateArchitectureContext(ctx context.Context, c *waroom.Client, s Scope, _ string, orig, edited []byte) (printer.Table, error) {
	if err := requireService("architecturecontexts", s.Service); err != nil {
		return printer.Table{}, err
	}
	var before, after architectureContextEdit
	if err := json.Unmarshal(orig, &before); err != nil {
		return printer.Table{}, err
	}
	if err := decodeEdited(edited, &after); err != nil {
		return printer.Table{}, err
	}
	if after.Blob == before.Blob {
		return printer.Table{}, ErrNoChanges
	}
	// The API rejects an empty blob and has no delete for the context.
	if err := requireBlob(after.Blob, ""); err != nil {
		return printer.Table{}, err
	}
	ac, err := c.Services.UpdateArchitectureContext(ctx, waroom.UpdateArchitectureContextReq{Blob: after.Blob},
		waroom.UpdateServiceArchitectureContextParams{Name: s.Service})
	if err != nil {
		return printer.Table{}, err
	}
	return architectureContextTable(ac.Service.Name, ac.Blob, ac.UpdatedAt.Or(time.Time{}), ac), nil
}

func describeArchitectureContext(ctx context.Context, c *waroom.Client, s Scope, _ string) (printer.Description, error) {
	if err := requireService("architecturecontexts", s.Service); err != nil {
		return nil, err
	}
	ac, err := c.Services.GetArchitectureContext(ctx, waroom.GetServiceArchitectureContextParams{Name: s.Service})
	if err != nil {
		return nil, err
	}
	return printer.Description{
		{Name: "Service", Value: ac.Service.Name},
		{Name: "Created", Value: formatTime(ac.CreatedAt.Or(time.Time{}))},
		{Name: "Updated", Value: formatTime(ac.UpdatedAt.Or(time.Time{}))},
		blobField(ac.Blob),
	}, nil
}
