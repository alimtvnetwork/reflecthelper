package reflecthelper

import (
	"reflect"

	"gitlab.com/evatix-go/reflecthelper/internal/errmsg"
)

// Get gets the data in to out by using reflection
//
// Example
//  TODO example
//
func Get(in interface{}, out interface{}) error {
	// in is nil, do nothing
	if in == nil {
		return nil
	}

	valueOfIn := reflect.ValueOf(in)
	valueOfOut := reflect.ValueOf(out)

	if valueOfOut.Kind() != reflect.Ptr {
		return errmsg.ExpectedButFound(reflect.Ptr, valueOfOut.Kind())
	}

	// to support unexported struct
	if valueOfIn.Kind() != reflect.Ptr {
		srcCopyPtr := reflect.New(valueOfIn.Type())
		srcCopyPtr.Elem().Set(valueOfIn)
		valueOfIn = srcCopyPtr
	}

	readableSrc := valueOfIn.Elem()
	getHelperRecursive(valueOfOut.Elem(), readableSrc)

	return nil
}
