package roots

import (
	"math"
	"math/cmplx"
)

func Solve(coeffs []float64, iters int) []complex128 {
	deg := degree(coeffs)
	if deg < 1 {
		return nil
	}
	a := make([]complex128, deg+1)
	for i, c := range coeffs {
		a[i] = complex(c/coeffs[0], 0)
	}
	guess := make([]complex128, deg)
	for i := 0; i < deg; i++ {
		ang := 2 * math.Pi * float64(i) / float64(deg)
		r := 0.4 * math.Pow(0.9, float64(i))
		guess[i] = complex(r*math.Cos(ang), r*math.Sin(ang))
	}
	if iters <= 0 {
		iters = 200
	}
	for it := 0; it < iters; it++ {
		maxDelta := 0.0
		next := make([]complex128, deg)
		for i := 0; i < deg; i++ {
			den := complex(1, 0)
			for j := 0; j < deg; j++ {
				if j != i {
					den *= guess[i] - guess[j]
				}
			}
			p := polyVal(a, guess[i])
			delta := p / den
			next[i] = guess[i] - delta
			d := cmplx.Abs(delta)
			if d > maxDelta {
				maxDelta = d
			}
		}
		guess = next
		if maxDelta < 1e-12 {
			break
		}
	}
	return guess
}

func CountRHP(rs []complex128, tol float64) int {
	n := 0
	for _, r := range rs {
		if real(r) > tol {
			n++
		}
	}
	return n
}

func degree(c []float64) int {
	for i := 0; i < len(c); i++ {
		if c[i] != 0 {
			return len(c) - 1 - i
		}
	}
	return -1
}

func polyVal(a []complex128, z complex128) complex128 {
	acc := a[0]
	for i := 1; i < len(a); i++ {
		acc = acc*z + a[i]
	}
	return acc
}
