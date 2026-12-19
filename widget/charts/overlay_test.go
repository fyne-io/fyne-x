package charts

import (
	"testing"
)

func TestSetOverlay(t *testing.T) {
	chart := NewHistogramChart()
	chart.SetBins([]float64{0, 10, 20}, []float64{3, 8})
	chart.SetOverlay(
		Series{Name: "Mean", Samples: []Sample{{X: 10, Y: 0}, {X: 10, Y: 8}}},
		Series{Name: "Fit", Samples: []Sample{{X: 0, Y: 3}, {X: 20, Y: 3}}},
	)

	overlays := chart.Overlays()
	if len(overlays) != 2 {
		t.Fatalf("Overlays() returned %d series, want 2", len(overlays))
	}
	if overlays[0].Name != "Mean" || overlays[1].Name != "Fit" {
		t.Errorf("Overlays() = %v, want Mean and Fit", overlays)
	}

	// the returned slice must be a copy
	overlays[0].Name = "changed"
	if chart.Overlays()[0].Name != "Mean" {
		t.Error("Overlays() returned the internal slice")
	}

	chart.AddOverlay(Series{Name: "Other"})
	if len(chart.Overlays()) != 3 {
		t.Errorf("AddOverlay did not append the series")
	}
}

func TestWithOverlay(t *testing.T) {
	chart := NewLineChart(WithOverlay(Series{Name: "Mean"}))
	if got := chart.Overlays(); len(got) != 1 || got[0].Name != "Mean" {
		t.Errorf("WithOverlay = %v, want one Mean series", got)
	}
}

func TestOverlayNotAvailableForPie(t *testing.T) {
	chart := NewPieChart()
	chart.SetOverlay(Series{Name: "Mean"})
	if got := chart.Overlays(); len(got) != 0 {
		t.Errorf("SetOverlay on a pie chart added %v", got)
	}
	chart.AddOverlay(Series{Name: "Other"})
	if got := chart.Overlays(); len(got) != 0 {
		t.Errorf("AddOverlay on a pie chart added %v", got)
	}
}
