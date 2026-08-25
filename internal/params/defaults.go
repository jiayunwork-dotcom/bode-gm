package params

import "math"

type DefaultSearch struct {
	W0 float64
	W1 float64
	N  int
}

func MarginsSearch() DefaultSearch {
	return DefaultSearch{W0: 1e-4, W1: 1e4, N: 4000}
}

func BodeSearch() DefaultSearch {
	return DefaultSearch{W0: 1e-2, W1: 1e2, N: 200}
}

func SanitizeSearch(s DefaultSearch) DefaultSearch {
	if s.W0 <= 0 {
		s.W0 = 1e-4
	}
	if s.W1 <= s.W0 {
		s.W1 = s.W0 * 1e6
	}
	if s.N < 100 {
		s.N = 100
	}
	if s.N > 20000 {
		s.N = 20000
	}
	return s
}

func (s DefaultSearch) GridSpan() float64 {
	return math.Log10(s.W1) - math.Log10(s.W0)
}
