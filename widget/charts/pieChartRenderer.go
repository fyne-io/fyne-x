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

const (
	pieLabelAnchor  = 0.95
	pieLabelElbow   = 1.14
	pieLabelLeader  = 10
	pieLabelTextGap = 4
	pieLabelPadding = 4
)

type pieChartRenderer struct {
	chart        *Chart
	image        *canvas.Raster
	overlay      *fyne.Container
	legend       *chartLegend
	labels       *fyne.Container
	labelList    []*sliceLabel
	labelMeasure []pieLabelMeasure
	cache        rasterCache
	size         fyne.Size
}

// sliceLabel is the label of one slice, with its two leader lines.
type sliceLabel struct {
	line *canvas.Line
	flat *canvas.Line
	text *canvas.Text
}

// pieLabelMeasure caches the measured width of a slice label for a text size.
type pieLabelMeasure struct {
	text  string
	size  float32
	width float32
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

// labelWidth returns the measured width of a slice label, reusing the cached
// value when the text and size have not changed.
func (p *pieChartRenderer) labelWidth(index int, label string, textSize float32) float64 {
	for len(p.labelMeasure) <= index {
		p.labelMeasure = append(p.labelMeasure, pieLabelMeasure{})
	}
	cached := &p.labelMeasure[index]
	if cached.text != label || cached.size != textSize {
		cached.text = label
		cached.size = textSize
		cached.width = fyne.MeasureText(label, textSize, fyne.TextStyle{}).Width
	}
	return float64(cached.width)
}

// pieGeometry returns the center and radius of the pie inside the given
// drawing area, and whether the slice labels fit around it. When slice labels
// do not fit, the radius falls back to the space without labels and the caller
// hides them.
func (p *pieChartRenderer) pieGeometry(size fyne.Size) (fyne.Position, float64, bool) {
	center := fyne.NewPos(size.Width/2, size.Height/2)
	width, height := float64(size.Width), float64(size.Height)
	baseRadius := math.Min(width, height)/2 - float64(p.chart.options.lineWidth)*2
	if baseRadius <= 0 {
		return center, 0, false
	}
	if !p.chart.options.sliceLabels {
		return center, baseRadius, false
	}

	// Non-positive slices are not skipped here yet; see Slice.Value.
	values := p.values()
	total := p.sum(values)
	if len(values) == 0 || total == 0 {
		return center, baseRadius, false
	}
	names := p.names()
	textSize := theme.TextSize() - 3
	labelOverhead := float64(pieLabelLeader + pieLabelTextGap + pieLabelPadding)
	maxRadius := baseRadius
	angle := 0.0
	for i, value := range values {
		sliceAngle := p.getAngle(total, value)
		mid := angle + sliceAngle/2
		angle += sliceAngle

		label := fmt.Sprintf("%s %.0f%%", names[i], value/total*100)
		textWidth := p.labelWidth(i, label, textSize)
		available := width/2 - labelOverhead - textWidth
		if available <= 0 {
			return center, baseRadius, false
		}
		reach := math.Abs(math.Cos((mid-90)*math.Pi/180)) * pieLabelElbow
		if reach > 1e-6 {
			if limit := available / reach; limit < maxRadius {
				maxRadius = limit
			}
		}
	}
	if maxRadius <= float64(p.chart.options.lineWidth)*2+1 {
		return center, baseRadius, false
	}
	return center, maxRadius, true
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

	center, radius, _ := p.pieGeometry(p.image.Size())
	bisector := start + angle/2
	pos := p.image.Position()
	position := fyne.NewPos(
		pos.X+center.X+float32(radius*0.5*math.Cos((bisector-90)*math.Pi/180)),
		pos.Y+center.Y+float32(radius*0.5*math.Sin((bisector-90)*math.Pi/180)),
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

	size := p.image.Size()
	center, radius, _ := p.pieGeometry(size)
	imagePos := p.image.Position()
	local := fyne.NewPos(pos.Position.X-imagePos.X, size.Height-(pos.Position.Y-imagePos.Y))

	var currentAngle float64
	for i, value := range values {
		angle := p.getAngle(total, value)
		if p.pointInSector(radius, center, local, angle, currentAngle) {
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

	position := p.chart.options.legendPosition
	if position != LegendLeft {
		position = LegendRight
	}
	drawWidth := size.Width - legendWidth
	if drawWidth < 1 {
		drawWidth = 1
	}
	drawSize := fyne.NewSize(drawWidth, size.Height)
	imagePos := fyne.NewPos(0, 0)
	if position == LegendLeft {
		imagePos.X = legendWidth
	}
	p.image.Move(imagePos)
	p.image.Resize(drawSize)
	p.labels.Move(imagePos)
	p.labels.Resize(drawSize)

	if position == LegendLeft {
		p.legend.box.Move(fyne.NewPos(8, max(0, (size.Height-legendSize.Height)/2)))
	} else {
		p.legend.box.Move(fyne.NewPos(size.Width-legendWidth+8, max(0, (size.Height-legendSize.Height)/2)))
	}

	p.overlay.Move(fyne.NewPos(0, 0))
	p.overlay.Resize(size)

	p.layoutLabels(drawSize)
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

	center, radius, labelsFit := p.pieGeometry(size)
	if !labelsFit || radius <= 0 {
		p.hideLabels(0)
		return
	}

	pal := p.palette()
	names := p.names()
	colors := p.colors(pal)
	textSize := theme.TextSize() - 3
	labelHeight := fyne.MeasureText("Ag", textSize, fyne.TextStyle{}).Height
	cx, cy := center.X, center.Y
	r := float32(radius)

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
			anchor: fyne.NewPos(cx+r*pieLabelAnchor*float32(cos), cy+r*pieLabelAnchor*float32(sin)),
			elbow:  cx + r*pieLabelElbow*float32(cos),
			y:      cy + r*pieLabelElbow*float32(sin),
			right:  cos >= 0,
		}
		if entry.right {
			right = append(right, entry)
		} else {
			left = append(left, entry)
		}
	}

	// spread the labels of each side, so they do not overlap and stay inside
	// the chart vertically
	minY := labelHeight/2 + 2
	maxY := size.Height - labelHeight/2 - 2
	if maxY < minY {
		mid := (minY + maxY) / 2
		minY, maxY = mid, mid
	}
	spread := func(entries []entry) {
		if len(entries) == 0 {
			return
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].y < entries[j].y })
		gap := labelHeight + 4
		for i := 1; i < len(entries); i++ {
			if entries[i].y < entries[i-1].y+gap {
				entries[i].y = entries[i-1].y + gap
			}
		}
		if entries[len(entries)-1].y > maxY {
			entries[len(entries)-1].y = maxY
			for i := len(entries) - 2; i >= 0; i-- {
				if entries[i].y > entries[i+1].y-gap {
					entries[i].y = entries[i+1].y - gap
				}
			}
		}
		if entries[0].y < minY {
			entries[0].y = minY
			for i := 1; i < len(entries); i++ {
				if entries[i].y < entries[i-1].y+gap {
					entries[i].y = entries[i-1].y + gap
				}
			}
		}
		for i := range entries {
			entries[i].y = min(max(entries[i].y, minY), maxY)
		}
	}
	spread(left)
	spread(right)

	placed := 0
	for _, entries := range [][]entry{left, right} {
		for _, entry := range entries {
			label := p.labelAt(entry.index)

			label.text.Text = fmt.Sprintf("%s %.0f%%", names[entry.index], values[entry.index]/total*100)
			label.text.TextSize = textSize
			label.text.Color = colors[entry.index]
			label.text.Resize(label.text.MinSize())
			textWidth := label.text.MinSize().Width

			end := entry.elbow + pieLabelLeader
			if !entry.right {
				end = entry.elbow - pieLabelLeader
			}
			x := end + pieLabelTextGap
			if !entry.right {
				x = end - pieLabelTextGap - textWidth
			}
			// keep the text inside the chart and point the flat line at its edge
			if x < 2 {
				x = 2
				if !entry.right {
					end = x + textWidth + pieLabelTextGap
				}
			}
			if maxX := size.Width - textWidth - 2; x > maxX {
				x = maxX
				if entry.right {
					end = x - pieLabelTextGap
				}
			}
			if x < 2 {
				x = 2
			}

			label.line.Position1 = entry.anchor
			label.line.Position2 = fyne.NewPos(entry.elbow, entry.y)
			label.line.StrokeColor = pal.muted
			label.line.StrokeWidth = 1
			label.line.Show()

			label.flat.Position1 = fyne.NewPos(entry.elbow, entry.y)
			label.flat.Position2 = fyne.NewPos(end, entry.y)
			label.flat.StrokeColor = pal.muted
			label.flat.StrokeWidth = 1
			label.flat.Show()

			label.text.Move(fyne.NewPos(x, entry.y-labelHeight/2))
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

	scale := float64(scaling(p.image))
	if scale <= 0 {
		scale = 1
	}
	logicalSize := fyne.NewSize(float32(float64(w)/scale), float32(float64(h)/scale))
	center, radius, _ := p.pieGeometry(logicalSize)
	cx, cy := float64(center.X)*scale, float64(center.Y)*scale
	r := radius * scale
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
		stroker.SetStroke(fixed.Int26_6(64*float64(p.chart.options.lineWidth)*scale), 64, nil, nil, nil, rasterx.ArcClip)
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
