package config

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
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
	if err != nil {
		h.t.Fatalf("config %s: %v", strings.Join(args, " "), err)
	}
	return out
}

func (h *harness) load() *configfile.Config {
	h.t.Helper()
	c, err := configfile.Load(h.path)
	if err != nil {
		h.t.Fatal(err)
	}
	return c
}

func TestContextLifecycle(t *testing.T) {
	h := newHarness(t)

	if out := h.mustRun("set-context", "local", "--base-url", "http://localhost:3001", "--service", "svc-a", "--api-key-env", "KEY_LOCAL"); out != "Context \"local\" created.\n" {
		t.Errorf("set-context output = %q", out)
	}
	h.mustRun("set-context", "prod", "--api-key-command", "op read op://vault/item/api-key")

	if _, _, err := h.run("current-context"); err == nil {
		t.Error("current-context without current-context set: want error")
	}
	if _, _, err := h.run("use-context", "nope"); err == nil {
		t.Error("use-context nope: want error")
	}
	h.mustRun("use-context", "local")
	if out := h.mustRun("current-context"); out != "local\n" {
		t.Errorf("current-context = %q, want local", out)
	}

	// --current merges into the existing context, and switching the key
	// source clears the other one.
	if out := h.mustRun("set-context", "--current", "--service", "svc-b", "--api-key-command", "get-key"); out != "Context \"local\" modified.\n" {
		t.Errorf("set-context --current output = %q", out)
	}
	got := *h.load().Context("local")
	want := configfile.Context{Name: "local", BaseURL: "http://localhost:3001", Service: "svc-b", APIKeyCommand: "get-key"}
	if got != want {
		t.Errorf("context = %+v, want %+v", got, want)
	}

	out := h.mustRun("get-contexts")
	for _, s := range []string{"CURRENT", "*   ", "local", "svc-b", "command", "prod"} {
		if !strings.Contains(out, s) {
			t.Errorf("get-contexts output missing %q:\n%s", s, out)
		}
	}

	out = h.mustRun("view", "--minify")
	if !strings.Contains(out, "name: local") || strings.Contains(out, "prod") {
		t.Errorf("view --minify:\n%s", out)
	}
	out = h.mustRun("view", "-o", "json")
	if !strings.Contains(out, `"current-context": "local"`) {
		t.Errorf("view -o json:\n%s", out)
	}

	_, stderr, err := h.run("delete-context", "local")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "removed your active context") {
		t.Errorf("delete-context stderr = %q", stderr)
	}
	c := h.load()
	if c.CurrentContext != "" || c.Context("local") != nil || c.Context("prod") == nil {
		t.Errorf("after delete-context: %+v", c)
	}
	if _, _, err := h.run("delete-context", "local"); err == nil {
		t.Error("delete-context twice: want error")
	}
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
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want containing %q", err, tt.wantErr)
			}
			if len(h.load().Contexts) != 0 {
				t.Error("config was written despite the error")
			}
		})
	}
}

func TestCompleteContextNames(t *testing.T) {
	h := newHarness(t)
	h.mustRun("set-context", "b")
	h.mustRun("set-context", "a")
	got, _ := CompleteContextNames(h.f)(nil, nil, "")
	if strings.Join(got, ",") != "b,a" {
		t.Errorf("completion = %v, want [b a]", got)
	}
}
