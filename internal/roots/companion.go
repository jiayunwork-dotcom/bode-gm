package roots

import "math"

func CompanionMatrix(coeffs []float64) [][]float64 {
	deg := degree(coeffs)
	if deg < 1 {
		return nil
	}
	m := make([][]float64, deg)
	for i := range m {
		m[i] = make([]float64, deg)
	}
	for i := 0; i < deg; i++ {
		m[i][deg-1] = -coeffs[i+1]
	}
	for i := 1; i < deg; i++ {
		m[i][i-1] = 1
	}
	return m
}

func Trace(c [][]float64) float64 {
	t := 0.0
	for i := range c {
		t += c[i][i]
	}
	return t
}

func CharacteristicSum(coeffs []float64, rs []complex128) float64 {
	deg := degree(coeffs)
	if deg < 1 {
		return math.NaN()
	}
	sum := 0.0
	for _, r := range rs {
		sum += real(r)
	}
	return sum + coeffs[1]
}
