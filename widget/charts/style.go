package charts

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// palette holds the colors used to draw a chart. They are read from the current
// theme so the charts follow the light and dark variants and the accent color.
type palette struct {
	background color.Color
	foreground color.Color
	muted      color.Color
	grid       color.Color
	axis       color.Color
	series     Scheme
}

// newPalette builds the chart palette from a theme and a variant.
func newPalette(th fyne.Theme, variant fyne.ThemeVariant) palette {
	primary := th.Color(theme.ColorNamePrimary, variant)
	return palette{
		background: th.Color(theme.ColorNameBackground, variant),
		foreground: th.Color(theme.ColorNameForeground, variant),
		muted:      th.Color(theme.ColorNamePlaceHolder, variant),
		grid:       withAlpha(th.Color(theme.ColorNameForeground, variant), 0x16),
		axis:       withAlpha(th.Color(theme.ColorNameForeground, variant), 0xa0),
		series:     CategoricalScheme(primary),
	}
}

// curatedSeries is the palette used after the primary color. The colors are
// muted on purpose, a chart should not glow.
var curatedSeries = []color.NRGBA{
	{R: 0xe0, G: 0x8a, B: 0x3c, A: 0xff}, // orange
	{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff}, // teal
	{R: 0x8e, G: 0x6b, B: 0xbf, A: 0xff}, // purple
	{R: 0xd9, G: 0x5a, B: 0x5a, A: 0xff}, // red
	{R: 0x4c, G: 0x9a, B: 0x5a, A: 0xff}, // green
	{R: 0xc9, G: 0xa2, B: 0x27, A: 0xff}, // yellow
	{R: 0xc9, G: 0x6f, B: 0x9a, A: 0xff}, // pink
	{R: 0x9a, G: 0x6e, B: 0x4f, A: 0xff}, // brown
}

// CategoricalScheme returns colors that are easy to tell apart, built around the
// given base color. The first color is the base color itself, the next ones are
// picked in the curated palette when their hue is far enough.
func CategoricalScheme(base color.Color) Scheme {
	scheme := Scheme{base}
	baseHue, _ := hueChroma(base)

	for _, candidate := range curatedSeries {
		hue, chroma := hueChroma(candidate)
		if chroma < 15 || hueDistance(hue, baseHue) < 25 {
			continue
		}

		close := false
		for _, other := range scheme {
			otherHue, _ := hueChroma(other)
			if hueDistance(hue, otherHue) < 35 {
				close = true
				break
			}
		}
		if close {
			continue
		}
		scheme = append(scheme, candidate)
	}
	return scheme
}

// hueChroma returns the hue and the chroma of a color in the HSLuv space.
func hueChroma(c color.Color) (hue, chroma float64) {
	r, g, b, _ := c.RGBA()
	hue, chroma, _ = HsluvFromRGB(float64(r>>8)/255, float64(g>>8)/255, float64(b>>8)/255)
	return hue, chroma
}

// hueDistance returns the smallest distance between two hues, in degrees.
func hueDistance(a, b float64) float64 {
	distance := math.Abs(a - b)
	if distance > 180 {
		distance = 360 - distance
	}
	return distance
}

// withAlpha returns the color with the given alpha channel.
func withAlpha(c color.Color, alpha uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: alpha}
}

// niceTicks returns rounded values between min and max, at most count intervals.
func niceTicks(min, max float64, count int) []float64 {
	if count < 1 {
		count = 1
	}
	if max <= min {
		max = min + 1
	}

	step := niceStep((max - min) / float64(count))
	start := math.Floor(min/step) * step
	end := math.Ceil(max/step) * step

	ticks := []float64{}
	for value := start; value <= end+step/2; value += step {
		ticks = append(ticks, roundTo(value, step))
	}
	return ticks
}

// niceStep returns a rounded step, close to the given raw step.
func niceStep(raw float64) float64 {
	if raw <= 0 {
		return 1
	}
	exp := math.Floor(math.Log10(raw))
	base := math.Pow(10, exp)
	norm := raw / base
	switch {
	case norm <= 1:
		return base
	case norm <= 2:
		return 2 * base
	case norm <= 5:
		return 5 * base
	default:
		return 10 * base
	}
}

// roundTo removes the floating point noise of the computed values, so a tick is
// 0.3 and not 0.30000000000000004.
func roundTo(value, step float64) float64 {
	decimals := math.Max(0, -math.Floor(math.Log10(step)))
	factor := math.Pow(10, decimals)
	return math.Round(value*factor) / factor
}

// formatValue formats a value for the axis labels.
func formatValue(value float64) string {
	abs := math.Abs(value)
	switch {
	case abs >= 1e9:
		return fmt.Sprintf("%.1fG", value/1e9)
	case abs >= 1e6:
		return fmt.Sprintf("%.1fM", value/1e6)
	case abs >= 1e4:
		return fmt.Sprintf("%.1fk", value/1e3)
	case abs >= 1:
		return strconv.FormatFloat(value, 'f', -1, 64)
	default:
		return strconv.FormatFloat(value, 'g', 2, 64)
	}
}

// dataRange returns the minimum and the maximum of all the data lines. The zero
// is included when origin is true, so the zero axis is always visible.
func dataRange(data [][]float32, origin bool) (min, max float64) {
	min, max = math.Inf(1), math.Inf(-1)
	for _, line := range data {
		for _, value := range line {
			v := float64(value)
			min = math.Min(min, v)
			max = math.Max(max, v)
		}
	}
	if math.IsInf(min, 1) {
		return 0, 1
	}
	if origin {
		min = math.Min(min, 0)
		max = math.Max(max, 0)
	}
	if max == min {
		max = min + 1
	}
	return min, max
}

// decimate reduces a data line to at most two values per column, keeping the
// minimum and the maximum of each column. This keeps the shape of the line,
// including the spikes, while drawing much less points.
func decimate(data []float32, columns int) []float32 {
	if columns < 1 || len(data) <= columns*2 {
		return data
	}

	out := make([]float32, 0, columns*2)
	step := float64(len(data)) / float64(columns)
	for column := 0; column < columns; column++ {
		from := int(float64(column) * step)
		to := int(float64(column+1) * step)
		if to > len(data) {
			to = len(data)
		}
		if from >= to {
			continue
		}
		min, max := data[from], data[from]
		for _, value := range data[from:to] {
			if value < min {
				min = value
			}
			if value > max {
				max = value
			}
		}
		out = append(out, min, max)
	}
	return out
}

// axisRange returns the range to display and the ticks to draw. The range is
// rounded to the ticks, so the grid lines are always inside the plot area.
func axisRange(data [][]float32, origin bool, count int) (min, max float64, ticks []float64) {
	min, max = dataRange(data, origin)
	ticks = niceTicks(min, max, count)
	if len(ticks) > 1 {
		min, max = ticks[0], ticks[len(ticks)-1]
	}
	return min, max, ticks
}
