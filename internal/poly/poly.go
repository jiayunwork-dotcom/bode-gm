package poly

import "math/cmplx"

type Poly struct {
	C []float64
}

func New(coeffs []float64) Poly {
	c := make([]float64, len(coeffs))
	copy(c, coeffs)
	return Poly{C: c}
}

func (p Poly) Degree() int {
	for i := 0; i < len(p.C); i++ {
		if p.C[i] != 0 {
			return len(p.C) - 1 - i
		}
	}
	return -1
}

func (p Poly) Eval(x float64) float64 {
	if len(p.C) == 0 {
		return 0
	}
	acc := p.C[0]
	for i := 1; i < len(p.C); i++ {
		acc = acc*x + p.C[i]
	}
	return acc
}

func (p Poly) EvalComplex(z complex128) complex128 {
	if len(p.C) == 0 {
		return 0
	}
	acc := complex(p.C[0], 0)
	for i := 1; i < len(p.C); i++ {
		acc = acc*z + complex(p.C[i], 0)
	}
	return acc
}

func (p Poly) IsZero() bool {
	return p.Degree() < 0
}

func (p Poly) HasNaN() bool {
	for _, c := range p.C {
		if c != c {
			return true
		}
	}
	return false
}

func (p Poly) Gain(k float64) Poly {
	c := make([]float64, len(p.C))
	for i, v := range p.C {
		c[i] = v * k
	}
	return Poly{C: c}
}

func (p Poly) EvalAt(omega float64) complex128 {
	return p.EvalComplex(complex(0, omega))
}

func (p Poly) MagnitudeAt(omega float64) float64 {
	return cmplx.Abs(p.EvalAt(omega))
}

func (p Poly) PhaseAt(omega float64) float64 {
	return cmplx.Phase(p.EvalAt(omega))
}
