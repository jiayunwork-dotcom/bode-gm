package delay

import "bode-gm/internal/tf"

func PadeSecondOrder(L float64) tf.TF {
	l2 := L * L / 12
	num := []float64{l2, -L / 2, 1}
	den := []float64{l2, L / 2, 1}
	return tf.FromCoeffs(num, den, 1, 0)
}

func MagnitudeRipple(L, omega float64) float64 {
	m := PadeSecondOrder(L).At(omega).Magnitude
	return m - 1
}

func PhaseError(L, omega float64) float64 {
	pade := PadeSecondOrder(L).At(omega).Phase
	return pade - (-omega * L)
}
