package composer

import (
	"slices"
	"testing"
)

func TestPreferredClipboardMIMETypes(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "qt image first (Flameshot, Spectacle)",
			in:   []string{"application/x-qt-image", "image/png", "image/bmp", "image/jpeg"},
			want: []string{"image/png", "image/bmp", "image/jpeg"},
		},
		{
			name: "png not first among images",
			in:   []string{"image/jpeg", "image/png"},
			want: []string{"image/png", "image/jpeg"},
		},
		{
			name: "only qt image is kept as a fallback",
			in:   []string{"application/x-qt-image"},
			want: []string{"application/x-qt-image"},
		},
		{
			name: "non-image file stays untouched",
			in:   []string{"application/pdf"},
			want: []string{"application/pdf"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := preferredClipboardMIMETypes(test.in)
			if !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
