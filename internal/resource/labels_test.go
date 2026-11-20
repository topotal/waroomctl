package resource

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const createdLabelJSON = `{"label": {
	"uuid": "00000000-0000-0000-0000-000000000001",
	"name": "example-label",
	"color": "ff0000",
	"created_at": "2025-01-01T00:00:00Z",
	"updated_at": "2025-01-01T00:00:00Z"
}}`

func TestCreateLabel(t *testing.T) {
	for _, color := range []string{"ff0000", "#ff0000"} {
		t.Run(color, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, createdLabelJSON)
			})

			tbl, err := createLabel(context.Background(), c, labelCreateOptions{service: "example-service", color: color}, "example-label")
			require.NoError(t, err)

			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, "/api/v0/services/example-service/labels", gotPath)
			assert.JSONEq(t, `{"label": {"name": "example-label", "color": "ff0000"}}`, gotBody)
			assert.Equal(t, []string{"UUID", "NAME", "COLOR", "CREATED"}, tbl.Headers)
			require.Len(t, tbl.Rows, 1)
			row := tbl.Rows[0]
			assert.Equal(t, []string{"00000000-0000-0000-0000-000000000001", "example-label", "#ff0000"}, row[:3])
			assert.NotEmpty(t, row[3], "CREATED")
			assert.NotNil(t, tbl.Raw)
		})
	}
}

func TestCreateLabelValidation(t *testing.T) {
	tests := []struct {
		name    string
		opts    labelCreateOptions
		wantErr string
	}{
		{"missing service", labelCreateOptions{color: "ff0000"}, "--service is required for labels"},
		{"missing color", labelCreateOptions{service: "example-service"}, "--color is required for labels"},
		{"hash only", labelCreateOptions{service: "example-service", color: "#"}, "--color is required for labels"},
		{"short color", labelCreateOptions{service: "example-service", color: "fff"}, "invalid --color"},
		{"not hex", labelCreateOptions{service: "example-service", color: "gggggg"}, "invalid --color"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := createLabel(context.Background(), c, tt.opts, "example-label")
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}
