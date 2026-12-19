package charts

import (
	"fmt"
	"image/color"
	"sort"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts/internal/charttip"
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
	Scatter
	// Histogram is a bar chart where the bars are contiguous.
	Histogram
)

var _ fyne.Widget = (*Chart)(nil)
var _ fyne.CanvasObject = (*Chart)(nil)

// bin is one bin of a histogram.
type bin struct {
	from, to float64
	count    float64
}

// Chart holds data and internal properties to draw a chart.
type Chart struct {
	widget.BaseWidget

	kind     Type
	options  options
	series   []Series
	overlays []Series
	slices   []Slice
	bins     []bin
	version  int
	locker   *sync.Mutex
	renderer fyne.WidgetRenderer

	hover   func(HoverInfo)
	tooltip *charttip.Tip
}

// NewChart creates a new chart. "kind" defines the kind of chart (pie, bar,
// line...), and the options configure its style.
func NewChart(kind Type, opts ...Option) *Chart {
	chart := &Chart{
		kind:    kind,
		options: defaultOptions(),
		locker:  new(sync.Mutex),
	}
	for _, option := range opts {
		option(&chart.options)
	}

	chart.overlays = append([]Series(nil), chart.options.overlays...)
	chart.options.overlays = nil

	chart.hover = chart.options.hover
	if chart.options.tooltip {
		chart.tooltip = newChartTooltip()
	}

	chart.ExtendBaseWidget(chart)
	return chart
}

// NewLineChart creates a line chart. Use SetSeries to set the data.
func NewLineChart(opts ...Option) *Chart {
	return NewChart(Line, opts...)
}

// NewBarChart creates a bar chart. Use SetSeries to set the data, the X of each
// sample is the category position.
func NewBarChart(opts ...Option) *Chart {
	return NewChart(Bar, opts...)
}

// NewPieChart creates a pie chart. Use SetSlices to set the data.
func NewPieChart(opts ...Option) *Chart {
	return NewChart(Pie, opts...)
}

// NewScatterChart creates a scatter chart. Use SetSeries to set the data.
func NewScatterChart(opts ...Option) *Chart {
	return NewChart(Scatter, opts...)
}

// NewHistogramChart creates a histogram. Use SetValues to set the raw values,
// the bins are computed from them, or SetBins for values that are already
// counted.
func NewHistogramChart(opts ...Option) *Chart {
	return NewChart(Histogram, opts...)
}

// SetSeries replaces the data of a line, bar or scatter chart.
func (plot *Chart) SetSeries(series ...Series) {
	if plot.kind == Pie || plot.kind == Histogram {
		fyne.LogError("charts: SetSeries is not available for this chart", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.series = append([]Series(nil), series...)
	plot.version++
	plot.Refresh()
}

// AddSeries appends one series to a line, bar or scatter chart.
func (plot *Chart) AddSeries(series Series) {
	if plot.kind == Pie || plot.kind == Histogram {
		fyne.LogError("charts: AddSeries is not available for this chart", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.series = append(plot.series, series)
	plot.version++
	plot.Refresh()
}

// SetSlices replaces the data of a pie chart.
func (plot *Chart) SetSlices(slices ...Slice) {
	if plot.kind != Pie {
		fyne.LogError("charts: SetSlices is only available for a pie chart", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.slices = append([]Slice(nil), slices...)
	plot.version++
	plot.Refresh()
}

// SetValues sets the raw values of a histogram, the bins are computed from them.
func (plot *Chart) SetValues(values []float64) {
	if plot.kind != Histogram {
		fyne.LogError("charts: SetValues is only available for a histogram", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.bins = computeBins(values, plot.options.bins)
	plot.version++
	plot.Refresh()
}

// SetBins sets the bins of a histogram for values that are already counted. The
// edges slice must have one more entry than the counts.
func (plot *Chart) SetBins(edges, counts []float64) {
	if plot.kind != Histogram {
		fyne.LogError("charts: SetBins is only available for a histogram", nil)
		return
	}
	if len(edges) < 2 || len(edges) != len(counts)+1 {
		fyne.LogError("charts: SetBins needs len(edges) == len(counts)+1", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.bins = make([]bin, len(counts))
	for i, count := range counts {
		plot.bins[i] = bin{from: edges[i], to: edges[i+1], count: count}
	}
	plot.version++
	plot.Refresh()
}

// SetOverlay replaces the overlay series of the chart. The overlays are drawn
// as lines on the same axes as the main data, and they are included in the value
// range. Use it to add a mean line or a fitted curve to a bar or histogram
// chart. It is not available for a pie chart.
func (plot *Chart) SetOverlay(series ...Series) {
	if plot.kind == Pie {
		fyne.LogError("charts: SetOverlay is not available for a pie chart", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.overlays = append([]Series(nil), series...)
	plot.version++
	plot.Refresh()
}

// AddOverlay appends one overlay series to the chart.
func (plot *Chart) AddOverlay(series Series) {
	if plot.kind == Pie {
		fyne.LogError("charts: AddOverlay is not available for a pie chart", nil)
		return
	}

	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.overlays = append(plot.overlays, series)
	plot.version++
	plot.Refresh()
}

// Overlays returns a copy of the overlay series of the chart.
func (plot *Chart) Overlays() []Series {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	return append([]Series(nil), plot.overlays...)
}

// drawSeries returns the main series followed by the overlays, so the range and
// the legend include both.
func (plot *Chart) drawSeries() []Series {
	if len(plot.overlays) == 0 {
		return plot.series
	}

	series := make([]Series, 0, len(plot.series)+len(plot.overlays))
	series = append(series, plot.series...)
	series = append(series, plot.overlays...)
	return series
}

// Series returns a copy of the data series of the chart.
func (plot *Chart) Series() []Series {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	return append([]Series(nil), plot.series...)
}

// Slices returns a copy of the slices of a pie chart.
func (plot *Chart) Slices() []Slice {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	return append([]Slice(nil), plot.slices...)
}

// Clear removes the data of the chart.
func (plot *Chart) Clear() {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	plot.series = nil
	plot.overlays = nil
	plot.slices = nil
	plot.bins = nil
	plot.version++
}

// SetLineWidth sets the line width, and the gap between the bars.
func (plot *Chart) SetLineWidth(width float32) {
	plot.options.lineWidth = width
	plot.Refresh()
}

// SetYRange sets the displayed Y range. A min greater than max is swapped, and
// an empty range is widened by one.
func (plot *Chart) SetYRange(min, max float64) {
	plot.options.fixedY = &fixedRange{min: min, max: max}
	plot.Refresh()
}

// SetXRange sets the displayed X range of the charts with numeric X values
// (line and scatter). A min greater than max is swapped, and an empty range is
// widened by one.
func (plot *Chart) SetXRange(min, max float64) {
	plot.options.fixedX = &fixedRange{min: min, max: max}
	plot.Refresh()
}

// SetMinSize sets the minimum size of the chart.
func (plot *Chart) SetMinSize(width, height float32) {
	plot.options.minSize = fyne.NewSize(width, height)
	plot.Refresh()
}

// SetPointRadius sets the radius of the scatter points.
func (plot *Chart) SetPointRadius(radius float32) {
	plot.options.pointRadius = radius
	plot.Refresh()
}

// SetFill fills or not the area below the line series.
func (plot *Chart) SetFill(fill bool) {
	plot.options.fill = fill
	plot.Refresh()
}

// SetScheme changes the color scheme used for the series and the pie slices.
func (plot *Chart) SetScheme(scheme Scheme) {
	plot.options.scheme = scheme
	plot.Refresh()
}

// SetTooltip shows or hides the tooltip under the pointer.
func (plot *Chart) SetTooltip(show bool) {
	plot.options.tooltip = show
	if !show {
		if plot.tooltip != nil {
			plot.tooltip.Hide()
		}
		return
	}

	if plot.tooltip != nil {
		return
	}
	plot.tooltip = newChartTooltip()
	if plot.renderer != nil {
		if overlay, ok := plot.renderer.(Overlayable); ok {
			overlay.Overlay().Add(plot.tooltip.Object())
			plot.tooltip.SetRefreshTarget(overlay.Overlay())
		}
	}
}

// SetSliceLabels shows or hides the labels of the pie slices.
func (plot *Chart) SetSliceLabels(show bool) {
	plot.options.sliceLabels = show
	plot.Refresh()
}

// SetGrid shows or hides the grid and the zero axis.
func (plot *Chart) SetGrid(show bool) {
	plot.options.grid = show
	plot.Refresh()
}

// SetLabels shows or hides the value labels.
func (plot *Chart) SetLabels(show bool) {
	plot.options.labels = show
	plot.Refresh()
}

// SetLegend shows or hides the legend.
func (plot *Chart) SetLegend(show bool) {
	plot.options.legend = show
	plot.Refresh()
}

// CreateRenderer is a private method to Fyne which links this widget to its renderer.
//
// Implements: fyne.Widget
func (plot *Chart) CreateRenderer() fyne.WidgetRenderer {
	switch plot.kind {
	case Bar, Histogram:
		plot.renderer = newBarChartRenderer(plot)
	case Pie:
		plot.renderer = newPieChartRenderer(plot)
	case Scatter:
		plot.renderer = newScatterRenderer(plot)
	default:
		plot.renderer = newLineChartRenderer(plot)
	}

	if plot.tooltip != nil {
		if overlay, ok := plot.renderer.(Overlayable); ok {
			overlay.Overlay().Add(plot.tooltip.Object())
			plot.tooltip.SetRefreshTarget(overlay.Overlay())
		}
	}
	return plot.renderer
}

// GetDataAt returns the data at the given pointer position.
func (plot *Chart) GetDataAt(pe fyne.PointEvent) []DataInfo {
	if p, ok := plot.renderer.(Pointable); ok {
		return p.AtPointer(pe)
	}
	return nil
}

// DataPosition returns the position in the chart of a data point, or false when
// the chart is not rendered or the series or index is unknown. The series index
// is the index in Series() for a line, bar or scatter chart. For a histogram
// use series 0 and the bin index. For a pie chart the series index is ignored
// and the index is the slice index.
func (plot *Chart) DataPosition(series, index int) (fyne.Position, bool) {
	if p, ok := plot.renderer.(Pointable); ok {
		if info := p.AtIndex(series, index); info != nil {
			return info.Position, true
		}
	}
	return fyne.Position{}, false
}

// Overlay returns the overlay container of the chart.
func (plot *Chart) Overlay() *fyne.Container {
	if o, ok := plot.renderer.(Overlayable); ok {
		return o.Overlay()
	}
	return nil
}

// MouseIn implements desktop.Hoverable. It shows the tooltip as soon as the
// pointer enters the chart, without waiting for a move.
func (plot *Chart) MouseIn(event *desktop.MouseEvent) {
	plot.hoverAt(event.Position)
}

// MouseOut implements desktop.Hoverable.
func (plot *Chart) MouseOut() {
	if plot.tooltip != nil {
		plot.tooltip.Hide()
	}
}

// MouseMoved implements desktop.Hoverable: it calls the hover handler and shows
// the tooltip, when they are enabled.
func (plot *Chart) MouseMoved(event *desktop.MouseEvent) {
	plot.hoverAt(event.Position)
}

// Tapped implements fyne.Tappable. It shows the tooltip at the click position,
// so a click always reveals the value, even on the first interaction with the
// window.
func (plot *Chart) Tapped(event *fyne.PointEvent) {
	plot.hoverAt(event.Position)
}

// hoverAt handles the data under the pointer, for the hover callback and the
// tooltip.
func (plot *Chart) hoverAt(position fyne.Position) {
	if plot.hover == nil && plot.tooltip == nil {
		return
	}

	infos := plot.GetDataAt(fyne.PointEvent{Position: position})
	if len(infos) == 0 {
		if plot.tooltip != nil {
			plot.tooltip.Hide()
		}
		return
	}

	info := infos[0]
	hover := HoverInfo{
		Series:   info.Series,
		Index:    info.Index,
		Value:    float64(info.Value),
		Position: info.Position,
	}
	if plot.hover != nil {
		plot.hover(hover)
	}
	if plot.tooltip != nil {
		plot.tooltip.Show(plot.tooltipLabel(hover), plot.hoverColor(info), position, plot.Size())
	}
}

// hoverColor returns the color of the hovered value, or nil when the renderer
// has no color for it.
func (plot *Chart) hoverColor(info DataInfo) color.Color {
	colorer, ok := plot.renderer.(interface {
		hoverColor(int) color.Color
	})
	if !ok {
		return nil
	}

	if plot.kind == Pie {
		return colorer.hoverColor(info.Index)
	}
	return colorer.hoverColor(info.Series)
}

// tooltipLabel returns the text of the tooltip for the hovered value.
func (plot *Chart) tooltipLabel(info HoverInfo) string {
	if plot.options.tooltipText != nil {
		return plot.options.tooltipText(info)
	}

	name := ""
	if plot.kind == Pie {
		slices := plot.Slices()
		if info.Index >= 0 && info.Index < len(slices) {
			name = slices[info.Index].Name
		}
	} else {
		series := plot.Series()
		if info.Series >= 0 && info.Series < len(series) {
			name = series[info.Series].Name
		}
	}

	value := formatNumber(info.Value)
	switch plot.kind {
	case Pie:
		total := 0.0
		for _, slice := range plot.Slices() {
			total += slice.Value
		}
		percent := 0.0
		if total != 0 {
			percent = info.Value / total * 100
		}
		if name == "" {
			return fmt.Sprintf("%s (%.0f%%)", value, percent)
		}
		return fmt.Sprintf("%s: %s (%.0f%%)", name, value, percent)
	case Scatter:
		series := plot.Series()
		x := 0.0
		if info.Series >= 0 && info.Series < len(series) && info.Index >= 0 && info.Index < len(series[info.Series].Samples) {
			x = series[info.Series].Samples[info.Index].X
		}
		if name == "" {
			return fmt.Sprintf("%s, %s", formatNumber(x), value)
		}
		return fmt.Sprintf("%s: %s, %s", name, formatNumber(x), value)
	case Histogram:
		if info.Index >= 0 && info.Index < len(plot.options.xLabels) {
			return plot.options.xLabels[info.Index] + ": " + value
		}
		plot.locker.Lock()
		bins := append([]bin(nil), plot.bins...)
		plot.locker.Unlock()
		if info.Index >= 0 && info.Index < len(bins) {
			return fmt.Sprintf("%s – %s: %s",
				formatNumber(bins[info.Index].from), formatNumber(bins[info.Index].to), value)
		}
		return value
	default:
		if name == "" {
			return value
		}
		return name + ": " + value
	}
}

// Refresh redraws the chart.
//
// Implements: fyne.Widget
func (plot *Chart) Refresh() {
	if plot.renderer != nil {
		plot.renderer.Refresh()
	}
}

// computeBins counts the values in the given number of bins.
func computeBins(values []float64, count int) []bin {
	if len(values) == 0 || count < 1 {
		return nil
	}

	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)

	minValue, maxValue := sorted[0], sorted[len(sorted)-1]
	step := (maxValue - minValue) / float64(count)
	if step == 0 {
		step = 1
	}

	bins := make([]bin, count)
	for i := range bins {
		bins[i] = bin{from: minValue + float64(i)*step, to: minValue + float64(i+1)*step}
	}
	for _, value := range sorted {
		index := int((value - minValue) / step)
		if index >= count {
			index = count - 1
		}
		bins[index].count++
	}
	return bins
}
