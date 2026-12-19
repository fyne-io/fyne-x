package charts

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestPieLegendHidden(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart(WithLegend(false))
	chart.SetSlices(
		Slice{Name: "A", Value: 70},
		Slice{Name: "B", Value: 30},
	)
	renderer := newPieChartRenderer(chart)
	size := fyne.NewSize(300, 200)
	renderer.Layout(size)

	if renderer.legend.box.Visible() {
		t.Error("pie legend is visible with WithLegend(false)")
	}
	if got := renderer.image.Size().Width; got != size.Width {
		t.Errorf("pie width with hidden legend = %v, want %v", got, size.Width)
	}

	chart.SetLegend(true)
	renderer.Layout(size)
	if !renderer.legend.box.Visible() {
		t.Error("pie legend is hidden after SetLegend(true)")
	}
	if got := renderer.image.Size().Width; got >= size.Width {
		t.Errorf("pie width with visible legend = %v, want less than %v", got, size.Width)
	}
}

func TestPieFullSlice(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart()
	chart.SetSlices(Slice{Name: "All", Value: 100})
	renderer := newPieChartRenderer(chart)

	img, ok := renderer.raster(160, 160).(*image.RGBA)
	if !ok {
		t.Fatal("pie raster is not an RGBA image")
	}
	opaque := 0
	for y := range 160 {
		for x := range 160 {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha != 0 {
				opaque++
			}
		}
	}
	if opaque < 10000 {
		t.Errorf("100%% pie slice drew %d opaque pixels, want a full disc", opaque)
	}
	if _, _, _, alpha := img.At(80, 80).RGBA(); alpha == 0 {
		t.Error("center of a 100% pie slice is transparent")
	}
}

func TestPieLabelsStayInsideChart(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart(WithSliceLabels(true))
	chart.SetSlices(
		Slice{Name: "Chrome", Value: 34},
		Slice{Name: "Safari", Value: 18},
		Slice{Name: "Firefox", Value: 9},
		Slice{Name: "Edge", Value: 5},
		Slice{Name: "Other", Value: 34},
	)
	renderer := chart.CreateRenderer().(*pieChartRenderer)

	for _, size := range []fyne.Size{
		fyne.NewSize(500, 350),
		fyne.NewSize(360, 260),
		fyne.NewSize(220, 160),
	} {
		renderer.Layout(size)
		drawSize := renderer.image.Size()
		visible := 0
		for _, label := range renderer.labelList {
			if !label.text.Visible() {
				continue
			}
			visible++
			pos := label.text.Position()
			labelSize := label.text.Size()
			if pos.X < -0.5 || pos.Y < -0.5 ||
				pos.X+labelSize.Width > drawSize.Width+0.5 ||
				pos.Y+labelSize.Height > drawSize.Height+0.5 {
				t.Errorf("size %v: label %q at %v size %v overflows draw area %v",
					size, label.text.Text, pos, labelSize, drawSize)
			}
		}
		if size.Width >= 500 && visible == 0 {
			t.Errorf("size %v: no pie label is visible", size)
		}
	}
}

func TestPieLegendPositionsAndHitTest(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart(WithLegendPosition(LegendLeft))
	chart.SetSlices(
		Slice{Name: "All", Value: 100},
	)
	renderer := chart.CreateRenderer().(*pieChartRenderer)
	size := fyne.NewSize(600, 400)
	renderer.Layout(size)

	legendPos := renderer.legend.box.Position()
	legendSize := renderer.legend.box.Size()
	imagePos := renderer.image.Position()
	if imagePos.X <= 0 {
		t.Fatalf("pie image position with left legend = %v, want a shifted image", imagePos)
	}
	if legendPos.X < 0 || legendPos.X+legendSize.Width > imagePos.X {
		t.Errorf("left legend at %v width %v overlaps the pie image at %v",
			legendPos, legendSize.Width, imagePos)
	}

	point, ok := chart.DataPosition(0, 0)
	if !ok || point.X < imagePos.X || point.X > imagePos.X+renderer.image.Size().Width {
		t.Fatalf("DataPosition with left legend = %v, want inside the shifted pie image %v", point, imagePos)
	}
	infos := chart.GetDataAt(fyne.PointEvent{Position: point})
	if len(infos) != 1 || infos[0].Index != 0 {
		t.Errorf("GetDataAt on a shifted pie = %+v, want slice 0", infos)
	}

	chart.SetLegendPosition(LegendAuto)
	renderer.Layout(size)
	if got := renderer.image.Position().X; got != 0 {
		t.Errorf("pie image position with automatic legend = %v, want 0", got)
	}
}
