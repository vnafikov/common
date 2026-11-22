package nullable

var (
	_ nullable         = Float64{}
	_ explicitNullable = Float64{}
)

type Float64 struct {
	Float64        float64
	IsValid        bool
	isExplicitNull bool
}

func (f Float64) IsNull() bool {
	return !f.IsValid
}

func (f Float64) IsExplicitNull() bool {
	return !f.IsValid && f.isExplicitNull
}

func (f *Float64) setExplicitNull() {
	f.IsValid = false
	f.isExplicitNull = true
}

func (f *Float64) ResetExplicitNull() {
	f.isExplicitNull = false
}

func (f *Float64) reset() {
	f.Float64 = 0
	f.IsValid = false
	f.isExplicitNull = false
}

func NewFloat64(f float64) Float64 {
	if f == 0 {
		return Float64{}
	}
	return Float64{
		Float64: f,
		IsValid: true,
	}
}

func NewValidFloat64(f float64) Float64 {
	return Float64{
		Float64: f,
		IsValid: true,
	}
}
