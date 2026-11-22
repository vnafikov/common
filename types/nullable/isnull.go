package nullable

import "reflect"

func IsNull(value any) bool {
	if value == nil {
		return true
	}

	if value, ok := value.(nullable); ok {
		return value.IsNull()
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan,
		reflect.Func,
		reflect.Interface,
		reflect.Map,
		reflect.Pointer,
		reflect.Slice:
		return v.IsNil()
	}
	return false
}

// IsExplicitNull проверяет, выставлен ли явный null (у поля во входящем запросе).
// Позволяет обнулять колонки в БД для таких полей.
func IsExplicitNull(value any) bool {
	if value, ok := value.(explicitNullable); ok {
		return value.IsExplicitNull()
	}
	return false
}
