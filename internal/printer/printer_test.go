package printer

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintDescription(t *testing.T) {
	tests := []struct {
		name string
		d    Description
		want string
	}{
		{
			name: "fields and block",
			d: Description{
				{Name: "UUID", Value: "00000000-0000-0000-0000-000000000010"},
				{Name: "Title", Value: ""},
				{Name: "Blob", Value: "# Summary\n\n## Timeline\n", Block: true},
			},
			want: "UUID:   00000000-0000-0000-0000-000000000010\n" +
				"Title:  <none>\n" +
				"\n" +
				"Blob:\n" +
				"-----\n" +
				"# Summary\n\n## Timeline\n",
		},
		{
			name: "block only, without a trailing newline",
			d:    Description{{Name: "Blob", Value: "# Summary", Block: true}},
			want: "Blob:\n-----\n# Summary\n",
		},
		{
			name: "empty block",
			d:    Description{{Name: "Blob", Value: "", Block: true}},
			want: "Blob:\n-----\n<none>\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, PrintDescription(&buf, tt.d))
			assert.Equal(t, tt.want, buf.String())
		})
	}
}

func TestPrintDescriptions(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintDescriptions(&buf, []Description{
		{{Name: "Title", Value: "First"}},
		{{Name: "Title", Value: "Second"}},
	}))
	assert.Equal(t, "Title:  First\n\n\nTitle:  Second\n", buf.String())
}
