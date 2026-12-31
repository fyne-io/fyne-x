package charts

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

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
	if base == nil {
		base = theme.Color(theme.ColorNamePrimary)
	}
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

// niceTicks returns rounded ticks inside the min..max range.
func niceTicks(min, max float64, count int) []float64 {
	if count < 1 {
		count = 1
	}
	if max <= min {
		max = min + 1
	}

	raw := (max - min) / float64(count)
	lower := ticksWithStep(min, max, niceStepFloor(raw))
	upper := ticksWithStep(min, max, niceStep(raw))
	target := count + 1

	var ticks []float64
	switch {
	case len(lower) == 0:
		ticks = upper
	case len(upper) == 0:
		ticks = lower
	default:
		lowerDiff := len(lower) - target
		if lowerDiff < 0 {
			lowerDiff = -lowerDiff
		}
		upperDiff := len(upper) - target
		if upperDiff < 0 {
			upperDiff = -upperDiff
		}
		if upperDiff < lowerDiff || (upperDiff == lowerDiff && len(upper) < len(lower)) {
			ticks = upper
		} else {
			ticks = lower
		}
	}
	if len(ticks) < 2 {
		return []float64{min, max}
	}
	return ticks
}

// ticksWithStep returns the multiples of step inside min..max.
func ticksWithStep(min, max, step float64) []float64 {
	if step <= 0 {
		return nil
	}
	epsilon := step * 1e-9
	first := math.Ceil((min - epsilon) / step)
	last := math.Floor((max + epsilon) / step)
	if last < first {
		return nil
	}
	count := int(last-first) + 1
	if count > 64 {
		count = 64
	}
	ticks := make([]float64, 0, count)
	for i := range count {
		ticks = append(ticks, roundTo((first+float64(i))*step, step))
	}
	return ticks
}

// niceStep returns the smallest rounded step greater than or equal to raw.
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

// niceStepFloor returns the largest rounded step lower than or equal to raw.
func niceStepFloor(raw float64) float64 {
	if raw <= 0 {
		return 1
	}
	exp := math.Floor(math.Log10(raw))
	base := math.Pow(10, exp)
	norm := raw / base
	switch {
	case norm >= 5:
		return 5 * base
	case norm >= 2:
		return 2 * base
	default:
		return base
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

// formatNumber formats a value for a tooltip: short, with at most three decimals
// and no floating point noise.
func formatNumber(value float64) string {
	abs := math.Abs(value)
	var text string
	switch {
	case abs >= 1e9:
		return fmt.Sprintf("%.1fG", value/1e9)
	case abs >= 1e6:
		return fmt.Sprintf("%.1fM", value/1e6)
	case abs >= 1e4:
		return fmt.Sprintf("%.1fk", value/1e3)
	case abs >= 100:
		return fmt.Sprintf("%.0f", value)
	case abs >= 10:
		text = fmt.Sprintf("%.1f", value)
	case abs >= 1:
		text = fmt.Sprintf("%.2f", value)
	default:
		return strconv.FormatFloat(value, 'g', 3, 64)
	}
	return strings.TrimRight(strings.TrimRight(text, "0"), ".")
}

// yRange returns the vertical range of the series. The zero is included when
// origin is true, so the zero axis is always visible.
func yRange(series []Series, origin bool) (min, max float64) {
	min, max = math.Inf(1), math.Inf(-1)
	for _, s := range series {
		for _, sample := range s.Samples {
			min = math.Min(min, sample.Y)
			max = math.Max(max, sample.Y)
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

// xRange returns the horizontal range of the series.
func xRange(series []Series) (min, max float64) {
	min, max = math.Inf(1), math.Inf(-1)
	for _, s := range series {
		for _, sample := range s.Samples {
			min = math.Min(min, sample.X)
			max = math.Max(max, sample.X)
		}
	}
	if math.IsInf(min, 1) {
		return 0, 1
	}
	if max == min {
		max = min + 1
	}
	return min, max
}

// lineWidthFor returns the line width of a series, or the chart default.
func lineWidthFor(series Series, fallback float32) float32 {
	if series.LineWidth > 0 {
		return series.LineWidth
	}
	return fallback
}

// maxLineWidth returns the widest line width of the series, or the chart
// default, so the drawing padding fits every line.
func maxLineWidth(series []Series, fallback float32) float32 {
	width := fallback
	for _, s := range series {
		if s.LineWidth > width {
			width = s.LineWidth
		}
	}
	return width
}

// bounds returns the fixed range, normalised so min < max.
func (r *fixedRange) bounds() (min, max float64) {
	if r == nil {
		return 0, 1
	}
	min, max = r.min, r.max
	if max < min {
		min, max = max, min
	}
	if max == min {
		max = min + 1
	}
	return min, max
}

// fixedAxis returns a fixed range with the grid ticks that fit inside it.
func fixedAxis(r *fixedRange, count int) (min, max float64, ticks []float64) {
	min, max = r.bounds()
	return min, max, niceTicks(min, max, count)
}

// xAxis returns the displayed X range and the ticks of numeric X charts. The
// automatic range keeps the data bounds, so a series fills the plot area.
func (o *options) xAxis(series []Series, count int) (min, max float64, ticks []float64) {
	if o.fixedX != nil {
		return fixedAxis(o.fixedX, count)
	}
	min, max = xRange(series)
	return min, max, niceTicks(min, max, count)
}

// yAxis returns the displayed Y range and the ticks of the series. The zero is
// included when origin is true, unless a fixed range is set. The automatic
// range keeps the data bounds.
func (o *options) yAxis(series []Series, origin bool, count int) (min, max float64, ticks []float64) {
	if o.fixedY != nil {
		return fixedAxis(o.fixedY, count)
	}
	min, max = yRange(series, origin)
	return min, max, niceTicks(min, max, count)
}

// format formats a Y value with the Y format function, or with the default
// format.
func (o *options) format(value float64) string {
	if o.yFormat != nil {
		return o.yFormat(value)
	}
	return formatValue(value)
}

// formatX formats an X value with the X format function, or with the default
// format.
func (o *options) formatX(value float64) string {
	if o.xFormat != nil {
		return o.xFormat(value)
	}
	return formatValue(value)
}
