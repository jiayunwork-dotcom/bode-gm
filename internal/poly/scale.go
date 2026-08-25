package poly

import "math"

func SubstituteAScale(p Poly, a float64) Poly {
	c := make([]float64, len(p.C))
	n := len(p.C) - 1
	for i := 0; i < len(p.C); i++ {
		power := n - i
		c[i] = p.C[i] * math.Pow(a, float64(power))
	}
	return Poly{C: c}
}

func SubstituteSOverA(p Poly, a float64) Poly {
	c := make([]float64, len(p.C))
	n := len(p.C) - 1
	for i := 0; i < len(p.C); i++ {
		power := n - i
		c[i] = p.C[i] / math.Pow(a, float64(power))
	}
	return Poly{C: c}
}

func Shift(p Poly, d float64) Poly {
	n := len(p.C) - 1
	res := make([]float64, n+1)
	for i := 0; i <= n; i++ {
		m := n - i
		coef := p.C[i]
		if coef == 0 {
			continue
		}
		for k := 0; k <= m; k++ {
			binom := binomCoeff(m, k)
			val := coef * binom * math.Pow(-d, float64(m-k))
			res[n-k] += val
		}
	}
	return Poly{C: res}
}

func binomCoeff(n, k int) float64 {
	if k < 0 || k > n {
		return 0
	}
	r := 1.0
	for i := 0; i < k; i++ {
		r = r * float64(n-i) / float64(i+1)
	}
	return r
}
