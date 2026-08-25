package sweep

import (
	"testing"
)

func TestRefineAddsPoints(t *testing.T) {
	g := []float64{0.1, 1, 10}
	db := []float64{0, -20, -40}
	r := Refine(g, db, 2)
	if len(r) <= len(g) {
		t.Fatalf("refine should add points: %v", r)
	}
}

func TestSteepRegions(t *testing.T) {
	db := []float64{0, -1, -25, -26}
	idx := SteepRegions(db, 5)
	if len(idx) != 1 || idx[0] != 1 {
		t.Fatalf("steep idx=%v want [1]", idx)
	}
}

func TestDedupe(t *testing.T) {
	in := []float64{1, 1, 2, 2}
	out := dedupe(in)
	if len(out) != 2 {
		t.Fatalf("dedupe len=%d", len(out))
	}
}
