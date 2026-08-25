package delay

import "bode-gm/internal/tf"

func PadeFirstOrder(L float64) tf.TF {
	num := []float64{-L / 2, 1}
	den := []float64{L / 2, 1}
	return tf.FromCoeffs(num, den, 1, 0)
}

func PadePhaseAt(L, omega float64) float64 {
	return PadeFirstOrder(L).At(omega).Phase
}

func PadeReduction(L, omegaC float64) float64 {
	return -PadePhaseAt(L, omegaC) * 180 / 3.141592653589793
}
