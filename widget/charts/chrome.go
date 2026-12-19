package charts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

const (
	chartMarginLeft   = 46
	chartMarginRight  = 12
	chartMarginTop    = 10
	chartMarginBottom = 24
	chartSparkPadding = 6
)

// chartMargins holds the space kept around the plot area.
type chartMargins struct {
	left, right, top, bottom float32
}

// textMeasure is the cached size of a text, so the font is measured only when the
// text or the size changes.
type textMeasure struct {
	text     string
	textSize float32
	size     fyne.Size
}

// measure returns the size of the text, and measures it only when needed.
func (m *textMeasure) measure(label *canvas.Text, text string, size float32) fyne.Size {
	if m.text != text || m.textSize != size {
		m.text = text
		m.textSize = size
		label.Text = text
		label.TextSize = size
		m.size = label.MinSize()
		return m.size
	}
	label.Text = text
	return m.size
}

// chartChrome draws the grid, the labels, the zero axis and the legend around a
// plot area. When a raster is given, it is placed inside the plot area.
type chartChrome struct {
	box     *fyne.Container
	plot    *canvas.Raster
	yGrid   []*canvas.Line
	yLabels []*canvas.Text
	xGrid   []*canvas.Line
	xLabels []*canvas.Text
	zero    *canvas.Line
	legend  *chartLegend
	margins chartMargins

	yMeasure []textMeasure
	xMeasure []textMeasure
}

func newChrome(plot *canvas.Raster) *chartChrome {
	c := &chartChrome{
		box:  container.NewWithoutLayout(),
		plot: plot,
		margins: chartMargins{
			left: chartMarginLeft, right: chartMarginRight,
			top: chartMarginTop, bottom: chartMarginBottom,
		},
	}
	if plot != nil {
		c.box.Add(plot)
	}

	for i := 0; i < 6; i++ {
		c.yGrid = append(c.yGrid, canvas.NewLine(color.Transparent))
		c.yLabels = append(c.yLabels, canvas.NewText("", color.Transparent))
		c.yMeasure = append(c.yMeasure, textMeasure{})
	}
	for i := 0; i < 12; i++ {
		c.xGrid = append(c.xGrid, canvas.NewLine(color.Transparent))
		c.xLabels = append(c.xLabels, canvas.NewText("", color.Transparent))
		c.xMeasure = append(c.xMeasure, textMeasure{})
	}
	c.zero = canvas.NewLine(color.Transparent)
	c.legend = newLegend()

	for _, line := range c.xGrid {
		c.box.Add(line)
	}
	for _, line := range c.yGrid {
		c.box.Add(line)
	}
	c.box.Add(c.zero)
	for _, label := range c.yLabels {
		c.box.Add(label)
	}
	for _, label := range c.xLabels {
		c.box.Add(label)
	}
	c.box.Add(c.legend.box)
	return c
}

// plotRect returns the position and the size of the plot area, without the
// margins used by the labels.
func (c *chartChrome) plotRect(size fyne.Size) (fyne.Position, fyne.Size) {
	width := size.Width - c.margins.left - c.margins.right
	height := size.Height - c.margins.top - c.margins.bottom
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return fyne.NewPos(c.margins.left, c.margins.top), fyne.NewSize(width, height)
}

// layoutMargins computes the margins for the labels. When labels are hidden,
// only a small padding is kept around the plot, for sparklines. Otherwise the
// left margin fits the widest Y label.
func (c *chartChrome) layoutMargins(options *options, yTicks []float64) {
	if !options.labels {
		c.margins = chartMargins{
			left: chartSparkPadding, right: chartSparkPadding,
			top: chartSparkPadding, bottom: chartSparkPadding,
		}
		return
	}

	textSize := theme.TextSize() - 3
	widest := float32(0)
	for i, tick := range yTicks {
		if i >= len(c.yLabels) {
			break
		}
		size := c.yMeasure[i].measure(c.yLabels[i], options.format(tick), textSize)
		if size.Width > widest {
			widest = size.Width
		}
	}
	c.margins = chartMargins{
		left:   widest + 14,
		right:  chartMarginRight,
		top:    chartMarginTop,
		bottom: textSize + 13,
	}
}

// layoutCategories places the grid and the labels of a chart where the X axis is
// a list of items, like a line or a bar chart.
func (c *chartChrome) layoutCategories(size fyne.Size, min, max float64, ticks []float64, options *options, pal palette) {
	c.layoutMargins(options, ticks)
	pos, plotSize := c.plotRect(size)
	c.placePlot(pos, plotSize)
	c.hideVertical()

	scale := yScale(pos, plotSize, min, max)
	c.placeYAxis(pos, plotSize, ticks, options, pal, scale)
	c.placeZero(pos, plotSize, min, max, options, pal, scale)

	if !options.labels || len(options.xLabels) == 0 {
		return
	}
	textSize := theme.TextSize() - 3
	if len(options.xLabels) > 2 {
		c.placeManyLabels(pos, plotSize, options.xLabels, pal, textSize)
		return
	}

	c.placeLabel(c.xLabels[0], &c.xMeasure[0], options.xLabels[0], pos.X, pos.Y+plotSize.Height+6, pal.muted, textSize, alignLeft)
	if len(options.xLabels) > 1 {
		last := options.xLabels[len(options.xLabels)-1]
		c.placeLabel(c.xLabels[1], &c.xMeasure[1], last, pos.X+plotSize.Width, pos.Y+plotSize.Height+6, pal.muted, textSize, alignRight)
	}
}

// layoutValues places the grid and the labels of a chart where both axes are
// values, like a scatter chart.
func (c *chartChrome) layoutValues(size fyne.Size, xMin, xMax, yMin, yMax float64, xTicks, yTicks []float64, options *options, pal palette) {
	c.layoutMargins(options, yTicks)
	pos, plotSize := c.plotRect(size)
	c.placePlot(pos, plotSize)

	scaleY := yScale(pos, plotSize, yMin, yMax)
	c.placeYAxis(pos, plotSize, yTicks, options, pal, scaleY)
	c.placeZero(pos, plotSize, yMin, yMax, options, pal, scaleY)

	spanX := xMax - xMin
	if spanX == 0 {
		spanX = 1
	}
	scaleX := func(value float64) float32 {
		return pos.X + plotSize.Width*float32((value-xMin)/spanX)
	}

	textSize := theme.TextSize() - 3
	for i, line := range c.xGrid {
		if !options.grid || i >= len(xTicks) {
			line.Hide()
			continue
		}
		x := scaleX(xTicks[i])
		line.Position1 = fyne.NewPos(x, pos.Y)
		line.Position2 = fyne.NewPos(x, pos.Y+plotSize.Height)
		line.StrokeColor = pal.grid
		line.StrokeWidth = 1
		line.Show()
	}

	for i, label := range c.xLabels {
		if !options.labels || i >= len(xTicks) {
			label.Hide()
			continue
		}
		c.placeLabel(label, &c.xMeasure[i], options.formatX(xTicks[i]), scaleX(xTicks[i]), pos.Y+plotSize.Height+6, pal.muted, textSize, alignCenter)
	}
}

func (c *chartChrome) placePlot(pos fyne.Position, plotSize fyne.Size) {
	if c.plot != nil {
		c.plot.Move(pos)
		c.plot.Resize(plotSize)
	}
}

func (c *chartChrome) placeYAxis(pos fyne.Position, plotSize fyne.Size, ticks []float64, options *options, pal palette, scaleY func(float64) float32) {
	textSize := theme.TextSize() - 3
	for i, label := range c.yLabels {
		if !options.labels || i >= len(ticks) {
			label.Hide()
			continue
		}
		size := c.yMeasure[i].measure(label, options.format(ticks[i]), textSize)
		label.Color = pal.muted
		label.Resize(size)
		label.Move(fyne.NewPos(pos.X-8-size.Width, scaleY(ticks[i])-size.Height/2))
		label.Show()
	}

	for i, line := range c.yGrid {
		if !options.grid || i >= len(ticks) {
			line.Hide()
			continue
		}
		y := scaleY(ticks[i])
		line.Position1 = fyne.NewPos(pos.X, y)
		line.Position2 = fyne.NewPos(pos.X+plotSize.Width, y)
		line.StrokeColor = pal.grid
		line.StrokeWidth = 1
		line.Show()
	}
}

func (c *chartChrome) placeZero(pos fyne.Position, plotSize fyne.Size, min, max float64, options *options, pal palette, scaleY func(float64) float32) {
	if !options.grid || min >= 0 || max <= 0 {
		c.zero.Hide()
		return
	}
	y := scaleY(0)
	c.zero.Position1 = fyne.NewPos(pos.X, y)
	c.zero.Position2 = fyne.NewPos(pos.X+plotSize.Width, y)
	c.zero.StrokeColor = pal.axis
	c.zero.StrokeWidth = 1
	c.zero.Show()
}

func (c *chartChrome) hideVertical() {
	for _, line := range c.xGrid {
		line.Hide()
	}
	for _, label := range c.xLabels {
		label.Hide()
	}
}

// layoutLegend places the legend at the top right of the plot area. It supports
// as many series as needed.
func (c *chartChrome) layoutLegend(pos fyne.Position, plotSize fyne.Size, options *options, names []string, colors []color.Color, textColor color.Color) {
	if !options.legend {
		names = nil
	}

	size := c.legend.layout(names, colors, textColor)
	c.legend.box.Resize(size)
	c.legend.place(pos.X+plotSize.Width-8, pos.Y+8)
}

// placeLabel positions a label, using the cached text size when possible.
const (
	alignLeft = iota
	alignRight
	alignCenter
)

// placeLabel positions a label, using the cached text size when possible.
func (c *chartChrome) placeLabel(label *canvas.Text, measure *textMeasure, text string, x, y float32, col color.Color, size float32, align int) {
	measured := measure.measure(label, text, size)
	label.Color = col
	label.Resize(measured)
	switch align {
	case alignRight:
		x -= measured.Width
	case alignCenter:
		x -= measured.Width / 2
	}
	label.Move(fyne.NewPos(x, y))
	label.Show()
}

// placeManyLabels places one label under each category, skipping some of them
// when there is not enough room.
func (c *chartChrome) placeManyLabels(pos fyne.Position, plotSize fyne.Size, labels []string, pal palette, textSize float32) {
	count := len(labels)
	stride := (count + len(c.xLabels) - 1) / len(c.xLabels)

	slot := 0
	for i := 0; i < count && slot < len(c.xLabels); i += stride {
		x := pos.X + plotSize.Width*(float32(i)+0.5)/float32(count)
		c.placeLabel(c.xLabels[slot], &c.xMeasure[slot], labels[i], x, pos.Y+plotSize.Height+6, pal.muted, textSize, alignCenter)
		slot++
	}
}

// Objects returns the chrome as a single canvas object.
func (c *chartChrome) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{c.box}
}

// Refresh asks the chrome to redraw its content.
func (c *chartChrome) Refresh() {
	c.box.Refresh()
}

// yScale returns the function that converts a value to a Y position in the plot.
func yScale(pos fyne.Position, plotSize fyne.Size, min, max float64) func(float64) float32 {
	span := max - min
	if span == 0 {
		span = 1
	}
	return func(value float64) float32 {
		return pos.Y + plotSize.Height*float32((max-value)/span)
	}
}
