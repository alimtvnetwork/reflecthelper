package reflecthelper

import (
	"reflect"
)

// StructToMap gets an struct object as argument and returns a
// pointer to a map[string]interface{}
//
// It only includes exported fields
func StructToMap(structObj interface{}) (*map[string]interface{}, error) {
	rv := reflect.ValueOf(structObj)

	return structToMapHelper(rv)
}
