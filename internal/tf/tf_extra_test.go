package tf

import (
	"math"
	"testing"
)

func TestToZPKIntegrator(t *testing.T) {
	tf := FromCoeffs([]float64{1}, []float64{1, 1}, 2, 0)
	z := tf.ToZPK()
	if math.Abs(z.K-2) > 1e-6 {
		t.Fatalf("gain=%v want 2", z.K)
	}
	if len(z.Poles) != 1 {
		t.Fatalf("poles=%d want 1", len(z.Poles))
	}
}

func TestCascade(t *testing.T) {
	a := FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	b := FromCoeffs([]float64{1}, []float64{1, 2}, 1, 0)
	c := Cascade(a, b)
	r := c.At(0)
	if math.Abs(r.Magnitude-0.5) > 1e-6 {
		t.Fatalf("mag=%v want 0.5", r.Magnitude)
	}
}

func TestCascadeDelayAdds(t *testing.T) {
	a := FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0.3)
	b := FromCoeffs([]float64{1}, []float64{1}, 1, 0.2)
	c := Cascade(a, b)
	if math.Abs(c.Delay-0.5) > 1e-9 {
		t.Fatalf("delay=%v want 0.5", c.Delay)
	}
}

func TestFeedback(t *testing.T) {
	g := FromCoeffs([]float64{1}, []float64{1, 1}, 1, 0)
	cl := Feedback(g)
	if len(cl.Den.C) != 2 {
		t.Fatalf("den len=%d", len(cl.Den.C))
	}
}
