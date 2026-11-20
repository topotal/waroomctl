package cmd

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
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
			var gotMethod, gotPath string
			var gotBody map[string]any
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				b, _ := io.ReadAll(r.Body)
				if err := json.Unmarshal(b, &gotBody); err != nil {
					t.Errorf("request body %q: %v", b, err)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, createdLabelJSON)
			})

			tbl, err := createLabel(context.Background(), c, createOptions{service: "example-service", color: color}, "example-label")
			if err != nil {
				t.Fatalf("createLabel: %v", err)
			}

			if gotMethod != http.MethodPost || gotPath != "/api/v0/services/example-service/labels" {
				t.Errorf("request = %s %s, want POST /api/v0/services/example-service/labels", gotMethod, gotPath)
			}
			wantBody := map[string]any{"label": map[string]any{"name": "example-label", "color": "ff0000"}}
			if !reflect.DeepEqual(gotBody, wantBody) {
				t.Errorf("request body = %v, want %v", gotBody, wantBody)
			}
			if want := []string{"UUID", "NAME", "COLOR", "CREATED"}; !reflect.DeepEqual(tbl.Headers, want) {
				t.Errorf("headers = %v, want %v", tbl.Headers, want)
			}
			if len(tbl.Rows) != 1 {
				t.Fatalf("rows = %v, want 1 row", tbl.Rows)
			}
			row := tbl.Rows[0]
			if row[0] != "00000000-0000-0000-0000-000000000001" || row[1] != "example-label" || row[2] != "#ff0000" || row[3] == "" {
				t.Errorf("row = %v", row)
			}
			if tbl.Raw == nil {
				t.Error("Raw is nil")
			}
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
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			})
			_, err := createLabel(context.Background(), c, tt.opts, "example-label")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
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
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestCreateResourceNames(t *testing.T) {
	got := createResourceNames()
	if !slices.Contains(got, "labels") || slices.Contains(got, "incidents") {
		t.Errorf("createResourceNames() = %v, want labels and not incidents", got)
	}
}
