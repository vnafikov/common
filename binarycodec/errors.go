package binarycodec

import "errors"

var (
	ErrOverflow = errors.New("value exceeds maximum size")

	ErrInvalidUnixTimeRange = errors.New("time is out of supported range")
)
