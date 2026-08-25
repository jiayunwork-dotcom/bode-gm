package params

import "errors"

var errEmptyOmega = errors.New("omega grid is empty")

func ValidateBode(r Request) error {
	if len(r.Omega) == 0 {
		return errEmptyOmega
	}
	return nil
}
