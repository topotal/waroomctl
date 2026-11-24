package resource

import (
	"context"
	"fmt"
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

func TestCreateLabelRandomColor(t *testing.T) {
	orig := randomColor
	t.Cleanup(func() { randomColor = orig })
	randomColor = func() string { return "00ff00" }

	var gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, createdLabelJSON)
	})

	_, err := createLabel(context.Background(), c, labelCreateOptions{service: "example-service"}, "example-label")
	require.NoError(t, err)
	assert.JSONEq(t, `{"label": {"name": "example-label", "color": "00ff00"}}`, gotBody)
}

func TestRandomColor(t *testing.T) {
	for range 100 {
		assert.Regexp(t, hexColor, randomColor())
	}
}

func TestCreateLabelValidation(t *testing.T) {
	tests := []struct {
		name    string
		opts    labelCreateOptions
		wantErr string
	}{
		{"missing service", labelCreateOptions{color: "ff0000"}, "--service is required for labels"},
		{"hash only", labelCreateOptions{service: "example-service", color: "#"}, "invalid --color"},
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

const (
	testLabelUUID  = "00000000-0000-0000-0000-000000000001"
	otherLabelUUID = "00000000-0000-0000-0000-000000000002"
)

func labelListJSON(uuids ...string) string {
	var items []string
	for _, id := range uuids {
		items = append(items, `{"uuid": "`+id+`", "name": "example-label", "color": "ff0000", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}`)
	}
	return `{"labels": [` + strings.Join(items, ",") + `], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 1}}`
}

func TestFetchLabelEdit(t *testing.T) {
	var gotPages []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/services/example-service/labels", r.URL.Path)
		page := r.URL.Query().Get("page")
		gotPages = append(gotPages, page)
		w.Header().Set("Content-Type", "application/json")
		if page == "1" {
			io.WriteString(w, labelListJSON(otherLabelUUID))
			return
		}
		io.WriteString(w, labelListJSON(testLabelUUID))
	})

	doc, err := fetchLabelEdit(context.Background(), c, Scope{Service: "example-service"}, testLabelUUID)
	require.NoError(t, err)
	assert.Equal(t, labelEdit{Name: "example-label", Color: "ff0000"}, doc)
	assert.Equal(t, []string{"1", "2"}, gotPages)
}

func TestFetchLabelEditNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, labelListJSON())
	})
	_, err := fetchLabelEdit(context.Background(), c, Scope{Service: "example-service"}, testLabelUUID)
	assert.ErrorContains(t, err, "not found")
}

func TestUpdateLabel(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, createdLabelJSON)
	})

	tbl, err := updateLabel(context.Background(), c, Scope{Service: "example-service"}, testLabelUUID,
		[]byte(`{"name": "example-label", "color": "ff0000"}`),
		[]byte(`{"name": "example-label", "color": "#00ff00"}`))
	require.NoError(t, err)

	assert.Equal(t, http.MethodPatch, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/labels/"+testLabelUUID, gotPath)
	assert.JSONEq(t, `{"label": {"color": "00ff00"}}`, gotBody, "only the changed field is sent")
	assert.Equal(t, labelHeaders, tbl.Headers)
	assert.NotNil(t, tbl.Raw)
}

func TestUpdateLabelErrors(t *testing.T) {
	const orig = `{"name": "example-label", "color": "ff0000"}`
	tests := []struct {
		name    string
		scope   Scope
		label   string
		edited  string
		wantErr error
		wantMsg string
	}{
		{"no changes", Scope{Service: "example-service"}, testLabelUUID, `{"name": "example-label", "color": "#ff0000"}`, ErrNoChanges, ""},
		{"missing service", Scope{}, testLabelUUID, orig, nil, "--service is required for labels"},
		{"unknown field", Scope{Service: "example-service"}, testLabelUUID, `{"name": "example-label", "colour": "00ff00"}`, nil, `unknown field "colour"`},
		{"empty name", Scope{Service: "example-service"}, testLabelUUID, `{"name": "", "color": "ff0000"}`, nil, "name is required"},
		{"bad color", Scope{Service: "example-service"}, testLabelUUID, `{"name": "example-label", "color": "fff"}`, nil, "invalid color"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
			})
			_, err := updateLabel(context.Background(), c, tt.scope, tt.label, []byte(orig), []byte(tt.edited))
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.ErrorContains(t, err, tt.wantMsg)
		})
	}
}

// labelPageJSON is one page of `GET /services/{name}/labels` holding labels with the given names.
func labelPageJSON(names ...string) string {
	var items []string
	for i, n := range names {
		items = append(items, fmt.Sprintf(`{"uuid": "00000000-0000-0000-0000-0000000001%02d", "name": %q, "color": "ff0000", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}`, i, n))
	}
	return `{"labels": [` + strings.Join(items, ",") + `], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 1}}`
}

func TestDeleteLabel(t *testing.T) {
	var gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, deleteLabel(context.Background(), c, Scope{Service: "example-service"}, testLabelUUID))
	assert.Equal(t, http.MethodDelete, gotMethod, "a UUID is used as is, without listing labels")
	assert.Equal(t, "/api/v0/services/example-service/labels/"+testLabelUUID, gotPath)
}

func TestDeleteLabelByName(t *testing.T) {
	var gotPages []string
	var gotDelete string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			assert.Equal(t, "/api/v0/services/example-service/labels", r.URL.Path)
			page := r.URL.Query().Get("page")
			gotPages = append(gotPages, page)
			w.Header().Set("Content-Type", "application/json")
			if page == "1" {
				io.WriteString(w, labelPageJSON("other-label"))
				return
			}
			io.WriteString(w, labelPageJSON("other-label", "example-label"))
		case http.MethodDelete:
			gotDelete = r.URL.Path
			w.WriteHeader(http.StatusNoContent)
		}
	})

	require.NoError(t, deleteLabel(context.Background(), c, Scope{Service: "example-service"}, "example-label"))
	assert.Equal(t, []string{"1", "2"}, gotPages)
	assert.Equal(t, "/api/v0/services/example-service/labels/00000000-0000-0000-0000-000000000101", gotDelete)
}

func TestDeleteLabelErrors(t *testing.T) {
	tests := []struct {
		name    string
		scope   Scope
		label   string
		wantErr string
	}{
		{"missing service", Scope{}, testLabelUUID, "--service is required for labels"},
		{"unknown name", Scope{Service: "example-service"}, "missing-label", `label "missing-label" not found in service "example-service"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Query().Get("page") == "1" {
					io.WriteString(w, labelPageJSON("other-label"))
					return
				}
				io.WriteString(w, labelPageJSON())
			})
			assert.ErrorContains(t, deleteLabel(context.Background(), c, tt.scope, tt.label), tt.wantErr)
		})
	}
}

func TestDeleteLabelNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error": "Not Found"}`)
	})
	assert.ErrorContains(t, deleteLabel(context.Background(), c, Scope{Service: "example-service"}, testLabelUUID), "404")
}

func TestFetchLabelEditByName(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			io.WriteString(w, labelPageJSON("other-label", "example-label"))
			return
		}
		io.WriteString(w, labelPageJSON())
	})

	doc, err := fetchLabelEdit(context.Background(), c, Scope{Service: "example-service"}, "example-label")
	require.NoError(t, err)
	assert.Equal(t, labelEdit{Name: "example-label", Color: "ff0000"}, doc)
}

// A NAME that is not a UUID is resolved through List before the update.
func TestUpdateLabelByName(t *testing.T) {
	var gotPatch string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			io.WriteString(w, labelPageJSON("example-label"))
		case http.MethodPatch:
			gotPatch = r.URL.Path
			io.WriteString(w, createdLabelJSON)
		}
	})

	_, err := updateLabel(context.Background(), c, Scope{Service: "example-service"}, "example-label",
		[]byte(`{"name": "example-label", "color": "ff0000"}`),
		[]byte(`{"name": "renamed-label", "color": "ff0000"}`))
	require.NoError(t, err)
	assert.Equal(t, "/api/v0/services/example-service/labels/00000000-0000-0000-0000-000000000100", gotPatch)
}
