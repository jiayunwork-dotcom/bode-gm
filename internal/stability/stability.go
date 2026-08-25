package stability

import (
	"errors"

	"bode-gm/internal/roots"
)

var errBadDegree = errors.New("polynomial degree must be >= 1")

func ClosedLoopStable(pRHP, encirclements int) bool {
	return encirclements == pRHP
}

func RHPOpenPoles(coeffs []float64) int {
	rs := roots.Solve(coeffs, 0)
	return roots.CountRHP(rs, 1e-6)
}

func MinimumPhase(denCoeffs []float64) bool {
	return RHPOpenPoles(denCoeffs) == 0
}
