package tf

import "bode-gm/internal/roots"

type ZPK struct {
	Zeros []complex128
	Poles []complex128
	K     float64
}

func (t TF) ToZPK() ZPK {
	z := roots.Solve(t.Num.C, 0)
	p := roots.Solve(t.Den.C, 0)
	return ZPK{Zeros: z, Poles: p, K: t.Gain}
}

func (z ZPK) RHPZeros() int {
	return roots.CountRHP(z.Zeros, 1e-6)
}

func (z ZPK) RHPPoles() int {
	return roots.CountRHP(z.Poles, 1e-6)
}

func (z ZPK) NonMinimumPhase() bool {
	return z.RHPZeros() > 0
}
