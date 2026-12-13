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

var _ fyne.WidgetRenderer = (*scatterRenderer)(nil) // ensure that the interface is respected
var _ Rasterizer = (*scatterRenderer)(nil)          // ensure that the interface is respected
var _ Overlayable = (*scatterRenderer)(nil)

// scatterRenderer draws the data as a cloud of points, one color per series, with
// the same grid and labels as the other cartesian charts.
type scatterRenderer struct {
	chart      *Chart
	image      *canvas.Raster
	chrome     *chartChrome
	overlay    *fyne.Container
	cache      rasterCache
	size       fyne.Size
	rasterSize fyne.Size
}

func newScatterRenderer(c *Chart) *scatterRenderer {
	s := &scatterRenderer{
		chart:   c,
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
	return []fyne.CanvasObject{s.chrome.box, s.overlay}
}

func (s *scatterRenderer) Overlay() *fyne.Container {
	return s.overlay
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
	xMin, xMax, yMin, yMax, xTicks, yTicks := s.ranges()
	s.chrome.layoutValues(size, xMin, xMax, yMin, yMax, xTicks, yTicks, s.chart.options, pal)

	pos, plotSize := s.chrome.plotRect(size)
	s.chrome.layoutLegend(pos, plotSize, s.chart.options, s.names(), s.colors(pal), pal.foreground)

	s.overlay.Move(fyne.NewPos(0, 0))
	s.overlay.Resize(size)
}

// ranges returns the extents of the data and the ticks of both axes.
func (s *scatterRenderer) ranges() (xMin, xMax, yMin, yMax float64, xTicks, yTicks []float64) {
	if len(s.chart.scatter) == 0 {
		min, max, ticks := axisRange(s.chart.data, true, 4)
		xMax = 0
		for _, line := range s.chart.data {
			if float64(len(line)-1) > xMax {
				xMax = float64(len(line) - 1)
			}
		}
		return 0, xMax, min, max, nil, ticks
	}

	xMin, xMax = math.Inf(1), math.Inf(-1)
	yMin, yMax = math.Inf(1), math.Inf(-1)
	for _, series := range s.chart.scatter {
		for _, sample := range series.Samples {
			xMin = math.Min(xMin, sample.X)
			xMax = math.Max(xMax, sample.X)
			yMin = math.Min(yMin, sample.Y)
			yMax = math.Max(yMax, sample.Y)
		}
	}
	if math.IsInf(xMin, 1) {
		return 0, 1, 0, 1, nil, nil
	}

	xTicks = niceTicks(xMin, xMax, 4)
	xMin, xMax = xTicks[0], xTicks[len(xTicks)-1]
	yTicks = niceTicks(yMin, yMax, 4)
	yMin, yMax = yTicks[0], yTicks[len(yTicks)-1]
	return xMin, xMax, yMin, yMax, xTicks, yTicks
}

func (s *scatterRenderer) names() []string {
	if len(s.chart.scatter) > 0 {
		names := make([]string, len(s.chart.scatter))
		for i, series := range s.chart.scatter {
			names[i] = series.Name
		}
		return names
	}
	return s.chart.options.SeriesNames
}

func (s *scatterRenderer) colors(pal palette) []color.Color {
	count := len(s.chart.scatter)
	if count == 0 {
		count = len(s.chart.data)
	}
	colors := make([]color.Color, count)
	for i := range colors {
		colors[i] = pal.series.ColorAt(i)
		if i == 0 && s.chart.options.LineColor != nil {
			colors[i] = s.chart.options.LineColor
		}
	}
	return colors
}

func (s *scatterRenderer) palette() palette {
	theme := s.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}

func (s *scatterRenderer) raster(w, h int) image.Image {
	s.chart.locker.Lock()
	defer s.chart.locker.Unlock()

	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	radius := float64(s.chart.options.PointRadius) * float64(scaling(s.image))
	pad := radius + 1
	scanner := s.cache.scannerFor(w, h)
	filler := createFiller(scanner)

	// all the points of a series are added to the same filler, Draw composites
	// the whole image so it must be called once per color, not once per point
	drawSeries := func(col color.Color, points func(add func(x, y float64))) {
		filler.SetColor(col)
		points(func(x, y float64) {
			rasterx.AddCircle(x, y, radius, filler)
		})
		filler.Draw()
		filler.Clear()
	}

	if len(s.chart.scatter) > 0 {
		pal := s.palette()
		xMin, xMax, yMin, yMax, _, _ := s.ranges()
		scaleX := func(value float64) float64 {
			return pad + (value-xMin)/(xMax-xMin)*(float64(w)-2*pad)
		}
		scaleY := func(value float64) float64 {
			return pad + (yMax-value)/(yMax-yMin)*(float64(h)-2*pad)
		}

		for index, series := range s.chart.scatter {
			col := pal.series.ColorAt(index)
			if index == 0 && s.chart.options.LineColor != nil {
				col = s.chart.options.LineColor
			}
			series := series
			drawSeries(col, func(add func(x, y float64)) {
				for _, sample := range series.Samples {
					add(scaleX(sample.X), scaleY(sample.Y))
				}
			})
		}
		return s.cache.image()
	}

	if len(s.chart.data) == 0 || len(s.chart.data[0]) == 0 {
		return image.NewAlpha(image.Rect(0, 0, w, h))
	}

	pal := s.palette()
	min, max, _ := axisRange(s.chart.data, true, 4)
	scaleY := func(value float64) float64 {
		return pad + (max-value)/(max-min)*(float64(h)-2*pad)
	}

	for index, data := range s.chart.data {
		col := pal.series.ColorAt(index)
		if index == 0 && s.chart.options.LineColor != nil {
			col = s.chart.options.LineColor
		}
		steps := (float64(w) - 2*pad) / math.Max(1, float64(len(data)-1))
		data := data
		drawSeries(col, func(add func(x, y float64)) {
			for i, value := range data {
				add(pad+float64(i)*steps, scaleY(float64(value)))
			}
		})
	}

	return s.cache.image()
}
