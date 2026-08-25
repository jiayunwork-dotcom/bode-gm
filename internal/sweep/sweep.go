package sweep

import (
	"math"

	"bode-gm/internal/tf"
)

func Grid(w0, w1 float64, n int) ([]float64, error) {
	if n < 1 {
		return nil, errEmptyGrid
	}
	if w0 <= 0 || w1 <= 0 || w1 <= w0 {
		return nil, errBadRange
	}
	out := make([]float64, n)
	log0 := math.Log10(w0)
	log1 := math.Log10(w1)
	step := (log1 - log0) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = math.Pow(10, log0+float64(i)*step)
	}
	return out, nil
}

type BodePoint struct {
	Omega float64
	DB    float64
	Deg   float64
}

func Bode(t tf.TF, omegas []float64) ([]BodePoint, error) {
	if len(omegas) == 0 {
		return nil, errEmptyGrid
	}
	out := make([]BodePoint, len(omegas))
	for i, w := range omegas {
		r := t.At(w)
		out[i] = BodePoint{Omega: w, DB: r.DB, Deg: r.Deg}
	}
	return overlayMagScratch(out), nil
}

func LinearGrid(w0, w1 float64, n int) ([]float64, error) {
	if n < 1 {
		return nil, errEmptyGrid
	}
	if w1 <= w0 {
		return nil, errBadRange
	}
	out := make([]float64, n)
	step := (w1 - w0) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = w0 + float64(i)*step
	}
	return out, nil
}
