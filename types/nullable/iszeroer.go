package nullable

// isZeroer дублирует неэкспортируемый [encoding/json.isZeroer].
type isZeroer interface {
	IsZero() bool
}
