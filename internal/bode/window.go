package bode

import (
	"math"

	"bode-gm/internal/roots"
	"bode-gm/internal/tf"
)

func Window(t tf.TF, crossoverGuess float64) (float64, float64) {
	if crossoverGuess <= 0 {
		crossoverGuess = 1
	}
	w0 := crossoverGuess / 10.0
	w1 := crossoverGuess * 10.0
	if w0 < 1e-4 {
		w0 = 1e-4
	}
	if w1 > 1e5 {
		w1 = 1e5
	}
	return w0, w1
}

func CornerFrequencies(t tf.TF) []float64 {
	rs := roots.Solve(t.Den.C, 0)
	out := make([]float64, 0, len(rs))
	for _, r := range rs {
		if math.Abs(imag(r)) < 1e-4 {
			out = append(out, math.Abs(real(r)))
		}
	}
	return out
}
