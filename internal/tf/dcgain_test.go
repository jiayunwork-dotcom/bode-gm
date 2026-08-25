package tf

import (
	"math"
	"testing"
)

func TestDCGainIntegrator(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 2}, 1, 0)
	if math.Abs(tf.DCGain()-0.5) > 1e-9 {
		t.Fatalf("dc=%v want 0.5", tf.DCGain())
	}
}

func TestTypeIntegrator(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0)
	if tf.Type() != 1 {
		t.Fatalf("type=%d want 1", tf.Type())
	}
	if math.Abs(LowFreqSlope(tf)+20) > 1e-9 {
		t.Fatalf("slope=%v want -20", LowFreqSlope(tf))
	}
}

func TestTypeNoIntegrator(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	if tf.Type() != 0 {
		t.Fatalf("type=%d want 0", tf.Type())
	}
}
