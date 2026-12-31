package charts

import (
	"image/color"
	"math/rand"
	"time"

	"fyne.io/fyne/v2/theme"
)

// Scheme is an ordered list of colors used for chart series and pie slices.
type Scheme []color.Color

// ColorAt returns the color at index, wrapping around the scheme. An empty
// scheme returns a transparent color, and a negative index counts from the end.
func (scheme Scheme) ColorAt(index int) color.Color {
	if len(scheme) == 0 {
		return color.Transparent
	}
	index %= len(scheme)
	if index < 0 {
		index += len(scheme)
	}
	return scheme[index]
}

// RandomScheme returns a scheme of random colors. It is mostly useful to test a
// chart, the categorical scheme is a better default.
func RandomScheme() Scheme {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))

	scheme := make(Scheme, 0, 360)
	for range 360 {
		col := color.NRGBA{
			R: uint8(random.Intn(255)),
			G: uint8(random.Intn(255)),
			B: uint8(random.Intn(255)),
			A: 255,
		}
		scheme = append(scheme, col)
	}
	return scheme
}

// AnalogousScheme returns colors with related hues around the given base color.
func AnalogousScheme(base color.Color) Scheme {
	if base == nil {
		base = theme.Color(theme.ColorNamePrimary)
	}
	scheme := make(Scheme, 0)
	r, g, b, _ := base.RGBA()
	h, c, l := HsluvFromRGB(float64(r&0xff)/255, float64(g&0xff)/255, float64(b&0xff)/255)
	offset := float64(10)
	for i := 0; i < 360; i += 30 {
		// change the luminance
		if i%2 == 0 {
			l = l + offset
		} else {
			l = l - offset
		}
		if l > 100 {
			l = 10
		}
		if l < 0 {
			l = 90
		}
		r, g, b := HsluvToRGB(h, c, l)
		scheme = append(scheme, color.NRGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255})
	}
	return scheme
}
