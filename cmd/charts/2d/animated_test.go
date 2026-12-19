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
