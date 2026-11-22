package nullable

var (
	_ nullable         = Int64{}
	_ explicitNullable = Int64{}
)

type Int64 struct {
	Int64          int64
	IsValid        bool
	isExplicitNull bool
}

func (i Int64) IsNull() bool {
	return !i.IsValid
}

func (i Int64) IsExplicitNull() bool {
	return !i.IsValid && i.isExplicitNull
}

func (i *Int64) setExplicitNull() {
	i.IsValid = false
	i.isExplicitNull = true
}

func (i *Int64) ResetExplicitNull() {
	i.isExplicitNull = false
}

func (i *Int64) reset() {
	i.Int64 = 0
	i.IsValid = false
	i.isExplicitNull = false
}

func NewInt64(i int64) Int64 {
	if i == 0 {
		return Int64{}
	}
	return Int64{
		Int64:   i,
		IsValid: true,
	}
}

func NewValidInt64(i int64) Int64 {
	return Int64{
		Int64:   i,
		IsValid: true,
	}
}
