package poly

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestEvalQuadratic(t *testing.T) {
	p := New([]float64{1, 3, 2})
	if got := p.Eval(-1); math.Abs(got) > 1e-9 {
		t.Fatalf("p(-1)=%v want 0", got)
	}
	if got := p.Eval(-2); math.Abs(got) > 1e-9 {
		t.Fatalf("p(-2)=%v want 0", got)
	}
}

func TestEvalComplexMatchesContinuous(t *testing.T) {
	p := New([]float64{1, 1, 1})
	z := p.EvalAt(1)
	if math.Abs(real(z)) > 1e-9 || math.Abs(imag(z)-1) > 1e-9 {
		t.Fatalf("p(j1)=%v want 0+1i", z)
	}
}

func TestDegreeAndZero(t *testing.T) {
	p := New([]float64{0, 0, 5})
	if p.Degree() != 0 {
		t.Fatalf("degree=%d want 0", p.Degree())
	}
	z := New([]float64{0, 0, 0})
	if !z.IsZero() {
		t.Fatalf("expected zero polynomial")
	}
}

func TestHasNaN(t *testing.T) {
	p := New([]float64{1, math.NaN()})
	if !p.HasNaN() {
		t.Fatalf("expected HasNaN true")
	}
}

func TestFromRoots(t *testing.T) {
	p := FromRoots([]float64{-1, -2})
	if len(p.C) != 3 {
		t.Fatalf("len=%d want 3", len(p.C))
	}
	want := []float64{1, 3, 2}
	for i := range want {
		if math.Abs(p.C[i]-want[i]) > 1e-9 {
			t.Fatalf("coeff[%d]=%v want %v", i, p.C[i], want[i])
		}
	}
}

func TestFromComplexRoots(t *testing.T) {
	p := FromComplexRoots([][2]float64{{0, 1}})
	z := p.EvalAt(1)
	if cmplx.Abs(z) > 1e-9 {
		t.Fatalf("p(j1)=%v want 0", z)
	}
}

func TestGain(t *testing.T) {
	p := New([]float64{1, 1}).Gain(2)
	if math.Abs(p.C[0]-2) > 1e-9 || math.Abs(p.C[1]-2) > 1e-9 {
		t.Fatalf("gain scaling wrong: %v", p.C)
	}
}
