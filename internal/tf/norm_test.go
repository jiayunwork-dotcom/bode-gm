package tf

import (
	"math"
	"testing"
)

func TestNormalizeDenominator(t *testing.T) {
	tf := FromCoeffs([]float64{2}, []float64{2, 4}, 1, 0)
	n := tf.NormalizeDenominator()
	if math.Abs(n.Den.C[0]-1) > 1e-9 || math.Abs(n.Den.C[1]-2) > 1e-9 {
		t.Fatalf("den=%v", n.Den.C)
	}
	if math.Abs(n.Num.C[0]-1) > 1e-9 {
		t.Fatalf("num=%v", n.Num.C)
	}
}

func TestUnityDCGain(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 2}, 1, 0)
	u := tf.UnityDCGain()
	if math.Abs(u.DCGain()-1) > 1e-6 {
		t.Fatalf("dc=%v want 1", u.DCGain())
	}
}
