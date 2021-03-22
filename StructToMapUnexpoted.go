package reflecthelper

import (
	"reflect"
)

// StructToMapUnexported gets an struct object as argument and returns a
// pointer to a map[string]interface{}
//
// It includes unexported fields
func StructToMapUnexported(structObj interface{}) (*map[string]interface{}, error) {
	rv := reflect.ValueOf(structObj)

	return structToMapHelperUnexported(rv)
}
