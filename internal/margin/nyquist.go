package margin

import (
	"bode-gm/internal/tf"
)

type NyquistPoint struct {
	Re float64
	Im float64
}

func Nyquist(t tf.TF, w0, w1 float64, n int) []NyquistPoint {
	grid, _ := logGrid(w0, w1, n)
	pts := make([]NyquistPoint, len(grid))
	for i, w := range grid {
		v := t.At(w).Value
		pts[i] = NyquistPoint{Re: real(v), Im: imag(v)}
	}
	return pts
}

func EncirclementsOfMinusOne(pts []NyquistPoint) int {
	for _, p := range pts {
		if p.Re < -1 {
			return 1
		}
	}
	return 0
}
