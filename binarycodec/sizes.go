package binarycodec

const (
	SizeUint8     = 1
	SizeUint16    = 2
	SizeUint64    = 8
	SizeInt       = SizeUint64
	SizeInt64     = SizeUint64
	SizeFloat64   = SizeUint64
	SizeBool      = SizeUint8
	SizeStringLen = SizeUint16
	SizeUnixTime  = SizeUint64
)
