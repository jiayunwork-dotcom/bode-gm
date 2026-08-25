package margin

import (
	"math"

	"bode-gm/internal/tf"
)

func GainSweep(t tf.TF, gains []float64, w0, w1 float64, n int) []float64 {
	out := make([]float64, len(gains))
	for i, k := range gains {
		scaled := tf.TF{Num: t.Num, Den: t.Den, Gain: k, Delay: t.Delay}
		m, err := Compute(scaled, w0, w1, n)
		if err != nil || !m.HasGainCrossover {
			out[i] = math.NaN()
			continue
		}
		out[i] = m.PhaseMargin
	}
	return out
}

func PMDerivative(t tf.TF, k0, rel float64, w0, w1 float64, n int) float64 {
	if rel <= 0 {
		rel = 1e-3
	}
	lo := tf.TF{Num: t.Num, Den: t.Den, Gain: k0 / (1 + rel), Delay: t.Delay}
	hi := tf.TF{Num: t.Num, Den: t.Den, Gain: k0 * (1 + rel), Delay: t.Delay}
	ml, _ := Compute(lo, w0, w1, n)
	mh, _ := Compute(hi, w0, w1, n)
	if !ml.HasGainCrossover || !mh.HasGainCrossover {
		return math.NaN()
	}
	dlog := math.Log10(k0*(1+rel)) - math.Log10(k0/(1+rel))
	return (mh.PhaseMargin - ml.PhaseMargin) / dlog
}
