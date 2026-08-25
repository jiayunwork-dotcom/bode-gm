package freq

import "math"

func RadToHz(omega float64) float64 {
	return omega / (2 * math.Pi)
}

func HzToRad(f float64) float64 {
	return 2 * math.Pi * f
}

func DecadeIndex(omega float64) float64 {
	return math.Log10(omega)
}

type PointsPerDecade struct {
	N int
}

func NewPointsPerDecade(n int) PointsPerDecade {
	if n < 1 {
		n = 1
	}
	return PointsPerDecade{N: n}
}

func (p PointsPerDecade) Count(d float64) int {
	if d <= 0 {
		return p.N
	}
	c := int(math.Ceil(d * float64(p.N)))
	if c < 1 {
		c = 1
	}
	return c
}

func NiceGrid(w0, w1 float64, perDecade int) []float64 {
	if perDecade < 1 {
		perDecade = 1
	}
	dec := math.Log10(w1) - math.Log10(w0)
	total := int(math.Ceil(dec*float64(perDecade))) + 1
	out := make([]float64, total)
	for i := 0; i < total; i++ {
		out[i] = w0 * math.Pow(10, float64(i)/float64(perDecade))
	}
	return out
}
