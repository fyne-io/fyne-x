package charts

import (
	"image"
	"image/color"
	"math"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

const (
	dashOn  = 6
	dashOff = 4
	// barOverlap is the overlap, in logical pixels, between stacked bar
	// segments. Fyne rounds a rectangle position and size separately, so up to
	// 1.5 pixels can be lost at a shared edge; 3 pixels keep at least one pixel
	// of real overlap and hide anti-aliased seams.
	barOverlap = 3
	// histogramBarGap is the visible gap, in logical pixels, between the bins
	// of a histogram. It is rounded to a whole number of screen pixels and the
	// bin edges are snapped to the pixel grid, so every gap has the same width.
	histogramBarGap = 1
)

var _ fyne.WidgetRenderer = (*cartesianRenderer)(nil)
var _ Pointable = (*cartesianRenderer)(nil)
var _ Overlayable = (*cartesianRenderer)(nil)
var _ Rasterizer = (*cartesianRenderer)(nil)

// barRecord stores the geometry of one drawn bar segment.
type barRecord struct {
	info       DataInfo
	pos        fyne.Position
	size       fyne.Size
	horizontal bool
}

// distanceTo returns the distance from the pointer to the bar value extent,
// when the pointer is in the channel of the bar.
func (b barRecord) distanceTo(pointer fyne.Position) (float32, bool) {
	if b.horizontal {
		if pointer.Y < b.pos.Y-1 || pointer.Y > b.pos.Y+b.size.Height+1 {
			return 0, false
		}
		x0, x1 := b.pos.X, b.pos.X+b.size.Width
		switch {
		case pointer.X < x0:
			return x0 - pointer.X, true
		case pointer.X > x1:
			return pointer.X - x1, true
		default:
			return 0, true
		}
	}
	if pointer.X < b.pos.X-1 || pointer.X > b.pos.X+b.size.Width+1 {
		return 0, false
	}
	y0, y1 := b.pos.Y, b.pos.Y+b.size.Height
	switch {
	case pointer.Y < y0:
		return y0 - pointer.Y, true
	case pointer.Y > y1:
		return pointer.Y - y1, true
	default:
		return 0, true
	}
}

// barSeriesRef is a series drawn with bars and its ordinal among the bar
// series of the chart.
type barSeriesRef struct {
	index     int
	effective int
	series    Series
	ordinal   int
}

// plotMap converts data values to positions in one plot area. It handles the
// numeric X axis of line, scatter and histogram charts, the category axis of
// bar charts, and the transposed value axis of horizontal bar charts.
type plotMap struct {
	kind       Type
	horizontal bool
	plotPos    fyne.Position
	plotSize   fyne.Size
	xMin, xMax float64
	yMin, yMax float64

	categories    []float64
	categoryIndex map[float64]int
	innerPad      float32
}

// categoryAxisBounds returns the start and length of the category or numeric X
// axis in screen space.
func (m plotMap) categoryAxisBounds() (float32, float32) {
	if m.horizontal {
		length := m.plotSize.Height
		if length < 1 {
			length = 1
		}
		return m.plotPos.Y, length
	}
	length := m.plotSize.Width
	if length < 1 {
		length = 1
	}
	return m.plotPos.X, length
}

// valueScreen maps a value to its screen coordinate along the value axis: Y
// when the value axis is vertical, X when it is horizontal.
func (m plotMap) valueScreen(value float64) float32 {
	span := m.yMax - m.yMin
	if span == 0 {
		span = 1
	}
	if m.horizontal {
		width := m.plotSize.Width
		if width < 1 {
			width = 1
		}
		return m.plotPos.X + width*float32((value-m.yMin)/span)
	}
	height := m.plotSize.Height
	if height < 1 {
		height = 1
	}
	return m.plotPos.Y + height*float32((m.yMax-value)/span)
}

// categoryScreen maps a category or numeric X value to its screen coordinate
// along the category axis: X when the category axis is horizontal, Y when it is
// vertical.
func (m plotMap) categoryScreen(value float64) float32 {
	if m.kind != Bar {
		span := m.xMax - m.xMin
		if span == 0 {
			span = 1
		}
		if m.horizontal {
			height := m.plotSize.Height
			if height < 1 {
				height = 1
			}
			return m.plotPos.Y + height*float32((value-m.xMin)/span)
		}
		width := m.plotSize.Width
		if width < 1 {
			width = 1
		}
		return m.plotPos.X + width*float32((value-m.xMin)/span)
	}

	n := len(m.categories)
	start, length := m.categoryAxisBounds()
	if n == 0 {
		return start
	}
	innerPad := m.innerPad
	slot := (length - 2*innerPad) / float32(n)
	if slot < 0 {
		slot = 0
	}
	center := func(index int) float32 {
		return start + innerPad + (float32(index)+0.5)*slot
	}
	if index, ok := m.categoryIndex[value]; ok {
		return center(index)
	}
	if value <= m.categories[0] {
		return center(0)
	}
	last := n - 1
	if value >= m.categories[last] {
		return center(last)
	}
	for i := range last {
		if value < m.categories[i] || value > m.categories[i+1] {
			continue
		}
		span := m.categories[i+1] - m.categories[i]
		if span == 0 {
			return center(i)
		}
		fraction := float32((value - m.categories[i]) / span)
		return center(i) + fraction*(center(i+1)-center(i))
	}
	return center(last)
}

// samplePoint maps a sample to its position in the plot area.
func (m plotMap) samplePoint(sample Sample) fyne.Position {
	if m.horizontal {
		return fyne.NewPos(m.valueScreen(sample.Y), m.categoryScreen(sample.X))
	}
	return fyne.NewPos(m.categoryScreen(sample.X), m.valueScreen(sample.Y))
}

// cartesianRenderer draws line, bar, scatter and histogram charts on a common
// set of axes. Bars are canvas rectangles, so their corners are rounded and
// their color follows the theme. Lines and points are painted on a single
// raster above the bars.
type cartesianRenderer struct {
	chart   *Chart
	image   *canvas.Raster
	chrome  *chartChrome
	barsBox *fyne.Container
	bars    []*canvas.Rectangle
	records []barRecord
	overlay *fyne.Container
	cache   rasterCache
	size    fyne.Size
	pad     float32
}

func newCartesianRenderer(p *Chart) *cartesianRenderer {
	r := &cartesianRenderer{
		chart:   p,
		barsBox: container.NewWithoutLayout(),
		overlay: container.NewWithoutLayout(),
	}
	r.image = canvas.NewRaster(r.raster)
	r.chrome = newChrome()
	return r
}

func (r *cartesianRenderer) Destroy() {}

func (r *cartesianRenderer) Image() *canvas.Raster {
	return r.image
}

func (r *cartesianRenderer) Overlay() *fyne.Container {
	return r.overlay
}

func (r *cartesianRenderer) MinSize() fyne.Size {
	return r.chart.options.minSize
}

func (r *cartesianRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.barsBox, r.image, r.chrome.box, r.overlay}
}

func (r *cartesianRenderer) palette() palette {
	theme := r.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}

func (r *cartesianRenderer) scheme(pal palette) Scheme {
	if r.chart.options.scheme != nil {
		return r.chart.options.scheme
	}
	return pal.series
}

// seriesOffset returns the index offset of the explicit series of the chart.
// A histogram with bins keeps index 0 for its bins.
func (r *cartesianRenderer) seriesOffset() int {
	if r.chart.kind == Histogram && len(r.chart.bins) > 0 {
		return 1
	}
	return 0
}

// resolveMark returns the effective mark of a series.
func (r *cartesianRenderer) resolveMark(series Series) Mark {
	if series.Mark != MarkAuto {
		return series.Mark
	}
	return defaultMark(r.chart.kind)
}

// colorForSeries returns the color of a series by its effective index.
func (r *cartesianRenderer) colorForSeries(index int, pal palette) color.Color {
	scheme := r.scheme(pal)
	col := scheme.ColorAt(index)
	if r.chart.kind == Histogram && len(r.chart.bins) > 0 {
		if index > 0 && index-1 < len(r.chart.series) {
			if override := r.chart.series[index-1].Color; override != nil {
				col = override
			}
		}
	} else if index >= 0 && index < len(r.chart.series) {
		if override := r.chart.series[index].Color; override != nil {
			col = override
		}
	}
	if index == 0 && r.chart.options.lineColor != nil {
		col = r.chart.options.lineColor
	}
	return col
}

// hoverColor returns the color of a series.
func (r *cartesianRenderer) hoverColor(series int) color.Color {
	return r.colorForSeries(series, r.palette())
}

// stackedSeries returns the explicit series with the cumulative values of the
// stacked bar marks, so the value range of a stacked chart fits the whole
// stack. Other marks are left untouched.
func (r *cartesianRenderer) stackedSeries(series []Series) []Series {
	if !r.chart.options.stacked {
		return series
	}
	positive := map[float64]float64{}
	negative := map[float64]float64{}
	out := make([]Series, len(series))
	for i, s := range series {
		out[i] = s
		if r.resolveMark(s) != MarkBar {
			continue
		}
		samples := make([]Sample, len(s.Samples))
		for j, sample := range s.Samples {
			var value float64
			if sample.Y >= 0 {
				base := positive[sample.X]
				value = base + sample.Y
				positive[sample.X] = value
			} else {
				base := negative[sample.X]
				value = base + sample.Y
				negative[sample.X] = value
			}
			samples[j] = Sample{X: sample.X, Y: value}
		}
		out[i].Samples = samples
	}
	return out
}

// valueSeries returns the explicit series plus, for a histogram, a synthetic
// series for the bin counts, with stacked bars accumulated for the range.
func (r *cartesianRenderer) valueSeries() []Series {
	series := r.stackedSeries(r.chart.series)
	if r.chart.kind != Histogram || len(r.chart.bins) == 0 {
		return series
	}
	samples := make([]Sample, len(r.chart.bins))
	for i, bin := range r.chart.bins {
		samples[i] = Sample{X: float64(i), Y: bin.count}
	}
	out := make([]Series, 0, len(series)+1)
	out = append(out, Series{Samples: samples})
	out = append(out, series...)
	return out
}

// valueAxis returns the displayed value range and ticks.
func (r *cartesianRenderer) valueAxis() (min, max float64, ticks []float64) {
	origin := r.chart.kind != Scatter
	return r.chart.options.yAxis(r.valueSeries(), origin, 4)
}

// categories returns the sorted unique X values of the explicit series, for a
// categorical bar chart.
func (r *cartesianRenderer) categories() []float64 {
	seen := map[float64]bool{}
	categories := []float64{}
	for _, series := range r.chart.series {
		for _, sample := range series.Samples {
			if seen[sample.X] {
				continue
			}
			seen[sample.X] = true
			categories = append(categories, sample.X)
		}
	}
	sort.Float64s(categories)
	return categories
}

// histogramXRange returns the numeric X range of a histogram, from its bin
// edges and its explicit series.
func (r *cartesianRenderer) histogramXRange() (min, max float64) {
	if r.chart.options.fixedX != nil {
		return r.chart.options.fixedX.bounds()
	}
	min, max = math.Inf(1), math.Inf(-1)
	for _, bin := range r.chart.bins {
		min = math.Min(min, bin.from)
		max = math.Max(max, bin.to)
	}
	for _, series := range r.chart.series {
		for _, sample := range series.Samples {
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

// numericXAxis returns the numeric X range and ticks of a line, scatter or
// histogram chart.
func (r *cartesianRenderer) numericXAxis() (min, max float64, ticks []float64) {
	if r.chart.kind == Histogram {
		min, max = r.histogramXRange()
		return min, max, nil
	}
	return r.chart.options.xAxis(r.chart.series, 4)
}

// categoryLabels returns the labels of the categories (bar chart) or bins
// (histogram chart).
func (r *cartesianRenderer) categoryLabels() []string {
	switch r.chart.kind {
	case Bar:
		categories := r.categories()
		labels := make([]string, len(categories))
		for i, category := range categories {
			if i < len(r.chart.options.categories) {
				labels[i] = r.chart.options.categories[i]
			} else {
				labels[i] = r.chart.options.formatX(category)
			}
		}
		return labels
	case Histogram:
		labels := make([]string, len(r.chart.bins))
		for i, bin := range r.chart.bins {
			if i < len(r.chart.options.categories) {
				labels[i] = r.chart.options.categories[i]
			} else {
				labels[i] = r.chart.options.formatX(bin.from)
			}
		}
		return labels
	}
	return nil
}

// categoryAnchor returns the callback that gives the anchor of a category
// label on the edge of the plot. For a vertical category axis it is the center
// of the slot on the bottom edge; for a horizontal category axis it is the
// center of the slot on the left edge.
func (r *cartesianRenderer) categoryAnchor(horizontal bool, categories []float64, xMin, xMax float64) func(int, fyne.Position, fyne.Size) fyne.Position {
	if r.chart.kind == Bar {
		return func(index int, pos fyne.Position, size fyne.Size) fyne.Position {
			n := len(categories)
			innerPad := float32(8)
			if n == 0 {
				if horizontal {
					return fyne.NewPos(pos.X, pos.Y)
				}
				return fyne.NewPos(pos.X, pos.Y+size.Height)
			}
			if horizontal {
				slot := (size.Height - 2*innerPad) / float32(n)
				y := pos.Y + innerPad + (float32(index)+0.5)*slot
				return fyne.NewPos(pos.X, y)
			}
			slot := (size.Width - 2*innerPad) / float32(n)
			x := pos.X + innerPad + (float32(index)+0.5)*slot
			return fyne.NewPos(x, pos.Y+size.Height)
		}
	}
	span := xMax - xMin
	if span == 0 {
		span = 1
	}
	return func(index int, pos fyne.Position, size fyne.Size) fyne.Position {
		if index < 0 || index >= len(r.chart.bins) {
			return pos
		}
		bin := r.chart.bins[index]
		center := (bin.from + bin.to) / 2
		if horizontal {
			y := pos.Y + size.Height*float32((center-xMin)/span)
			return fyne.NewPos(pos.X, y)
		}
		x := pos.X + size.Width*float32((center-xMin)/span)
		return fyne.NewPos(x, pos.Y+size.Height)
	}
}

// rasterPad returns the padding kept around the raster, so thick lines and
// points at the edge of the plot are not clipped. The raster is drawn over a
// slightly larger area than the plot and moved by the same padding, so the
// samples stay aligned with the axes and the bars.
func (r *cartesianRenderer) rasterPad() float32 {
	pad := float32(0)
	hasRaster := false
	for _, series := range r.chart.series {
		switch r.resolveMark(series) {
		case MarkLine:
			hasRaster = true
			if width := lineWidthFor(series, r.chart.options.lineWidth) / 2; width > pad {
				pad = width
			}
		case MarkScatter:
			hasRaster = true
			if r.chart.options.pointRadius > pad {
				pad = r.chart.options.pointRadius
			}
		}
	}
	if !hasRaster {
		return 0
	}
	if pad < 0 {
		pad = 0
	}
	return pad + 1
}

// mapFor builds the coordinate mapping for a plot area.
func (r *cartesianRenderer) mapFor(pos fyne.Position, plotSize fyne.Size) plotMap {
	kind := r.chart.kind
	minY, maxY, _ := r.valueAxis()
	mp := plotMap{
		kind:       kind,
		horizontal: (kind == Bar || kind == Histogram) && r.chart.options.horizontal,
		plotPos:    pos,
		plotSize:   plotSize,
		yMin:       minY,
		yMax:       maxY,
	}
	switch kind {
	case Line, Scatter:
		mp.xMin, mp.xMax, _ = r.numericXAxis()
	case Histogram:
		mp.xMin, mp.xMax = r.histogramXRange()
	case Bar:
		mp.categories = r.categories()
		mp.categoryIndex = make(map[float64]int, len(mp.categories))
		for i, category := range mp.categories {
			mp.categoryIndex[category] = i
		}
		mp.innerPad = 8
	}
	return mp
}

// Layout lays out the chart.
func (r *cartesianRenderer) Layout(size fyne.Size) {
	r.size = size
	r.layoutSize(size)
	r.image.Refresh()
}

// Refresh redraws the chart.
func (r *cartesianRenderer) Refresh() {
	if r.size.Width == 0 || r.size.Height == 0 {
		return
	}
	r.layoutSize(r.size)
	r.image.Refresh()
	r.chrome.Refresh()
	r.barsBox.Refresh()
	r.overlay.Refresh()
}

func (r *cartesianRenderer) layoutSize(size fyne.Size) {
	pal := r.palette()
	options := &r.chart.options
	kind := r.chart.kind

	minY, maxY, yTicks := r.valueAxis()
	horizontal := (kind == Bar || kind == Histogram) && options.horizontal

	names, colors := r.legendEntries(pal)
	r.chrome.prepareLegend(options, names, colors, pal.foreground)

	var pos fyne.Position
	var plotSize fyne.Size
	var xMin, xMax float64
	var categories []float64

	switch kind {
	case Line, Scatter:
		var xTicks []float64
		xMin, xMax, xTicks = r.numericXAxis()
		pos, plotSize = r.chrome.layoutValues(size, xMin, xMax, xTicks, minY, maxY, yTicks, options, pal)
	case Bar, Histogram:
		categories = r.categories()
		if kind == Histogram {
			xMin, xMax = r.histogramXRange()
		}
		labels := r.categoryLabels()
		anchor := r.categoryAnchor(horizontal, categories, xMin, xMax)
		if horizontal {
			pos, plotSize = r.chrome.layoutHorizontalCategories(size, minY, maxY, yTicks, labels, options, pal, anchor)
		} else {
			pos, plotSize = r.chrome.layoutVerticalCategories(size, minY, maxY, yTicks, labels, options, pal, anchor)
		}
	}

	r.chrome.box.Move(fyne.NewPos(0, 0))
	r.chrome.box.Resize(size)
	r.chrome.categoriesBox.Move(fyne.NewPos(0, 0))
	r.chrome.categoriesBox.Resize(size)

	r.pad = r.rasterPad()
	r.image.Move(fyne.NewPos(pos.X-r.pad, pos.Y-r.pad))
	r.image.Resize(fyne.NewSize(plotSize.Width+2*r.pad, plotSize.Height+2*r.pad))
	r.overlay.Move(fyne.NewPos(0, 0))
	r.overlay.Resize(size)
	r.barsBox.Move(fyne.NewPos(0, 0))
	r.barsBox.Resize(size)

	mp := r.mapFor(pos, plotSize)
	r.layoutBars(mp, pal)

	r.chrome.placeLegend(pos, plotSize, size, options)
}

// legendEntries returns the names and colors shown in the legend. The bins of
// a histogram are not named, so only its explicit series appear.
func (r *cartesianRenderer) legendEntries(pal palette) ([]string, []color.Color) {
	names := make([]string, len(r.chart.series))
	colors := make([]color.Color, len(r.chart.series))
	offset := r.seriesOffset()
	for i, series := range r.chart.series {
		names[i] = series.Name
		colors[i] = r.colorForSeries(offset+i, pal)
	}
	return names, colors
}

// barAt returns the bar rectangle at the given index, creating it if needed.
func (r *cartesianRenderer) barAt(index int) *canvas.Rectangle {
	for len(r.bars) <= index {
		rect := canvas.NewRectangle(color.Transparent)
		r.bars = append(r.bars, rect)
		r.barsBox.Add(rect)
	}
	return r.bars[index]
}

// hideBarsFrom hides the bars from the given index.
func (r *cartesianRenderer) hideBarsFrom(index int) {
	for i := index; i < len(r.bars); i++ {
		r.bars[i].Hide()
	}
}

// layoutBars draws the histogram bins and the explicit bar series.
func (r *cartesianRenderer) layoutBars(mp plotMap, pal palette) {
	r.records = r.records[:0]

	addBar := func(series, index int, value float64, catStart, catThickness float32, base, next float64, overlapBase bool) {
		if overlapBase && base != 0 && next != base {
			length := float64(mp.plotSize.Height)
			if mp.horizontal {
				length = float64(mp.plotSize.Width)
			}
			if length > 0 {
				delta := (mp.yMax - mp.yMin) / length * barOverlap
				switch {
				case base > 0:
					base = max(0, base-delta)
				case base < 0:
					base = min(0, base+delta)
				}
			}
		}

		var x0, x1, y0, y1 float32
		if mp.horizontal {
			v0, v1 := mp.valueScreen(base), mp.valueScreen(next)
			x0, x1 = min(v0, v1), max(v0, v1)
			y0, y1 = catStart, catStart+catThickness
		} else {
			v0, v1 := mp.valueScreen(base), mp.valueScreen(next)
			y0, y1 = min(v0, v1), max(v0, v1)
			x0, x1 = catStart, catStart+catThickness
		}

		// Clip the bar to the plot area, so a fixed range crops it cleanly.
		px0, py0 := mp.plotPos.X, mp.plotPos.Y
		px1, py1 := px0+mp.plotSize.Width, py0+mp.plotSize.Height
		x0, x1 = clampF32(x0, px0, px1), clampF32(x1, px0, px1)
		y0, y1 = clampF32(y0, py0, py1), clampF32(y1, py0, py1)
		width, height := x1-x0, y1-y0
		if width < 0.01 || height < 0.01 {
			return
		}
		x, y := x0, y0

		idx := len(r.records)
		rect := r.barAt(idx)
		rect.Move(fyne.NewPos(x, y))
		rect.Resize(fyne.NewSize(width, height))
		rect.FillColor = r.colorForSeries(series, pal)
		corner := r.chart.options.cornerRadius
		if half := min(width, height) / 2; corner > half {
			corner = half
		}
		if corner < 0 {
			corner = 0
		}
		rect.CornerRadius = corner
		rect.Show()

		var end fyne.Position
		if mp.horizontal {
			ex := x1
			if next < base {
				ex = x0
			}
			end = fyne.NewPos(ex, y+height/2)
		} else {
			ey := y0
			if next < base {
				ey = y1
			}
			end = fyne.NewPos(x+width/2, ey)
		}
		r.records = append(r.records, barRecord{
			info: DataInfo{
				Value:    float32(value),
				Series:   series,
				Index:    index,
				Position: end,
			},
			pos:        fyne.NewPos(x, y),
			size:       fyne.NewSize(width, height),
			horizontal: mp.horizontal,
		})
	}

	// The histogram bins are drawn first, separated by a uniform gap snapped
	// to the screen pixel grid so it stays even across resizes and scales.
	if r.chart.kind == Histogram && len(r.chart.bins) > 0 {
		scale := scaling(r.image)
		if scale <= 0 {
			scale = 1
		}
		gapPx := int(math.Round(float64(histogramBarGap * scale)))
		if gapPx < 1 {
			gapPx = 1
		}
		insetStart := float32(gapPx/2) / scale
		insetEnd := float32(gapPx-gapPx/2) / scale
		for i, bin := range r.chart.bins {
			c0, c1 := mp.categoryScreen(bin.from), mp.categoryScreen(bin.to)
			if c0 > c1 {
				c0, c1 = c1, c0
			}
			start := float32(math.Round(float64(c0)*float64(scale))) / scale
			end := float32(math.Round(float64(c1)*float64(scale))) / scale
			start += insetStart
			end -= insetEnd
			if end-start < 0.01 {
				continue
			}
			addBar(0, i, bin.count, start, end-start, 0, bin.count, false)
		}
	}

	var refs []barSeriesRef
	for i, series := range r.chart.series {
		if r.resolveMark(series) != MarkBar {
			continue
		}
		refs = append(refs, barSeriesRef{
			index:     i,
			effective: r.seriesOffset() + i,
			series:    series,
			ordinal:   len(refs),
		})
	}
	if len(refs) > 0 {
		if r.chart.kind == Bar {
			r.layoutCategoricalBars(mp, refs, addBar)
		} else {
			r.layoutNumericBars(mp, refs, addBar)
		}
	}

	r.hideBarsFrom(len(r.records))
}

func (r *cartesianRenderer) layoutCategoricalBars(mp plotMap, refs []barSeriesRef, addBar func(int, int, float64, float32, float32, float64, float64, bool)) {
	n := len(mp.categories)
	if n == 0 {
		return
	}
	options := &r.chart.options
	start, length := mp.categoryAxisBounds()
	slot := (length - 2*mp.innerPad) / float32(n)
	if slot <= 0 {
		return
	}

	gap := options.lineWidth
	if gap < 0 {
		gap = 0
	}
	count := len(refs)
	stacked := options.stacked
	var perBar, groupWidth float32
	if stacked {
		if options.barWidth > 0 {
			perBar = slot * clampFraction(options.barWidth)
		} else {
			perBar = slot - gap
		}
		if perBar < 1 && slot >= 1 {
			perBar = 1
		}
		if perBar > slot {
			perBar = slot
		}
		groupWidth = perBar
	} else {
		if options.barWidth > 0 {
			perBar = slot * clampFraction(options.barWidth)
		} else {
			total := slot - gap
			if total < float32(count) {
				total = float32(count)
			}
			perBar = (total - gap*float32(count-1)) / float32(count)
		}
		if perBar < 1 && slot >= 1 {
			perBar = 1
		}
		groupWidth = perBar*float32(count) + gap*float32(count-1)
	}

	positive := make([]float64, n)
	negative := make([]float64, n)
	for _, ref := range refs {
		for sampleIndex, sample := range ref.series.Samples {
			categoryIndex, ok := mp.categoryIndex[sample.X]
			if !ok {
				continue
			}
			base, next := 0.0, sample.Y
			if stacked {
				if sample.Y >= 0 {
					base = positive[categoryIndex]
					next = base + sample.Y
					positive[categoryIndex] = next
				} else {
					base = negative[categoryIndex]
					next = base + sample.Y
					negative[categoryIndex] = next
				}
			}
			slotStart := start + mp.innerPad + float32(categoryIndex)*slot
			thickness := perBar
			var barStart float32
			if stacked {
				barStart = slotStart + (slot-perBar)/2
			} else {
				barStart = slotStart + (slot-groupWidth)/2 + float32(ref.ordinal)*(perBar+gap)
			}
			addBar(ref.effective, sampleIndex, sample.Y, barStart, thickness, base, next, stacked)
		}
	}
}

func (r *cartesianRenderer) layoutNumericBars(mp plotMap, refs []barSeriesRef, addBar func(int, int, float64, float32, float32, float64, float64, bool)) {
	options := &r.chart.options
	seen := map[float64]bool{}
	var xs []float64
	for _, ref := range refs {
		for _, sample := range ref.series.Samples {
			if seen[sample.X] {
				continue
			}
			seen[sample.X] = true
			xs = append(xs, sample.X)
		}
	}
	if len(xs) == 0 {
		return
	}
	sort.Float64s(xs)
	coords := make([]float32, len(xs))
	for i, x := range xs {
		coords[i] = mp.categoryScreen(x)
	}
	spacing := float32(0)
	for i := 1; i < len(coords); i++ {
		distance := absF32(coords[i] - coords[i-1])
		if distance > 0 && (spacing == 0 || distance < spacing) {
			spacing = distance
		}
	}
	if spacing <= 0 {
		_, length := mp.categoryAxisBounds()
		spacing = length / float32(len(xs)+1)
		if spacing <= 0 {
			spacing = 10
		}
	}
	fraction := float32(0.8)
	if options.barWidth > 0 {
		fraction = clampFraction(options.barWidth)
	}
	groupWidth := spacing * fraction
	if groupWidth < 1 {
		groupWidth = 1
	}
	if groupWidth > spacing {
		groupWidth = spacing
	}

	gap := options.lineWidth
	if gap < 0 {
		gap = 0
	}
	count := len(refs)
	stacked := options.stacked
	perBar := groupWidth
	if !stacked {
		perBar = (groupWidth - gap*float32(count-1)) / float32(count)
		if perBar < 1 {
			perBar = 1
		}
	}

	positive := map[float64]float64{}
	negative := map[float64]float64{}
	for _, ref := range refs {
		for sampleIndex, sample := range ref.series.Samples {
			center := mp.categoryScreen(sample.X)
			base, next := 0.0, sample.Y
			if stacked {
				if sample.Y >= 0 {
					base = positive[sample.X]
					next = base + sample.Y
					positive[sample.X] = next
				} else {
					base = negative[sample.X]
					next = base + sample.Y
					negative[sample.X] = next
				}
			}
			thickness := perBar
			var barStart float32
			if stacked {
				barStart = center - groupWidth/2
			} else {
				total := perBar*float32(count) + gap*float32(count-1)
				barStart = center - total/2 + float32(ref.ordinal)*(perBar+gap)
			}
			addBar(ref.effective, sampleIndex, sample.Y, barStart, thickness, base, next, stacked)
		}
	}
}

// AtIndex returns the data at the given series and index.
func (r *cartesianRenderer) AtIndex(dataline, index int) *DataInfo {
	r.chart.locker.Lock()
	defer r.chart.locker.Unlock()

	if r.size.Width == 0 || r.size.Height == 0 {
		return nil
	}
	pos, plotSize := r.chrome.plotRect(r.size)
	mp := r.mapFor(pos, plotSize)

	offset := r.seriesOffset()
	if r.chart.kind == Histogram && offset == 1 {
		if dataline == 0 {
			if index < 0 || index >= len(r.chart.bins) {
				return nil
			}
			if record, ok := r.findBar(0, index); ok {
				info := record.info
				return &info
			}
			return nil
		}
	}
	seriesIndex := dataline - offset
	if seriesIndex < 0 || seriesIndex >= len(r.chart.series) {
		return nil
	}

	series := r.chart.series[seriesIndex]
	if index < 0 || index >= len(series.Samples) {
		return nil
	}
	if r.resolveMark(series) == MarkBar {
		if record, ok := r.findBar(dataline, index); ok {
			info := record.info
			return &info
		}
		return nil
	}
	sample := series.Samples[index]
	return &DataInfo{
		Value:    float32(sample.Y),
		Series:   dataline,
		Index:    index,
		Position: mp.samplePoint(sample),
	}
}

// DataRect returns the rectangle of a drawn bar segment.
func (r *cartesianRenderer) DataRect(series, index int) (fyne.Position, fyne.Size, bool) {
	r.chart.locker.Lock()
	defer r.chart.locker.Unlock()

	if r.size.Width == 0 || r.size.Height == 0 || series < 0 || index < 0 {
		return fyne.Position{}, fyne.Size{}, false
	}
	offset := r.seriesOffset()
	if !(r.chart.kind == Histogram && offset == 1 && series == 0) {
		seriesIndex := series - offset
		if seriesIndex < 0 || seriesIndex >= len(r.chart.series) {
			return fyne.Position{}, fyne.Size{}, false
		}
	}
	if record, ok := r.findBar(series, index); ok {
		return record.pos, record.size, true
	}
	return fyne.Position{}, fyne.Size{}, false
}

func (r *cartesianRenderer) findBar(series, index int) (barRecord, bool) {
	for _, record := range r.records {
		if record.info.Series == series && record.info.Index == index {
			return record, true
		}
	}
	return barRecord{}, false
}

// AtPointer returns the data closest to the pointer position.
func (r *cartesianRenderer) AtPointer(event fyne.PointEvent) []DataInfo {
	r.chart.locker.Lock()
	defer r.chart.locker.Unlock()

	if r.size.Width == 0 || r.size.Height == 0 {
		return nil
	}
	pos, plotSize := r.chrome.plotRect(r.size)
	if !insidePlot(event.Position, pos, plotSize, 6) {
		return nil
	}
	mp := r.mapFor(pos, plotSize)

	best := DataInfo{}
	bestDistance := float32(math.MaxFloat32)
	found := false
	consider := func(info DataInfo, distance float32) {
		if distance < bestDistance {
			best = info
			bestDistance = distance
			found = true
		}
	}

	for _, record := range r.records {
		distance, ok := record.distanceTo(event.Position)
		if ok {
			consider(record.info, distance)
		}
	}

	offset := r.seriesOffset()
	for i, series := range r.chart.series {
		effective := offset + i
		switch r.resolveMark(series) {
		case MarkLine:
			if len(series.Samples) < 2 {
				continue
			}
			sampleIndex := nearestLineSample(mp, series.Samples, event.Position)
			sample := series.Samples[sampleIndex]
			position := mp.samplePoint(sample)
			consider(DataInfo{
				Value:    float32(sample.Y),
				Series:   effective,
				Index:    sampleIndex,
				Position: position,
			}, distanceBetween(event.Position, position))
		case MarkScatter:
			threshold := 24 + r.chart.options.pointRadius
			for sampleIndex, sample := range series.Samples {
				position := mp.samplePoint(sample)
				distance := distanceBetween(event.Position, position)
				if distance > threshold {
					continue
				}
				consider(DataInfo{
					Value:    float32(sample.Y),
					Series:   effective,
					Index:    sampleIndex,
					Position: position,
				}, distance)
			}
		}
	}

	if !found {
		return nil
	}
	return []DataInfo{best}
}

// nearestLineSample returns the sample of a line whose category coordinate is
// the closest to the pointer.
func nearestLineSample(mp plotMap, samples []Sample, pointer fyne.Position) int {
	best, bestDistance := 0, float32(math.MaxFloat32)
	for i, sample := range samples {
		coordinate := mp.categoryScreen(sample.X)
		distance := absF32(coordinate - pointer.X)
		if mp.horizontal {
			distance = absF32(coordinate - pointer.Y)
		}
		if distance < bestDistance {
			best, bestDistance = i, distance
		}
	}
	return best
}

// raster paints the line and scatter series above the bars.
func (r *cartesianRenderer) raster(w, h int) image.Image {
	r.chart.locker.Lock()
	defer r.chart.locker.Unlock()

	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}
	if r.size.Width == 0 || r.size.Height == 0 {
		return image.NewAlpha(image.Rect(0, 0, w, h))
	}

	pal := r.palette()
	_, plotSize := r.chrome.plotRect(r.size)
	mp := r.mapFor(fyne.NewPos(r.pad, r.pad), plotSize)
	scale := float64(scaling(r.image))
	scanner := r.cache.scannerFor(w, h)

	offset := r.seriesOffset()
	for i, series := range r.chart.series {
		mark := r.resolveMark(series)
		if mark == MarkBar || len(series.Samples) == 0 {
			continue
		}
		col := r.colorForSeries(offset+i, pal)

		switch mark {
		case MarkLine:
			if len(series.Samples) < 2 {
				continue
			}
			if (series.Fill || r.chart.options.fill) && !mp.horizontal {
				fill := createFiller(scanner)
				fill.SetColor(withAlpha(col, 0x26))
				zeroY := float64(mp.valueScreen(0)) * scale
				first := mp.samplePoint(series.Samples[0])
				fill.Start(rasterx.ToFixedP(float64(first.X)*scale, zeroY))
				for _, sample := range series.Samples {
					point := mp.samplePoint(sample)
					fill.Line(rasterx.ToFixedP(float64(point.X)*scale, float64(point.Y)*scale))
				}
				last := mp.samplePoint(series.Samples[len(series.Samples)-1])
				fill.Line(rasterx.ToFixedP(float64(last.X)*scale, zeroY))
				fill.Stop(true)
				fill.Draw()
				scanner.Clear()
			}
			width := float64(lineWidthFor(series, r.chart.options.lineWidth))
			if series.Dashed {
				dasher := rasterx.NewDasher(w, h, scanner)
				dasher.SetColor(col)
				dasher.SetStroke(
					fixed.Int26_6(64*width*scale),
					1,
					rasterx.QuadraticCap,
					rasterx.QuadraticCap,
					rasterx.QuadraticGap,
					rasterx.ArcClip,
					[]float64{float64(dashOn) * scale, float64(dashOff) * scale},
					0,
				)
				r.strokeSamples(dasher, series.Samples, mp, scale)
				scanner.Clear()
			} else {
				stroke := createStroker(scanner)
				stroke.SetColor(col)
				stroke.SetStroke(
					fixed.Int26_6(64*width*scale),
					1,
					rasterx.QuadraticCap,
					rasterx.QuadraticCap,
					rasterx.QuadraticGap,
					rasterx.ArcClip,
				)
				r.strokeSamples(stroke, series.Samples, mp, scale)
				scanner.Clear()
			}
		case MarkScatter:
			filler := createFiller(scanner)
			radius := float64(r.chart.options.pointRadius) * scale
			filler.SetColor(col)
			for _, sample := range series.Samples {
				point := mp.samplePoint(sample)
				rasterx.AddCircle(float64(point.X)*scale, float64(point.Y)*scale, radius, filler)
			}
			filler.Draw()
			scanner.Clear()
		}
	}

	return r.cache.image()
}

// strokeType is satisfied by both rasterx.Stroker and rasterx.Dasher.
type strokeType interface {
	Start(fixed.Point26_6)
	Line(fixed.Point26_6)
	Stop(bool)
	Draw()
}

func (r *cartesianRenderer) strokeSamples(stroke strokeType, samples []Sample, mp plotMap, scale float64) {
	first := mp.samplePoint(samples[0])
	stroke.Start(rasterx.ToFixedP(float64(first.X)*scale, float64(first.Y)*scale))
	for _, sample := range samples[1:] {
		point := mp.samplePoint(sample)
		stroke.Line(rasterx.ToFixedP(float64(point.X)*scale, float64(point.Y)*scale))
	}
	stroke.Stop(false)
	stroke.Draw()
}

// absF32 returns the absolute value of a float32.
func absF32(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

// clampF32 clamps a value between min and max.
func clampF32(value, minValue, maxValue float32) float32 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

// clampFraction clamps a bar width fraction between 0.1 and 1.
func clampFraction(value float32) float32 {
	if value < 0.1 {
		return 0.1
	}
	if value > 1 {
		return 1
	}
	return value
}
