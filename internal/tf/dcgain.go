package tf

import "math"

func (t TF) DCGain() float64 {
	dn := t.Den.Eval(0)
	if dn == 0 {
		return math.NaN()
	}
	return t.Gain * t.Num.Eval(0) / dn
}

func (t TF) Type() int {
	nz := countOriginZeros(t.Num.C)
	pz := countOriginZeros(t.Den.C)
	typ := pz - nz
	if typ < 0 {
		typ = 0
	}
	return typ
}

func countOriginZeros(c []float64) int {
	n := 0
	for i := len(c) - 1; i >= 0; i-- {
		if math.Abs(c[i]) < 1e-12 {
			n++
		} else {
			break
		}
	}
	return n
}

func LowFreqSlope(t TF) float64 {
	return -20 * float64(t.Type())
}
