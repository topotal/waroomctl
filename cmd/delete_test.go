package cmd

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/resource"
)

const (
	testIncidentUUID   = "00000000-0000-0000-0000-000000000001"
	testActionItemUUID = "00000000-0000-0000-0000-000000000002"
	testLabelUUID      = "00000000-0000-0000-0000-000000000003"
)

func TestDeleteCmd(t *testing.T) {
	var gotMethod, gotPath string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}, "")

	var out bytes.Buffer
	cmd := newDeleteCmd()
	cmd.SetArgs([]string{"ai", testActionItemUUID, "--incident", testIncidentUUID})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/incidents/"+testIncidentUUID+"/action_items/"+testActionItemUUID, gotPath)
	assert.Equal(t, `actionitem "`+testActionItemUUID+`" deleted`+"\n", out.String())
}

// TestDeleteCmdContextService checks that the context's service reaches a
// service-scoped delete when -s is not given.
func TestDeleteCmdContextService(t *testing.T) {
	var gotMethod, gotPath string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}, "current-context: test\ncontexts:\n- name: test\n  service: context-service\n")

	var out bytes.Buffer
	cmd := newDeleteCmd()
	cmd.SetArgs([]string{"label", testLabelUUID})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/services/context-service/labels/"+testLabelUUID, gotPath)
	assert.Equal(t, `label "`+testLabelUUID+`" deleted`+"\n", out.String())
}

// TestDeleteCmdIncidentDocumentTemplate checks that a service-scoped singleton
// is deleted without NAME, identified by -s alone.
func TestDeleteCmdIncidentDocumentTemplate(t *testing.T) {
	var gotMethod, gotPath string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}, "")

	var out bytes.Buffer
	cmd := newDeleteCmd()
	cmd.SetArgs([]string{"incidentdocumenttemplate", "-s", "example-service"})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/services/example-service/incident_document_template", gotPath)
	assert.Equal(t, "incidentdocumenttemplate deleted\n", out.String())
}

func TestDeleteCmdUnsupportedResource(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"incidents", "x"}, `deleting incidents is not supported`},
		{[]string{"nope", "x"}, `unknown resource "nope"`},
		{[]string{"label"}, `NAME is required for labels`},
		{[]string{"incidentdocumenttemplate", "x", "-s", "example-service"}, `incidentdocumenttemplates takes no NAME`},
	}
	for _, tt := range tests {
		t.Run(tt.args[0], func(t *testing.T) {
			cmd := newDeleteCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			assert.ErrorContains(t, cmd.Execute(), tt.wantErr)
		})
	}
}

func TestDeleteResourceNames(t *testing.T) {
	got := deleteResourceNames()
	assert.Contains(t, got, "actionitem")
	assert.Contains(t, got, "label")
	assert.NotContains(t, got, "incident")
}

func TestItemLabel(t *testing.T) {
	label, _ := resource.Lookup("label")
	assert.Equal(t, `label "x"`, itemLabel(label, "x"))
	ac, _ := resource.Lookup("architecturecontext")
	assert.Equal(t, "architecturecontext", itemLabel(ac, ""))
}

// TestDeleteCmdIncidentDescriptionTemplate checks that an organization-wide
// singleton is deleted without NAME and rejects one.
func TestDeleteCmdIncidentDescriptionTemplate(t *testing.T) {
	var gotMethod, gotPath string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}, "")

	var out bytes.Buffer
	cmd := newDeleteCmd()
	cmd.SetArgs([]string{"incidentdescriptiontemplate"})
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/api/v0/incident_description_template", gotPath)
	assert.Equal(t, "incidentdescriptiontemplate deleted\n", out.String())

	gotMethod = ""
	cmd = newDeleteCmd()
	cmd.SetArgs([]string{"incidentdescriptiontemplate", "x"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	assert.ErrorContains(t, cmd.Execute(), "incidentdescriptiontemplates takes no NAME")
	assert.Empty(t, gotMethod)
}
