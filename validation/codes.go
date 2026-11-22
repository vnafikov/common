package validation

const (
	CodeRequire   Code = "require"
	CodeEq        Code = "eq"
	CodeRange     Code = "range"
	CodeMin       Code = "min"
	CodeMax       Code = "max"
	CodeLen       Code = "len"
	CodeLenRange  Code = "len range"
	CodeMinLen    Code = "min len"
	CodeMaxLen    Code = "max len"
	CodeFormat    Code = "format"
	CodeUnique    Code = "unique"
	CodeExclusion Code = "exclusion"
)

type Code string
