package filesystem

import (
	"errors"
	"fmt"
)

var (
	ErrWithRoot = errors.New("with root error")

	ErrOpenRoot  = fmt.Errorf("%w: cannot open root directory", ErrWithRoot)
	ErrCloseRoot = fmt.Errorf("%w: cannot close root directory", ErrWithRoot)
)
