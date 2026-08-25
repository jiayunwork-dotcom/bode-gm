package params

import (
	"errors"

	"bode-gm/internal/tf"
)

var errUnknownMode = errors.New("mode must be 'coeff' or 'zpk'")

func buildTF(r Request) (tf.TF, error) {
	mode := r.Mode
	if mode == "" {
		mode = "coeff"
	}
	var t tf.TF
	switch mode {
	case "coeff":
		if len(r.Num) == 0 || len(r.Den) == 0 {
			return tf.TF{}, errors.New("num and den are required in coeff mode")
		}
		t = tf.FromCoeffs(r.Num, r.Den, r.Gain, r.Delay)
	case "zpk":
		t = tf.FromZerosPoles(r.Zeros, r.Poles, r.Gain, r.Delay)
	default:
		return tf.TF{}, errUnknownMode
	}
	if err := t.Validate(); err != nil {
		return tf.TF{}, bindBadPlant(err)
	}
	return t, nil
}
