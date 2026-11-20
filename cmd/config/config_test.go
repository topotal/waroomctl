package config

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/clientutil"
	configfile "github.com/topotal/waroomctl/internal/config"
)

type harness struct {
	t    *testing.T
	f    *clientutil.Factory
	path string
}

func newHarness(t *testing.T) *harness {
	path := filepath.Join(t.TempDir(), "config.yaml")
	f := &clientutil.Factory{Getenv: func(k string) string {
		if k == configfile.EnvConfig {
			return path
		}
		return ""
	}}
	return &harness{t: t, f: f, path: path}
}

// run executes "config ARGS..." under a root with the global -o flag and
// returns stdout and stderr.
func (h *harness) run(args ...string) (string, string, error) {
	h.t.Helper()
	root := &cobra.Command{Use: "waroomctl", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringP("output", "o", "table", "")
	root.PersistentFlags().StringVar(&h.f.Context, "context", "", "")
	root.PersistentFlags().String("base-url", "", "")
	root.AddCommand(NewCmd(h.f))
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(append([]string{"config"}, args...))
	err := root.Execute()
	return out.String(), errOut.String(), err
}

func (h *harness) mustRun(args ...string) string {
	h.t.Helper()
	out, _, err := h.run(args...)
	require.NoError(h.t, err, "config %s", strings.Join(args, " "))
	return out
}

func (h *harness) load() *configfile.Config {
	h.t.Helper()
	c, err := configfile.Load(h.path)
	require.NoError(h.t, err)
	return c
}

func TestContextLifecycle(t *testing.T) {
	h := newHarness(t)

	out := h.mustRun("set-context", "local", "--base-url", "http://localhost:3001", "--service", "svc-a", "--api-key-env", "KEY_LOCAL")
	assert.Equal(t, "Context \"local\" created.\n", out, "set-context output")
	h.mustRun("set-context", "prod", "--api-key-command", "op read op://vault/item/api-key")

	_, _, err := h.run("current-context")
	assert.Error(t, err, "current-context without current-context set")
	_, _, err = h.run("use-context", "nope")
	assert.Error(t, err, "use-context nope")
	h.mustRun("use-context", "local")
	assert.Equal(t, "local\n", h.mustRun("current-context"))

	// --current merges into the existing context, and switching the key
	// source clears the other one.
	out = h.mustRun("set-context", "--current", "--service", "svc-b", "--api-key-command", "get-key")
	assert.Equal(t, "Context \"local\" modified.\n", out, "set-context --current output")
	want := configfile.Context{Name: "local", BaseURL: "http://localhost:3001", Service: "svc-b", APIKeyCommand: "get-key"}
	assert.Equal(t, want, *h.load().Context("local"))

	out = h.mustRun("get-contexts")
	for _, s := range []string{"CURRENT", "*   ", "local", "svc-b", "command", "prod"} {
		assert.Contains(t, out, s, "get-contexts output")
	}

	out = h.mustRun("view", "--minify")
	assert.Contains(t, out, "name: local", "view --minify")
	assert.NotContains(t, out, "prod", "view --minify")
	out = h.mustRun("view", "-o", "json")
	assert.Contains(t, out, `"current-context": "local"`, "view -o json")

	_, stderr, err := h.run("delete-context", "local")
	require.NoError(t, err)
	assert.Contains(t, stderr, "removed your active context", "delete-context stderr")
	c := h.load()
	assert.Empty(t, c.CurrentContext, "after delete-context")
	assert.Nil(t, c.Context("local"), "after delete-context")
	assert.NotNil(t, c.Context("prod"), "after delete-context")
	_, _, err = h.run("delete-context", "local")
	assert.Error(t, err, "delete-context twice")
}

func TestSetContextRejects(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"no name", []string{"set-context", "--service", "s"}, "either a context NAME or --current"},
		{"name and current", []string{"set-context", "a", "--current"}, "either a context NAME or --current"},
		{"current unset", []string{"set-context", "--current", "--service", "s"}, "current-context is not set"},
		{"both key sources", []string{"set-context", "a", "--api-key-env", "X", "--api-key-command", "y"}, "mutually exclusive"},
		{"api prefix", []string{"set-context", "a", "--base-url", "http://localhost:3001/api/v0"}, "must not contain /api/v0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			_, _, err := h.run(tt.args...)
			assert.ErrorContains(t, err, tt.wantErr)
			assert.Empty(t, h.load().Contexts, "config was written despite the error")
		})
	}
}

func TestInit(t *testing.T) {
	h := newHarness(t)

	out := h.mustRun("init")
	assert.Equal(t, "Wrote "+h.path+".\n", out)
	c := h.load()
	assert.Equal(t, "default", c.CurrentContext)
	assert.Equal(t, []configfile.Context{{Name: "default", APIKeyEnv: "WAROOM_API_KEY"}}, c.Contexts)

	h.mustRun("set-context", "local")
	_, _, err := h.run("init")
	assert.ErrorContains(t, err, "already exists")
	assert.NotNil(t, h.load().Context("local"), "init overwrote the config without --force")

	h.mustRun("init", "--force")
	assert.Nil(t, h.load().Context("local"), "init --force kept the old config")
}

func TestCompleteContextNames(t *testing.T) {
	h := newHarness(t)
	h.mustRun("set-context", "b")
	h.mustRun("set-context", "a")
	got, _ := CompleteContextNames(h.f)(nil, nil, "")
	assert.Equal(t, []string{"b", "a"}, got)
}
