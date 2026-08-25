package tf

import (
	"math"

	"bode-gm/internal/poly"
)

func (t TF) NormalizeDenominator() TF {
	dd := t.Den.Degree()
	if dd < 0 {
		return t
	}
	lead := t.Den.C[0]
	if lead == 0 {
		return t
	}
	num := make([]float64, len(t.Num.C))
	den := make([]float64, len(t.Den.C))
	for i := range t.Num.C {
		num[i] = t.Num.C[i] / lead
	}
	for i := range t.Den.C {
		den[i] = t.Den.C[i] / lead
	}
	return TF{Num: poly.New(num), Den: poly.New(den), Gain: t.Gain, Delay: t.Delay}
}

func (t TF) UnityDCGain() TF {
	g := t.DCGain()
	if g == 0 || math.IsNaN(g) {
		return t
	}
	return TF{Num: t.Num, Den: t.Den, Gain: t.Gain / g, Delay: t.Delay}
}
