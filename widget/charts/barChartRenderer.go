package charts

import (
	"image/color"
	"math"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

var _ fyne.WidgetRenderer = (*barChartRenderer)(nil)
var _ Pointable = (*barChartRenderer)(nil)
var _ Overlayable = (*barChartRenderer)(nil)

// barChartRenderer draws the bars with canvas rectangles, so the corners are
// rounded and the colors follow the theme. A histogram uses the same renderer
// with contiguous bars.
type barChartRenderer struct {
	chart   *Chart
	chrome  *chartChrome
	bars    []*canvas.Rectangle
	meta    []DataInfo
	barsBox *fyne.Container
	lines   *overlayLines
	overlay *fyne.Container
	size    fyne.Size
}

func newBarChartRenderer(p *Chart) *barChartRenderer {
	b := &barChartRenderer{
		chart:   p,
		barsBox: container.NewWithoutLayout(),
		overlay: container.NewWithoutLayout(),
	}
	b.chrome = newChrome(nil)
	b.lines = newOverlayLines()
	return b
}

// data returns the series to draw: the series of a bar chart, or one series
// built from the bins of a histogram.
func (b *barChartRenderer) data() []Series {
	if b.chart.kind != Histogram {
		return b.chart.series
	}

	samples := make([]Sample, len(b.chart.bins))
	for i, bin := range b.chart.bins {
		samples[i] = Sample{X: float64(i), Y: bin.count}
	}
	return []Series{{Samples: samples}}
}

// categories returns the sorted list of the X values of the series.
func (b *barChartRenderer) categories(series []Series) []float64 {
	seen := map[float64]bool{}
	categories := []float64{}
	for _, s := range series {
		for _, sample := range s.Samples {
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

// labels returns the X labels of the chart, generated when not given.
func (b *barChartRenderer) labels(series []Series, categories []float64) []string {
	if len(b.chart.options.xLabels) > 0 {
		return b.chart.options.xLabels
	}

	if b.chart.kind == Histogram {
		labels := make([]string, len(b.chart.bins))
		for i, bin := range b.chart.bins {
			labels[i] = b.chart.options.formatX(bin.from)
		}
		return labels
	}

	labels := make([]string, len(categories))
	for i, category := range categories {
		labels[i] = b.chart.options.formatX(category)
	}
	return labels
}

func (b *barChartRenderer) AtIndex(dataline, index int) *DataInfo {
	b.chart.locker.Lock()
	defer b.chart.locker.Unlock()

	for _, info := range b.meta {
		if info.Series == dataline && info.Index == index {
			return &info
		}
	}
	return nil
}

// AtPointer returns the bar of the category under the pointer. The pointer must
// be in the plot area, but not necessarily on the bar itself, so the value is
// easy to reach.
func (b *barChartRenderer) AtPointer(event fyne.PointEvent) []DataInfo {
	b.chart.locker.Lock()
	defer b.chart.locker.Unlock()

	pos, size := b.chrome.plotRect(b.size)
	if !insidePlot(event.Position, pos, size, 0) {
		return nil
	}

	for index, rect := range b.bars {
		if index >= len(b.meta) || !rect.Visible() {
			continue
		}
		barPos, barSize := rect.Position(), rect.Size()
		if event.Position.X < barPos.X-1 || event.Position.X > barPos.X+barSize.Width+1 {
			continue
		}
		return []DataInfo{b.meta[index]}
	}
	return nil
}

// hoverColor returns the color of a series.
func (b *barChartRenderer) hoverColor(series int) color.Color {
	colors := b.colors(b.palette())
	if series < 0 || series >= len(colors) {
		return nil
	}
	return colors[series]
}

func (b *barChartRenderer) Destroy() {}

func (b *barChartRenderer) Layout(size fyne.Size) {
	b.size = size
	b.layoutSize(size)
}

func (b *barChartRenderer) MinSize() fyne.Size {
	return b.chart.options.minSize
}

func (b *barChartRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{b.chrome.box, b.barsBox, b.lines.box, b.overlay}
}

func (b *barChartRenderer) Overlay() *fyne.Container {
	return b.overlay
}

func (b *barChartRenderer) Refresh() {
	if b.size.Width == 0 {
		return
	}
	b.layoutSize(b.size)
	b.barsBox.Refresh()
	b.chrome.Refresh()
	b.overlay.Refresh()
}

func (b *barChartRenderer) layoutSize(size fyne.Size) {
	pal := b.palette()
	series := b.data()
	categories := b.categories(series)

	minY, maxY, ticks := b.chart.options.yAxis(b.allData(), true, 4)
	options := b.chart.options
	options.xLabels = b.labels(series, categories)
	b.chrome.layoutCategories(size, minY, maxY, ticks, &options, pal)

	pos, plotSize := b.chrome.plotRect(size)
	b.chrome.layoutLegend(pos, plotSize, &options, b.legendNames(), b.legendColors(pal), pal.foreground)

	b.overlay.Move(fyne.NewPos(0, 0))
	b.overlay.Resize(size)

	if len(categories) == 0 {
		b.hideFrom(0)
		b.lines.box.Hide()
		return
	}

	scaleY := yScale(pos, plotSize, minY, maxY)
	zeroY := scaleY(0)

	histogram := b.chart.kind == Histogram
	innerPad, gap := float32(8), b.chart.options.lineWidth
	if histogram {
		innerPad, gap = 0, 1
	}

	slot := (plotSize.Width - 2*innerPad) / float32(len(categories))
	seriesCount := len(series)
	if histogram {
		seriesCount = 1
	}

	barWidth := (slot - gap*float32(seriesCount)) / float32(seriesCount)
	if b.chart.options.barWidth > 0 {
		barWidth = slot * float32(math.Max(0.1, math.Min(1, float64(b.chart.options.barWidth))))
	}
	if barWidth < 1 {
		barWidth = 1
	}

	colors := b.colors(pal)
	if histogram && len(colors) > 0 && len(b.chart.series) > 0 && b.chart.series[0].Color != nil {
		colors[0] = b.chart.series[0].Color
	}

	index := 0
	b.meta = b.meta[:0]
	for dataline, s := range series {
		if histogram && dataline > 0 {
			break
		}
		color := colors[dataline]
		for i, sample := range s.Samples {
			rect := b.barAt(index)
			index++

			y := scaleY(sample.Y)
			top, height := y, zeroY-y
			if y > zeroY {
				top, height = zeroY, y-zeroY
			}

			x := pos.X + innerPad + float32(i)*slot + gap/2
			if !histogram {
				x += float32(dataline) * (barWidth + gap)
			}

			rect.Move(fyne.NewPos(x, top))
			rect.Resize(fyne.NewSize(barWidth, height))
			rect.FillColor = color
			rect.CornerRadius = float32(math.Min(float64(b.chart.options.cornerRadius), float64(barWidth/2)))
			rect.Show()

			b.meta = append(b.meta, DataInfo{
				Value:    float32(sample.Y),
				Series:   dataline,
				Index:    i,
				Position: fyne.NewPos(x+barWidth/2, top),
			})
		}
	}
	b.hideFrom(index)
	b.layoutOverlays(pal)
}

// barAt returns the bar at the given index, creating it if needed.
func (b *barChartRenderer) barAt(index int) *canvas.Rectangle {
	for len(b.bars) <= index {
		rect := canvas.NewRectangle(nil)
		b.bars = append(b.bars, rect)
		b.barsBox.Add(rect)
	}
	return b.bars[index]
}

// hideFrom hides the bars from the given index.
func (b *barChartRenderer) hideFrom(index int) {
	for i := index; i < len(b.bars); i++ {
		b.bars[i].Hide()
	}
}

// scheme returns the color scheme used for the series.
func (b *barChartRenderer) scheme(pal palette) Scheme {
	if b.chart.options.scheme != nil {
		return b.chart.options.scheme
	}
	return pal.series
}

// colors returns the color of each series.
func (b *barChartRenderer) colors(pal palette) []color.Color {
	scheme := b.scheme(pal)
	series := b.allData()
	colors := make([]color.Color, len(series))
	for i, s := range series {
		colors[i] = scheme.ColorAt(i)
		if s.Color != nil {
			colors[i] = s.Color
		}
		if i == 0 && b.chart.options.lineColor != nil {
			colors[i] = b.chart.options.lineColor
		}
	}
	return colors
}

// allData returns the series to draw followed by the overlays.
func (b *barChartRenderer) allData() []Series {
	series := b.data()
	if len(b.chart.overlays) == 0 {
		return series
	}

	all := make([]Series, 0, len(series)+len(b.chart.overlays))
	all = append(all, series...)
	all = append(all, b.chart.overlays...)
	return all
}

// legendNames returns the names to show in the legend. A histogram has no name
// for its bars, only the overlays have one.
func (b *barChartRenderer) legendNames() []string {
	if b.chart.kind == Histogram {
		names := make([]string, len(b.chart.overlays))
		for i, series := range b.chart.overlays {
			names[i] = series.Name
		}
		return names
	}

	names := make([]string, 0, len(b.chart.series)+len(b.chart.overlays))
	for _, series := range b.chart.series {
		names = append(names, series.Name)
	}
	for _, series := range b.chart.overlays {
		names = append(names, series.Name)
	}
	return names
}

// legendColors returns the colors that match legendNames.
func (b *barChartRenderer) legendColors(pal palette) []color.Color {
	colors := b.colors(pal)
	if b.chart.kind == Histogram {
		return colors[len(b.data()):]
	}
	return colors
}

// layoutOverlays places the overlay lines above the bars.
func (b *barChartRenderer) layoutOverlays(pal palette) {
	pos, plotSize := b.chrome.plotRect(b.size)
	minY, maxY, _ := b.chart.options.yAxis(b.allData(), true, 4)
	spanY := maxY - minY
	if spanY == 0 {
		spanY = 1
	}

	mapper := func(sample Sample) fyne.Position {
		x := b.overlayX(sample.X, pos, plotSize)
		y := pos.Y + plotSize.Height*float32((maxY-sample.Y)/spanY)
		return fyne.NewPos(x, y)
	}

	colors := b.colors(pal)
	b.lines.box.Resize(b.size)
	if len(b.chart.overlays) == 0 {
		b.lines.box.Hide()
	} else {
		b.lines.box.Show()
	}
	b.lines.layout(b.chart.overlays, colors[len(b.data()):], b.chart.options.lineWidth, mapper)
}

// overlayX maps a value to the screen X of the plot area. A histogram uses its
// bin edges as a continuous axis, a bar chart interpolates between categories.
func (b *barChartRenderer) overlayX(value float64, pos fyne.Position, plotSize fyne.Size) float32 {
	if b.chart.kind == Histogram {
		if len(b.chart.bins) == 0 {
			return pos.X
		}
		min, max := b.chart.bins[0].from, b.chart.bins[len(b.chart.bins)-1].to
		if max == min {
			max = min + 1
		}
		return pos.X + plotSize.Width*float32((value-min)/(max-min))
	}

	categories := b.categories(b.data())
	if len(categories) == 0 {
		return pos.X
	}

	innerPad := float32(8)
	slot := (plotSize.Width - 2*innerPad) / float32(len(categories))
	center := func(index int) float32 {
		return pos.X + innerPad + (float32(index)+0.5)*slot
	}

	if value <= categories[0] {
		return center(0)
	}
	last := len(categories) - 1
	if value >= categories[last] {
		return center(last)
	}

	for i := 0; i < last; i++ {
		if value < categories[i] || value > categories[i+1] {
			continue
		}
		span := categories[i+1] - categories[i]
		if span == 0 {
			return center(i)
		}
		fraction := float32((value - categories[i]) / span)
		return center(i) + fraction*(center(i+1)-center(i))
	}
	return center(last)
}

func (b *barChartRenderer) palette() palette {
	theme := b.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}
