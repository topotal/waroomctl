package cmd

import (
	"bytes"
	"io"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroom-client-go/waroom"
)

func useBuildInfo(t *testing.T, bi *debug.BuildInfo) {
	t.Helper()
	orig := readBuildInfo
	readBuildInfo = func() (*debug.BuildInfo, bool) { return bi, bi != nil }
	t.Cleanup(func() { readBuildInfo = orig })
}

func runVersion(t *testing.T, output string) string {
	t.Helper()
	orig := globals.output
	globals.output = output
	t.Cleanup(func() { globals.output = orig })

	var out bytes.Buffer
	cmd := newVersionCmd()
	cmd.SetArgs(nil)
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	require.NoError(t, cmd.Execute())
	return out.String()
}

func TestVersionCmd(t *testing.T) {
	useBuildInfo(t, &debug.BuildInfo{Deps: []*debug.Module{
		{Path: "github.com/spf13/cobra", Version: "v1.0.0"},
		{Path: clientGoModule, Version: "v1.2.3"},
	}})

	assert.Equal(t, "Client Version:            dev\n"+
		"Commit:                    none\n"+
		"Build Date:                unknown\n"+
		"waroom-client-go Version:  v1.2.3\n"+
		"API Spec Version:          "+waroom.APISpecVersion+"\n", runVersion(t, "table"))

	assert.JSONEq(t, `{
		"clientVersion": {"version": "dev", "commit": "none", "buildDate": "unknown"},
		"waroomClientGoVersion": "v1.2.3",
		"apiSpecVersion": "`+waroom.APISpecVersion+`"
	}`, runVersion(t, "json"))

	assert.Contains(t, runVersion(t, "yaml"), "waroomClientGoVersion: v1.2.3\n")
}

func TestClientGoVersion(t *testing.T) {
	tests := []struct {
		name string
		bi   *debug.BuildInfo
		want string
	}{
		{"no build info", nil, "unknown"},
		{"not a dependency", &debug.BuildInfo{}, "unknown"},
		{"released", &debug.BuildInfo{Deps: []*debug.Module{{Path: clientGoModule, Version: "v1.2.3"}}}, "v1.2.3"},
		{"replaced by a version", &debug.BuildInfo{Deps: []*debug.Module{
			{Path: clientGoModule, Version: "v1.2.3", Replace: &debug.Module{Path: "example.com/fork", Version: "v1.2.4"}},
		}}, "v1.2.4"},
		{"replaced by a directory", &debug.BuildInfo{Deps: []*debug.Module{
			{Path: clientGoModule, Version: "v1.2.3", Replace: &debug.Module{Path: "../waroom-client-go"}},
		}}, "(devel)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useBuildInfo(t, tt.bi)
			assert.Equal(t, tt.want, clientGoVersion())
		})
	}
}
