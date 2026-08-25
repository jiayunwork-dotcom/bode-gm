package sweep

import (
	"math"
	"testing"

	"bode-gm/internal/tf"
)

func TestGridLog(t *testing.T) {
	g, err := Grid(0.1, 10, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 3 {
		t.Fatalf("len=%d", len(g))
	}
	if math.Abs(g[0]-0.1) > 1e-9 || math.Abs(g[2]-10) > 1e-9 {
		t.Fatalf("endpoints %v %v", g[0], g[2])
	}
}

func TestGridEmpty(t *testing.T) {
	if _, err := Grid(0.1, 10, 0); err != errEmptyGrid {
		t.Fatalf("want errEmptyGrid got %v", err)
	}
}

func TestBodeIntegrator(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	grid, _ := Grid(0.1, 10, 10)
	pts, err := Bode(tf0, grid)
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 10 {
		t.Fatalf("want 10 points got %d", len(pts))
	}
	if math.Abs(pts[9].DB+20.043) > 1e-2 {
		t.Fatalf("db at omega=10 not -20? got %v", pts[9].DB)
	}
}

func TestBodeEmptyGrid(t *testing.T) {
	if _, err := Bode(tf.FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0), nil); err != errEmptyGrid {
		t.Fatalf("want errEmptyGrid got %v", err)
	}
}

func TestLinearGrid(t *testing.T) {
	g, err := LinearGrid(0, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if g[0] != 0 || g[1] != 1 {
		t.Fatalf("linear grid wrong: %v", g)
	}
}
