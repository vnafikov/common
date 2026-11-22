package aesgcm

import (
	"errors"
	"fmt"
)

var (
	Err = errors.New("AES-GCM error")

	ErrSealedDataTooShort = fmt.Errorf("%w: invalid sealed data: too short", Err)
)
