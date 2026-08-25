package poly

import (
	"math"
	"testing"
)

func TestDerivative(t *testing.T) {
	p := New([]float64{1, 3, 2})
	d := Derivative(p)
	if len(d.C) != 2 {
		t.Fatalf("len=%d", len(d.C))
	}
	if math.Abs(d.C[0]-2) > 1e-9 || math.Abs(d.C[1]-3) > 1e-9 {
		t.Fatalf("deriv=%v", d.C)
	}
}

func TestIntegral(t *testing.T) {
	p := New([]float64{2, 3})
	in := Integral(p)
	if math.Abs(in.C[0]-1) > 1e-9 || math.Abs(in.C[1]-3) > 1e-9 {
		t.Fatalf("integ=%v", in.C)
	}
}

func TestSlopeAtInfinity(t *testing.T) {
	p := New([]float64{1, 0, 0})
	if s := SlopeAtInfinity(p); s != 40 {
		t.Fatalf("slope=%v want 40", s)
	}
}
