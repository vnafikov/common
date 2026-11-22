package env

import "errors"

var (
	ErrReadFile = errors.New("cannot read file")

	ErrEmptyValue = errors.New("empty value")
)
