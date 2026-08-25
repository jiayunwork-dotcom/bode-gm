package freq

import (
	"math"
	"testing"
)

func TestRadHzRoundTrip(t *testing.T) {
	w := 2 * math.Pi
	if math.Abs(RadToHz(w)-1) > 1e-9 {
		t.Fatalf("RadToHz=%v want 1", RadToHz(w))
	}
	if math.Abs(HzToRad(1)-w) > 1e-9 {
		t.Fatalf("HzToRad=%v want 2pi", HzToRad(1))
	}
}

func TestCount(t *testing.T) {
	p := NewPointsPerDecade(10)
	if p.Count(2) != 20 {
		t.Fatalf("count=%d want 20", p.Count(2))
	}
}

func TestNiceGrid(t *testing.T) {
	g := NiceGrid(1, 100, 2)
	if len(g) < 5 {
		t.Fatalf("grid too short: %d", len(g))
	}
	if math.Abs(g[0]-1) > 1e-9 {
		t.Fatalf("first=%v want 1", g[0])
	}
}
