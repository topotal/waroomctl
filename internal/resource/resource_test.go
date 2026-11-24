package resource

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourcesHaveSingularAlias(t *testing.T) {
	for _, r := range All() {
		if assert.NotEmpty(t, r.Aliases, r.Name) {
			assert.Equal(t, strings.TrimSuffix(r.Name, "s"), r.Singular(), "first alias of %s must be its singular name", r.Name)
		}
	}
}

func TestResourcesHaveList(t *testing.T) {
	for _, r := range All() {
		assert.NotNil(t, r.List, r.Name)
	}
}

func TestLookup(t *testing.T) {
	for _, name := range []string{"actionitems", "actionitem", "ai"} {
		r, ok := Lookup(name)
		if assert.True(t, ok, name) {
			assert.Equal(t, "actionitems", r.Name)
		}
	}
	_, ok := Lookup("nope")
	assert.False(t, ok)
}

func TestItemName(t *testing.T) {
	item := Resource{Name: "labels", Aliases: []string{"label"}}
	singleton := Resource{Name: "architecturecontexts", Aliases: []string{"architecturecontext"}, Singleton: true}

	name, err := item.ItemName([]string{"x"})
	require.NoError(t, err)
	assert.Equal(t, "x", name)
	_, err = item.ItemName(nil)
	assert.EqualError(t, err, "NAME is required for labels")
	_, err = item.ItemName([]string{"x", "y"})
	assert.EqualError(t, err, "only one NAME is allowed, got 2")

	name, err = singleton.ItemName(nil)
	require.NoError(t, err)
	assert.Empty(t, name)
	_, err = singleton.ItemName([]string{"x"})
	assert.EqualError(t, err, "architecturecontexts takes no NAME: there is only one per scope")
}

func TestBlobLines(t *testing.T) {
	for in, want := range map[string]int{"": 0, "\n": 0, "a": 1, "a\n": 1, "a\n\n": 2, "a\nb": 2} {
		assert.Equal(t, want, blobLines(in), "%q", in)
	}
}

func TestBlobPreview(t *testing.T) {
	long := strings.Repeat("a", blobPreviewWidth+1)
	tests := map[string]string{
		"":                                    "",
		"\n  \n":                              "",
		"\n  \n\ta\tb\nc":                     "a b",
		strings.Repeat("a", blobPreviewWidth): strings.Repeat("a", blobPreviewWidth),
		long:                                  strings.Repeat("a", blobPreviewWidth-3) + "...",
		"あいうえお":                               "あいうえお",
	}
	for in, want := range tests {
		assert.Equal(t, want, blobPreview(in), "%q", in)
	}
}
