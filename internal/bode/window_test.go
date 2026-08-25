package bode

import (
	"math"
	"testing"

	"bode-gm/internal/tf"
)

func TestWindowAroundCrossover(t *testing.T) {
	w0, w1 := Window(tf.FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0), 0.4457)
	if math.Abs(w0-0.04457) > 1e-3 || math.Abs(w1-4.457) > 1e-2 {
		t.Fatalf("window=%v %v", w0, w1)
	}
}

func TestCornerFrequencies(t *testing.T) {
	tf := tf.FromCoeffs([]float64{1}, []float64{1, 3, 2}, 1, 0)
	cf := CornerFrequencies(tf)
	if len(cf) != 2 {
		t.Fatalf("corners=%v want 2", cf)
	}
}
