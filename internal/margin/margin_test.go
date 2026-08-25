package margin

import (
	"testing"

	"bode-gm/internal/tf"
)

func plant2p(K float64) tf.TF {
	return tf.FromCoeffs([]float64{K}, []float64{1, 3, 2, 0}, 1, 0)
}

func TestPlant2pPositivePM(t *testing.T) {
	m, err := Compute(plant2p(1), 1e-3, 1e3, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if !m.HasGainCrossover {
		t.Fatal("expected finite gain crossover")
	}
	if m.PhaseMargin <= 0 || m.PhaseMargin > 90 {
		t.Fatalf("PM=%v want positive tens of degrees", m.PhaseMargin)
	}
	if !m.Stable {
		t.Fatalf("expected stable plant")
	}
}

func TestKGainReducesPM(t *testing.T) {
	m1, _ := Compute(plant2p(1), 1e-3, 1e3, 4000)
	m2, _ := Compute(plant2p(4), 1e-3, 1e3, 4000)
	if m2.PhaseMargin >= m1.PhaseMargin {
		t.Fatalf("increasing K should reduce PM: %v vs %v", m2.PhaseMargin, m1.PhaseMargin)
	}
	if m2.GainCrossover <= m1.GainCrossover {
		t.Fatalf("increasing K should shift omega_c right: %v vs %v", m2.GainCrossover, m1.GainCrossover)
	}
}

func TestKToZeroGainMarginInfinite(t *testing.T) {
	m, err := Compute(plant2p(1e-6), 1e-3, 1e3, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if !m.HasPhaseCrossover {
		t.Fatal("expected a finite phase crossover")
	}
	if m.GainMargin < 1e3 {
		t.Fatalf("tiny K should give huge GM, got %v", m.GainMargin)
	}
}

func TestPoleToOriginReducesPM(t *testing.T) {
	base := tf.FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0)
	far, _ := Compute(base, 1e-3, 1e3, 4000)
	near := tf.FromCoeffs([]float64{1}, []float64{1, 1.2, 0.2, 0}, 1, 0)
	mNear, _ := Compute(near, 1e-3, 1e3, 4000)
	if mNear.PhaseMargin >= far.PhaseMargin {
		t.Fatalf("moving stable pole toward origin should reduce PM: %v vs %v", mNear.PhaseMargin, far.PhaseMargin)
	}
}

func TestDelayReducesPM(t *testing.T) {
	base, _ := Compute(plant2p(1), 1e-3, 1e3, 4000)
	delayed := tf.FromCoeffs([]float64{1}, []float64{1, 3, 2, 0}, 1, 0.2)
	md, _ := Compute(delayed, 1e-3, 1e3, 4000)
	if md.PhaseMargin >= base.PhaseMargin {
		t.Fatalf("delay should reduce PM: %v vs %v", md.PhaseMargin, base.PhaseMargin)
	}
}

func TestNoFiniteCrossoverReporting(t *testing.T) {
	m, err := Compute(tf.FromCoeffs([]float64{2}, []float64{1}, 1, 0), 1e-3, 1e3, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if m.HasGainCrossover {
		t.Fatalf("constant gain should not have gain crossover")
	}
}

func TestValidateImproperRejected(t *testing.T) {
	tfBad := tf.FromCoeffs([]float64{1, 0}, []float64{1}, 1, 0)
	if _, err := Compute(tfBad, 1e-3, 1e3, 100); err == nil {
		t.Fatal("improper TF should error")
	}
}
