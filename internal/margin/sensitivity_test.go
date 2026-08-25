package margin

import (
	"testing"

	"bode-gm/internal/tf"
)

func TestGainSweepMonotonic(t *testing.T) {
	plant := tf.FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0)
	gains := []float64{0.5, 1, 2, 4, 8}
	pm := GainSweep(plant, gains, 1e-3, 1e3, 4000)
	for i := 1; i < len(pm); i++ {
		if pm[i] >= pm[i-1] {
			t.Fatalf("PM should drop as K rises: %v -> %v", pm[i-1], pm[i])
		}
	}
}

func TestPMDerivativeNegative(t *testing.T) {
	plant := tf.FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0)
	d := PMDerivative(plant, 1, 0.5, 1e-3, 1e3, 4000)
	if !(d < 0) {
		t.Fatalf("dPM/dlogK=%v want negative", d)
	}
}
