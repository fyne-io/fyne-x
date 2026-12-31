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
	slices   []Slice
	bins     []bin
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

// SetSeries replaces the data of a line, bar, scatter or histogram chart. The
// series can use different marks, so lines, bars and points can be mixed on
// the same axes. On a histogram the bins set with SetValues or SetBins remain,
// and the series are drawn over them.
func (plot *Chart) SetSeries(series ...Series) {
	if plot.kind == Pie {
		fyne.LogError("charts: SetSeries is not available for this chart", nil)
		return
	}

	plot.locker.Lock()
	plot.series = append([]Series(nil), series...)
	plot.locker.Unlock()
	plot.Refresh()
}

// AddSeries appends one series to a line, bar, scatter or histogram chart. On a
// histogram it adds the series over the bins.
func (plot *Chart) AddSeries(series Series) {
	if plot.kind == Pie {
		fyne.LogError("charts: AddSeries is not available for this chart", nil)
		return
	}

	plot.locker.Lock()
	plot.series = append(plot.series, series)
	plot.locker.Unlock()
	plot.Refresh()
}

// SetSlices replaces the data of a pie chart.
// Values are expected to be positive. Non-positive slices are not supported by
// the slice label layout yet.
func (plot *Chart) SetSlices(slices ...Slice) {
	if plot.kind != Pie {
		fyne.LogError("charts: SetSlices is only available for a pie chart", nil)
		return
	}

	plot.locker.Lock()
	plot.slices = append([]Slice(nil), slices...)
	plot.locker.Unlock()
	plot.Refresh()
}

// SetValues sets the raw values of a histogram, the bins are computed from them.
func (plot *Chart) SetValues(values []float64) {
	if plot.kind != Histogram {
		fyne.LogError("charts: SetValues is only available for a histogram", nil)
		return
	}

	plot.locker.Lock()
	plot.bins = computeBins(values, plot.options.bins)
	plot.locker.Unlock()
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
	plot.bins = make([]bin, len(counts))
	for i, count := range counts {
		plot.bins[i] = bin{from: edges[i], to: edges[i+1], count: count}
	}
	plot.locker.Unlock()
	plot.Refresh()
}

// Series returns a copy of the data series of the chart.
func (plot *Chart) Series() []Series {
	plot.locker.Lock()
	defer plot.locker.Unlock()
	return append([]Series(nil), plot.series...)
}

// SetStacked stacks the MarkBar series of a bar, histogram, line or scatter
// chart. Positive values stack up (or to the right) and negative values stack
// down (or to the left).
func (plot *Chart) SetStacked(stacked bool) {
	if plot.kind == Pie {
		fyne.LogError("charts: SetStacked is not available for a pie chart", nil)
		return
	}
	plot.locker.Lock()
	plot.options.stacked = stacked
	plot.locker.Unlock()
	plot.Refresh()
}

// SetHorizontal transposes the display of a bar or histogram chart: the
// categories are on the vertical axis and the values on the horizontal axis.
func (plot *Chart) SetHorizontal(horizontal bool) {
	if plot.kind != Bar && plot.kind != Histogram {
		fyne.LogError("charts: SetHorizontal is only available for bar and histogram charts", nil)
		return
	}
	plot.locker.Lock()
	plot.options.horizontal = horizontal
	plot.locker.Unlock()
	plot.Refresh()
}

// SetCategories sets the labels of the categories of a bar or histogram chart.
// A label can span several lines with '\n'.
func (plot *Chart) SetCategories(labels ...string) {
	if plot.kind != Bar && plot.kind != Histogram {
		fyne.LogError("charts: SetCategories is only available for bar and histogram charts", nil)
		return
	}
	plot.locker.Lock()
	plot.options.categories = append([]string(nil), labels...)
	plot.locker.Unlock()
	plot.Refresh()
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
	plot.series = nil
	plot.slices = nil
	plot.bins = nil
	plot.locker.Unlock()
	plot.Refresh()
}

// SetLineWidth sets the line width, and the gap between the bars.
func (plot *Chart) SetLineWidth(width float32) {
	plot.locker.Lock()
	plot.options.lineWidth = width
	plot.locker.Unlock()
	plot.Refresh()
}

// SetYRange sets the displayed value range. On a horizontal bar or histogram
// chart it is the horizontal value axis. A min greater than max is swapped, and
// an empty range is widened by one.
func (plot *Chart) SetYRange(min, max float64) {
	plot.locker.Lock()
	plot.options.fixedY = &fixedRange{min: min, max: max}
	plot.locker.Unlock()
	plot.Refresh()
}

// SetXRange sets the displayed X range of the charts with numeric X values
// (line, scatter and histogram). A min greater than max is swapped, and an
// empty range is widened by one.
func (plot *Chart) SetXRange(min, max float64) {
	plot.locker.Lock()
	plot.options.fixedX = &fixedRange{min: min, max: max}
	plot.locker.Unlock()
	plot.Refresh()
}

// SetMinSize sets the minimum size of the chart.
func (plot *Chart) SetMinSize(width, height float32) {
	plot.locker.Lock()
	plot.options.minSize = fyne.NewSize(width, height)
	plot.locker.Unlock()
	plot.Refresh()
}

// SetPointRadius sets the radius of the scatter points.
func (plot *Chart) SetPointRadius(radius float32) {
	plot.locker.Lock()
	plot.options.pointRadius = radius
	plot.locker.Unlock()
	plot.Refresh()
}

// SetFill fills or not the area below the line series.
func (plot *Chart) SetFill(fill bool) {
	plot.locker.Lock()
	plot.options.fill = fill
	plot.locker.Unlock()
	plot.Refresh()
}

// SetScheme changes the color scheme used for the series and the pie slices.
func (plot *Chart) SetScheme(scheme Scheme) {
	plot.locker.Lock()
	plot.options.scheme = scheme
	plot.locker.Unlock()
	plot.Refresh()
}

// SetTooltip shows or hides the tooltip under the pointer.
func (plot *Chart) SetTooltip(show bool) {
	plot.locker.Lock()
	plot.options.tooltip = show
	if !show {
		tip := plot.tooltip
		plot.locker.Unlock()
		if tip != nil {
			tip.Hide()
		}
		return
	}
	if plot.tooltip != nil {
		plot.locker.Unlock()
		return
	}
	plot.tooltip = newChartTooltip()
	tip := plot.tooltip
	if plot.renderer != nil {
		if overlay, ok := plot.renderer.(Overlayable); ok {
			overlay.Overlay().Add(tip.Object())
			tip.SetRefreshTarget(overlay.Overlay())
		}
	}
	plot.locker.Unlock()
}

// SetSliceLabels shows or hides the labels of the pie slices.
func (plot *Chart) SetSliceLabels(show bool) {
	plot.locker.Lock()
	plot.options.sliceLabels = show
	plot.locker.Unlock()
	plot.Refresh()
}

// SetGrid shows or hides the grid and the zero axis.
func (plot *Chart) SetGrid(show bool) {
	plot.locker.Lock()
	plot.options.grid = show
	plot.locker.Unlock()
	plot.Refresh()
}

// SetLabels shows or hides the value and category labels.
func (plot *Chart) SetLabels(show bool) {
	plot.locker.Lock()
	plot.options.labels = show
	plot.locker.Unlock()
	plot.Refresh()
}

// SetLegend shows or hides the legend.
func (plot *Chart) SetLegend(show bool) {
	plot.locker.Lock()
	plot.options.legend = show
	plot.locker.Unlock()
	plot.Refresh()
}

// SetLegendPosition sets where the legend is placed. LegendRight and
// LegendLeft reserve a column beside the chart, so the legend does not cover
// the bars or lines.
func (plot *Chart) SetLegendPosition(position LegendPosition) {
	plot.locker.Lock()
	plot.options.legendPosition = position
	plot.locker.Unlock()
	plot.Refresh()
}

// CreateRenderer is a private method to Fyne which links this widget to its renderer.
//
// Implements: fyne.Widget
func (plot *Chart) CreateRenderer() fyne.WidgetRenderer {
	switch plot.kind {
	case Pie:
		plot.renderer = newPieChartRenderer(plot)
	default:
		plot.renderer = newCartesianRenderer(plot)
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
// is the index in Series(). For a histogram, series 0 and the bin index refers
// to the bins, and the series returned by Series() use indices starting at 1.
// For a stacked bar, the position is the end of the stacked segment, so it is
// not the raw sample value once other segments are below it. For a pie chart
// the series index is ignored and the index is the slice index.
func (plot *Chart) DataPosition(series, index int) (fyne.Position, bool) {
	if p, ok := plot.renderer.(Pointable); ok {
		if info := p.AtIndex(series, index); info != nil {
			return info.Position, true
		}
	}
	return fyne.Position{}, false
}

// DataRect returns the drawn rectangle of a bar segment, or false when the
// chart is not rendered or the series or index is unknown or is not a bar. The
// series index follows the same convention as DataPosition: for a histogram,
// series 0 is the bins and the series returned by Series() start at 1.
func (plot *Chart) DataRect(series, index int) (fyne.Position, fyne.Size, bool) {
	if r, ok := plot.renderer.(interface {
		DataRect(series, index int) (fyne.Position, fyne.Size, bool)
	}); ok {
		return r.DataRect(series, index)
	}
	return fyne.Position{}, fyne.Size{}, false
}

// Overlay returns the container stacked above the chart drawing, for custom
// Fyne canvas objects.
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

	if plot.kind == Pie {
		name := ""
		slices := plot.Slices()
		if info.Index >= 0 && info.Index < len(slices) {
			name = slices[info.Index].Name
		}
		value := formatNumber(info.Value)
		total := 0.0
		for _, slice := range slices {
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
	}

	plot.locker.Lock()
	series := append([]Series(nil), plot.series...)
	bins := append([]bin(nil), plot.bins...)
	categories := append([]string(nil), plot.options.categories...)
	plot.locker.Unlock()

	value := formatNumber(info.Value)
	offset := 0
	if plot.kind == Histogram && len(bins) > 0 {
		offset = 1
		if info.Series == 0 {
			if info.Index >= 0 && info.Index < len(bins) {
				if info.Index < len(categories) {
					return categories[info.Index] + ": " + value
				}
				return fmt.Sprintf("%s – %s: %s",
					formatNumber(bins[info.Index].from), formatNumber(bins[info.Index].to), value)
			}
			return value
		}
	}

	seriesIndex := info.Series - offset
	selected, hasSeries := Series{}, false
	if seriesIndex >= 0 && seriesIndex < len(series) {
		selected = series[seriesIndex]
		hasSeries = true
	}
	name := ""
	mark := MarkAuto
	if hasSeries {
		name = selected.Name
		mark = selected.Mark
		if mark == MarkAuto {
			mark = defaultMark(plot.kind)
		}
	}
	if hasSeries && mark == MarkScatter {
		x := 0.0
		if info.Index >= 0 && info.Index < len(selected.Samples) {
			x = selected.Samples[info.Index].X
		}
		if name == "" {
			return fmt.Sprintf("%s, %s", formatNumber(x), value)
		}
		return fmt.Sprintf("%s: %s, %s", name, formatNumber(x), value)
	}
	if name == "" {
		return value
	}
	return name + ": " + value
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
