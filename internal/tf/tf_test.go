package tf

import (
	"math"
	"testing"
)

func TestValidateImproper(t *testing.T) {
	tf := FromCoeffs([]float64{1, 0, 0}, []float64{1, 1}, 1, 0)
	if err := tf.Validate(); err != errImproper {
		t.Fatalf("want errImproper got %v", err)
	}
}

func TestValidateNaN(t *testing.T) {
	tf := FromCoeffs([]float64{math.NaN(), 1}, []float64{1, 1}, 1, 0)
	if err := tf.Validate(); err != errNaN {
		t.Fatalf("want errNaN got %v", err)
	}
}

func TestValidateNegativeDelay(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 1}, 1, -1)
	if err := tf.Validate(); err != errNegativeDelay {
		t.Fatalf("want errNegativeDelay got %v", err)
	}
}

func TestEvalIntegratorGain(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	r := tf.At(1)
	if math.Abs(r.Magnitude-math.Sqrt(0.5)) > 1e-9 {
		t.Fatalf("mag=%v want %v", r.Magnitude, math.Sqrt(0.5))
	}
}

func TestDelayPhase(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1}, 1, 1)
	r := tf.At(1)
	want := -1.0
	if math.Abs(r.Phase-want) > 1e-9 {
		t.Fatalf("phase=%v want %v", r.Phase, want)
	}
}

func TestFromZerosPoles(t *testing.T) {
	tf := FromZerosPoles([]float64{}, []float64{-1, -2}, 1, 0)
	r := tf.At(0)
	if math.Abs(r.Magnitude-0.5) > 1e-9 {
		t.Fatalf("G(0) for 1/((s+1)(s+2)) = %v want 0.5", r.Magnitude)
	}
}
