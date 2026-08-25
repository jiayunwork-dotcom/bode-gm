package tf

import (
	"math"
	"math/cmplx"

	"bode-gm/internal/poly"
)

type TF struct {
	Num   poly.Poly
	Den   poly.Poly
	Gain  float64
	Delay float64
}

type Response struct {
	Omega     float64
	Value     complex128
	Magnitude float64
	Phase     float64
	DB        float64
	Deg       float64
}

func (t TF) Validate() error {
	if t.Num.HasNaN() || t.Den.HasNaN() {
		return errNaN
	}
	if t.Gain != t.Gain {
		return errNaN
	}
	if t.Delay < 0 {
		return errNegativeDelay
	}
	nd := t.Num.Degree()
	dd := t.Den.Degree()
	if nd < 0 {
		return errZeroNum
	}
	if dd < 0 {
		return errZeroDen
	}
	if nd > dd {
		return errImproper
	}
	return nil
}

func (t TF) IsProper() bool {
	return t.Num.Degree() <= t.Den.Degree()
}

func (t TF) Eval(omega float64) complex128 {
	if omega < 0 {
		omega = -omega
	}
	rational := t.Num.EvalAt(omega) / t.Den.EvalAt(omega)
	val := complex(t.Gain, 0) * rational
	if t.Delay > 0 {
		val *= cmplx.Exp(complex(0, -omega*t.Delay))
	}
	return val
}

func (t TF) At(omega float64) Response {
	v := t.Eval(omega)
	mag := cmplx.Abs(v)
	phase := cmplx.Phase(v)
	db := 20 * math.Log10(mag)
	var deg float64
	if mag > 0 {
		deg = phase * 180 / math.Pi
	}
	return HoldAtLive(Response{
		Omega:     omega,
		Value:     v,
		Magnitude: mag,
		Phase:     phase,
		DB:        db,
		Deg:       deg,
	})
}

func FromCoeffs(num, den []float64, gain, delay float64) TF {
	return TF{
		Num:   poly.New(num),
		Den:   poly.New(den),
		Gain:  gain,
		Delay: delay,
	}
}

func FromZerosPoles(zeros, poles []float64, gain, delay float64) TF {
	num := poly.FromRoots(zeros)
	den := poly.FromRoots(poles)
	return TF{Num: num, Den: den, Gain: gain, Delay: delay}
}
