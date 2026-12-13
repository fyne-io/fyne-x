package charts3d

import "image/color"

// defaultPalette is the palette used for the series when no color is set.
var defaultPalette = []color.Color{
	color.NRGBA{R: 0x35, G: 0x84, B: 0xe4, A: 0xff},
	color.NRGBA{R: 0xe0, G: 0x8a, B: 0x3c, A: 0xff},
	color.NRGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff},
	color.NRGBA{R: 0x8e, G: 0x6b, B: 0xbf, A: 0xff},
	color.NRGBA{R: 0xd9, G: 0x5a, B: 0x5a, A: 0xff},
	color.NRGBA{R: 0x4c, G: 0x9a, B: 0x5a, A: 0xff},
	color.NRGBA{R: 0xc9, G: 0xa2, B: 0x27, A: 0xff},
	color.NRGBA{R: 0xc9, G: 0x6f, B: 0x9a, A: 0xff},
}

// seriesColor returns the palette color at the given index.
func seriesColor(index int) color.Color {
	return defaultPalette[index%len(defaultPalette)]
}
