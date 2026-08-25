package delay

import (
	"math"
	"testing"
)

func TestPhaseContribution(t *testing.T) {
	if got := PhaseContribution(1, 2); math.Abs(got-(-2)) > 1e-9 {
		t.Fatalf("got %v want -2", got)
	}
}

func TestMarginReductionPositive(t *testing.T) {
	r := MarginReduction(1, 0.5)
	if r <= 0 {
		t.Fatalf("reduction should be positive, got %v", r)
	}
}

func TestDelayNeverIncreasesPM(t *testing.T) {
	if DelayIncreasesPM(45, 1, 0.1) {
		t.Fatalf("delay must not increase PM")
	}
}

func TestEffectivePhaseMargin(t *testing.T) {
	got := EffectivePhaseMargin(60, 1, 0.1)
	want := 60 - 0.1*180/math.Pi
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v want %v", got, want)
	}
}
