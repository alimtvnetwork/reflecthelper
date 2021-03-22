package reflecthelper

import (
	"reflect"
	"unsafe"
)

// assume struct has unexported fields
func structToMapHelperUnexported(structValue reflect.Value) (
	*map[string]interface{}, error,
) {

	structType := structValue.Type()
	structNumFields := structType.NumField()
	fieldToValueMap := make(map[string]interface{}, structNumFields)

	// structValue is not addressable, create a temporary copy
	if !structValue.CanAddr() {
		newType := reflect.New(structType).Elem()
		newType.Set(structValue)
		// structValue is now addressable
		structValue = newType
	}

	for i := 0; i < structNumFields; i++ {
		fieldStruct := structType.Field(i)
		field := structValue.Field(i)

		if fieldStruct.PkgPath != "" {
			unexportedField := reflect.NewAt(fieldStruct.Type,
				unsafe.Pointer(field.UnsafeAddr())).Elem()
			fieldToValueMap[fieldStruct.Name] = unexportedField.Interface()
		} else {
			fieldToValueMap[fieldStruct.Name] = field.Interface()
		}
	}

	return &fieldToValueMap, nil
}
