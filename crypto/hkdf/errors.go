package hkdf

import (
	"errors"
	"fmt"
)

var (
	Err = errors.New("HKDF error")

	ErrEmptyDerivationKey = fmt.Errorf("%w: empty derivation key", Err)
)
