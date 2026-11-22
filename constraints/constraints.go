package constraints

import "golang.org/x/exp/constraints"

type SignedNumber interface {
	constraints.Signed | constraints.Float
}
