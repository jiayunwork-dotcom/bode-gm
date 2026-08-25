package stability

import "testing"

func TestClosedLoopStableMinPhase(t *testing.T) {
	if !ClosedLoopStable(0, 0) {
		t.Fatal("P=0, N=0 should be stable")
	}
	if ClosedLoopStable(0, 1) {
		t.Fatal("P=0, N=1 should be unstable")
	}
}

func TestRHPOpenPolesStable(t *testing.T) {
	if n := RHPOpenPoles([]float64{1, 3, 2}); n != 0 {
		t.Fatalf("RHP=%d want 0", n)
	}
}

func TestMinimumPhase(t *testing.T) {
	if !MinimumPhase([]float64{1, 3, 2}) {
		t.Fatal("expected minimum phase")
	}
	if MinimumPhase([]float64{1, -1, -2}) {
		t.Fatal("s^2-s-2 has RHP pole, not minimum phase")
	}
}
