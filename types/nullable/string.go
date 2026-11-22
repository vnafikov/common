package nullable

var (
	_ nullable         = String{}
	_ explicitNullable = String{}
)

type String struct {
	String         string
	IsValid        bool
	isExplicitNull bool
}

func (s String) IsNull() bool {
	return !s.IsValid
}

func (s String) IsExplicitNull() bool {
	return !s.IsValid && s.isExplicitNull
}

func (s *String) setExplicitNull() {
	s.IsValid = false
	s.isExplicitNull = true
}

func (s *String) ResetExplicitNull() {
	s.isExplicitNull = false
}

func (s *String) reset() {
	s.String = ""
	s.IsValid = false
	s.isExplicitNull = false
}

func NewString(s string) String {
	if s == "" {
		return String{}
	}
	return String{
		String:  s,
		IsValid: true,
	}
}

func NewValidString(s string) String {
	return String{
		String:  s,
		IsValid: true,
	}
}
