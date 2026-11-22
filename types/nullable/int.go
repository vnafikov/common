package nullable

var (
	_ nullable         = Int{}
	_ explicitNullable = Int{}
)

type Int struct {
	Int            int
	IsValid        bool
	isExplicitNull bool
}

func (i Int) IsNull() bool {
	return !i.IsValid
}

func (i Int) IsExplicitNull() bool {
	return !i.IsValid && i.isExplicitNull
}

func (i *Int) setExplicitNull() {
	i.IsValid = false
	i.isExplicitNull = true
}

func (i *Int) ResetExplicitNull() {
	i.isExplicitNull = false
}

func (i *Int) reset() {
	i.Int = 0
	i.IsValid = false
	i.isExplicitNull = false
}

func NewInt(i int) Int {
	if i == 0 {
		return Int{}
	}
	return Int{
		Int:     i,
		IsValid: true,
	}
}

func NewValidInt(i int) Int {
	return Int{
		Int:     i,
		IsValid: true,
	}
}
