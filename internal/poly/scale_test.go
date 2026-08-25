package poly

import (
	"math"
	"testing"
)

func TestSubstituteAScale(t *testing.T) {
	p := New([]float64{1, 1})
	q := SubstituteAScale(p, 2)
	if math.Abs(q.C[0]-2) > 1e-9 || math.Abs(q.C[1]-1) > 1e-9 {
		t.Fatalf("scale wrong: %v", q.C)
	}
}

func TestSubstituteSOverA(t *testing.T) {
	p := New([]float64{1, 1})
	q := SubstituteSOverA(p, 2)
	if math.Abs(q.C[0]-0.5) > 1e-9 || math.Abs(q.C[1]-1) > 1e-9 {
		t.Fatalf("s/a wrong: %v", q.C)
	}
}

func TestShiftRoot(t *testing.T) {
	p := New([]float64{1, -1})
	q := Shift(p, -1)
	if math.Abs(q.C[0]-1) > 1e-9 || math.Abs(q.C[1]) > 1e-9 {
		t.Fatalf("shift wrong: %v", q.C)
	}
}
