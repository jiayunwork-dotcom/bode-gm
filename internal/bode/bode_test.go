package bode

import (
	"math"
	"testing"

	"bode-gm/internal/tf"
)

func TestComputeIntegrator(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	grid, _ := DefaultGrid(0.1, 10, 20)
	d, err := Compute(tf0, grid)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.DB) != 20 || len(d.Deg) != 20 {
		t.Fatalf("lengths %d %d", len(d.DB), len(d.Deg))
	}
}

func TestComputeEmptyGrid(t *testing.T) {
	tf0 := tf.FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	if _, err := Compute(tf0, nil); err == nil {
		t.Fatal("expected empty grid error")
	}
}

func TestDefaultGridRange(t *testing.T) {
	g, err := DefaultGrid(1e-2, 1e2, 50)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(g[0]-1e-2) > 1e-12 || math.Abs(g[49]-1e2) > 1e-12 {
		t.Fatalf("endpoints %v %v", g[0], g[49])
	}
}
