package validation

import "math"

func IsValidInt32(value int) bool {
	return value >= math.MinInt32 && value <= math.MaxInt32
}
