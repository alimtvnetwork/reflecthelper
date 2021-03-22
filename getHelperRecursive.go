package reflecthelper

import (
	"reflect"
	"unsafe"
)

// getHelperRecursive recursively visits the user object and assign each src fields
// to corresponding userValue field. It creates pointer if it needs to. If the pointer
// type matches with each other then it simply assigns the pointer. It doesn't
// inspect underlying ptr types if it can assign pointer.
//
// to work with both exported and unexported structs, we need both userValue and src to
// be addressable. the caller of getHelperRecursive first need to check if src is addressable.
// If it's not then the caller requires to create a temporary copy of src and pass that
// to this function.
//
// the difference between deepCopy and getHelperRecursive:
// - deepCopy expects user to give them any pointer, it'll work if the user gives `&v` where
//   v is `interface{}`. deepCopy will inspect src and try to create new types and assign
//   them to v.
//
// - but in the case of recursive assign, user is required to give the actual object. It'll
//   inspect the user object and as it iterates along, it'll try to find the same filed in
//   src with same type and name. If it fails to do so, it'll ignore the field altogether.
//
// difference between reflectcast and getHelperRecursive:
// - reflectcast is strict with names and types.
// - getHelperRecursive user may assign *T from T and vice-versa
//
// @limitations:
// - Map is not handled explicitly, if the map type is same for both src and dest it'll work
//   fine. but if they differ in type it won't work. one example is like this:
// 	```go
//		var m1 map[string]int
//		var m2 map[string]*int
// 	```
//  It won't work here. Here any of m1 or m2 can be src or userValue
func getHelperRecursive(userValue, src reflect.Value) {
	if !userValue.IsValid() || !src.IsValid() {
		return
	}

	if src.Kind() == reflect.Ptr {
		getHelperRecursive(userValue, src.Elem())

		return
	}

	switch userValue.Kind() {
	case reflect.Ptr:
		isSrcPtr := src.Kind() == reflect.Ptr
		// Case 1: src is also ptr of same type, assign pointer
		if isSrcPtr && userValue.Type() == src.Type() {
			if src.IsNil() {
				return
			}

			// assign pointer; no value copy
			readableSrc := reflect.NewAt(src.Type(),
				unsafe.Pointer(src.UnsafeAddr())).Elem()
			reflect.NewAt(userValue.Type(), unsafe.Pointer(userValue.UnsafeAddr())).
				Elem().
				Set(readableSrc)

			return
		}

		// allocate memory for the new data
		userValueType := userValue.Type()
		underlyingType := userValueType.Elem()
		newElement := reflect.New(underlyingType)
		reflect.NewAt(userValueType, unsafe.Pointer(userValue.UnsafeAddr())).
			Elem().
			Set(newElement)

		if isSrcPtr {
			getHelperRecursive(userValue.Elem(), src.Elem())

			return
		}

		// src is not pointer, try assigning value
		getHelperRecursive(userValue.Elem(), src)

	case reflect.Interface:
		if src.Kind() == reflect.Interface {
			getHelperRecursive(userValue, src.Elem())

			return
		}

		// create whatever the src is, because userValue is interface and
		// it can hold any value.
		newValueCreatedAsSrcType := reflect.New(src.Type()).Elem()

		// assign to newly created value
		getHelperRecursive(newValueCreatedAsSrcType, src)

		// now assign the newly created value to userValue
		setValueAt(userValue, newValueCreatedAsSrcType)

	case reflect.Struct: // userValue is struct
		if src.Kind() == reflect.Ptr {
			getHelperRecursive(userValue, src.Elem())
		}

		userValueType := userValue.Type()
		srcType := src.Type()
		userNumFields := userValueType.NumField()

		for i := 0; i < userNumFields; i++ {
			userStructField := userValue.Field(i)
			userFieldTypeStruct := userValueType.Field(i)
			userStructFieldName := userFieldTypeStruct.Name

			srcFieldStruct, found := srcType.FieldByName(userStructFieldName)

			if !found {
				continue
			}

			srcField := src.FieldByIndex(srcFieldStruct.Index)

			getHelperRecursive(userStructField, srcField)
		}

	case reflect.Slice:
		if src.IsNil() {
			return
		}

		// expecting src as slice
		if src.Kind() != reflect.Slice {
			return
		}

		sliceLen := src.Len()
		sliceCap := src.Cap()
		newSlice := reflect.MakeSlice(src.Type(), sliceLen, sliceCap)
		reflect.NewAt(userValue.Type(), unsafe.Pointer(userValue.UnsafeAddr())).
			Elem().
			Set(newSlice)

		for i := 0; i < sliceLen; i++ {
			getHelperRecursive(userValue.Index(i), src.Index(i))
		}

	case reflect.Array:
		arrayLen := src.Len()

		// create new array ptr
		newArrayPtr := reflect.New(src.Type())
		newArray := newArrayPtr.Elem()
		setValueAt(userValue, newArray)

		for i := 0; i < arrayLen; i++ {
			getHelperRecursive(userValue.Index(i), src.Index(i))
		}

	default:
		readableSrc := reflect.NewAt(src.Type(),
			unsafe.Pointer(src.UnsafeAddr())).Elem()

		setValueAt(userValue, readableSrc)
	}
}

func setValueAt(field, value reflect.Value) {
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
