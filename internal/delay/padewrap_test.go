package delay

import (
	"math"
	"testing"
)

func TestPadeMatchesExactPhase(t *testing.T) {
	L, w := 0.1, 1.0
	pade := PadePhaseAt(L, w)
	exact := -w * L
	if math.Abs(pade-exact) > 0.02 {
		t.Fatalf("pade=%v exact=%v", pade, exact)
	}
}

func TestPadeReductionPositive(t *testing.T) {
	if r := PadeReduction(0.2, 2.0); r <= 0 {
		t.Fatalf("reduction=%v want positive", r)
	}
}

func TestPadeFirstOrderForm(t *testing.T) {
	p := PadeFirstOrder(0.5)
	if math.Abs(p.Gain-1) > 1e-9 {
		t.Fatalf("gain=%v want 1", p.Gain)
	}
}
