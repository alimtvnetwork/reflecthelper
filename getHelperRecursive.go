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
func getHelperRecursive(to, from reflect.Value) {
	if !to.IsValid() || !from.IsValid() {
		return
	}

	if from.Kind() == reflect.Ptr {
		getHelperRecursive(to, from.Elem())

		return
	}

	switch to.Kind() {
	case reflect.Ptr:
		isSrcPtr := from.Kind() == reflect.Ptr
		// Case 1: from is also ptr of same type, assign pointer
		if isSrcPtr && to.Type() == from.Type() {
			if from.IsNil() {
				return
			}

			// assign pointer; no value copy
			readableSrc := reflect.NewAt(from.Type(),
				unsafe.Pointer(from.UnsafeAddr())).Elem()
			reflect.NewAt(to.Type(), unsafe.Pointer(to.UnsafeAddr())).
				Elem().
				Set(readableSrc)

			return
		}

		// allocate memory for the new data
		userValueType := to.Type()
		underlyingType := userValueType.Elem()
		newElement := reflect.New(underlyingType)
		reflect.NewAt(userValueType, unsafe.Pointer(to.UnsafeAddr())).
			Elem().
			Set(newElement)

		if isSrcPtr {
			getHelperRecursive(to.Elem(), from.Elem())

			return
		}

		// from is not pointer, try assigning value
		getHelperRecursive(to.Elem(), from)

	case reflect.Interface:
		if from.Kind() == reflect.Interface {
			getHelperRecursive(to, from.Elem())

			return
		}

		// create whatever the from is, because to is interface and
		// it can hold any value.
		newValueCreatedAsSrcType := reflect.New(from.Type()).Elem()

		// assign to newly created value
		getHelperRecursive(newValueCreatedAsSrcType, from)

		// now assign the newly created value to to
		setPrivateValueAt(to, newValueCreatedAsSrcType)

	case reflect.Struct: // to is struct
		if from.Kind() == reflect.Ptr {
			getHelperRecursive(to, from.Elem())
		}

		userValueType := to.Type()
		srcType := from.Type()
		userNumFields := userValueType.NumField()

		for i := 0; i < userNumFields; i++ {
			userStructField := to.Field(i)
			userFieldTypeStruct := userValueType.Field(i)
			userStructFieldName := userFieldTypeStruct.Name

			srcFieldStruct, found := srcType.FieldByName(userStructFieldName)

			if !found {
				continue
			}

			srcField := from.FieldByIndex(srcFieldStruct.Index)

			getHelperRecursive(userStructField, srcField)
		}

	case reflect.Slice:
		if from.IsNil() {
			return
		}

		// expecting from as slice
		if from.Kind() != reflect.Slice {
			return
		}

		sliceLen := from.Len()
		sliceCap := from.Cap()
		newSlice := reflect.MakeSlice(from.Type(), sliceLen, sliceCap)
		reflect.NewAt(to.Type(), unsafe.Pointer(to.UnsafeAddr())).
			Elem().
			Set(newSlice)

		for i := 0; i < sliceLen; i++ {
			getHelperRecursive(to.Index(i), from.Index(i))
		}

	case reflect.Array:
		arrayLen := from.Len()

		// create new array ptr
		newArrayPtr := reflect.New(from.Type())
		newArray := newArrayPtr.Elem()
		setPrivateValueAt(to, newArray)

		for i := 0; i < arrayLen; i++ {
			getHelperRecursive(to.Index(i), from.Index(i))
		}

	default:
		readableSrc := reflect.NewAt(from.Type(),
			unsafe.Pointer(from.UnsafeAddr())).Elem()

		setPrivateValueAt(to, readableSrc)
	}
}
