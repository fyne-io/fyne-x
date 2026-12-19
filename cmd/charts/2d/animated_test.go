package main

import (
	"math"
	"testing"
)

func TestEQLevels(t *testing.T) {
	levels := make([]float64, eqBands)
	eqLevels(levels, 0, 1)
	for i, value := range levels {
		if value < 4 || value > 96 {
			t.Fatalf("band %d level = %v, want inside 4..96", i, value)
		}
	}

	if hz := eqFrequency(0); math.Abs(hz-20) > 1e-6 {
		t.Errorf("first band frequency = %v, want 20", hz)
	}
	if hz := eqFrequency(eqBands - 1); math.Abs(hz-20000) > 1e-6 {
		t.Errorf("last band frequency = %v, want 20000", hz)
	}

	before := append([]float64(nil), levels...)
	eqLevels(levels, 0.56, 0.05)
	changed := false
	for i := range levels {
		if math.Abs(levels[i]-before[i]) > 1 {
			changed = true
			break
		}
	}
	if !changed {
		t.Error("simulated spectrum did not change between frames")
	}
}

func BenchmarkEQLevels(b *testing.B) {
	levels := make([]float64, eqBands)
	eqLevels(levels, 0, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eqLevels(levels, float64(i)*0.016, 0.016)
	}
}

func TestInterpolateValues(t *testing.T) {
	from := []float64{0, 100}
	target := []float64{100, 0}
	out := make([]float64, 2)

	interpolateValues(from, target, out, 0)
	if out[0] != 0 || out[1] != 100 {
		t.Errorf("progress 0 gave %v, want %v", out, from)
	}
	interpolateValues(from, target, out, 1)
	if out[0] != 100 || out[1] != 0 {
		t.Errorf("progress 1 gave %v, want %v", out, target)
	}
	interpolateValues(from, target, out, 0.5)
	if out[0] != 50 || out[1] != 50 {
		t.Errorf("progress 0.5 gave %v, want midway values", out)
	}

	if len(transitionYears) != len(transitionValues) {
		t.Fatalf("transition years = %d, datasets = %d", len(transitionYears), len(transitionValues))
	}
	for i, values := range transitionValues {
		if len(values) != len(months) {
			t.Errorf("dataset %d has %d months, want %d", i, len(values), len(months))
		}
	}
}
