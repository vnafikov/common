package nullable

var (
	_ nullable         = Bool{}
	_ explicitNullable = Bool{}
)

type Bool struct {
	Bool           bool
	IsValid        bool
	isExplicitNull bool
}

func (b Bool) IsNull() bool {
	return !b.IsValid
}

func (b Bool) IsExplicitNull() bool {
	return !b.IsValid && b.isExplicitNull
}

func (b *Bool) setExplicitNull() {
	b.IsValid = false
	b.isExplicitNull = true
}

func (b *Bool) ResetExplicitNull() {
	b.isExplicitNull = false
}

func (b *Bool) reset() {
	b.Bool = false
	b.IsValid = false
	b.isExplicitNull = false
}

func NewBool(b bool) Bool {
	if !b {
		return Bool{}
	}
	return Bool{
		Bool:    b,
		IsValid: true,
	}
}

func NewValidBool(b bool) Bool {
	return Bool{
		Bool:    b,
		IsValid: true,
	}
}
