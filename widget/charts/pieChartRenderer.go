package charts

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

var _ fyne.WidgetRenderer = (*pieChartRenderer)(nil)
var _ Pointable = (*pieChartRenderer)(nil)
var _ Overlayable = (*pieChartRenderer)(nil)
var _ Rasterizer = (*pieChartRenderer)(nil)

type pieChartRenderer struct {
	chart      *Chart
	image      *canvas.Raster
	overlay    *fyne.Container
	legend     *chartLegend
	cache      rasterCache
	size       fyne.Size
	rasterSize fyne.Size
}

func newPieChartRenderer(chart *Chart) *pieChartRenderer {
	p := &pieChartRenderer{
		chart:   chart,
		overlay: container.NewWithoutLayout(),
		legend:  newLegend(),
	}

	p.image = canvas.NewRaster(p.raster)

	return p
}

// values returns the values of the slices, from the slices or from the raw data.
func (p *pieChartRenderer) values() []float32 {
	if len(p.chart.slices) > 0 {
		values := make([]float32, len(p.chart.slices))
		for i, slice := range p.chart.slices {
			values[i] = float32(slice.Value)
		}
		return values
	}
	if len(p.chart.data) == 0 {
		return nil
	}
	return p.chart.data[0]
}

// series returns the names and the colors of the slices.
func (p *pieChartRenderer) series(pal palette) (names []string, colors []color.Color) {
	values := p.values()
	scheme := p.chart.options.Scheme
	if scheme == nil {
		scheme = pal.series
	}

	for i := range values {
		name := ""
		if i < len(p.chart.slices) {
			name = p.chart.slices[i].Name
		}
		if name == "" {
			name = fmt.Sprintf("Slice %d", i+1)
		}
		names = append(names, name)
		colors = append(colors, scheme.ColorAt(i))
	}
	return names, colors
}

func (*pieChartRenderer) AtIndex(_, i int) *DataInfo {
	//TODO
	return nil
}

func (p *pieChartRenderer) AtPointer(pos fyne.PointEvent) []DataInfo {
	data := p.values() // only one series is possible with pie chart
	total := p.sum(data)
	w := p.image.Size().Width
	h := p.image.Size().Height
	center := fyne.NewPos(w/2, h/2)
	r := (math.Min(float64(w), float64(h)) / 2) - float64(p.chart.options.LineWidth)*2
	currAngle := 0.0
	for _, d := range data {
		angle := p.getAngle(total, d)
		y := h - pos.Position.Y
		if p.pointInSector(r, center, fyne.NewPos(pos.Position.X, y), angle, currAngle) {
			point := DataInfo{}
			point.Value = d

			// data coord is in the "inner middle" of the pie slice
			// so we need to calculate the bisector axis and get
			// x and y at the center of the radius
			bisector := currAngle + angle/2
			r /= 2
			px := center.X + float32(r*math.Cos((bisector-90)*math.Pi/180))
			py := center.Y + float32(r*math.Sin((bisector-90)*math.Pi/180))
			point.Position = fyne.NewPos(px, py)

			return []DataInfo{point}
		}
		currAngle += angle
	}
	return []DataInfo{}
}

func (pieChartRenderer) Destroy() {}

func (p *pieChartRenderer) Image() *canvas.Raster {
	return p.image
}

func (p *pieChartRenderer) Layout(size fyne.Size) {
	p.size = size
	p.layoutSize(size)
	if p.rasterSize != size {
		p.rasterSize = size
		p.image.Refresh()
	}
}

func (p *pieChartRenderer) layoutSize(size fyne.Size) {
	pal := p.palette()
	names, colors := p.series(pal)
	legendSize := p.legend.layout(names, colors, pal.foreground)
	p.legend.box.Resize(legendSize)

	legendWidth := float32(0)
	if legendSize.Width > 0 {
		legendWidth = legendSize.Width + 16
	}

	p.image.Move(fyne.NewPos(0, 0))
	p.image.Resize(fyne.NewSize(size.Width-legendWidth, size.Height))
	p.legend.box.Move(fyne.NewPos(size.Width-legendWidth+8, (size.Height-legendSize.Height)/2))

	p.overlay.Move(fyne.NewPos(0, 0))
	p.overlay.Resize(size)
}

func (p *pieChartRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 200)
}

func (p *pieChartRenderer) Refresh() {
	if p.size.Width == 0 {
		return
	}
	p.layoutSize(p.size)
	p.image.Refresh()
	p.overlay.Refresh()
}

func (p *pieChartRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{p.image, p.legend.box, p.overlay}
}

func (p *pieChartRenderer) Overlay() *fyne.Container {
	return p.overlay
}

func (p *pieChartRenderer) raster(w, h int) image.Image {

	p.chart.locker.Lock()
	defer p.chart.locker.Unlock()

	data := p.values()
	if len(data) == 0 {
		return image.NewAlpha(image.Rect(0, 0, w, h))
	}
	if w == 0 || h == 0 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	scanner := p.cache.scannerFor(w, h)
	scanner.SetColor(color.Transparent)
	var angle float64
	cx, cy := float64(w)/2, float64(h)/2
	r := (math.Min(float64(w), float64(h)) / 2) - float64(p.chart.options.LineWidth)*2
	px, py := cx, cy-r // start on the right side
	total := p.sum(data)

	pal := p.palette()
	scheme := p.chart.options.Scheme
	if scheme == nil {
		scheme = pal.series
	}

	filler := createFiller(scanner)
	for i, d := range data {
		col := scheme.ColorAt(i)

		filler.SetColor(col)
		angle += p.getAngle(total, d)
		px, py = p.piePart(cx, cy, px, py, r, angle, filler)
	}

	if p.chart.options.LineWidth > 0 {
		separator := p.chart.options.LineColor
		if separator == nil {
			separator = pal.background
		}
		stroker := rasterx.NewStroker(w, h, scanner)
		stroker.SetStroke(fixed.Int26_6(64*float64(p.chart.options.LineWidth*scaling(p.image))), 64, nil, nil, nil, rasterx.ArcClip)
		px, py = cx, cy-r
		angle = 0.0
		for _, d := range data {
			stroker.SetColor(separator)
			angle += p.getAngle(total, d)
			px, py = p.piePart(cx, cy, px, py, r, angle, stroker)
		}
	}

	return p.cache.image()
}

func (*pieChartRenderer) sum(data []float32) float64 {
	var sum float32
	for _, d := range data {
		sum += d
	}
	return float64(sum)
}

func (*pieChartRenderer) getAngle(sum float64, d float32) float64 {
	return 360.0 * float64(d) / sum
}

func (*pieChartRenderer) piePart(cx, cy, fx, fy, r, angle float64, ra rasterx.Adder) (float64, float64) {
	rot := (angle - 90) * math.Pi / 180.0
	px := cx + r*math.Cos(rot)
	py := cy + r*math.Sin(rot)

	points := []float64{r, r, 0, 1, 0, fx, fy}
	ra.Start(rasterx.ToFixedP(px, py))
	rasterx.AddArc(points, cx, cy, px, py, ra)
	ra.Line(rasterx.ToFixedP(cx, cy))
	ra.Stop(true)
	ra.(rasterx.Scanner).Draw()
	ra.(rasterx.Scanner).Clear()

	return px, py
}

func (p *pieChartRenderer) pointInSector(radius float64, center, pos fyne.Position, dataAngle, startAngle float64) bool {
	x, y := float64(pos.X-center.X), float64(pos.Y-center.Y)
	endAngle := startAngle + dataAngle
	polarRadius := math.Sqrt(x*x + y*y)

	// angle should be in range [0, 2*pi]
	angle := math.Atan2(y, x) * 360 / (2 * math.Pi)
	angle = -(angle - 90)
	if angle < 0 {
		angle += 360
	}

	return angle >= startAngle && angle <= endAngle && polarRadius < radius
}

func (p *pieChartRenderer) palette() palette {
	theme := p.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	return newPalette(theme, variant)
}
