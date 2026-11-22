package structhelper

import (
	"reflect"
	"testing"
	"unsafe"
)

func SetUnexportedField(t *testing.T, s any, fieldName string, value any) {
	t.Helper()

	v := reflect.ValueOf(s).Elem()
	f := v.FieldByName(fieldName)
	if !f.IsValid() {
		t.Fatalf("field %q not found", fieldName)
	}

	fPtr := unsafe.Pointer(f.UnsafeAddr())
	reflect.NewAt(f.Type(), fPtr).Elem().Set(reflect.ValueOf(value))
}
