package reflecthelper

import (
	"reflect"
	"unsafe"
)

// It is a hack to set private field values, it should work for public fields as well.
//
// However, we should not use it for private field, as it is slow process.
func setPrivateValueAt(field, value reflect.Value) {
	fieldType := field.Type()
	valueType := value.Type()

	if valueType != fieldType {
		// value type is not convertible, abort
		if !valueType.ConvertibleTo(fieldType) {
			return
		}

		value = value.Convert(fieldType)
	}

	reflect.NewAt(fieldType, unsafe.Pointer(field.UnsafeAddr())).
		Elem().
		Set(value)
}
