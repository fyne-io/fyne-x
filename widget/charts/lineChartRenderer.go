package charts

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

var _ fyne.WidgetRenderer = (*lineChartRenderer)(nil)
var _ Pointable = (*lineChartRenderer)(nil)
var _ Rasterizer = (*lineChartRenderer)(nil)
var _ Overlayable = (*lineChartRenderer)(nil)

type lineChartRenderer struct {
	chart   *Chart
	image   *canvas.Raster
	chrome  *chartChrome
	lines   *overlayLines
	overlay *fyne.Container
	cache   rasterCache
	size    fyne.Size
}

func newLineChartRenderer(p *Chart) *lineChartRenderer {
	l := &lineChartRenderer{
		chart:   p,
		lines:   newOverlayLines(),
		overlay: container.NewWithoutLayout(),
	}
	l.image = canvas.NewRaster(l.raster)
	l.chrome = newChrome(l.image)
	return l
}

func (l *lineChartRenderer) AtIndex(dataline, index int) *DataInfo {
	l.chart.locker.Lock()
	defer l.chart.locker.Unlock()

	if dataline < 0 || dataline >= len(l.chart.series) {
		return nil
	}
	samples := l.chart.series[dataline].Samples
	if index < 0 || index >= len(samples) {
		return nil
	}

	pos, size := l.chrome.plotRect(l.size)
	all := l.chart.drawSeries()
	minY, maxY, _ := l.chart.options.yAxis(all, true, 4)
	minX, maxX := l.chart.options.xBounds(all)

	return &DataInfo{
		Value:  float32(samples[index].Y),
		Series: dataline,
		Index:  index,
		Position: fyne.NewPos(
			pos.X+size.Width*float32((samples[index].X-minX)/(maxX-minX)),
			pos.Y+size.Height*float32((maxY-samples[index].Y)/(maxY-minY)),
		),
	}
}

// AtPointer returns the data value of the line that is the closest to the given
// pointer position.
func (l *lineChartRenderer) AtPointer(event fyne.PointEvent) []DataInfo {
	l.chart.locker.Lock()
	defer l.chart.locker.Unlock()

	if len(l.chart.series) == 0 {
		return nil
	}
	pos, size := l.chrome.plotRect(l.size)
	if !insidePlot(event.Position, pos, size, 10) {
		return nil
	}

	all := l.chart.drawSeries()
	minX, maxX := l.chart.options.xBounds(all)
	minY, maxY, _ := l.chart.options.yAxis(all, true, 4)
	spanX, spanY := maxX-minX, maxY-minY
	if spanX == 0 {
		spanX = 1
	}
	if spanY == 0 {
		spanY = 1
	}

	// find the sample of each line at the pointer X, and keep the line that is
	// the closest to the pointer on the screen
	dataX := minX + float64(event.Position.X-pos.X)/float64(size.Width)*spanX
	best := DataInfo{}
	bestDistance := float32(math.MaxFloat32)
	found := false
	for seriesIndex, series := range l.chart.series {
		if len(series.Samples) < 2 {
			continue
		}
		index := nearestX(series.Samples, dataX)
		sample := series.Samples[index]
		position := fyne.NewPos(
			pos.X+size.Width*float32((sample.X-minX)/spanX),
			pos.Y+size.Height*float32((maxY-sample.Y)/spanY),
		)
		distance := distanceBetween(event.Position, position)
		if distance < bestDistance {
			bestDistance = distance
			found = true
			best = DataInfo{
				Value:    float32(sample.Y),
				Series:   seriesIndex,
				Index:    index,
				Position: position,
			}
		}
	}

	if !found {
		return nil
	}
	return []DataInfo{best}
}

// hoverColor returns the color of a line.
func (l *lineChartRenderer) hoverColor(series int) color.Color {
	colors := l.colors(l.palette())
	if series < 0 || series >= len(colors) {
		return nil
	}
	return colors[series]
}

func (l *lineChartRenderer) Destroy() {}

func (l *lineChartRenderer) Layout(size fyne.Size) {
	l.size = size
	pal := l.palette()
	minY, maxY, ticks := l.chart.options.yAxis(l.chart.drawSeries(), true, 4)
	l.chrome.layoutCategories(size, minY, maxY, ticks, &l.chart.options, pal)
	pos, plotSize := l.chrome.plotRect(size)
	l.chrome.layoutLegend(pos, plotSize, &l.chart.options, l.names(), l.colors(pal), pal.foreground)
	l.layoutOverlays(pal)

	l.overlay.Move(fyne.NewPos(0, 0))
	l.overlay.Resize(size)
	l.image.Refresh()
}

func (l *lineChartRenderer) MinSize() fyne.Size {
	return l.chart.options.minSize
}

func (l *lineChartRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{l.chrome.box, l.lines.box, l.overlay}
}

func (l *lineChartRenderer) Overlay() *fyne.Container {
	return l.overlay
}

func (l *lineChartRenderer) Refresh() {
	if l.size.Width == 0 {
		return
	}
	pal := l.palette()
	minY, maxY, ticks := l.chart.options.yAxis(l.chart.drawSeries(), true, 4)
	l.chrome.layoutCategories(l.size, minY, maxY, ticks, &l.chart.options, pal)
	pos, plotSize := l.chrome.plotRect(l.size)
	l.chrome.layoutLegend(pos, plotSize, &l.chart.options, l.names(), l.colors(pal), pal.foreground)
	l.layoutOverlays(pal)

	l.image.Refresh()
	l.chrome.Refresh()
	l.overlay.Refresh()
}

func (l *lineChartRenderer) palette() palette {
	theme := l.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}

// scheme returns the color scheme used for the series.
func (l *lineChartRenderer) scheme(pal palette) Scheme {
	if l.chart.options.scheme != nil {
		return l.chart.options.scheme
	}
	return pal.series
}

// colors returns the color of each series.
func (l *lineChartRenderer) colors(pal palette) []color.Color {
	scheme := l.scheme(pal)
	all := l.chart.drawSeries()
	colors := make([]color.Color, len(all))
	for i, series := range all {
		colors[i] = scheme.ColorAt(i)
		if series.Color != nil {
			colors[i] = series.Color
		}
		if i == 0 && l.chart.options.lineColor != nil {
			colors[i] = l.chart.options.lineColor
		}
	}
	return colors
}

// names returns the name of each series.
func (l *lineChartRenderer) names() []string {
	all := l.chart.drawSeries()
	names := make([]string, len(all))
	for i, series := range all {
		names[i] = series.Name
	}
	return names
}

// layoutOverlays places the overlay lines above the chart data.
func (l *lineChartRenderer) layoutOverlays(pal palette) {
	pos, plotSize := l.chrome.plotRect(l.size)
	all := l.chart.drawSeries()
	minX, maxX := l.chart.options.xBounds(all)
	minY, maxY, _ := l.chart.options.yAxis(all, true, 4)
	spanX, spanY := maxX-minX, maxY-minY
	if spanX == 0 {
		spanX = 1
	}
	if spanY == 0 {
		spanY = 1
	}

	pad := float64(maxLineWidth(all, l.chart.options.lineWidth))/2 + 1
	mapper := func(sample Sample) fyne.Position {
		return fyne.NewPos(
			pos.X+float32(pad+(sample.X-minX)/spanX*(float64(plotSize.Width)-2*pad)),
			pos.Y+plotSize.Height*float32((maxY-sample.Y)/spanY),
		)
	}

	colors := l.colors(pal)
	l.lines.box.Resize(l.size)
	if len(l.chart.overlays) == 0 {
		l.lines.box.Hide()
	} else {
		l.lines.box.Show()
	}
	l.lines.layout(l.chart.overlays, colors[len(l.chart.series):], l.chart.options.lineWidth, mapper)
}

func (l *lineChartRenderer) raster(w, h int) image.Image {
	l.chart.locker.Lock()
	defer l.chart.locker.Unlock()

	all := l.chart.drawSeries()
	if len(all) == 0 {
		return image.NewAlpha(image.Rect(0, 0, w, h))
	}
	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	pal := l.palette()
	colors := l.colors(pal)
	minY, maxY, _ := l.chart.options.yAxis(all, true, 4)
	minX, maxX := l.chart.options.xBounds(all)
	spanY, spanX := maxY-minY, maxX-minX
	if spanY == 0 {
		spanY = 1
	}
	if spanX == 0 {
		spanX = 1
	}

	scale := float64(scaling(l.image))
	lineWidth := float64(maxLineWidth(all, l.chart.options.lineWidth)) * scale
	pad := lineWidth/2 + 1
	scanner := l.cache.scannerFor(w, h)

	scaleX := func(value float64) float64 {
		return pad + (value-minX)/spanX*(float64(w)-2*pad)
	}
	scaleY := func(value float64) float64 {
		return float64(h) * (maxY - value) / spanY
	}
	zeroY := scaleY(0)

	for index, series := range l.chart.series {
		if len(series.Samples) < 2 {
			continue
		}
		color := colors[index]

		if series.Fill || l.chart.options.fill {
			fill := createFiller(scanner)
			fill.SetColor(withAlpha(color, 0x26))
			fill.Start(rasterx.ToFixedP(scaleX(series.Samples[0].X), zeroY))
			for _, sample := range series.Samples {
				fill.Line(rasterx.ToFixedP(scaleX(sample.X), scaleY(sample.Y)))
			}
			fill.Line(rasterx.ToFixedP(scaleX(series.Samples[len(series.Samples)-1].X), zeroY))
			fill.Stop(true)
			fill.Draw()
		}

		stroke := createStroker(scanner)
		stroke.SetColor(color)
		stroke.SetStroke(
			fixed.Int26_6(64*float64(lineWidthFor(series, l.chart.options.lineWidth))*scale),
			1,
			rasterx.QuadraticCap,
			rasterx.QuadraticCap,
			rasterx.QuadraticGap,
			rasterx.ArcClip)

		stroke.Start(rasterx.ToFixedP(scaleX(series.Samples[0].X), scaleY(series.Samples[0].Y)))
		for _, sample := range series.Samples[1:] {
			stroke.Line(rasterx.ToFixedP(scaleX(sample.X), scaleY(sample.Y)))
		}
		stroke.Stop(false)
		stroke.Draw()
	}

	return l.cache.image()
}

func (l *lineChartRenderer) Image() *canvas.Raster {
	return l.image
}
