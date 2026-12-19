package charts

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

var _ fyne.WidgetRenderer = (*pieChartRenderer)(nil)
var _ Pointable = (*pieChartRenderer)(nil)
var _ Overlayable = (*pieChartRenderer)(nil)
var _ Rasterizer = (*pieChartRenderer)(nil)

type pieChartRenderer struct {
	chart     *Chart
	image     *canvas.Raster
	overlay   *fyne.Container
	legend    *chartLegend
	labels    *fyne.Container
	labelList []*sliceLabel
	cache     rasterCache
	size      fyne.Size
}

// sliceLabel is the label of one slice, with its two leader lines.
type sliceLabel struct {
	line *canvas.Line
	flat *canvas.Line
	text *canvas.Text
}

func newPieChartRenderer(chart *Chart) *pieChartRenderer {
	p := &pieChartRenderer{
		chart:   chart,
		overlay: container.NewWithoutLayout(),
		legend:  newLegend(),
		labels:  container.NewWithoutLayout(),
	}
	p.image = canvas.NewRaster(p.raster)
	return p
}

// values returns the values of the slices.
func (p *pieChartRenderer) values() []float64 {
	values := make([]float64, len(p.chart.slices))
	for i, slice := range p.chart.slices {
		values[i] = slice.Value
	}
	return values
}

// names returns the name of each slice.
func (p *pieChartRenderer) names() []string {
	names := make([]string, len(p.chart.slices))
	for i, slice := range p.chart.slices {
		names[i] = slice.Name
		if names[i] == "" {
			names[i] = fmt.Sprintf("Slice %d", i+1)
		}
	}
	return names
}

// scheme returns the color scheme used for the slices.
func (p *pieChartRenderer) scheme(pal palette) Scheme {
	if p.chart.options.scheme != nil {
		return p.chart.options.scheme
	}
	return pal.series
}

// colors returns the color of each slice.
func (p *pieChartRenderer) colors(pal palette) []color.Color {
	scheme := p.scheme(pal)
	colors := make([]color.Color, len(p.chart.slices))
	for i, slice := range p.chart.slices {
		colors[i] = scheme.ColorAt(i)
		if slice.Color != nil {
			colors[i] = slice.Color
		}
	}
	return colors
}

func (*pieChartRenderer) sum(values []float64) float64 {
	var sum float64
	for _, value := range values {
		sum += value
	}
	return sum
}

func (*pieChartRenderer) getAngle(sum, value float64) float64 {
	return 360.0 * value / sum
}

func (p *pieChartRenderer) AtIndex(_, index int) *DataInfo {
	p.chart.locker.Lock()
	defer p.chart.locker.Unlock()
	return p.indexLocked(index)
}

// indexLocked returns the data of a slice. The caller must hold the chart lock.
func (p *pieChartRenderer) indexLocked(index int) *DataInfo {
	if index < 0 || index >= len(p.chart.slices) {
		return nil
	}
	values := p.values()
	total := p.sum(values)

	var angle, start float64
	for i, value := range values {
		next := p.getAngle(total, value)
		if i == index {
			angle, start = next, angle
			break
		}
		angle += next
	}

	w := p.image.Size().Width
	h := p.image.Size().Height
	radius := (math.Min(float64(w), float64(h)) / 2) - float64(p.chart.options.lineWidth)*2
	bisector := start + angle/2
	position := fyne.NewPos(
		w/2+float32(radius*0.5*math.Cos((bisector-90)*math.Pi/180)),
		h/2+float32(radius*0.5*math.Sin((bisector-90)*math.Pi/180)),
	)
	return &DataInfo{
		Value:    float32(p.chart.slices[index].Value),
		Series:   0,
		Index:    index,
		Position: position,
	}
}

// AtPointer returns the slice pointed by the pointer.
func (p *pieChartRenderer) AtPointer(pos fyne.PointEvent) []DataInfo {
	p.chart.locker.Lock()
	defer p.chart.locker.Unlock()

	values := p.values()
	total := p.sum(values)
	if total == 0 {
		return nil
	}

	w := p.image.Size().Width
	h := p.image.Size().Height
	center := fyne.NewPos(w/2, h/2)
	radius := (math.Min(float64(w), float64(h)) / 2) - float64(p.chart.options.lineWidth)*2

	var currentAngle float64
	for i, value := range values {
		angle := p.getAngle(total, value)
		if p.pointInSector(radius, center, fyne.NewPos(pos.Position.X, h-pos.Position.Y), angle, currentAngle) {
			info := p.indexLocked(i)
			if info == nil {
				return nil
			}
			return []DataInfo{*info}
		}
		currentAngle += angle
	}
	return nil
}

// hoverColor returns the color of a slice.
func (p *pieChartRenderer) hoverColor(index int) color.Color {
	colors := p.colors(p.palette())
	if index < 0 || index >= len(colors) {
		return nil
	}
	return colors[index]
}

func (pieChartRenderer) Destroy() {}

func (p *pieChartRenderer) Image() *canvas.Raster {
	return p.image
}

func (p *pieChartRenderer) Layout(size fyne.Size) {
	p.size = size
	p.layoutSize(size)
}

func (p *pieChartRenderer) layoutSize(size fyne.Size) {
	pal := p.palette()
	names := p.names()
	if !p.chart.options.legend {
		names = nil
	}
	legendSize := p.legend.layout(names, p.colors(pal), pal.foreground)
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

	p.layoutLabels(fyne.NewSize(size.Width-legendWidth, size.Height))
}

func (p *pieChartRenderer) MinSize() fyne.Size {
	return p.chart.options.minSize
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
	return []fyne.CanvasObject{p.image, p.labels, p.legend.box, p.overlay}
}

func (p *pieChartRenderer) Overlay() *fyne.Container {
	return p.overlay
}

// labelAt returns the label of the slice at the given index, creating it if needed.
func (p *pieChartRenderer) labelAt(index int) *sliceLabel {
	for len(p.labelList) <= index {
		label := &sliceLabel{
			line: canvas.NewLine(color.Transparent),
			flat: canvas.NewLine(color.Transparent),
			text: canvas.NewText("", color.Transparent),
		}
		p.labelList = append(p.labelList, label)
		p.labels.Add(label.line)
		p.labels.Add(label.flat)
		p.labels.Add(label.text)
	}
	return p.labelList[index]
}

// layoutLabels places the slice labels around the pie, with leader lines.
func (p *pieChartRenderer) layoutLabels(size fyne.Size) {
	values := p.values()
	total := p.sum(values)
	if !p.chart.options.sliceLabels || total == 0 || size.Width < 2 || size.Height < 2 {
		p.hideLabels(0)
		return
	}

	pal := p.palette()
	textSize := theme.TextSize() - 3
	cx, cy := size.Width/2, size.Height/2
	radius := float32(math.Min(float64(size.Width), float64(size.Height))/2 - float64(p.chart.options.lineWidth)*2)
	if radius <= 0 {
		p.hideLabels(0)
		return
	}

	type entry struct {
		index  int
		anchor fyne.Position
		elbow  float32
		y      float32
		right  bool
	}

	left, right := []entry{}, []entry{}
	var angle float64
	for i, value := range values {
		sliceAngle := p.getAngle(total, value)
		mid := angle + sliceAngle/2
		angle += sliceAngle

		rot := (mid - 90) * math.Pi / 180
		cos, sin := math.Cos(rot), math.Sin(rot)
		entry := entry{
			index:  i,
			anchor: fyne.NewPos(cx+radius*0.95*float32(cos), cy+radius*0.95*float32(sin)),
			elbow:  cx + radius*1.14*float32(cos),
			y:      cy + radius*1.14*float32(sin),
			right:  cos >= 0,
		}
		if entry.right {
			right = append(right, entry)
		} else {
			left = append(left, entry)
		}
	}

	// spread the labels of each side, so they do not overlap
	spread := func(entries []entry) {
		sort.Slice(entries, func(i, j int) bool { return entries[i].y < entries[j].y })
		gap := textSize + 4
		for i := 1; i < len(entries); i++ {
			if entries[i].y < entries[i-1].y+gap {
				entries[i].y = entries[i-1].y + gap
			}
		}
	}
	spread(left)
	spread(right)

	// keep the labels inside the chart
	maxY := size.Height - textSize - 2
	for i := range left {
		if left[i].y > maxY {
			left[i].y = maxY
		}
	}
	for i := range right {
		if right[i].y > maxY {
			right[i].y = maxY
		}
	}

	colors := p.colors(pal)
	placed := 0
	for _, entries := range [][]entry{left, right} {
		for _, entry := range entries {
			label := p.labelAt(entry.index)

			label.line.Position1 = entry.anchor
			label.line.Position2 = fyne.NewPos(entry.elbow, entry.y)
			label.line.StrokeColor = pal.muted
			label.line.StrokeWidth = 1
			label.line.Show()

			end := entry.elbow + 10
			if !entry.right {
				end = entry.elbow - 10
			}
			label.flat.Position1 = fyne.NewPos(entry.elbow, entry.y)
			label.flat.Position2 = fyne.NewPos(end, entry.y)
			label.flat.StrokeColor = pal.muted
			label.flat.StrokeWidth = 1
			label.flat.Show()

			name := p.names()[entry.index]
			label.text.Text = fmt.Sprintf("%s %.0f%%", name, values[entry.index]/total*100)
			label.text.TextSize = textSize
			label.text.Color = colors[entry.index]
			label.text.Resize(label.text.MinSize())

			x := end + 4
			if !entry.right {
				x = end - 4 - label.text.MinSize().Width
			}
			label.text.Move(fyne.NewPos(x, entry.y-textSize/2))
			label.text.Show()
			placed++
		}
	}
	p.hideLabels(placed)
}

// hideLabels hides the labels from the given index.
func (p *pieChartRenderer) hideLabels(index int) {
	for i := index; i < len(p.labelList); i++ {
		p.labelList[i].line.Hide()
		p.labelList[i].flat.Hide()
		p.labelList[i].text.Hide()
	}
}

func (p *pieChartRenderer) raster(w, h int) image.Image {
	p.chart.locker.Lock()
	defer p.chart.locker.Unlock()

	if len(p.chart.slices) == 0 || w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	values := p.values()
	total := p.sum(values)
	if total == 0 {
		return image.NewAlpha(image.Rect(0, 0, w, h))
	}

	pal := p.palette()
	colors := p.colors(pal)
	separator := p.chart.options.lineColor
	if separator == nil {
		separator = pal.background
	}

	scanner := p.cache.scannerFor(w, h)
	scanner.SetColor(color.Transparent)

	cx, cy := float64(w)/2, float64(h)/2
	r := (math.Min(float64(w), float64(h)) / 2) - float64(p.chart.options.lineWidth)*2
	px, py := cx, cy-r

	filler := createFiller(scanner)
	start := 0.0
	for i, value := range values {
		if value <= 0 {
			continue
		}
		sliceAngle := p.getAngle(total, value)
		end := start + sliceAngle
		filler.SetColor(colors[i])
		if isFullCircle(sliceAngle) {
			p.drawFullCircle(cx, cy, r, filler)
			px, py = cx, cy-r
		} else {
			px, py = p.piePart(cx, cy, px, py, r, end, filler)
		}
		start = end
	}

	if p.chart.options.lineWidth > 0 {
		stroker := rasterx.NewStroker(w, h, scanner)
		stroker.SetStroke(fixed.Int26_6(64*float64(p.chart.options.lineWidth*scaling(p.image))), 64, nil, nil, nil, rasterx.ArcClip)
		px, py = cx, cy-r
		start = 0.0
		for _, value := range values {
			if value <= 0 {
				continue
			}
			sliceAngle := p.getAngle(total, value)
			end := start + sliceAngle
			stroker.SetColor(separator)
			if isFullCircle(sliceAngle) {
				p.drawFullCircle(cx, cy, r, stroker)
				px, py = cx, cy-r
			} else {
				px, py = p.piePart(cx, cy, px, py, r, end, stroker)
			}
			start = end
		}
	}

	return p.cache.image()
}

// isFullCircle reports whether a slice covers the whole pie.
func isFullCircle(sliceAngle float64) bool {
	return sliceAngle >= 360-1e-6
}

// drawFullCircle draws a whole disc or its outline, because an arc from a point
// to itself has no sweep.
func (p *pieChartRenderer) drawFullCircle(cx, cy, r float64, ra rasterx.Adder) {
	rasterx.AddCircle(cx, cy, r, ra)
	ra.(rasterx.Scanner).Draw()
	ra.(rasterx.Scanner).Clear()
}

func (p *pieChartRenderer) piePart(cx, cy, fx, fy, r, angle float64, ra rasterx.Adder) (float64, float64) {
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
