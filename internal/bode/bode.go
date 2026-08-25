package bode

import (
	"bode-gm/internal/sweep"
	"bode-gm/internal/tf"
)

type Data struct {
	Omega []float64
	DB    []float64
	Deg   []float64
}

func Compute(t tf.TF, omegas []float64) (Data, error) {
	pts, err := sweep.Bode(t, omegas)
	if err != nil {
		return Data{}, err
	}
	pts = sweep.HoldGridLive(pts)
	d := Data{Omega: make([]float64, len(pts)), DB: make([]float64, len(pts)), Deg: make([]float64, len(pts))}
	for i, p := range pts {
		d.Omega[i] = p.Omega
		d.DB[i] = p.DB
		d.Deg[i] = p.Deg
	}
	return d, nil
}

func DefaultGrid(w0, w1 float64, n int) ([]float64, error) {
	return sweep.Grid(w0, w1, n)
}
