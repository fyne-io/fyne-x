package charts

import (
	"image"
	"image/color"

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
	chart      *Chart
	image      *canvas.Raster
	chrome     *chartChrome
	overlay    *fyne.Container
	cache      rasterCache
	size       fyne.Size
	rasterSize fyne.Size
}

func newLineChartRenderer(p *Chart) *lineChartRenderer {
	l := &lineChartRenderer{
		chart:   p,
		overlay: container.NewWithoutLayout(),
	}
	l.image = canvas.NewRaster(l.raster)
	l.chrome = newChrome(l.image)
	return l
}

func (l *lineChartRenderer) AtIndex(dataline, index int) *DataInfo {
	l.chart.locker.Lock()
	defer l.chart.locker.Unlock()

	if dataline < 0 || dataline >= len(l.chart.data) {
		return nil
	}
	line := l.chart.data[dataline]
	if index < 0 || index >= len(line) {
		return nil
	}

	pos, size := l.chrome.plotRect(l.size)
	min, max, _ := axisRange(l.chart.data, true, 4)
	span := max - min

	step := size.Width / float32(len(line)-1)
	return &DataInfo{
		Value: line[index],
		Position: fyne.NewPos(
			pos.X+float32(index)*step,
			pos.Y+size.Height*float32((max-float64(line[index]))/span),
		),
	}
}

// AtPointer returns the data value and position of each line, close to the
// given pointer position.
func (l *lineChartRenderer) AtPointer(event fyne.PointEvent) []DataInfo {
	l.chart.locker.Lock()
	defer l.chart.locker.Unlock()

	if len(l.chart.data) == 0 {
		return nil
	}

	pos, size := l.chrome.plotRect(l.size)
	relative := (event.Position.X - pos.X) / size.Width
	if relative < 0 {
		relative = 0
	}
	if relative > 1 {
		relative = 1
	}

	points := make([]DataInfo, 0, len(l.chart.data))
	for _, line := range l.chart.data {
		if len(line) < 2 {
			continue
		}
		index := int(relative * float32(len(line)-1))
		near := DataInfo{
			Value: line[index],
			Position: fyne.NewPos(
				pos.X+float32(index)*(size.Width/float32(len(line)-1)),
				0,
			),
		}
		points = append(points, near)
	}
	return points
}

func (l *lineChartRenderer) Destroy() {}

func (l *lineChartRenderer) Layout(size fyne.Size) {
	l.size = size
	pal := l.palette()
	min, max, ticks := axisRange(l.chart.data, true, 4)
	l.chrome.layoutCategories(size, min, max, ticks, l.chart.options, pal)
	pos, plotSize := l.chrome.plotRect(size)
	l.chrome.layoutLegend(pos, plotSize, l.chart.options, l.chart.options.SeriesNames, l.seriesColors(pal), pal.foreground)
	l.overlay.Move(fyne.NewPos(0, 0))
	l.overlay.Resize(size)
	if l.rasterSize != size {
		l.rasterSize = size
		l.image.Refresh()
	}
}

func (l *lineChartRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 200)
}

func (l *lineChartRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{l.chrome.box, l.overlay}
}

func (l *lineChartRenderer) Overlay() *fyne.Container {
	return l.overlay
}

func (l *lineChartRenderer) Refresh() {
	if l.size.Width == 0 {
		return
	}
	pal := l.palette()
	min, max, ticks := axisRange(l.chart.data, true, 4)
	l.chrome.layoutCategories(l.size, min, max, ticks, l.chart.options, pal)
	pos, plotSize := l.chrome.plotRect(l.size)
	l.chrome.layoutLegend(pos, plotSize, l.chart.options, l.chart.options.SeriesNames, l.seriesColors(pal), pal.foreground)
	l.image.Refresh()
	l.chrome.Refresh()
	l.overlay.Refresh()
}

func (l *lineChartRenderer) palette() palette {
	theme := l.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}

// seriesColors returns the color of each data line, from the theme palette.
func (l *lineChartRenderer) seriesColors(pal palette) []color.Color {
	colors := make([]color.Color, len(l.chart.data))
	for i := range colors {
		colors[i] = pal.series.ColorAt(i)
		if i == 0 && l.chart.options.LineColor != nil {
			colors[i] = l.chart.options.LineColor
		}
	}
	return colors
}

func (l *lineChartRenderer) raster(w, h int) image.Image {
	l.chart.locker.Lock()
	defer l.chart.locker.Unlock()

	if len(l.chart.data) == 0 || len(l.chart.data[0]) == 0 {
		return image.NewAlpha(image.Rect(0, 0, w, h))
	}
	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	pal := l.palette()
	min, max, _ := axisRange(l.chart.data, true, 4)
	span := max - min
	scaleY := func(value float64) float64 {
		return float64(h) * (max - value) / span
	}
	zeroY := scaleY(0)

	lineWidth := float64(l.chart.options.LineWidth) * float64(scaling(l.image))
	pad := lineWidth/2 + 1
	scanner := l.cache.scannerFor(w, h)

	for index, data := range l.chart.data {
		points := decimate(data, w)
		if len(points) < 2 {
			continue
		}

		color := pal.series.ColorAt(index)
		if index == 0 && l.chart.options.LineColor != nil {
			color = l.chart.options.LineColor
		}

		steps := (float64(w) - 2*pad) / float64(len(points)-1)

		// filling several lines at the same time makes a muddy result, only the
		// first line is filled when there are several data lines
		if index == 0 && (l.chart.options.Fill || l.chart.options.FillColor != nil) {
			fill := createFiller(scanner)
			fillColor := l.chart.options.FillColor
			if fillColor == nil {
				fillColor = withAlpha(color, 0x26)
			}
			fill.SetColor(fillColor)
			fill.Start(rasterx.ToFixedP(pad, zeroY))
			for i, value := range points {
				fill.Line(rasterx.ToFixedP(pad+float64(i)*steps, scaleY(float64(value))))
			}
			fill.Line(rasterx.ToFixedP(float64(w)-pad, zeroY))
			fill.Stop(true)
			fill.Draw()
		}

		stroke := createStroker(scanner)
		stroke.SetColor(color)
		stroke.SetStroke(
			fixed.Int26_6(64*lineWidth),
			1,
			rasterx.QuadraticCap,
			rasterx.QuadraticCap,
			rasterx.QuadraticGap,
			rasterx.ArcClip)

		stroke.Start(rasterx.ToFixedP(pad, scaleY(float64(points[0]))))
		for i, value := range points {
			stroke.Line(rasterx.ToFixedP(pad+float64(i)*steps, scaleY(float64(value))))
		}
		stroke.Stop(false)
		stroke.Draw()
	}

	return l.cache.image()
}

func (l *lineChartRenderer) Image() *canvas.Raster {
	return l.image
}
