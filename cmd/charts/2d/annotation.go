package main

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

// pointAnnotation draws a label and an arrow pointing at one sample of a
// chart, using Fyne canvas objects stacked over the chart. The position comes
// from Chart.DataPosition, so the annotation follows resizes and axis changes.
type pointAnnotation struct {
	widget.BaseWidget

	chart  *charts.Chart
	series int
	index  int
	label  string
}

func newPointAnnotation(chart *charts.Chart, series, index int, label string) *pointAnnotation {
	annotation := &pointAnnotation{
		chart:  chart,
		series: series,
		index:  index,
		label:  label,
	}
	annotation.ExtendBaseWidget(annotation)
	return annotation
}

func (a *pointAnnotation) CreateRenderer() fyne.WidgetRenderer {
	r := &pointAnnotationRenderer{
		a:     a,
		shaft: canvas.NewLine(color.Transparent),
		left:  canvas.NewLine(color.Transparent),
		right: canvas.NewLine(color.Transparent),
		dot:   canvas.NewCircle(color.Transparent),
		text:  canvas.NewText("", color.Transparent),
	}
	r.hide()
	return r
}

type pointAnnotationRenderer struct {
	a *pointAnnotation

	shaft *canvas.Line
	left  *canvas.Line
	right *canvas.Line
	dot   *canvas.Circle
	text  *canvas.Text
}

func (r *pointAnnotationRenderer) Layout(size fyne.Size) {
	point, ok := r.a.chart.DataPosition(r.a.series, r.a.index)
	if !ok {
		r.hide()
		return
	}

	accent := r.a.chart.Theme().Color(theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
	r.text.Text = r.a.label
	r.text.TextSize = theme.TextSize() - 2
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Color = accent
	textSize := r.text.MinSize()
	r.text.Resize(textSize)

	// Place the label near the point, preferring the space above it and
	// moving it clear of the bars when the chart uses bar marks.
	labelPos := r.placeLabel(point, textSize, size)
	r.text.Move(labelPos)
	r.text.Show()

	// Draw the marker and an arrow from the label edge to the point.
	dotSize := float32(6)
	r.dot.FillColor = accent
	r.dot.StrokeColor = color.Transparent
	r.dot.Resize(fyne.NewSize(dotSize, dotSize))
	r.dot.Move(point.AddXY(-dotSize/2, -dotSize/2))
	r.dot.Show()

	tail := fyne.NewPos(
		clampFloat32(point.X, labelPos.X, labelPos.X+textSize.Width),
		clampFloat32(point.Y, labelPos.Y, labelPos.Y+textSize.Height),
	)
	dx, dy := float64(tail.X-point.X), float64(tail.Y-point.Y)
	length := math.Hypot(dx, dy)
	if length < 1 {
		r.hideLines()
	} else {
		angle := math.Atan2(dy, dx)
		head := math.Min(10, length*0.6)
		spread := 0.5
		leftEnd := fyne.NewPos(
			point.X+float32(head*math.Cos(angle-spread)),
			point.Y+float32(head*math.Sin(angle-spread)),
		)
		rightEnd := fyne.NewPos(
			point.X+float32(head*math.Cos(angle+spread)),
			point.Y+float32(head*math.Sin(angle+spread)),
		)
		r.setLine(r.shaft, point, tail, accent)
		r.setLine(r.left, point, leftEnd, accent)
		r.setLine(r.right, point, rightEnd, accent)
	}
	r.text.Refresh()
}

// annotationBar is the rectangle of one drawn bar, used to keep the label
// clear of the chart data.
type annotationBar struct {
	pos  fyne.Position
	size fyne.Size
}

func (b annotationBar) overlaps(pos fyne.Position, size fyne.Size, pad float32) bool {
	return pos.X < b.pos.X+b.size.Width+pad && pos.X+size.Width > b.pos.X-pad &&
		pos.Y < b.pos.Y+b.size.Height+pad && pos.Y+size.Height > b.pos.Y-pad
}

// barRects returns the rectangles of the bars of the chart, probing the series
// index beyond Series() for the histogram bins.
func (r *pointAnnotationRenderer) barRects() []annotationBar {
	series := r.a.chart.Series()
	var bars []annotationBar
	for seriesIndex := 0; seriesIndex <= len(series); seriesIndex++ {
		for index := 0; ; index++ {
			pos, size, ok := r.a.chart.DataRect(seriesIndex, index)
			if !ok {
				break
			}
			bars = append(bars, annotationBar{pos: pos, size: size})
		}
	}
	return bars
}

// placeLabel finds a position for the label near the point without covering a
// bar when possible. It prefers the space above the point, then the sides of
// the target bar, and only falls back to the space below.
func (r *pointAnnotationRenderer) placeLabel(point fyne.Position, textSize, size fyne.Size) fyne.Position {
	const (
		margin float32 = 4
		gap    float32 = 20
		barPad float32 = 2
	)
	bars := r.barRects()
	maxX := size.Width - margin - textSize.Width
	if maxX < margin {
		maxX = margin
	}
	maxY := size.Height - margin - textSize.Height
	if maxY < margin {
		maxY = margin
	}
	valid := func(pos fyne.Position) bool {
		if pos.X < margin-0.01 || pos.Y < margin-0.01 || pos.X > maxX+0.01 || pos.Y > maxY+0.01 {
			return false
		}
		for _, bar := range bars {
			if bar.overlaps(pos, textSize, barPad) {
				return false
			}
		}
		return true
	}
	try := func(pos fyne.Position) (fyne.Position, bool) {
		pos.X = clampFloat32(pos.X, margin, maxX)
		pos.Y = clampFloat32(pos.Y, margin, maxY)
		return pos, valid(pos)
	}

	// try above the point, pushing the label above any bar it would cover
	baseY := point.Y - textSize.Height - gap
	for _, x := range []float32{
		clampFloat32(point.X-textSize.Width/2, margin, maxX),
		clampFloat32(point.X+gap, margin, maxX),
		clampFloat32(point.X-gap-textSize.Width, margin, maxX),
	} {
		pos := fyne.NewPos(x, baseY)
		for pos.Y >= margin {
			moved := false
			for _, bar := range bars {
				if bar.overlaps(pos, textSize, barPad) {
					if nextY := bar.pos.Y - textSize.Height - barPad; nextY < pos.Y {
						pos.Y = nextY
						moved = true
					}
				}
			}
			if !moved {
				if valid(pos) {
					return pos
				}
				break
			}
		}
	}

	// try beside the target bar, which handles a stacked peak touching the top
	// of the plot where there is no room above the point
	if ownPos, ownSize, ok := r.a.chart.DataRect(r.a.series, r.a.index); ok {
		// prefer placing the label below the top of the point so the arrow is
		// angled instead of running along the top edge of the bar
		ys := []float32{
			clampFloat32(point.Y+gap, margin, maxY),
			clampFloat32(point.Y-textSize.Height/2, margin, maxY),
			clampFloat32(point.Y-textSize.Height-gap, margin, maxY),
		}
		xs := []float32{
			ownPos.X - gap - textSize.Width,
			ownPos.X + ownSize.Width + gap,
		}
		for _, y := range ys {
			for _, x := range xs {
				if pos, ok := try(fyne.NewPos(x, y)); ok {
					return pos
				}
			}
		}
	}

	// otherwise try below the point, pushing the label under the bars
	for _, x := range []float32{
		clampFloat32(point.X-textSize.Width/2, margin, maxX),
		clampFloat32(point.X+gap, margin, maxX),
		clampFloat32(point.X-gap-textSize.Width, margin, maxX),
	} {
		pos := fyne.NewPos(x, point.Y+gap)
		for pos.Y+textSize.Height <= size.Height-margin {
			moved := false
			for _, bar := range bars {
				if bar.overlaps(pos, textSize, barPad) {
					if nextY := bar.pos.Y + bar.size.Height + barPad; nextY > pos.Y {
						pos.Y = nextY
						moved = true
					}
				}
			}
			if !moved {
				if valid(pos) {
					return pos
				}
				break
			}
		}
	}

	return fyne.NewPos(
		clampFloat32(point.X+gap, margin, maxX),
		clampFloat32(point.Y-textSize.Height-gap, margin, maxY),
	)
}

func (r *pointAnnotationRenderer) setLine(line *canvas.Line, from, to fyne.Position, col color.Color) {
	line.Position1 = from
	line.Position2 = to
	line.StrokeColor = col
	line.StrokeWidth = 1.5
	line.Show()
}

func (r *pointAnnotationRenderer) hide() {
	r.hideLines()
	r.dot.Hide()
	r.text.Hide()
}

func (r *pointAnnotationRenderer) hideLines() {
	r.shaft.Hide()
	r.left.Hide()
	r.right.Hide()
}

func (r *pointAnnotationRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 0)
}

func (r *pointAnnotationRenderer) Refresh() {
	r.Layout(r.a.Size())
}

func (r *pointAnnotationRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.shaft, r.left, r.right, r.dot, r.text}
}

func (r *pointAnnotationRenderer) Destroy() {}

func clampFloat32(value, min, max float32) float32 {
	if max < min {
		max = min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
