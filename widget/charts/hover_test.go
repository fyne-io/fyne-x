package charts

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestScatterGetDataAt(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewScatterChart()
	chart.SetSeries(
		Series{Name: "Left", Samples: []Sample{{X: 1, Y: 1}, {X: 2, Y: 2}}},
		Series{Name: "Right", Samples: []Sample{{X: 9, Y: 9}, {X: 10, Y: 10}}},
	)

	win := test.NewWindow(chart)
	win.Resize(fyne.NewSize(600, 400))
	win.Show()
	defer win.Close()

	renderer := chart.renderer.(*cartesianRenderer)
	for _, expected := range []struct {
		series, index int
	}{
		{0, 1},
		{1, 0},
	} {
		position := renderer.AtIndex(expected.series, expected.index).Position
		got := chart.GetDataAt(fyne.PointEvent{Position: position})
		if len(got) != 1 || got[0].Series != expected.series || got[0].Index != expected.index {
			t.Errorf("GetDataAt at %v = %+v, want series %d index %d",
				position, got, expected.series, expected.index)
		}
	}

	if got := chart.GetDataAt(fyne.PointEvent{Position: fyne.NewPos(300, 200)}); len(got) != 0 {
		t.Errorf("GetDataAt in empty space = %+v, want nothing", got)
	}
}

func TestLineGetDataAt(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart()
	chart.SetSeries(
		Series{Name: "Low", Samples: []Sample{{X: 0, Y: -10}, {X: 1, Y: -10}}},
		Series{Name: "High", Samples: []Sample{{X: 0, Y: 10}, {X: 1, Y: 10}}},
	)

	win := test.NewWindow(chart)
	win.Resize(fyne.NewSize(600, 400))
	win.Show()
	defer win.Close()

	renderer := chart.renderer.(*cartesianRenderer)
	for _, expected := range []struct {
		series, index int
	}{
		{0, 0},
		{1, 1},
	} {
		position := renderer.AtIndex(expected.series, expected.index).Position
		got := chart.GetDataAt(fyne.PointEvent{Position: position})
		if len(got) != 1 || got[0].Series != expected.series {
			t.Errorf("GetDataAt at %v = %+v, want series %d", position, got, expected.series)
		}
	}
}

func TestBarGetDataAt(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewBarChart()
	chart.SetSeries(
		Series{Name: "A", Samples: []Sample{{X: 0, Y: 2}, {X: 1, Y: 4}}},
		Series{Name: "B", Samples: []Sample{{X: 0, Y: 1}, {X: 1, Y: 3}}},
	)

	win := test.NewWindow(chart)
	win.Resize(fyne.NewSize(600, 400))
	win.Show()
	defer win.Close()

	renderer := chart.renderer.(*cartesianRenderer)
	for index, record := range renderer.records {
		position := fyne.NewPos(record.pos.X+record.size.Width/2, record.pos.Y+record.size.Height/2)
		got := chart.GetDataAt(fyne.PointEvent{Position: position})
		if len(got) != 1 || got[0].Series != record.info.Series || got[0].Index != record.info.Index {
			t.Errorf("GetDataAt on bar %d = %+v, want %+v", index, got, record.info)
		}
	}

	// hovering above a bar still shows its value
	first := renderer.records[0]
	above := fyne.NewPos(first.pos.X+first.size.Width/2, 20)
	if got := chart.GetDataAt(fyne.PointEvent{Position: above}); len(got) != 1 {
		t.Errorf("GetDataAt above a bar = %+v, want the bar value", got)
	}

	// but the axis labels and the legend are outside the plot area
	if got := chart.GetDataAt(fyne.PointEvent{Position: fyne.NewPos(2, 2)}); len(got) != 0 {
		t.Errorf("GetDataAt outside the plot = %+v, want nothing", got)
	}
}

func TestPieGetDataAt(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart()
	chart.SetSlices(
		Slice{Name: "Big", Value: 70},
		Slice{Name: "Small", Value: 30},
	)

	win := test.NewWindow(chart)
	win.Resize(fyne.NewSize(600, 400))
	win.Show()
	defer win.Close()

	renderer := chart.renderer.(*pieChartRenderer)
	for index := 0; index < 2; index++ {
		position := renderer.AtIndex(0, index).Position
		got := chart.GetDataAt(fyne.PointEvent{Position: position})
		if len(got) != 1 || got[0].Index != index {
			t.Errorf("GetDataAt at %v = %+v, want slice %d", position, got, index)
		}
	}

	if got := chart.GetDataAt(fyne.PointEvent{Position: fyne.NewPos(2, 2)}); len(got) != 0 {
		t.Errorf("GetDataAt outside the pie = %+v, want nothing", got)
	}
}
