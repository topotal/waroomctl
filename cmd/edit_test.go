package cmd

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/topotal/waroomctl/internal/clientutil"
)

// useEditor makes `edit` run script (a sh script that gets the file as $1) as
// the editor.
func useEditor(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("editor scripts need sh")
	}
	path := filepath.Join(t.TempDir(), "editor.sh")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700))
	getenv := factory.Getenv
	factory.Getenv = func(key string) string {
		if key == clientutil.EnvEditor {
			return path
		}
		return getenv(key)
	}
}

// fakeLabelAPI serves one label and records the PATCH bodies it gets. When
// reject is set, the first PATCH fails with 422.
func fakeLabelAPI(t *testing.T, reject bool) *[]string {
	t.Helper()
	var patches []string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			assert.Equal(t, "/api/v0/services/example-service/labels", r.URL.Path)
			io.WriteString(w, `{"labels": [{"uuid": "`+testLabelUUID+`", "name": "example-label", "color": "ff0000", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z"}], "response_metadata": {"current_page": 1, "next_page": null, "prev_page": null, "total_pages": 1, "total_count": 1}}`)
		case http.MethodPatch:
			assert.Equal(t, "/api/v0/services/example-service/labels/"+testLabelUUID, r.URL.Path)
			b, _ := io.ReadAll(r.Body)
			patches = append(patches, string(b))
			if reject && len(patches) == 1 {
				w.WriteHeader(http.StatusUnprocessableEntity)
				io.WriteString(w, `{"error": "Name has already been taken"}`)
				return
			}
			io.WriteString(w, `{"label": {"uuid": "`+testLabelUUID+`", "name": "renamed", "color": "ff0000", "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-02T00:00:00Z"}}`)
		default:
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		}
	}, "")
	return &patches
}

func runEdit(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := newEditCmd()
	cmd.SetArgs(args)
	cmd.SetIn(bytes.NewReader(nil))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestEditCmd(t *testing.T) {
	patches := fakeLabelAPI(t, false)
	useEditor(t, `
grep -q '^name: example-label$' "$1" || exit 1
grep -q '^color: ff0000$' "$1" || exit 1
printf 'name: renamed\ncolor: ff0000\n' > "$1"
`)

	out, _, err := runEdit(t, "label", testLabelUUID, "-s", "example-service")
	require.NoError(t, err)
	assert.Equal(t, `label "`+testLabelUUID+`" edited`+"\n", out)
	require.Len(t, *patches, 1)
	assert.JSONEq(t, `{"label": {"name": "renamed"}}`, (*patches)[0])
}

func TestEditCmdCancelled(t *testing.T) {
	for name, script := range map[string]string{
		"unchanged":  `true`,
		"comments":   `printf '# a comment\nname: example-label\ncolor: ff0000\n' > "$1"`,
		"empty":      `: > "$1"`,
		"same value": `printf 'name: example-label\ncolor: "#ff0000"\n' > "$1"`,
	} {
		t.Run(name, func(t *testing.T) {
			patches := fakeLabelAPI(t, false)
			useEditor(t, script)

			out, errOut, err := runEdit(t, "label", testLabelUUID, "-s", "example-service")
			require.NoError(t, err)
			assert.Empty(t, out)
			assert.Equal(t, "Edit cancelled, no changes made.\n", errOut)
			assert.Empty(t, *patches)
		})
	}
}

// The editor reopens with the API error at the top; the second save succeeds.
func TestEditCmdRetry(t *testing.T) {
	patches := fakeLabelAPI(t, true)
	count := filepath.Join(t.TempDir(), "count")
	useEditor(t, `
echo x >> "`+count+`"
if [ "$(wc -l < "`+count+`")" -eq 1 ]; then
  printf 'name: taken\ncolor: ff0000\n' > "$1"
  exit 0
fi
grep -q '^# error: .*Name has already been taken' "$1" || exit 1
grep -q '^name: taken$' "$1" || exit 1
printf 'name: renamed\ncolor: ff0000\n' > "$1"
`)

	out, _, err := runEdit(t, "label", testLabelUUID, "-s", "example-service")
	require.NoError(t, err)
	assert.Equal(t, `label "`+testLabelUUID+`" edited`+"\n", out)
	require.Len(t, *patches, 2)
	assert.JSONEq(t, `{"label": {"name": "taken"}}`, (*patches)[0])
	assert.JSONEq(t, `{"label": {"name": "renamed"}}`, (*patches)[1])
}

// Saving unchanged after an error gives up and keeps a copy of the changes.
func TestEditCmdGiveUp(t *testing.T) {
	patches := fakeLabelAPI(t, false)
	count := filepath.Join(t.TempDir(), "count")
	useEditor(t, `
echo x >> "`+count+`"
if [ "$(wc -l < "`+count+`")" -eq 1 ]; then
  printf 'name: renamed\ncolor: nope\n' > "$1"
fi
`)

	_, _, err := runEdit(t, "label", testLabelUUID, "-s", "example-service")
	require.Error(t, err)
	assert.ErrorContains(t, err, "no valid changes were saved")
	assert.ErrorContains(t, err, `invalid color "nope"`)
	assert.Empty(t, *patches)

	// The error names the kept copy: "... is in <path>): ...".
	msg := err.Error()
	_, rest, _ := strings.Cut(msg, "is in ")
	path, _, _ := strings.Cut(rest, "):")
	t.Cleanup(func() { os.Remove(path) })
	b, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Contains(t, string(b), "color: nope")
}

// fakePostmortemDefaultTemplateAPI serves the default postmortem template and
// records the PATCH bodies it gets.
func fakePostmortemDefaultTemplateAPI(t *testing.T) *[]string {
	t.Helper()
	var patches []string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		assert.Equal(t, "/api/v0/postmortem_template", r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			io.WriteString(w, `{"blob": "# Summary\n"}`)
		case http.MethodPatch:
			b, _ := io.ReadAll(r.Body)
			patches = append(patches, string(b))
			io.WriteString(w, `{"blob": "# Summary\n\n## Impact\n"}`)
		default:
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		}
	}, "")
	return &patches
}

// A singleton takes no NAME.
func TestEditCmdPostmortemDefaultTemplate(t *testing.T) {
	patches := fakePostmortemDefaultTemplateAPI(t)
	useEditor(t, `
grep -q 'Summary' "$1" || exit 1
printf 'blob: |\n  # Summary\n\n  ## Impact\n' > "$1"
`)

	out, _, err := runEdit(t, "postmortemdefaulttemplate")
	require.NoError(t, err)
	assert.Equal(t, "postmortemdefaulttemplate edited\n", out)
	require.Len(t, *patches, 1)
	assert.JSONEq(t, `{"blob": "# Summary\n\n## Impact\n"}`, (*patches)[0])
}

func TestEditCmdPostmortemDefaultTemplateRejectsName(t *testing.T) {
	patches := fakePostmortemDefaultTemplateAPI(t)

	_, _, err := runEdit(t, "postmortemdefaulttemplate", "x")
	assert.ErrorContains(t, err, "postmortemdefaulttemplates takes no NAME")
	assert.Empty(t, *patches)
}
func TestEditCmdUnsupportedResource(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"users", "x"}, `editing users is not supported`},
		{[]string{"nope", "x"}, `unknown resource "nope"`},
		{[]string{"label"}, `NAME is required for labels`},
		{[]string{"incidentdocumenttemplate", "x", "-s", "example-service"}, `incidentdocumenttemplates takes no NAME`},
	}
	for _, tt := range tests {
		t.Run(tt.args[0], func(t *testing.T) {
			_, _, err := runEdit(t, tt.args...)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestEditResourceNames(t *testing.T) {
	got := editResourceNames()
	assert.Contains(t, got, "label")
	assert.NotContains(t, got, "user")
}

func TestStripHeader(t *testing.T) {
	assert.Equal(t, "name: x\n# kept\n", string(stripHeader(append(editHeader("label", assert.AnError), "name: x\n# kept\n"...))))
	assert.Empty(t, stripHeader([]byte("# only a comment")))
}

// TestEditCmdIncidentDescriptionTemplate checks that an organization-wide
// singleton is edited without NAME, prints the updated object with -o json, and
// rejects a NAME.
func TestEditCmdIncidentDescriptionTemplate(t *testing.T) {
	var patches []string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/incident_description_template", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			io.WriteString(w, `{"blob": "## Summary\n"}`)
		case http.MethodPatch:
			b, _ := io.ReadAll(r.Body)
			patches = append(patches, string(b))
			io.WriteString(w, `{"blob": "## Summary\n\n## Impact\n"}`)
		default:
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		}
	}, "")
	useEditor(t, `
grep -q '## Summary' "$1" || exit 1
printf 'blob: |\n  ## Summary\n\n  ## Impact\n' > "$1"
`)

	out, _, err := runEdit(t, "incidentdescriptiontemplate")
	require.NoError(t, err)
	assert.Equal(t, "incidentdescriptiontemplate edited\n", out)
	require.Len(t, patches, 1)
	assert.JSONEq(t, `{"incident_description_template": {"blob": "## Summary\n\n## Impact\n"}}`, patches[0])

	origOutput := globals.output
	globals.output = "json"
	t.Cleanup(func() { globals.output = origOutput })
	out, _, err = runEdit(t, "incidentdescriptiontemplate")
	require.NoError(t, err)
	assert.JSONEq(t, `{"blob": "## Summary\n\n## Impact\n"}`, out)

	_, _, err = runEdit(t, "incidentdescriptiontemplate", "x")
	assert.ErrorContains(t, err, "incidentdescriptiontemplates takes no NAME")
	assert.Len(t, patches, 2)
}

// TestEditCmdIncidentDocumentTemplate checks that a service-scoped singleton is
// edited without NAME, identified by -s alone.
func TestEditCmdIncidentDocumentTemplate(t *testing.T) {
	const path = "/api/v0/services/example-service/incident_document_template"
	var patches []string
	useFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, path, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			io.WriteString(w, `{"blob": "# Example template\n"}`)
		case http.MethodPatch:
			b, _ := io.ReadAll(r.Body)
			patches = append(patches, string(b))
			io.WriteString(w, `{"blob": "# Edited template\n"}`)
		default:
			assert.Fail(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
		}
	}, "")
	useEditor(t, `
grep -q '^blob: |$' "$1" || exit 1
printf 'blob: |\n  # Edited template\n' > "$1"
`)

	out, _, err := runEdit(t, "incidentdocumenttemplate", "-s", "example-service")
	require.NoError(t, err)
	assert.Equal(t, "incidentdocumenttemplate edited\n", out)
	require.Len(t, patches, 1)
	assert.JSONEq(t, `{"incident_document_template": {"blob": "# Edited template\n"}}`, patches[0])
}
