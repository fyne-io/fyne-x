package charts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	dashOn  = 6
	dashOff = 4
)

// overlayLines draws the overlay series as canvas lines above the chart data.
// Canvas lines are cheap for the few points of a mean line or a fitted curve,
// and they avoid repainting a full raster for each overlay color.
type overlayLines struct {
	box   *fyne.Container
	lines []*canvas.Line
}

func newOverlayLines() *overlayLines {
	return &overlayLines{box: container.NewWithoutLayout()}
}

// layout places the overlay lines. The mapper returns the position of a sample
// in the coordinates of the chart, and the colors must have one entry per
// overlay.
func (o *overlayLines) layout(overlays []Series, colors []color.Color, defaultWidth float32, mapper func(Sample) fyne.Position) {
	index := 0
	for overlayIndex, series := range overlays {
		if len(series.Samples) < 2 || overlayIndex >= len(colors) {
			continue
		}

		width := lineWidthFor(series, defaultWidth)
		var dashes *dashState
		if series.Dashed {
			dashes = newDashState()
		}

		for i := 1; i < len(series.Samples); i++ {
			start := mapper(series.Samples[i-1])
			end := mapper(series.Samples[i])

			segments := [][2]fyne.Position{{start, end}}
			if dashes != nil {
				segments = dashes.segments(start, end)
			}

			for _, segment := range segments {
				line := o.lineAt(index)
				index++
				line.Position1 = segment[0]
				line.Position2 = segment[1]
				line.StrokeColor = colors[overlayIndex]
				line.StrokeWidth = width
				line.Show()
			}
		}
	}

	o.hideFrom(index)
	o.box.Refresh()
}

// lineAt returns the line at the given index, creating it if needed.
func (o *overlayLines) lineAt(index int) *canvas.Line {
	for len(o.lines) <= index {
		line := canvas.NewLine(color.Transparent)
		o.lines = append(o.lines, line)
		o.box.Add(line)
	}
	return o.lines[index]
}

// hideFrom hides the lines from the given index.
func (o *overlayLines) hideFrom(index int) {
	for i := index; i < len(o.lines); i++ {
		o.lines[i].Hide()
	}
}

// dashState splits a polyline into dashes. The state is kept between two
// segments, so a curve has a continuous dash pattern.
type dashState struct {
	remaining float32
	on        bool
}

func newDashState() *dashState {
	return &dashState{remaining: dashOn, on: true}
}

// segments returns the visible parts of the segment a-b.
func (d *dashState) segments(a, b fyne.Position) [][2]fyne.Position {
	length := distanceBetween(a, b)
	if length == 0 {
		return nil
	}

	dx := (b.X - a.X) / length
	dy := (b.Y - a.Y) / length
	current := a
	position := float32(0)
	segments := make([][2]fyne.Position, 0, 4)

	for position < length {
		step := d.remaining
		if step > length-position {
			step = length - position
		}

		next := fyne.NewPos(current.X+dx*step, current.Y+dy*step)
		if d.on {
			segments = append(segments, [2]fyne.Position{current, next})
		}

		position += step
		current = next
		d.remaining -= step
		if d.remaining <= 0 {
			d.on = !d.on
			if d.on {
				d.remaining = dashOn
			} else {
				d.remaining = dashOff
			}
		}
	}

	return segments
}
