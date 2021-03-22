package reflecthelper

import (
	"reflect"

	"gitlab.com/evatix-go/reflecthelper/internal/errmsg"
)

// FieldNamesHashSet returns a set of all struct fields
func FieldNamesHashSet(structObj interface{}) (*map[string]bool, error) {
	structValue := reflect.ValueOf(structObj)

	for structValue.Kind() == reflect.Ptr {
		structValue = structValue.Elem()
	}

	if !structValue.IsValid() || structValue.Kind() != reflect.Struct {
		return nil, errmsg.ExpectedButFound(reflect.Struct, structValue.Kind())
	}

	structType := structValue.Type()
	structNumFields := structType.NumField()
	fields := make(map[string]bool, structNumFields)

	for i := 0; i < structNumFields; i++ {
		name := structType.Field(i).Name
		fields[name] = true
	}

	return &fields, nil
}
