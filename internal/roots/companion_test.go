package roots

import (
	"math"
	"testing"
)

func TestCompanionMatrix(t *testing.T) {
	c := CompanionMatrix([]float64{1, 3, 2})
	if len(c) != 2 {
		t.Fatalf("size=%d", len(c))
	}
	if math.Abs(c[1][0]-1) > 1e-9 {
		t.Fatalf("subdiag=%v want 1", c[1][0])
	}
	if math.Abs(c[0][1]-(-3)) > 1e-9 || math.Abs(c[1][1]-(-2)) > 1e-9 {
		t.Fatalf("last col wrong: %v %v", c[0][1], c[1][1])
	}
}

func TestCharacteristicSum(t *testing.T) {
	rs := Solve([]float64{1, 3, 2}, 0)
	if s := CharacteristicSum([]float64{1, 3, 2}, rs); math.Abs(s) > 1e-3 {
		t.Fatalf("char sum residual=%v", s)
	}
}

func TestTrace(t *testing.T) {
	c := CompanionMatrix([]float64{1, 3, 2})
	if math.Abs(Trace(c)-(-2)) > 1e-9 {
		t.Fatalf("trace=%v want -2", Trace(c))
	}
}
