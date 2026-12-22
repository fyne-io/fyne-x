//go:build linux || freebsd || openbsd || netbsd

package theme

import (
	"image/color"
	"testing"
)

func TestAccentFromValue(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  *color.RGBA
	}{
		{
			name:  "three components",
			value: []any{1.0, 0.0, 0.0},
			want:  &color.RGBA{R: 0xff, A: 0xff},
		},
		{
			name:  "four components",
			value: []any{0.0, 1.0, 0.0, 0.5},
			want:  &color.RGBA{G: 0xff, A: 0x80},
		},
		{
			name:  "float64 slice",
			value: []float64{0.0, 0.0, 1.0},
			want:  &color.RGBA{B: 0xff, A: 0xff},
		},
		{
			name:  "out of range values",
			value: []any{-1.0, 2.0, 0.5},
			want:  &color.RGBA{G: 0xff, B: 0x80, A: 0xff},
		},
		{
			name:  "unknown type",
			value: "red",
		},
		{
			name:  "not enough components",
			value: []any{0.0, 1.0},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := accentFromValue(test.value)
			if test.want == nil {
				if got != nil {
					t.Errorf("got %v, want nil", got)
				}
				return
			}
			if got == nil || *got != *test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
