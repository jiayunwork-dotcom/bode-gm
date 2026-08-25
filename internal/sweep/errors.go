package sweep

import "errors"

var (
	errEmptyGrid = errors.New("frequency grid is empty")
	errBadRange  = errors.New("invalid frequency range")
)
