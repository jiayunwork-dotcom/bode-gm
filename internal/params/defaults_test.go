package params

import (
	"math"
	"testing"
)

func TestMarginsSearch(t *testing.T) {
	s := MarginsSearch()
	if s.W0 != 1e-4 || s.W1 != 1e4 || s.N != 4000 {
		t.Fatalf("defaults wrong: %+v", s)
	}
	if math.Abs(s.GridSpan()-8) > 1e-9 {
		t.Fatalf("span=%v want 8", s.GridSpan())
	}
}

func TestSanitizeSearch(t *testing.T) {
	s := SanitizeSearch(DefaultSearch{W0: -1, W1: 0, N: 1})
	if s.W0 <= 0 || s.W1 <= s.W0 || s.N < 100 {
		t.Fatalf("sanitize failed: %+v", s)
	}
}
