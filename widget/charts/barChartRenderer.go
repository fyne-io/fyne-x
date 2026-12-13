package charts

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

var _ fyne.WidgetRenderer = (*barChartRenderer)(nil)
var _ Pointable = (*barChartRenderer)(nil)
var _ Overlayable = (*barChartRenderer)(nil)

// barChartRenderer draws the bars with canvas rectangles, so the corners are
// rounded and the colors follow the theme.
type barChartRenderer struct {
	chart   *Chart
	chrome  *chartChrome
	bars    []*canvas.Rectangle
	barsBox *fyne.Container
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
	return b
}

func (b *barChartRenderer) AtIndex(dataline, index int) *DataInfo {
	b.chart.locker.Lock()
	defer b.chart.locker.Unlock()

	if dataline < 0 || dataline >= len(b.chart.data) {
		return nil
	}
	line := b.chart.data[dataline]
	if index < 0 || index >= len(line) {
		return nil
	}

	pos, size := b.chrome.plotRect(b.size)
	min, max, _ := axisRange(b.chart.data, true, 4)
	span := max - min

	count := b.count()
	if count == 0 {
		return nil
	}
	const innerPad = 8
	groupWidth := (size.Width - 2*innerPad) / float32(count)
	gap := b.chart.options.LineWidth
	series := float32(len(b.chart.data))
	barWidth := (groupWidth - gap*series) / series

	x := pos.X + innerPad + float32(index)*groupWidth + gap/2 + float32(dataline)*(barWidth+gap) + barWidth/2
	y := pos.Y + size.Height*float32((max-float64(line[index]))/span)
	return &DataInfo{Value: line[index], Position: fyne.NewPos(x, y)}
}

func (b *barChartRenderer) AtPointer(event fyne.PointEvent) []DataInfo {
	b.chart.locker.Lock()
	defer b.chart.locker.Unlock()

	count := b.count()
	if count == 0 {
		return nil
	}
	pos, size := b.chrome.plotRect(b.size)
	const innerPad = 8
	groupWidth := (size.Width - 2*innerPad) / float32(count)
	index := int((event.Position.X - pos.X) / groupWidth)
	if index < 0 {
		index = 0
	}
	if index >= count {
		index = count - 1
	}

	points := make([]DataInfo, 0, len(b.chart.data))
	for dataline, line := range b.chart.data {
		if index >= len(line) {
			continue
		}
		info := b.AtIndexLocked(dataline, index)
		if info != nil {
			points = append(points, *info)
		}
	}
	return points
}

// AtIndexLocked is AtIndex without taking the lock, for the internal use.
func (b *barChartRenderer) AtIndexLocked(dataline, index int) *DataInfo {
	pos, size := b.chrome.plotRect(b.size)
	min, max, _ := axisRange(b.chart.data, true, 4)
	span := max - min
	count := b.count()
	const innerPad = 8
	groupWidth := (size.Width - 2*innerPad) / float32(count)
	gap := b.chart.options.LineWidth
	series := float32(len(b.chart.data))
	barWidth := (groupWidth - gap*series) / series

	line := b.chart.data[dataline]
	x := pos.X + innerPad + float32(index)*groupWidth + gap/2 + float32(dataline)*(barWidth+gap) + barWidth/2
	y := pos.Y + size.Height*float32((max-float64(line[index]))/span)
	return &DataInfo{Value: line[index], Position: fyne.NewPos(x, y)}
}

func (b *barChartRenderer) Destroy() {}

func (b *barChartRenderer) Layout(size fyne.Size) {
	b.size = size
	b.layoutSize(size)
}

func (b *barChartRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 200)
}

func (b *barChartRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{b.chrome.box, b.barsBox, b.overlay}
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
	min, max, ticks := axisRange(b.chart.data, true, 4)
	b.chrome.layoutCategories(size, min, max, ticks, b.chart.options, pal)
	plotPos, plotSize := b.chrome.plotRect(size)
	b.chrome.layoutLegend(plotPos, plotSize, b.chart.options, b.chart.options.SeriesNames, b.seriesColors(pal), pal.foreground)
	b.overlay.Move(fyne.NewPos(0, 0))
	b.overlay.Resize(size)

	pos, plotSize := b.chrome.plotRect(size)
	span := max - min
	scaleY := func(value float64) float32 {
		return pos.Y + plotSize.Height*float32((max-value)/span)
	}
	zeroY := scaleY(0)

	count := b.count()
	if count == 0 {
		b.hideFrom(0)
		return
	}

	series := len(b.chart.data)
	gap := b.chart.options.LineWidth
	innerPad := float32(8)
	corner := b.chart.options.CornerRadius
	if b.chart.kind == Histogram {
		// contiguous bars, only the first data line is used
		series = 1
		gap = 1
		innerPad = 0
		corner = 0
	}
	groupWidth := (plotSize.Width - 2*innerPad) / float32(count)
	barWidth := (groupWidth - gap*float32(series)) / float32(series)
	if barWidth < 1 {
		barWidth = 1
	}

	index := 0
	for dataline, line := range b.chart.data {
		if b.chart.kind == Histogram && dataline > 0 {
			break
		}
		color := pal.series.ColorAt(dataline)
		if dataline == 0 && b.chart.options.LineColor != nil {
			color = b.chart.options.LineColor
		}
		for i, value := range line {
			rect := b.barAt(index)
			index++

			x := pos.X + innerPad + float32(i)*groupWidth + gap/2 + float32(dataline)*(barWidth+gap)
			y := scaleY(float64(value))
			top, height := y, zeroY-y
			if y > zeroY {
				top, height = zeroY, y-zeroY
			}

			rect.Move(fyne.NewPos(x, top))
			rect.Resize(fyne.NewSize(barWidth, height))
			rect.FillColor = color
			rect.CornerRadius = float32(math.Min(float64(corner), float64(barWidth/2)))
			rect.Show()
		}
	}
	b.hideFrom(index)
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

// count returns the size of the biggest data line.
func (b *barChartRenderer) count() int {
	count := 0
	for _, line := range b.chart.data {
		if len(line) > count {
			count = len(line)
		}
	}
	return count
}

// seriesColors returns the color of each data line, from the theme palette.
func (b *barChartRenderer) seriesColors(pal palette) []color.Color {
	colors := make([]color.Color, len(b.chart.data))
	for i := range colors {
		colors[i] = pal.series.ColorAt(i)
		if i == 0 && b.chart.options.LineColor != nil {
			colors[i] = b.chart.options.LineColor
		}
	}
	return colors
}

func (b *barChartRenderer) palette() palette {
	theme := b.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}
