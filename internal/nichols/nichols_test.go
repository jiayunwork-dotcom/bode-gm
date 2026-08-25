package nichols

import (
	"testing"

	"bode-gm/internal/tf"
)

func simpleSystem() tf.TF {
	return tf.FromCoeffs([]float64{1}, []float64{1, 3, 3, 1}, 1, 0)
}

func TestComputeBasic(t *testing.T) {
	sys := simpleSystem()
	c, err := Compute(sys, 0.01, 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Points) != 100 {
		t.Fatalf("expected 100 points, got %d", len(c.Points))
	}
}

func TestComputeBadRange(t *testing.T) {
	sys := simpleSystem()
	_, err := Compute(sys, 100, 0.01, 100)
	if err != ErrBadRange {
		t.Fatal("expected ErrBadRange")
	}
}

func TestClosedLoopMagnitude(t *testing.T) {
	sys := simpleSystem()
	m := ClosedLoopMagnitude(sys, 0.1)
	if m <= 0 || m > 10 {
		t.Fatalf("unexpected closed-loop magnitude: %f", m)
	}
}

func TestClosedLoopPhase(t *testing.T) {
	sys := simpleSystem()
	p := ClosedLoopPhase(sys, 0.1)
	if p > 0 || p < -360 {
		t.Fatalf("unexpected phase: %f", p)
	}
}

func TestMContour(t *testing.T) {
	pts := MContour(2.0, 50)
	if len(pts) != 50 {
		t.Fatalf("expected 50 points, got %d", len(pts))
	}
}

func TestNContour(t *testing.T) {
	pts := NContour(30, 50)
	if len(pts) != 50 {
		t.Fatalf("expected 50 points, got %d", len(pts))
	}
}

func TestResonantPeak(t *testing.T) {
	sys := simpleSystem()
	db, w := ResonantPeak(sys, 0.01, 100, 200)
	if w <= 0 {
		t.Fatal("peak frequency must be positive")
	}
	_ = db
}
