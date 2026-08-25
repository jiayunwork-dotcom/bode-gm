package delay

import "math"

func PhaseContribution(omega, L float64) float64 {
	return -omega * L
}

func MarginReduction(omegaC, L float64) float64 {
	if L < 0 {
		L = 0
	}
	return -PhaseContribution(omegaC, L) * 180 / math.Pi
}

func EffectivePhaseMargin(pmNoDelay, omegaC, L float64) float64 {
	return pmNoDelay - MarginReduction(omegaC, L)
}

func DelayIncreasesPM(pmNoDelay, omegaC, L float64) bool {
	return EffectivePhaseMargin(pmNoDelay, omegaC, L) > pmNoDelay
}
