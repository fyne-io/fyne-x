package charts

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/srwiley/rasterx"
)

var _ fyne.WidgetRenderer = (*scatterRenderer)(nil)
var _ Pointable = (*scatterRenderer)(nil)
var _ Rasterizer = (*scatterRenderer)(nil)
var _ Overlayable = (*scatterRenderer)(nil)

// scatterRenderer draws the data as a cloud of points, one color per series, with
// the same grid and labels as the other cartesian charts.
type scatterRenderer struct {
	chart   *Chart
	image   *canvas.Raster
	chrome  *chartChrome
	lines   *overlayLines
	overlay *fyne.Container
	cache   rasterCache
	size    fyne.Size
}

func newScatterRenderer(c *Chart) *scatterRenderer {
	s := &scatterRenderer{
		chart:   c,
		lines:   newOverlayLines(),
		overlay: container.NewWithoutLayout(),
	}
	s.image = canvas.NewRaster(s.raster)
	s.chrome = newChrome(s.image)
	return s
}

func (s *scatterRenderer) Destroy() {}

func (s *scatterRenderer) Image() *canvas.Raster {
	return s.image
}

func (s *scatterRenderer) Layout(size fyne.Size) {
	s.size = size
	s.layoutSize(size)
}

func (s *scatterRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 200)
}

func (s *scatterRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{s.chrome.box, s.lines.box, s.overlay}
}

func (s *scatterRenderer) Overlay() *fyne.Container {
	return s.overlay
}

func (s *scatterRenderer) AtIndex(dataline, index int) *DataInfo {
	s.chart.locker.Lock()
	defer s.chart.locker.Unlock()

	if dataline < 0 || dataline >= len(s.chart.series) {
		return nil
	}
	samples := s.chart.series[dataline].Samples
	if index < 0 || index >= len(samples) {
		return nil
	}

	pos, size := s.chrome.plotRect(s.size)
	all := s.chart.drawSeries()
	rawMinX, rawMaxX := xRange(all)
	minX, maxX, _ := axisRange(rawMinX, rawMaxX, 4)
	rawMinY, rawMaxY := yRange(all, false)
	minY, maxY, _ := axisRange(rawMinY, rawMaxY, 4)
	sample := samples[index]

	return &DataInfo{
		Value:    float32(sample.Y),
		Series:   dataline,
		Index:    index,
		Position: s.dataPosition(sample, pos, size, minX, maxX, minY, maxY),
	}
}

// AtPointer returns the sample that is the closest to the pointer, or nothing
// when the pointer is too far from every point.
func (s *scatterRenderer) AtPointer(event fyne.PointEvent) []DataInfo {
	s.chart.locker.Lock()
	defer s.chart.locker.Unlock()

	if len(s.chart.series) == 0 {
		return nil
	}
	pos, size := s.chrome.plotRect(s.size)
	if !insidePlot(event.Position, pos, size, 6) {
		return nil
	}

	all := s.chart.drawSeries()
	rawMinX, rawMaxX := xRange(all)
	minX, maxX, _ := axisRange(rawMinX, rawMaxX, 4)
	rawMinY, rawMaxY := yRange(all, false)
	minY, maxY, _ := axisRange(rawMinY, rawMaxY, 4)

	best := DataInfo{}
	bestDistance := float32(math.MaxFloat32)
	found := false
	for seriesIndex, series := range s.chart.series {
		for index, sample := range series.Samples {
			position := s.dataPosition(sample, pos, size, minX, maxX, minY, maxY)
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
	}

	// the pointer must be near a point, so hovering the empty space does not show
	// a random value
	if !found || bestDistance > 24+s.chart.options.pointRadius {
		return nil
	}
	return []DataInfo{best}
}

// dataPosition returns the position of a sample in the plot area. It uses the
// same padding as the raster, so the tooltip matches the drawn points.
func (s *scatterRenderer) dataPosition(sample Sample, pos fyne.Position, size fyne.Size, minX, maxX, minY, maxY float64) fyne.Position {
	spanX, spanY := maxX-minX, maxY-minY
	if spanX == 0 {
		spanX = 1
	}
	if spanY == 0 {
		spanY = 1
	}

	pad := float64(s.chart.options.pointRadius) + 1/float64(scaling(s.image))
	return fyne.NewPos(
		pos.X+float32(pad+(sample.X-minX)/spanX*(float64(size.Width)-2*pad)),
		pos.Y+float32(pad+(maxY-sample.Y)/spanY*(float64(size.Height)-2*pad)),
	)
}

// hoverColor returns the color of a series.
func (s *scatterRenderer) hoverColor(series int) color.Color {
	colors := s.colors(s.palette())
	if series < 0 || series >= len(colors) {
		return nil
	}
	return colors[series]
}

func (s *scatterRenderer) Refresh() {
	if s.size.Width == 0 {
		return
	}
	s.layoutSize(s.size)
	s.image.Refresh()
	s.chrome.Refresh()
	s.overlay.Refresh()
}

func (s *scatterRenderer) layoutSize(size fyne.Size) {
	pal := s.palette()

	all := s.chart.drawSeries()
	minX, maxX := xRange(all)
	minY, maxY := yRange(all, false)
	minX, maxX, xTicks := axisRange(minX, maxX, 4)
	minY, maxY, yTicks := axisRange(minY, maxY, 4)

	s.chrome.layoutValues(size, minX, maxX, minY, maxY, xTicks, yTicks, &s.chart.options, pal)

	pos, plotSize := s.chrome.plotRect(size)
	s.chrome.layoutLegend(pos, plotSize, &s.chart.options, s.names(), s.colors(pal), pal.foreground)
	s.layoutOverlays(pal)

	s.overlay.Move(fyne.NewPos(0, 0))
	s.overlay.Resize(size)
}

// scheme returns the color scheme used for the series.
func (s *scatterRenderer) scheme(pal palette) Scheme {
	if s.chart.options.scheme != nil {
		return s.chart.options.scheme
	}
	return pal.series
}

func (s *scatterRenderer) names() []string {
	all := s.chart.drawSeries()
	names := make([]string, len(all))
	for i, series := range all {
		names[i] = series.Name
	}
	return names
}

func (s *scatterRenderer) colors(pal palette) []color.Color {
	scheme := s.scheme(pal)
	all := s.chart.drawSeries()
	colors := make([]color.Color, len(all))
	for i, series := range all {
		colors[i] = scheme.ColorAt(i)
		if series.Color != nil {
			colors[i] = series.Color
		}
		if i == 0 && s.chart.options.lineColor != nil {
			colors[i] = s.chart.options.lineColor
		}
	}
	return colors
}

func (s *scatterRenderer) palette() palette {
	theme := s.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}

// layoutOverlays places the overlay lines above the chart data.
func (s *scatterRenderer) layoutOverlays(pal palette) {
	pos, size := s.chrome.plotRect(s.size)
	all := s.chart.drawSeries()
	rawMinX, rawMaxX := xRange(all)
	minX, maxX, _ := axisRange(rawMinX, rawMaxX, 4)
	rawMinY, rawMaxY := yRange(all, false)
	minY, maxY, _ := axisRange(rawMinY, rawMaxY, 4)

	mapper := func(sample Sample) fyne.Position {
		return s.dataPosition(sample, pos, size, minX, maxX, minY, maxY)
	}

	colors := s.colors(pal)
	s.lines.box.Resize(s.size)
	if len(s.chart.overlays) == 0 {
		s.lines.box.Hide()
	} else {
		s.lines.box.Show()
	}
	s.lines.layout(s.chart.overlays, colors[len(s.chart.series):], s.chart.options.lineWidth, mapper)
}

func (s *scatterRenderer) raster(w, h int) image.Image {
	s.chart.locker.Lock()
	defer s.chart.locker.Unlock()

	all := s.chart.drawSeries()
	if len(all) == 0 || w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	pal := s.palette()
	colors := s.colors(pal)

	rawMinX, rawMaxX := xRange(all)
	minX, maxX, _ := axisRange(rawMinX, rawMaxX, 4)
	rawMinY, rawMaxY := yRange(all, false)
	minY, maxY, _ := axisRange(rawMinY, rawMaxY, 4)
	spanX, spanY := maxX-minX, maxY-minY
	if spanX == 0 {
		spanX = 1
	}
	if spanY == 0 {
		spanY = 1
	}

	radius := float64(s.chart.options.pointRadius) * float64(scaling(s.image))
	pad := radius + 1
	scanner := s.cache.scannerFor(w, h)
	filler := createFiller(scanner)

	scaleX := func(value float64) float64 {
		return pad + (value-minX)/spanX*(float64(w)-2*pad)
	}
	scaleY := func(value float64) float64 {
		return pad + (maxY-value)/spanY*(float64(h)-2*pad)
	}

	for index, series := range s.chart.series {
		if len(series.Samples) == 0 {
			continue
		}
		filler.SetColor(colors[index])
		for _, sample := range series.Samples {
			rasterx.AddCircle(scaleX(sample.X), scaleY(sample.Y), radius, filler)
		}
		filler.Draw()
		filler.Clear()
	}

	return s.cache.image()
}
