package charts

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestSeriesMarksAndSetters(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart(WithStacked(true), WithHorizontal(true), WithCategories("A", "B"))
	if !chart.options.stacked || !chart.options.horizontal {
		t.Fatal("bar options were not applied")
	}
	chart.SetStacked(false)
	chart.SetHorizontal(false)
	chart.SetCategories("C", "D")
	if chart.options.stacked || chart.options.horizontal {
		t.Error("bar setters did not update the options")
	}
	if got := chart.options.categories; len(got) != 2 || got[0] != "C" || got[1] != "D" {
		t.Errorf("SetCategories gave %v, want C and D", got)
	}

	chart.SetSeries(
		Series{Name: "Bars", Samples: []Sample{{X: 0, Y: 1}}},
		Series{Name: "Dots", Mark: MarkScatter, Samples: []Sample{{X: 0, Y: 2}}},
	)
	chart.AddSeries(Series{Name: "Line", Mark: MarkLine, Samples: []Sample{{X: 0, Y: 3}}})
	if got := chart.Series(); len(got) != 3 || got[1].Mark != MarkScatter || got[2].Mark != MarkLine {
		t.Errorf("Series() = %+v, want the three marks", got)
	}

	pie := NewPieChart()
	pie.SetStacked(true)
	pie.SetHorizontal(true)
	pie.SetCategories("A")
	pie.SetSeries(Series{Name: "Nope"})
	pie.AddSeries(Series{Name: "Nope"})
	if pie.options.stacked || pie.options.horizontal || len(pie.options.categories) != 0 || len(pie.Series()) != 0 {
		t.Error("a pie chart accepted cartesian series options")
	}
}

func TestHistogramSeriesAndBins(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewHistogramChart(WithCategories("Jan", "Feb"))
	chart.SetBins([]float64{0, 1, 2}, []float64{2, 5})
	chart.SetSeries(
		Series{Name: "Mean", Samples: []Sample{{X: 0.5, Y: 0}, {X: 0.5, Y: 5}}},
		Series{Name: "Bars", Mark: MarkBar, Samples: []Sample{{X: 0.5, Y: 3}}},
	)
	chart.AddSeries(Series{Name: "Dots", Mark: MarkScatter, Samples: []Sample{{X: 1.5, Y: 4}}})

	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(500, 350))
	if _, ok := chart.DataPosition(0, 0); !ok {
		t.Fatal("DataPosition failed on a histogram bin")
	}
	if _, ok := chart.DataPosition(1, 0); !ok {
		t.Fatal("DataPosition failed on an explicit line series over the bins")
	}
	if _, ok := chart.DataPosition(3, 0); !ok {
		t.Fatal("DataPosition failed on an explicit scatter series over the bins")
	}
	if got := chart.tooltipLabel(HoverInfo{Series: 0, Index: 1, Value: 5}); got != "Feb: 5" {
		t.Errorf("bin tooltip = %q, want the category label", got)
	}
	if got := chart.tooltipLabel(HoverInfo{Series: 1, Index: 0, Value: 3}); got != "Mean: 3" {
		t.Errorf("series tooltip = %q, want Mean: 3", got)
	}
	if got := chart.tooltipLabel(HoverInfo{Series: 3, Index: 0, Value: 4}); got != "Dots: 1.5, 4" {
		t.Errorf("scatter tooltip = %q, want Dots: 1.5, 4", got)
	}
}

func TestStackedBars(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart(WithStacked(true), WithYRange(-10, 10))
	chart.SetSeries(
		Series{Name: "A+", Samples: []Sample{{X: 0, Y: 4}}},
		Series{Name: "B+", Samples: []Sample{{X: 0, Y: 3}}},
		Series{Name: "A-", Samples: []Sample{{X: 0, Y: -2}}},
		Series{Name: "B-", Samples: []Sample{{X: 0, Y: -5}}},
		Series{Name: "Line", Mark: MarkLine, Samples: []Sample{{X: 0, Y: 1}}},
	)

	size := fyne.NewSize(500, 350)
	renderer := chart.CreateRenderer()
	renderer.Layout(size)
	r := renderer.(*cartesianRenderer)
	pos, plotSize := r.chrome.plotRect(size)
	mp := r.mapFor(pos, plotSize)

	// positive values stack upwards
	if _, _, ok := chart.DataRect(0, 0); !ok {
		t.Fatal("DataRect failed on the stacked bar base")
	}
	pos1, size1, ok := chart.DataRect(1, 0)
	if !ok {
		t.Fatal("DataRect failed on the stacked bar top")
	}
	if want := mp.valueScreen(7); math.Abs(float64(pos1.Y-want)) > 0.5 {
		t.Errorf("second stacked bar top = %v, want %v", pos1.Y, want)
	}
	if want := mp.valueScreen(4) - mp.valueScreen(7) + barOverlap; math.Abs(float64(size1.Height-want)) > 0.5 {
		t.Errorf("second stacked bar height = %v, want %v", size1.Height, want)
	}
	info1, ok := chart.DataPosition(1, 0)
	if !ok || math.Abs(float64(info1.Y-pos1.Y)) > 0.5 {
		t.Errorf("stacked DataPosition = %v, want the segment end %v", info1, pos1.Y)
	}

	// negative values stack downwards
	negBasePos, negBaseSize, ok := chart.DataRect(2, 0)
	if !ok {
		t.Fatal("DataRect failed on the negative base bar")
	}
	negNextPos, negNextSize, ok := chart.DataRect(3, 0)
	if !ok {
		t.Fatal("DataRect failed on the negative stacked bar")
	}
	if wantTop, wantBaseEnd := mp.valueScreen(-2)-barOverlap, mp.valueScreen(-2); math.Abs(float64(negNextPos.Y-wantTop)) > 0.5 ||
		math.Abs(float64(negBasePos.Y+negBaseSize.Height-wantBaseEnd)) > 0.5 {
		t.Errorf("negative stack top = %v/%v, want %v/%v", negNextPos.Y, negBasePos.Y+negBaseSize.Height, wantTop, wantBaseEnd)
	}
	if want := math.Abs(float64(mp.valueScreen(-2)-mp.valueScreen(-7))) + barOverlap; math.Abs(float64(negNextSize.Height)-want) > 0.5 {
		t.Errorf("negative stacked bar height = %v, want %v", negNextSize.Height, want)
	}
	negInfo, ok := chart.DataPosition(3, 0)
	if !ok || math.Abs(float64(negInfo.Y-mp.valueScreen(-7))) > 0.5 {
		t.Errorf("negative stacked DataPosition = %v, want %v", negInfo, mp.valueScreen(-7))
	}

	// a line mark is not stacked with the bars
	lineInfo, ok := chart.DataPosition(4, 0)
	if !ok {
		t.Fatal("DataPosition failed on the line mark over the bars")
	}
	if want := mp.valueScreen(1); math.Abs(float64(lineInfo.Y-want)) > 0.5 {
		t.Errorf("line mark over bars = %v, want %v", lineInfo, want)
	}

	// the automatic range includes the whole stack
	rangeChart := NewBarChart(WithStacked(true))
	rangeChart.SetSeries(
		Series{Samples: []Sample{{X: 0, Y: 4}}},
		Series{Samples: []Sample{{X: 0, Y: 3}}},
	)
	rangeRenderer := newCartesianRenderer(rangeChart)
	rangeRenderer.Layout(size)
	if _, maxY, _ := rangeRenderer.valueAxis(); maxY < 7 {
		t.Errorf("stacked value range max = %v, want at least 7", maxY)
	}
}

func TestHorizontalBars(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart(
		WithHorizontal(true),
		WithCategories("A\nrow", "B\nrow"),
		WithYRange(-10, 10),
		WithYFormat(func(value float64) string { return fmt.Sprintf("v%.0f", value) }),
	)
	chart.SetSeries(Series{Name: "Values", Samples: []Sample{{X: 0, Y: 4}, {X: 1, Y: -6}}})

	size := fyne.NewSize(600, 400)
	renderer := chart.CreateRenderer()
	renderer.Layout(size)
	r := renderer.(*cartesianRenderer)
	pos, plotSize := r.chrome.plotRect(size)
	mp := r.mapFor(pos, plotSize)

	rectPos, rectSize, ok := chart.DataRect(0, 0)
	if !ok {
		t.Fatal("DataRect failed on a horizontal bar")
	}
	if want := mp.valueScreen(0); math.Abs(float64(rectPos.X-want)) > 0.5 {
		t.Errorf("horizontal bar start = %v, want %v", rectPos.X, want)
	}
	if want := math.Abs(float64(mp.valueScreen(4) - mp.valueScreen(0))); math.Abs(float64(rectSize.Width)-want) > 0.5 {
		t.Errorf("horizontal bar width = %v, want %v", rectSize.Width, want)
	}
	if want := mp.categoryScreen(0); math.Abs(float64(rectPos.Y+rectSize.Height/2-want)) > 0.5 {
		t.Errorf("horizontal bar center = %v, want %v", rectPos.Y+rectSize.Height/2, want)
	}
	info, ok := chart.DataPosition(0, 0)
	if !ok {
		t.Fatal("DataPosition failed on a horizontal bar")
	}
	if want := mp.valueScreen(4); math.Abs(float64(info.X-want)) > 0.5 {
		t.Errorf("horizontal bar DataPosition X = %v, want %v", info.X, want)
	}

	negPos, negSize, ok := chart.DataRect(0, 1)
	if !ok {
		t.Fatal("DataRect failed on the negative horizontal bar")
	}
	if want := mp.valueScreen(-6); math.Abs(float64(negPos.X-want)) > 0.5 {
		t.Errorf("negative horizontal bar start = %v, want %v", negPos.X, want)
	}
	if want := math.Abs(float64(mp.valueScreen(-6) - mp.valueScreen(0))); math.Abs(float64(negSize.Width)-want) > 0.5 {
		t.Errorf("negative horizontal bar width = %v, want %v", negSize.Width, want)
	}

	// multi-line category labels are on the left and value labels use the Y
	// format under the plot
	block := r.chrome.categoryBlocks[0]
	if block.count != 2 || len(block.lines) < 2 {
		t.Fatal("multi-line category label was not split")
	}
	for i := range 2 {
		line := block.lines[i]
		if !line.text.Visible() {
			t.Errorf("horizontal category line %d is hidden", i)
		}
		if line.text.Position().X+line.measure.size.Width > pos.X {
			t.Errorf("horizontal category line %d is inside the plot at %v", i, line.text.Position())
		}
	}
	valueLabels := 0
	for _, label := range r.chrome.valueLabels {
		if !label.Visible() {
			continue
		}
		valueLabels++
		if !strings.HasPrefix(label.Text, "v") {
			t.Errorf("horizontal value label = %q, want the Y format", label.Text)
		}
		if label.Position().Y <= pos.Y+plotSize.Height {
			t.Errorf("horizontal value label Y = %v, want below the plot", label.Position().Y)
		}
	}
	if valueLabels == 0 {
		t.Error("no value labels on the horizontal axis")
	}

	// a horizontal histogram uses the same transposed axes
	histogram := NewHistogramChart(WithHorizontal(true), WithYRange(0, 10))
	histogram.SetBins([]float64{0, 1, 2}, []float64{2, 5})
	hRenderer := histogram.CreateRenderer()
	hRenderer.Layout(size)
	hPos, hSize, ok := histogram.DataRect(0, 1)
	if !ok || hSize.Width <= 0 || hSize.Height <= 0 {
		t.Fatalf("horizontal histogram bar = %v %v, ok=%v", hPos, hSize, ok)
	}
	hInfo, ok := histogram.DataPosition(0, 1)
	if !ok || math.Abs(float64(hInfo.X-(hPos.X+hSize.Width))) > 0.5 {
		t.Errorf("horizontal histogram DataPosition = %v, want the bar value end %v", hInfo, hPos.X+hSize.Width)
	}
}

func TestHorizontalDivergingStack(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart(
		WithHorizontal(true),
		WithStacked(true),
		WithYRange(-5, 5),
		WithCategories("Young", "Old"),
	)
	chart.SetSeries(
		Series{Name: "Neg A", Samples: []Sample{{X: 0, Y: -2}, {X: 1, Y: -1}}},
		Series{Name: "Neg B", Samples: []Sample{{X: 0, Y: -3}, {X: 1, Y: -2}}},
		Series{Name: "Pos A", Samples: []Sample{{X: 0, Y: 2}, {X: 1, Y: 3}}},
		Series{Name: "Pos B", Samples: []Sample{{X: 0, Y: 1}, {X: 1, Y: 2}}},
	)

	size := fyne.NewSize(600, 400)
	renderer := chart.CreateRenderer()
	renderer.Layout(size)
	r := renderer.(*cartesianRenderer)
	pos, plotSize := r.chrome.plotRect(size)
	mp := r.mapFor(pos, plotSize)

	// negative values stack to the left of zero: the second segment starts at
	// -2 and ends at -5
	negPos, negSize, ok := chart.DataRect(1, 0)
	if !ok {
		t.Fatal("DataRect failed on the second negative stack segment")
	}
	if want := mp.valueScreen(-5); math.Abs(float64(negPos.X-want)) > 0.5 {
		t.Errorf("negative stack left edge = %v, want %v", negPos.X, want)
	}
	if want := math.Abs(float64(mp.valueScreen(-2)-mp.valueScreen(-5))) + barOverlap; math.Abs(float64(negSize.Width)-want) > 0.5 {
		t.Errorf("negative stack second width = %v, want %v", negSize.Width, want)
	}
	negInfo, ok := chart.DataPosition(1, 0)
	if !ok || math.Abs(float64(negInfo.X-mp.valueScreen(-5))) > 0.5 {
		t.Errorf("negative stack DataPosition = %v, want the left end %v", negInfo, mp.valueScreen(-5))
	}

	// positive values stack to the right of zero: the second segment starts at
	// 2 and ends at 3
	posPos, posSize, ok := chart.DataRect(3, 0)
	if !ok {
		t.Fatal("DataRect failed on the second positive stack segment")
	}
	if want := mp.valueScreen(2) - barOverlap; math.Abs(float64(posPos.X-want)) > 0.5 {
		t.Errorf("positive stack left edge = %v, want %v", posPos.X, want)
	}
	if want := math.Abs(float64(mp.valueScreen(3)-mp.valueScreen(2))) + barOverlap; math.Abs(float64(posSize.Width)-want) > 0.5 {
		t.Errorf("positive stack second width = %v, want %v", posSize.Width, want)
	}
	posInfo, ok := chart.DataPosition(3, 0)
	if !ok || math.Abs(float64(posInfo.X-mp.valueScreen(3))) > 0.5 {
		t.Errorf("positive stack DataPosition = %v, want the right end %v", posInfo, mp.valueScreen(3))
	}

	for _, pair := range [][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}} {
		rectPos, rectSize, ok := chart.DataRect(pair[0], pair[1])
		if !ok {
			t.Fatalf("DataRect failed for series %d", pair[0])
		}
		if rectPos.X < pos.X-0.5 || rectPos.X+rectSize.Width > pos.X+plotSize.Width+0.5 {
			t.Errorf("series %d bar outside the plot: %v %v", pair[0], rectPos, rectSize)
		}
	}
}

func TestMultiLineCategoryMargins(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	size := fyne.NewSize(500, 350)
	multi := NewBarChart(WithCategories("Q1\n2025", "Q2\n2025"))
	multi.SetSeries(Series{Samples: []Sample{{X: 0, Y: 1}, {X: 1, Y: 2}}})
	multiRenderer := multi.CreateRenderer()
	multiRenderer.Layout(size)
	m := multiRenderer.(*cartesianRenderer)

	block := m.chrome.categoryBlocks[0]
	if block.count != 2 || len(block.lines) < 2 {
		t.Fatal("multi-line category label was not split")
	}
	for i := range 2 {
		if !block.lines[i].text.Visible() {
			t.Errorf("category line %d is hidden", i)
		}
	}
	if block.lines[1].text.Position().Y <= block.lines[0].text.Position().Y {
		t.Errorf("second category line = %v, want below the first at %v",
			block.lines[1].text.Position().Y, block.lines[0].text.Position().Y)
	}

	single := NewBarChart(WithCategories("Q1", "Q2"))
	single.SetSeries(Series{Samples: []Sample{{X: 0, Y: 1}, {X: 1, Y: 2}}})
	singleRenderer := single.CreateRenderer()
	singleRenderer.Layout(size)
	s := singleRenderer.(*cartesianRenderer)
	if m.chrome.margins.bottom <= s.chrome.margins.bottom {
		t.Errorf("multi-line bottom margin = %v, want more than %v",
			m.chrome.margins.bottom, s.chrome.margins.bottom)
	}
}

func TestDataRectValidation(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	size := fyne.NewSize(500, 350)
	bar := NewBarChart()
	bar.SetSeries(Series{Samples: []Sample{{X: 0, Y: 1}}})
	bar.CreateRenderer().Layout(size)
	if _, _, ok := bar.DataRect(0, 0); !ok {
		t.Fatal("DataRect failed on a bar")
	}
	for _, index := range [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}} {
		if _, _, ok := bar.DataRect(index[0], index[1]); ok {
			t.Errorf("DataRect succeeded for invalid series/index %v", index)
		}
	}

	line := NewLineChart()
	line.SetSeries(Series{Samples: []Sample{{X: 0, Y: 1}, {X: 1, Y: 2}}})
	line.CreateRenderer().Layout(size)
	if _, _, ok := line.DataRect(0, 0); ok {
		t.Error("DataRect succeeded on a line mark")
	}

	histogram := NewHistogramChart()
	histogram.SetBins([]float64{0, 1, 2}, []float64{2, 5})
	histogram.SetSeries(Series{Name: "Bars", Mark: MarkBar, Samples: []Sample{{X: 0.5, Y: 3}}})
	histogram.CreateRenderer().Layout(size)
	if _, _, ok := histogram.DataRect(0, 0); !ok {
		t.Error("DataRect failed on a histogram bin")
	}
	if _, _, ok := histogram.DataRect(1, 0); !ok {
		t.Error("DataRect failed on an explicit bar series over a histogram")
	}
	if _, _, ok := histogram.DataRect(2, 0); ok {
		t.Error("DataRect succeeded for an unknown histogram series")
	}
	if _, ok := histogram.DataPosition(1, 0); !ok {
		t.Error("DataPosition failed on an explicit bar series over a histogram")
	}
}

func TestLegendPositions(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart(WithLegendPosition(LegendRight))
	chart.SetSeries(
		Series{Name: "Cloud", Samples: []Sample{{X: 0, Y: 4}, {X: 1, Y: 6}}},
		Series{Name: "Devices", Samples: []Sample{{X: 0, Y: 2}, {X: 1, Y: 3}}},
		Series{Name: "Services", Samples: []Sample{{X: 0, Y: 1}, {X: 1, Y: 2}}},
	)
	size := fyne.NewSize(600, 400)
	renderer := chart.CreateRenderer().(*cartesianRenderer)
	chart.SetLegendPosition(LegendAuto)
	renderer.Layout(size)

	autoPos, autoPlot := renderer.chrome.plotRect(size)
	legendSize := renderer.chrome.legend.box.Size()
	for _, position := range []LegendPosition{LegendRight, LegendLeft} {
		chart.SetLegendPosition(position)
		renderer.Layout(size)
		plotPos, plotSize := renderer.chrome.plotRect(size)
		legendPos := renderer.chrome.legend.box.Position()
		if legendSize.Width == 0 || legendSize.Height == 0 {
			t.Fatalf("%v legend has no size", position)
		}
		if plotSize.Width >= autoPlot.Width {
			t.Errorf("%v legend did not reserve width: plot width %v, want less than %v",
				position, plotSize.Width, autoPlot.Width)
		}
		if legendPos.Y < 0 || legendPos.Y+legendSize.Height > size.Height {
			t.Errorf("%v legend Y = %v height %v outside chart height %v",
				position, legendPos.Y, legendSize.Height, size.Height)
		}
		if position == LegendRight {
			if legendPos.X < plotPos.X+plotSize.Width {
				t.Errorf("right legend at %v overlaps plot ending at %v", legendPos.X, plotPos.X+plotSize.Width)
			}
		} else if legendPos.X+legendSize.Width > plotPos.X {
			t.Errorf("left legend ending at %v overlaps plot starting at %v", legendPos.X+legendSize.Width, plotPos.X)
		}
	}

	chart.SetLegendPosition(LegendAuto)
	renderer.Layout(size)
	pos, plotSize := renderer.chrome.plotRect(size)
	if pos != autoPos || plotSize != autoPlot {
		t.Errorf("automatic legend changed the plot rect: got %v %v, want %v %v",
			pos, plotSize, autoPos, autoPlot)
	}
}

func TestClearRefreshesChart(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart()
	chart.SetSeries(Series{Samples: []Sample{{X: 0, Y: 4}}})
	renderer := chart.CreateRenderer().(*cartesianRenderer)
	renderer.Layout(fyne.NewSize(400, 300))
	if len(renderer.records) == 0 {
		t.Fatal("bar was not laid out")
	}
	chart.Clear()
	if len(renderer.records) != 0 {
		t.Errorf("Clear left %d bars in the renderer, want none", len(renderer.records))
	}
	if len(chart.Series()) != 0 {
		t.Errorf("Clear left series: %+v", chart.Series())
	}
}

func TestHistogramGapAndStackedOverlap(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	size := fyne.NewSize(500, 350)
	histogram := NewHistogramChart()
	histogram.SetBins([]float64{0, 1, 2, 3}, []float64{2, 4, 3})
	histogram.CreateRenderer().Layout(size)
	prevPos, prevSize, ok := histogram.DataRect(0, 0)
	if !ok {
		t.Fatal("DataRect failed on the first histogram bin")
	}
	wantGap := float32(histogramBarGap)
	for i := 1; i < 3; i++ {
		pos, barSize, ok := histogram.DataRect(0, i)
		if !ok {
			t.Fatalf("DataRect failed on histogram bin %d", i)
		}
		if gap := pos.X - (prevPos.X + prevSize.Width); math.Abs(float64(gap-wantGap)) > 0.01 {
			t.Errorf("histogram bin %d gap = %v, want %v", i, gap, wantGap)
		}
		prevPos, prevSize = pos, barSize
	}

	stacked := NewBarChart(WithStacked(true))
	stacked.SetSeries(
		Series{Name: "Base", Samples: []Sample{{X: 0, Y: 4}}},
		Series{Name: "Top", Samples: []Sample{{X: 0, Y: 3}}},
		Series{Name: "Neg A", Samples: []Sample{{X: 1, Y: -2}}},
		Series{Name: "Neg B", Samples: []Sample{{X: 1, Y: -3}}},
	)
	stacked.CreateRenderer().Layout(size)
	basePos, _, ok := stacked.DataRect(0, 0)
	if !ok {
		t.Fatal("DataRect failed on the base stacked bar")
	}
	topPos, topSize, ok := stacked.DataRect(1, 0)
	if !ok {
		t.Fatal("DataRect failed on the top stacked bar")
	}
	if topPos.Y+topSize.Height <= basePos.Y {
		t.Errorf("stacked segments leave a gap: base top at %v, upper segment ends at %v",
			basePos.Y, topPos.Y+topSize.Height)
	}
	if topPos.Y+topSize.Height > basePos.Y+barOverlap+0.5 {
		t.Errorf("stacked segment overlaps the base by too much: ends at %v, base top at %v",
			topPos.Y+topSize.Height, basePos.Y)
	}

	negPos, negSize, ok := stacked.DataRect(2, 0)
	if !ok {
		t.Fatal("DataRect failed on the negative base stacked bar")
	}
	negNextPos, _, ok := stacked.DataRect(3, 0)
	if !ok {
		t.Fatal("DataRect failed on the negative upper stacked bar")
	}
	if negNextPos.Y >= negPos.Y+negSize.Height {
		t.Errorf("negative stacked segments leave a gap: base ends at %v, upper starts at %v",
			negPos.Y+negSize.Height, negNextPos.Y)
	}
	if negNextPos.Y < negPos.Y+negSize.Height-barOverlap-0.5 {
		t.Errorf("negative stacked segment overlaps the base by too much: starts at %v, base ends at %v",
			negNextPos.Y, negPos.Y+negSize.Height)
	}
}
