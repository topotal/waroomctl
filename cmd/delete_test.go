package cmd

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testIncidentUUID   = "00000000-0000-0000-0000-000000000001"
	testActionItemUUID = "00000000-0000-0000-0000-000000000002"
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

func TestDeleteCmdUnsupportedResource(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"incidents", "x"}, `deleting incidents is not supported`},
		{[]string{"nope", "x"}, `unknown resource "nope"`},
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
	assert.NotContains(t, got, "incident")
}
