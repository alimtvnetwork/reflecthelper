package reflecthelper

import (
	"reflect"

	"gitlab.com/evatix-go/reflecthelper/internal/errmsg"
)

// Get gets data from src and populate userObj
func Get(userObj interface{}, originalObj interface{}) error {
	// originalObj is nil, do nothing
	if originalObj == nil {
		return nil
	}

	originalValue := reflect.ValueOf(originalObj)
	userValue := reflect.ValueOf(userObj)

	if userValue.Kind() != reflect.Ptr {
		return errmsg.ExpectedButFound(reflect.Ptr, userValue.Kind())
	}

	// to support unexported struct
	if originalValue.Kind() != reflect.Ptr {
		srcCopyPtr := reflect.New(originalValue.Type())
		srcCopyPtr.Elem().Set(originalValue)
		originalValue = srcCopyPtr
	}

	readableSrc := originalValue.Elem()
	getHelperRecursive(userValue.Elem(), readableSrc)

	return nil
}
