package tf

import "errors"

var (
	errNaN           = errors.New("coefficient or gain is NaN")
	errNegativeDelay = errors.New("delay must be non-negative")
	errZeroNum       = errors.New("numerator is zero polynomial")
	errZeroDen       = errors.New("denominator is zero polynomial")
	errImproper      = errors.New("transfer function is not proper: numerator degree exceeds denominator degree")
)
