package margin

import (
	"testing"

	"bode-gm/internal/tf"
)

func TestNyquistSamples(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	pts := Nyquist(tf0, 1e-2, 1e2, 50)
	if len(pts) != 50 {
		t.Fatalf("len=%d", len(pts))
	}
}

func TestEncirclementsStable(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	pts := Nyquist(tf0, 1e-3, 1e3, 2000)
	if n := EncirclementsOfMinusOne(pts); n != 0 {
		t.Fatalf("encirclements=%d want 0", n)
	}
}
