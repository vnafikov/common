package num

import "github.com/vnafikov/common/constraints"

func Abs[T constraints.SignedNumber](n T) T {
	if n < 0 {
		return -n
	}
	return n
}
