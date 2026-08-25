package poly

func Derivative(p Poly) Poly {
	n := len(p.C) - 1
	if n <= 0 {
		return Poly{C: []float64{0}}
	}
	c := make([]float64, n)
	for i := 0; i < n; i++ {
		power := n - i
		c[i] = p.C[i] * float64(power)
	}
	return Poly{C: c}
}

func Integral(p Poly) Poly {
	n := len(p.C) - 1
	c := make([]float64, n+2)
	for i := 0; i <= n; i++ {
		power := n - i
		c[i] = p.C[i] / float64(power+1)
	}
	c[n+1] = 0
	return Poly{C: c}
}

func SlopeAtInfinity(p Poly) float64 {
	return 20 * float64(p.Degree())
}
