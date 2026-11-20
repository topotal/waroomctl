package cmd

import (
	"context"
	"io"
	"net/http"
	"strings"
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

			tbl, err := createLabel(context.Background(), c, createOptions{service: "example-service", color: color}, "example-label")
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
		opts    createOptions
		wantErr string
	}{
		{"missing service", createOptions{color: "ff0000"}, "--service is required for labels"},
		{"missing color", createOptions{service: "example-service"}, "--color is required for labels"},
		{"hash only", createOptions{service: "example-service", color: "#"}, "--color is required for labels"},
		{"short color", createOptions{service: "example-service", color: "fff"}, "invalid --color"},
		{"not hex", createOptions{service: "example-service", color: "gggggg"}, "invalid --color"},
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

func TestCreateService(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"service": {"name": "example-service"}}`)
	})

	tbl, err := createService(context.Background(), c, createOptions{}, "example-service")
	require.NoError(t, err)

	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/api/v0/services", gotPath)
	assert.JSONEq(t, `{"service": {"name": "example-service"}}`, gotBody)
	assert.Equal(t, []string{"NAME"}, tbl.Headers)
	assert.Equal(t, [][]string{{"example-service"}}, tbl.Rows)
	assert.NotNil(t, tbl.Raw)
}

func TestCreateServiceAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		// The server returns "errors", not the "error" in the spec
		// (topotal/waroom-backend#3849), so the client drops the message for now.
		io.WriteString(w, `{"errors": ["Name has already been taken"]}`)
	})

	_, err := createService(context.Background(), c, createOptions{}, "example-service")
	assert.ErrorContains(t, err, "422")
}

func TestCreateCmdUnsupportedResource(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"incidents", "x"}, `creating incidents is not supported`},
		{[]string{"nope", "x"}, `unknown resource "nope"`},
	}
	for _, tt := range tests {
		t.Run(tt.args[0], func(t *testing.T) {
			cmd := newCreateCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			assert.ErrorContains(t, cmd.Execute(), tt.wantErr)
		})
	}
}

func TestCreateResourceNames(t *testing.T) {
	got := createResourceNames()
	assert.Contains(t, got, "label")
	assert.Contains(t, got, "service")
	assert.NotContains(t, got, "incident")
}

func TestResourcesHaveSingularAlias(t *testing.T) {
	for name, r := range resources {
		if assert.NotEmpty(t, r.aliases, name) {
			assert.Equal(t, strings.TrimSuffix(name, "s"), r.aliases[0], "first alias of %s must be its singular name", name)
		}
	}
}
