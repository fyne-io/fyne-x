package charts

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Type defines the kind of plot (pie, bar, line...).
type Type uint8

const (
	// Bar is a bar chart.
	Bar Type = iota
	// Line is a line chart.
	Line
	// Pie is a pie chart.
	Pie
	// Scatter is a scatter chart.
	SCatter
	// Histogram is a bar chart where the bars are contiguous.
	Histogram
)

var _ fyne.Widget = (*Chart)(nil)
var _ fyne.CanvasObject = (*Chart)(nil)

// PieSlice is one slice of a pie chart.
type PieSlice struct {
	Name  string
	Value float64
}

// ScatterSample is one sample of a scatter series.
type ScatterSample struct {
	X, Y float64
}

// ScatterSeries is a group of samples drawn with the same color. The name is
// used by the legend.
type ScatterSeries struct {
	Name    string
	Samples []ScatterSample
}

// Chart holds data and internal properties to draw a chart.
type Chart struct {
	widget.BaseWidget
	data     [][]float32
	scatter  []ScatterSeries
	slices   []PieSlice
	kind     Type
	options  *Options
	locker   *sync.Mutex
	renderer fyne.WidgetRenderer
	version  int
}

// NewChart creates a new plot. "kind" defines the kind of plot (pie, bar, line...).
// Options can be nil.
func NewChart(kind Type, options *Options) *Chart {
	plot := &Chart{
		kind:   kind,
		locker: new(sync.Mutex),
	}

	if options == nil {
		options = &Options{}
	}
	if options.LineWidth == 0 {
		options.LineWidth = 2
	}
	if options.CornerRadius == 0 {
		options.CornerRadius = 4
	}
	if options.PointRadius == 0 {
		options.PointRadius = 3
	}

	plot.options = options
	plot.ExtendBaseWidget(plot)
	return plot
}

// SetScatter sets the data of a scatter chart. Each series is a group of X/Y
// samples, drawn with its own color and listed in the legend.
func (plot *Chart) SetScatter(series ...ScatterSeries) {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.scatter = series
	plot.version++
	plot.Refresh()
}

// SetSlices sets the data of a pie chart. The name of each slice is used by the
// legend.
func (plot *Chart) SetSlices(slices ...PieSlice) {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.slices = slices
	plot.version++
	plot.Refresh()
}

// Clear removes all the data from the chart. It will not Refresh the chart view.
func (plot *Chart) Clear() {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.data = [][]float32{}
	plot.scatter = nil
	plot.slices = nil
	plot.version++
}

// CreateRenderer is a private method to Fyne which links this widget to its renderer.
//
// Implements: fyne.Widget
func (plot *Chart) CreateRenderer() fyne.WidgetRenderer {
	switch plot.kind {
	case Bar:
		plot.renderer = newBarChartRenderer(plot)
	case Line:
		plot.renderer = newLineChartRenderer(plot)
	case Pie:
		plot.renderer = newPieChartRenderer(plot)
	case SCatter:
		plot.renderer = newScatterRenderer(plot)
	case Histogram:
		plot.renderer = newBarChartRenderer(plot)
	default:
		plot.renderer = newLineChartRenderer(plot)
	}
	return plot.renderer
}

// GetYAt returns the value at the given x position.
func (plot *Chart) GetDataAt(pe fyne.PointEvent) []DataInfo {
	if p, ok := plot.renderer.(Pointable); ok {
		return p.AtPointer(pe)
	}
	return nil
}

// Options returns the options of the chart.
func (plot *Chart) Options() *Options {
	return plot.options
}

// Overlay returns the overlay container of the chart.
func (plot *Chart) Overlay() *fyne.Container {
	if o, ok := plot.renderer.(Overlayable); ok {
		return o.Overlay()
	}
	return nil
}

// SetData set all the data for the chart. Because line and bar charts can stack
// several data lines, the data is a 2 dimensional slice.
func (plot *Chart) SetData(data [][]float32) {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.data = data
	plot.version++
	plot.Refresh()
}

// Plot adds a new data line to the chart and draw it.
// Warning, PieChart will ignore the added data.
func (plot *Chart) Plot(data []float32) {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	if data != nil && len(data) > 0 {
		plot.data = append(plot.data, data)
		plot.version++
	}
	plot.Refresh()
}

// Refresh redraw the chart.
//
// Implements: fyne.Widget
func (plot *Chart) Refresh() {
	if plot.renderer != nil {
		plot.renderer.Refresh()
	}
}
