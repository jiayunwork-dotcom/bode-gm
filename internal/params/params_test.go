package params

import (
	"math"
	"testing"
)

func TestToTFCoeff(t *testing.T) {
	r := Request{Num: []float64{1}, Den: []float64{1, 1}, Gain: 2, Mode: "coeff"}
	tf, err := r.ToTF()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(tf.Gain-2) > 1e-9 {
		t.Fatalf("gain=%v", tf.Gain)
	}
}

func TestToTFZPK(t *testing.T) {
	r := Request{Zeros: []float64{}, Poles: []float64{-1, -2}, Gain: 1, Mode: "zpk"}
	if _, err := r.ToTF(); err != nil {
		t.Fatal(err)
	}
}

func TestToTFImproper(t *testing.T) {
	r := Request{Num: []float64{1, 0}, Den: []float64{1}, Gain: 1, Mode: "coeff"}
	if _, err := r.ToTF(); err == nil {
		t.Fatal("expected improper error")
	}
}

func TestToTFNaN(t *testing.T) {
	r := Request{Num: []float64{math.NaN()}, Den: []float64{1, 1}, Gain: 1, Mode: "coeff"}
	if _, err := r.ToTF(); err == nil {
		t.Fatal("expected NaN error")
	}
}

func TestValidateBodeEmpty(t *testing.T) {
	r := Request{Num: []float64{1}, Den: []float64{1, 1}, Gain: 1}
	if err := ValidateBode(r); err != errEmptyOmega {
		t.Fatalf("want errEmptyOmega got %v", err)
	}
}

func TestUnknownMode(t *testing.T) {
	r := Request{Mode: "bogus"}
	if _, err := r.ToTF(); err != errUnknownMode {
		t.Fatalf("want errUnknownMode got %v", err)
	}
}
