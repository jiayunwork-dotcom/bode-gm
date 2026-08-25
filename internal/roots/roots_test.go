package roots

import (
	"math"
	"testing"
)

func TestSolveQuadratic(t *testing.T) {
	rs := Solve([]float64{1, 3, 2}, 0)
	if len(rs) != 2 {
		t.Fatalf("len=%d", len(rs))
	}
	reals := []float64{real(rs[0]), real(rs[1])}
	imags := []float64{imag(rs[0]), imag(rs[1])}
	for i := 0; i < 2; i++ {
		if math.Abs(imags[i]) > 1e-6 {
			t.Fatalf("root %d has imag %v", i, imags[i])
		}
		if math.Abs(reals[i]+1) > 1e-4 && math.Abs(reals[i]+2) > 1e-4 {
			t.Fatalf("root %d real=%v", i, reals[i])
		}
	}
}

func TestCountRHPStable(t *testing.T) {
	rs := Solve([]float64{1, 3, 2}, 0)
	if n := CountRHP(rs, 1e-6); n != 0 {
		t.Fatalf("RHP count=%d want 0", n)
	}
}

func TestCountRHPUnstable(t *testing.T) {
	rs := Solve([]float64{1, -1, -2}, 0)
	if n := CountRHP(rs, 1e-6); n != 1 {
		t.Fatalf("RHP count=%d want 1", n)
	}
}
