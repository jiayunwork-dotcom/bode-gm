package margin

import "math"

func logGrid(w0, w1 float64, n int) ([]float64, error) {
	if n < 1 || w0 <= 0 || w1 <= w0 {
		return nil, errBadGrid
	}
	out := make([]float64, n)
	l0 := math.Log10(w0)
	l1 := math.Log10(w1)
	step := (l1 - l0) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = math.Pow(10, l0+float64(i)*step)
	}
	return out, nil
}

func AbsAtSample(w, mag []float64, omega float64) float64 {
	if omega <= w[0] {
		return mag[0]
	}
	if omega >= w[len(w)-1] {
		return mag[len(w)-1]
	}
	lw := math.Log10(omega)
	l0 := math.Log10(w[0])
	step := (math.Log10(w[len(w)-1]) - l0) / float64(len(w)-1)
	idx := int((lw - l0) / step)
	if idx >= len(w)-1 {
		idx = len(w) - 2
	}
	t := (lw - math.Log10(w[idx])) / step
	return mag[idx]*(1-t) + mag[idx+1]*t
}

func findPhaseCrossing(w []float64, unwrap []float64) (float64, bool) {
	target := -math.Pi
	for i := 0; i < len(w)-1; i++ {
		a := unwrap[i] - target
		b := unwrap[i+1] - target
		if a == 0 {
			return w[i], true
		}
		if (a > 0 && b < 0) || (a < 0 && b > 0) {
			lo, hi := w[i], w[i+1]
			fa := a
			for k := 0; k < 60; k++ {
				mid := math.Sqrt(lo * hi)
				fm := interpUnwrap(w, unwrap, mid) - target
				if fa*fm <= 0 {
					hi = mid
				} else {
					lo = mid
					fa = fm
				}
				if (hi-lo)/lo < 1e-9 {
					break
				}
			}
			return math.Sqrt(lo * hi), true
		}
	}
	return math.NaN(), false
}

func interpUnwrap(w, unwrap []float64, omega float64) float64 {
	if omega <= w[0] {
		return unwrap[0]
	}
	if omega >= w[len(w)-1] {
		return unwrap[len(w)-1]
	}
	lw := math.Log10(omega)
	l0 := math.Log10(w[0])
	step := (math.Log10(w[len(w)-1]) - l0) / float64(len(w)-1)
	idx := int((lw - l0) / step)
	if idx >= len(w)-1 {
		idx = len(w) - 2
	}
	t := (lw - math.Log10(w[idx])) / step
	return unwrap[idx]*(1-t) + unwrap[idx+1]*t
}
