package nyquist

import (
	"math"
	"testing"

	"bode-gm/internal/tf"
)

func simpleSystem() tf.TF {
	return tf.FromCoeffs([]float64{1}, []float64{1, 3, 3, 1}, 1, 0)
}

func TestTraceBasic(t *testing.T) {
	sys := simpleSystem()
	c, err := Trace(sys, 0.01, 100, 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Points) != 200 {
		t.Fatalf("expected 200 points, got %d", len(c.Points))
	}
	if c.Points[0].Omega < 0.01 || c.Points[0].Omega > 0.02 {
		t.Fatalf("first omega wrong: %f", c.Points[0].Omega)
	}
}

func TestTraceEncirclements(t *testing.T) {
	sys := simpleSystem()
	c, err := Trace(sys, 0.01, 100, 500)
	if err != nil {
		t.Fatal(err)
	}
	if c.Encircles != 0 {
		t.Fatalf("stable system should have 0 encirclements, got %d", c.Encircles)
	}
}

func TestClosestDistance(t *testing.T) {
	sys := simpleSystem()
	c, err := Trace(sys, 0.01, 100, 500)
	if err != nil {
		t.Fatal(err)
	}
	if c.ClosestDist <= 0 {
		t.Fatal("closest distance must be positive")
	}
	if c.ClosestOmega <= 0 {
		t.Fatal("closest omega must be positive")
	}
}

func TestBadRange(t *testing.T) {
	sys := simpleSystem()
	_, err := Trace(sys, 100, 0.01, 200)
	if err != ErrBadRange {
		t.Fatal("expected ErrBadRange")
	}
}

func TestDistanceToCritical(t *testing.T) {
	sys := simpleSystem()
	d := DistanceToCritical(sys, 1.0)
	if d <= 0 {
		t.Fatal("distance must be positive for stable system")
	}
}

func TestPeakMagnitude(t *testing.T) {
	sys := simpleSystem()
	peak, w := PeakMagnitude(sys, 0.01, 100, 200)
	if peak <= 0 {
		t.Fatal("peak must be positive")
	}
	if w <= 0 {
		t.Fatal("peak frequency must be positive")
	}
}

func TestStabilityFromNyquist(t *testing.T) {
	if !StabilityFromNyquist(0, 0) {
		t.Fatal("0 encirclements + 0 unstable poles = stable")
	}
	if StabilityFromNyquist(-1, 0) {
		t.Fatal("-1 encirclement should be unstable")
	}
}

func TestSensitivityPeak(t *testing.T) {
	sys := simpleSystem()
	peak, w := SensitivityPeak(sys, 0.01, 100, 200)
	if peak < 1 {
		t.Fatalf("sensitivity peak should be >= 1: got %f", peak)
	}
	if w <= 0 {
		t.Fatal("peak frequency must be positive")
	}
	_ = math.Pi
}
