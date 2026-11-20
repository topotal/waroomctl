package resource

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
