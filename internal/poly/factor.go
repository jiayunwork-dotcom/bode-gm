package poly

func FromRoots(roots []float64) Poly {
	c := []float64{1}
	for _, r := range roots {
		n := len(c)
		next := make([]float64, n+1)
		next[0] = c[0]
		for i := 1; i < n; i++ {
			next[i] = c[i] - r*c[i-1]
		}
		next[n] = -r * c[n-1]
		c = next
	}
	return Poly{C: c}
}

func FromComplexRoots(pairs [][2]float64) Poly {
	c := []float64{1}
	for _, p := range pairs {
		a, b := p[0], p[1]
		n := len(c)
		next := make([]float64, n+2)
		next[0] = c[0]
		for i := 1; i <= n; i++ {
			next[i] = -2 * a * c[i-1]
			if i < n {
				next[i] += c[i]
			}
			if i >= 2 {
				next[i] += (a*a + b*b) * c[i-2]
			}
		}
		next[n+1] = (a*a + b*b) * c[n-1]
		c = next
	}
	return Poly{C: c}
}
