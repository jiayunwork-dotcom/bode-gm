package tf

import "bode-gm/internal/poly"

func Cascade(a, b TF) TF {
	num := polyConv(a.Num.C, b.Num.C)
	den := polyConv(a.Den.C, b.Den.C)
	return TF{
		Num:   poly.New(num),
		Den:   poly.New(den),
		Gain:  a.Gain * b.Gain,
		Delay: a.Delay + b.Delay,
	}
}

func polyConv(x, y []float64) []float64 {
	if len(x) == 0 || len(y) == 0 {
		return []float64{0}
	}
	out := make([]float64, len(x)+len(y)-1)
	for i := 0; i < len(x); i++ {
		for j := 0; j < len(y); j++ {
			out[i+j] += x[i] * y[j]
		}
	}
	return out
}

func Feedback(g TF) TF {
	num := g.Num.Gain(g.Gain)
	char := polyConv(g.Den.C, []float64{1})
	kn := g.Num.Gain(g.Gain)
	for i := 0; i < len(kn.C) && i < len(char); i++ {
		char[i] += kn.C[i]
	}
	return TF{Num: num, Den: poly.New(char), Gain: 1, Delay: 0}
}
