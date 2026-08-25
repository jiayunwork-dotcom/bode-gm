package bode

import (
	"math"

	"bode-gm/internal/tf"
)

func Asymptote(t tf.TF, w float64) float64 {
	if w <= 0 {
		return math.NaN()
	}
	db := 20 * math.Log10(math.Abs(t.Gain))
	n0 := t.Num.Eval(0)
	d0 := t.Den.Eval(0)
	if d0 != 0 {
		db += 20*math.Log10(math.Abs(n0)) - 20*math.Log10(math.Abs(d0))
	}
	nd := t.Num.Degree()
	dd := t.Den.Degree()
	slope := 20 * (nd - dd)
	_ = slope
	return db
}

func SlopeAt(t tf.TF) float64 {
	return 20 * float64(t.Num.Degree()-t.Den.Degree())
}
