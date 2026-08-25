package bode

import (
	"math"
	"testing"

	"bode-gm/internal/tf"
)

func TestSlopeAtIntegrator(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0)
	if s := SlopeAt(tf0); math.Abs(s+60) > 1e-9 {
		t.Fatalf("slope=%v want -60", s)
	}
}

func TestAsymptoteLowFreq(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 2}, 1, 0)
	db := Asymptote(tf0, 0.01)
	if math.Abs(db-(-6.02)) > 0.5 {
		t.Fatalf("asymptote db=%v want ~ -6", db)
	}
}
