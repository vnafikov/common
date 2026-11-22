package nullable

type nullable interface {
	IsNull() bool
}

type explicitNullable interface {
	IsExplicitNull() bool
}
