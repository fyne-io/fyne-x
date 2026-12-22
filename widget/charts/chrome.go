package charts

import (
	"image/color"
	"strings"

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
	categoryLineGap   = 2
	categoryGap       = 6
	categoryPad       = 14
	chromeSlots       = 16
	legendGap         = 12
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

// categoryLine is one line of a category label. A category can span several
// lines with '\n'.
type categoryLine struct {
	text    *canvas.Text
	measure textMeasure
}

// categoryBlock is the laid out label of one category.
type categoryBlock struct {
	lines []categoryLine
	count int
}

// chartChrome draws the grid, the labels, the zero axis and the legend around a
// plot area. The value axis can be vertical (most charts) or horizontal
// (horizontal bar and histogram charts), and category labels can span several
// lines.
type chartChrome struct {
	box *fyne.Container

	valueGrid    []*canvas.Line
	valueLabels  []*canvas.Text
	valueMeasure []textMeasure
	crossGrid    []*canvas.Line
	crossLabels  []*canvas.Text
	crossMeasure []textMeasure

	categoriesBox  *fyne.Container
	categoryBlocks []categoryBlock
	zero           *canvas.Line
	legend         *chartLegend
	legendSize     fyne.Size
	margins        chartMargins
}

func newChrome() *chartChrome {
	c := &chartChrome{
		box:           container.NewWithoutLayout(),
		categoriesBox: container.NewWithoutLayout(),
		margins: chartMargins{
			left: chartMarginLeft, right: chartMarginRight,
			top: chartMarginTop, bottom: chartMarginBottom,
		},
	}

	for range chromeSlots {
		c.valueGrid = append(c.valueGrid, canvas.NewLine(color.Transparent))
		c.valueLabels = append(c.valueLabels, canvas.NewText("", color.Transparent))
		c.valueMeasure = append(c.valueMeasure, textMeasure{})
		c.crossGrid = append(c.crossGrid, canvas.NewLine(color.Transparent))
		c.crossLabels = append(c.crossLabels, canvas.NewText("", color.Transparent))
		c.crossMeasure = append(c.crossMeasure, textMeasure{})
	}
	c.zero = canvas.NewLine(color.Transparent)
	c.legend = newLegend()

	for _, line := range c.crossGrid {
		c.box.Add(line)
	}
	for _, line := range c.valueGrid {
		c.box.Add(line)
	}
	c.box.Add(c.zero)
	for _, label := range c.valueLabels {
		c.box.Add(label)
	}
	for _, label := range c.crossLabels {
		c.box.Add(label)
	}
	c.box.Add(c.categoriesBox)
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

// measureValueLabels measures the value labels of the ticks.
func (c *chartChrome) measureValueLabels(ticks []float64, options *options, textSize float32) (widest, height float32) {
	count := len(ticks)
	if count > chromeSlots {
		count = chromeSlots
	}
	for i := range count {
		size := c.valueMeasure[i].measure(c.valueLabels[i], options.format(ticks[i]), textSize)
		if size.Width > widest {
			widest = size.Width
		}
		if size.Height > height {
			height = size.Height
		}
	}
	return widest, height
}

// measureCrossLabels measures the labels of the numeric X ticks.
func (c *chartChrome) measureCrossLabels(ticks []float64, options *options, textSize float32) (widest, height float32) {
	count := len(ticks)
	if count > chromeSlots {
		count = chromeSlots
	}
	for i := range count {
		size := c.crossMeasure[i].measure(c.crossLabels[i], options.formatX(ticks[i]), textSize)
		if size.Width > widest {
			widest = size.Width
		}
		if size.Height > height {
			height = size.Height
		}
	}
	return widest, height
}

// hideCross hides the labels and the grid of the numeric X axis.
func (c *chartChrome) hideCross() {
	for i := range c.crossGrid {
		c.crossGrid[i].Hide()
		c.crossLabels[i].Hide()
	}
}

// categoryBlock returns the block of the label at the given index, creating it
// if needed.
func (c *chartChrome) categoryBlock(index int) *categoryBlock {
	for len(c.categoryBlocks) <= index {
		block := categoryBlock{}
		c.categoryBlocks = append(c.categoryBlocks, block)
	}
	return &c.categoryBlocks[index]
}

// measureCategories splits the labels on new lines and measures every line. It
// returns the widest line and the height of the tallest label block.
func (c *chartChrome) measureCategories(labels []string, textSize float32) (maxWidth, maxHeight float32) {
	for i, label := range labels {
		block := c.categoryBlock(i)
		parts := strings.Split(label, "\n")
		block.count = len(parts)

		for len(block.lines) < len(parts) {
			text := canvas.NewText("", color.Transparent)
			block.lines = append(block.lines, categoryLine{text: text})
			c.categoriesBox.Add(text)
		}

		blockWidth, blockHeight := float32(0), float32(0)
		for j := range block.lines {
			line := &block.lines[j]
			if j >= len(parts) {
				line.text.Hide()
				continue
			}
			size := line.measure.measure(line.text, parts[j], textSize)
			if size.Width > blockWidth {
				blockWidth = size.Width
			}
			if j > 0 {
				blockHeight += categoryLineGap
			}
			blockHeight += size.Height
		}
		if blockWidth > maxWidth {
			maxWidth = blockWidth
		}
		if blockHeight > maxHeight {
			maxHeight = blockHeight
		}
	}
	c.hideCategoryBlocksFrom(len(labels))
	return maxWidth, maxHeight
}

// hideCategoryBlocksFrom hides the category labels from the given index.
func (c *chartChrome) hideCategoryBlocksFrom(index int) {
	for i := index; i < len(c.categoryBlocks); i++ {
		for j := range c.categoryBlocks[i].lines {
			c.categoryBlocks[i].lines[j].text.Hide()
		}
	}
}

// hideCategories hides every category label.
func (c *chartChrome) hideCategories() {
	c.hideCategoryBlocksFrom(0)
}

// categoryBlockHeight returns the height of the active lines of a block.
func categoryBlockHeight(block *categoryBlock) float32 {
	height := float32(0)
	for i := range min(block.count, len(block.lines)) {
		if i > 0 {
			height += categoryLineGap
		}
		height += block.lines[i].measure.size.Height
	}
	return height
}

// layoutValues lays out the grid and labels of a chart where both axes are
// numeric values, like a line or a scatter chart.
func (c *chartChrome) layoutValues(size fyne.Size, xMin, xMax float64, xTicks []float64, yMin, yMax float64, yTicks []float64, options *options, pal palette) (fyne.Position, fyne.Size) {
	textSize := theme.TextSize() - 3
	valueWidth, _ := c.measureValueLabels(yTicks, options, textSize)
	_, crossHeight := c.measureCrossLabels(xTicks, options, textSize)
	c.hideCategories()

	if !options.labels {
		c.margins = chartMargins{
			left: chartSparkPadding, right: chartSparkPadding,
			top: chartSparkPadding, bottom: chartSparkPadding,
		}
	} else {
		bottom := textSize + 13
		if needed := crossHeight + 12; needed > bottom {
			bottom = needed
		}
		c.margins = chartMargins{
			left:   valueWidth + categoryPad,
			right:  chartMarginRight,
			top:    chartMarginTop,
			bottom: bottom,
		}
	}
	c.reserveLegend(options)

	pos, plotSize := c.plotRect(size)
	c.placeValueAxisVertical(pos, plotSize, yMin, yMax, yTicks, options, pal)
	c.placeZeroVertical(pos, plotSize, yMin, yMax, options, pal)
	c.placeCrossAxis(pos, plotSize, xMin, xMax, xTicks, options, pal)
	return pos, plotSize
}

// layoutVerticalCategories lays out a chart with values on the vertical axis
// and categories on the horizontal axis, like a bar or histogram chart.
func (c *chartChrome) layoutVerticalCategories(size fyne.Size, min, max float64, ticks []float64, labels []string, options *options, pal palette, categoryAt func(int, fyne.Position, fyne.Size) fyne.Position) (fyne.Position, fyne.Size) {
	textSize := theme.TextSize() - 3
	valueWidth, _ := c.measureValueLabels(ticks, options, textSize)
	c.hideCross()

	var categoryHeight float32
	if options.labels {
		_, categoryHeight = c.measureCategories(labels, textSize)
	} else {
		c.hideCategories()
	}

	if !options.labels {
		c.margins = chartMargins{
			left: chartSparkPadding, right: chartSparkPadding,
			top: chartSparkPadding, bottom: chartSparkPadding,
		}
	} else {
		bottom := textSize + 13
		if len(labels) > 0 {
			if needed := 2*categoryGap + categoryHeight; needed > bottom {
				bottom = needed
			}
		}
		c.margins = chartMargins{
			left:   valueWidth + categoryPad,
			right:  chartMarginRight,
			top:    chartMarginTop,
			bottom: bottom,
		}
	}
	c.reserveLegend(options)

	pos, plotSize := c.plotRect(size)
	c.placeValueAxisVertical(pos, plotSize, min, max, ticks, options, pal)
	c.placeZeroVertical(pos, plotSize, min, max, options, pal)
	if options.labels {
		c.placeCategoriesVertical(pos, plotSize, labels, pal, categoryAt)
	} else {
		c.hideCategories()
	}
	return pos, plotSize
}

// layoutHorizontalCategories lays out a chart with categories on the vertical
// axis and values on the horizontal axis, like a horizontal bar chart.
func (c *chartChrome) layoutHorizontalCategories(size fyne.Size, min, max float64, ticks []float64, labels []string, options *options, pal palette, categoryAt func(int, fyne.Position, fyne.Size) fyne.Position) (fyne.Position, fyne.Size) {
	textSize := theme.TextSize() - 3
	_, valueHeight := c.measureValueLabels(ticks, options, textSize)
	c.hideCross()

	var categoryWidth float32
	if options.labels {
		categoryWidth, _ = c.measureCategories(labels, textSize)
	} else {
		c.hideCategories()
	}

	if !options.labels {
		c.margins = chartMargins{
			left: chartSparkPadding, right: chartSparkPadding,
			top: chartSparkPadding, bottom: chartSparkPadding,
		}
	} else {
		bottom := textSize + 13
		if needed := 2*categoryGap + valueHeight; needed > bottom {
			bottom = needed
		}
		left := float32(chartMarginRight)
		if len(labels) > 0 {
			left = categoryWidth + categoryPad
		}
		c.margins = chartMargins{
			left:   left,
			right:  chartMarginRight,
			top:    chartMarginTop,
			bottom: bottom,
		}
	}
	c.reserveLegend(options)

	pos, plotSize := c.plotRect(size)
	c.placeValueAxisHorizontal(pos, plotSize, min, max, ticks, options, pal)
	c.placeZeroHorizontal(pos, plotSize, min, max, options, pal)
	if options.labels {
		c.placeCategoriesHorizontal(pos, plotSize, labels, pal, categoryAt)
	} else {
		c.hideCategories()
	}
	return pos, plotSize
}

// placeValueAxisVertical places the ticks of a vertical value axis: horizontal
// grid lines and labels on the left of the plot.
func (c *chartChrome) placeValueAxisVertical(pos fyne.Position, plotSize fyne.Size, min, max float64, ticks []float64, options *options, pal palette) {
	scale := yScale(pos, plotSize, min, max)
	count := len(ticks)
	if count > chromeSlots {
		count = chromeSlots
	}
	for i := range count {
		label := c.valueLabels[i]
		if !options.labels {
			label.Hide()
		} else {
			size := c.valueMeasure[i].size
			label.Color = pal.muted
			label.Resize(size)
			label.Move(fyne.NewPos(pos.X-8-size.Width, scale(ticks[i])-size.Height/2))
			label.Show()
		}

		line := c.valueGrid[i]
		if !options.grid {
			line.Hide()
			continue
		}
		y := scale(ticks[i])
		line.Position1 = fyne.NewPos(pos.X, y)
		line.Position2 = fyne.NewPos(pos.X+plotSize.Width, y)
		line.StrokeColor = pal.grid
		line.StrokeWidth = 1
		line.Show()
	}
	for i := count; i < chromeSlots; i++ {
		c.valueLabels[i].Hide()
		c.valueGrid[i].Hide()
	}
}

// placeValueAxisHorizontal places the ticks of a horizontal value axis:
// vertical grid lines and labels under the plot.
func (c *chartChrome) placeValueAxisHorizontal(pos fyne.Position, plotSize fyne.Size, min, max float64, ticks []float64, options *options, pal palette) {
	scale := xScale(pos, plotSize, min, max)
	count := len(ticks)
	if count > chromeSlots {
		count = chromeSlots
	}
	for i := range count {
		label := c.valueLabels[i]
		if !options.labels {
			label.Hide()
		} else {
			size := c.valueMeasure[i].size
			label.Color = pal.muted
			label.Resize(size)
			label.Move(fyne.NewPos(scale(ticks[i])-size.Width/2, pos.Y+plotSize.Height+categoryGap))
			label.Show()
		}

		line := c.valueGrid[i]
		if !options.grid {
			line.Hide()
			continue
		}
		x := scale(ticks[i])
		line.Position1 = fyne.NewPos(x, pos.Y)
		line.Position2 = fyne.NewPos(x, pos.Y+plotSize.Height)
		line.StrokeColor = pal.grid
		line.StrokeWidth = 1
		line.Show()
	}
	for i := count; i < chromeSlots; i++ {
		c.valueLabels[i].Hide()
		c.valueGrid[i].Hide()
	}
}

// placeCrossAxis places the ticks of the numeric X axis: vertical grid lines
// and labels under the plot.
func (c *chartChrome) placeCrossAxis(pos fyne.Position, plotSize fyne.Size, min, max float64, ticks []float64, options *options, pal palette) {
	scale := xScale(pos, plotSize, min, max)
	count := len(ticks)
	if count > chromeSlots {
		count = chromeSlots
	}
	for i := range count {
		label := c.crossLabels[i]
		if !options.labels {
			label.Hide()
		} else {
			size := c.crossMeasure[i].size
			label.Color = pal.muted
			label.Resize(size)
			label.Move(fyne.NewPos(scale(ticks[i])-size.Width/2, pos.Y+plotSize.Height+categoryGap))
			label.Show()
		}

		line := c.crossGrid[i]
		if !options.grid {
			line.Hide()
			continue
		}
		x := scale(ticks[i])
		line.Position1 = fyne.NewPos(x, pos.Y)
		line.Position2 = fyne.NewPos(x, pos.Y+plotSize.Height)
		line.StrokeColor = pal.grid
		line.StrokeWidth = 1
		line.Show()
	}
	for i := count; i < chromeSlots; i++ {
		c.crossLabels[i].Hide()
		c.crossGrid[i].Hide()
	}
}

// placeZeroVertical draws the zero axis of a vertical value axis.
func (c *chartChrome) placeZeroVertical(pos fyne.Position, plotSize fyne.Size, min, max float64, options *options, pal palette) {
	if !options.grid || min >= 0 || max <= 0 {
		c.zero.Hide()
		return
	}
	y := yScale(pos, plotSize, min, max)(0)
	c.zero.Position1 = fyne.NewPos(pos.X, y)
	c.zero.Position2 = fyne.NewPos(pos.X+plotSize.Width, y)
	c.zero.StrokeColor = pal.axis
	c.zero.StrokeWidth = 1
	c.zero.Show()
}

// placeZeroHorizontal draws the zero axis of a horizontal value axis.
func (c *chartChrome) placeZeroHorizontal(pos fyne.Position, plotSize fyne.Size, min, max float64, options *options, pal palette) {
	if !options.grid || min >= 0 || max <= 0 {
		c.zero.Hide()
		return
	}
	x := xScale(pos, plotSize, min, max)(0)
	c.zero.Position1 = fyne.NewPos(x, pos.Y)
	c.zero.Position2 = fyne.NewPos(x, pos.Y+plotSize.Height)
	c.zero.StrokeColor = pal.axis
	c.zero.StrokeWidth = 1
	c.zero.Show()
}

// placeCategoriesVertical places category labels under the plot. A label can
// span several lines, each line centered under its category.
func (c *chartChrome) placeCategoriesVertical(pos fyne.Position, plotSize fyne.Size, labels []string, pal palette, categoryAt func(int, fyne.Position, fyne.Size) fyne.Position) {
	for i := range labels {
		anchor := categoryAt(i, pos, plotSize)
		block := &c.categoryBlocks[i]
		y := pos.Y + plotSize.Height + categoryGap
		for j := range min(block.count, len(block.lines)) {
			line := &block.lines[j]
			size := line.measure.size
			line.text.Color = pal.muted
			line.text.Resize(size)
			line.text.Move(fyne.NewPos(anchor.X-size.Width/2, y))
			line.text.Show()
			y += size.Height + categoryLineGap
		}
	}
	c.hideCategoryBlocksFrom(len(labels))
}

// placeCategoriesHorizontal places category labels left of the plot. A label
// can span several lines, right aligned and vertically centered on its
// category.
func (c *chartChrome) placeCategoriesHorizontal(pos fyne.Position, plotSize fyne.Size, labels []string, pal palette, categoryAt func(int, fyne.Position, fyne.Size) fyne.Position) {
	for i := range labels {
		anchor := categoryAt(i, pos, plotSize)
		block := &c.categoryBlocks[i]
		y := anchor.Y - categoryBlockHeight(block)/2
		for j := range min(block.count, len(block.lines)) {
			line := &block.lines[j]
			size := line.measure.size
			line.text.Color = pal.muted
			line.text.Resize(size)
			line.text.Move(fyne.NewPos(pos.X-8-size.Width, y))
			line.text.Show()
			y += size.Height + categoryLineGap
		}
	}
	c.hideCategoryBlocksFrom(len(labels))
}

// prepareLegend measures and builds the legend entries. The reserved margins
// are added by the layout methods, and placeLegend moves the legend once the
// plot area is known.
func (c *chartChrome) prepareLegend(options *options, names []string, colors []color.Color, textColor color.Color) {
	if !options.legend {
		names = nil
	}
	c.legendSize = c.legend.layout(names, colors, textColor)
	c.legend.box.Resize(c.legendSize)
}

// reserveLegend widens the margins for a legend placed beside the plot.
func (c *chartChrome) reserveLegend(options *options) {
	if !options.legend || (c.legendSize.Width == 0 && c.legendSize.Height == 0) {
		return
	}
	switch options.legendPosition {
	case LegendLeft:
		c.margins.left += c.legendSize.Width + legendGap
	case LegendRight:
		c.margins.right += c.legendSize.Width + legendGap
	}
}

// placeLegend places the legend inside the top right corner of the plot or in
// the side column reserved by LegendLeft and LegendRight.
func (c *chartChrome) placeLegend(pos fyne.Position, plotSize, fullSize fyne.Size, options *options) {
	if !options.legend || (c.legendSize.Width == 0 && c.legendSize.Height == 0) {
		return
	}
	if options.legendPosition != LegendLeft && options.legendPosition != LegendRight {
		c.legend.place(pos.X+plotSize.Width-8, pos.Y+8)
		return
	}

	top := pos.Y + (plotSize.Height-c.legendSize.Height)/2
	if top < 0 {
		top = 0
	}
	if maxTop := fullSize.Height - c.legendSize.Height; top > maxTop {
		top = maxTop
		if top < 0 {
			top = 0
		}
	}
	if options.legendPosition == LegendLeft {
		c.legend.box.Move(fyne.NewPos(chartSparkPadding, top))
		return
	}
	c.legend.box.Move(fyne.NewPos(fullSize.Width-chartMarginRight-c.legendSize.Width, top))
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

// xScale returns the function that converts a value to an X position in the plot.
func xScale(pos fyne.Position, plotSize fyne.Size, min, max float64) func(float64) float32 {
	span := max - min
	if span == 0 {
		span = 1
	}
	return func(value float64) float32 {
		return pos.X + plotSize.Width*float32((value-min)/span)
	}
}
