package delay

import (
	"math"
	"testing"
)

func TestPadeSecondOrderPhase(t *testing.T) {
	L, w := 0.05, 1.0
	if err := PhaseError(L, w); math.Abs(err) > 0.01 {
		t.Fatalf("phase error=%v want small", err)
	}
}

func TestMagnitudeRippleSmall(t *testing.T) {
	if r := MagnitudeRipple(0.05, 1.0); math.Abs(r) > 0.01 {
		t.Fatalf("ripple=%v want small", r)
	}
}

func TestPadeSecondOrderForm(t *testing.T) {
	p := PadeSecondOrder(0.3)
	if math.Abs(p.Gain-1) > 1e-9 {
		t.Fatalf("gain=%v want 1", p.Gain)
	}
}
