package nullable

var (
	_ nullable         = As[string]{}
	_ explicitNullable = As[string]{}
)

type As[T any] struct {
	V              T
	IsValid        bool
	isExplicitNull bool
}

func (as As[T]) IsNull() bool {
	return !as.IsValid
}

func (as As[T]) IsExplicitNull() bool {
	return !as.IsValid && as.isExplicitNull
}

func (as *As[T]) setExplicitNull() {
	as.IsValid = false
	as.isExplicitNull = true
}

func (as *As[T]) ResetExplicitNull() {
	as.isExplicitNull = false
}

func (as *As[T]) reset() {
	var zero T
	as.V = zero
	as.IsValid = false
	as.isExplicitNull = false
}

func NewAs[T comparable](value T) As[T] {
	var zero T
	if value == zero {
		return As[T]{}
	}
	return As[T]{
		V:       value,
		IsValid: true,
	}
}

func NewValidAs[T any](value T) As[T] {
	return As[T]{
		V:       value,
		IsValid: true,
	}
}
