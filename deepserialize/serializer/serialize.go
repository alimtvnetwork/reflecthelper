// Package experimental serializer, try to make sense things

package serializer

import (
	"reflect"

	"gitlab.com/evatix-go/reflecthelper/datatype"
	"gitlab.com/evatix-go/reflecthelper/generictype"
	"gitlab.com/evatix-go/reflecthelper/internal/defaulterr"
	"gitlab.com/evatix-go/reflecthelper/internal/errmsg"
	"gitlab.com/evatix-go/reflecthelper/reflecterr"
)

// will decide later whether should we keep this
func encodePrimitive(v reflect.Value) (*generictype.GenericPrimitive, error) {
	switch v.Kind() {
	case reflect.Bool:
		genericPrimitive := &generictype.GenericPrimitive{
			Value:          v.Bool(),
			ReflectionType: reflect.Bool.String(),
		}

		return genericPrimitive, nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		genericPrimitive := &generictype.GenericPrimitive{
			Value:          v.Int(),
			ReflectionType: reflect.Int.String(),
		}

		return genericPrimitive, nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		genericPrimitive := &generictype.GenericPrimitive{
			Value:          v.Uint(),
			ReflectionType: reflect.Uint.String(),
		}

		return genericPrimitive, nil

	case reflect.Float32, reflect.Float64:
		genericPrimitive := &generictype.GenericPrimitive{
			Value:          v.Float(),
			ReflectionType: reflect.Float32.String(),
		}

		return genericPrimitive, nil

	case reflect.String:
		genericPrimitive := &generictype.GenericPrimitive{
			Value:          v.String(),
			ReflectionType: reflect.String.String(),
		}

		return genericPrimitive, nil

	default:
		return nil, errmsg.ExpectedPrimitiveButFound(v.Kind())
	}
}

func encodeAny(rv reflect.Value) (*generictype.Arbitrary, *reflecterr.Wrapper) {
	errWrapper := reflecterr.New()

	switch kind := rv.Kind(); kind {
	case reflect.Invalid:
		errWrapper.Add(defaulterr.ErrEncodingInvalidType)

		return nil, errWrapper

	case reflect.Array:
		// fallthrough works for encode, but won't work in decode methods
		// creating array is different from creating slice
	case reflect.Slice:
		encodedSlice, errSlice := encodeSlice(rv)

		if !errSlice.IsEmpty() {
			errWrapper.Extend(errSlice)

			return nil, errWrapper
		}

		return generictype.NewGenericSlice(encodedSlice), errWrapper
	case reflect.Struct:
		encodedStruct, errStruct := encodeStruct(rv)

		if !errStruct.IsEmpty() {
			errWrapper.Extend(errStruct)

			return nil, errWrapper
		}

		return generictype.NewGenericStruct(encodedStruct), errWrapper
	case reflect.Map:
		encodedMap, errMap := encodeMap(rv)

		if !errMap.IsEmpty() {
			errWrapper.Extend(errMap)

			return nil, errWrapper
		}

		return generictype.NewGenericMap(encodedMap), errWrapper
	case reflect.Ptr:
		return encodeAny(rv.Elem())

	case reflect.Interface:
		return encodeAny(rv.Elem())
	default:
		if datatype.IsPrimitive(kind) {
			primitiveType, err := encodePrimitive(rv)

			if err != nil {
				errWrapper.Add(err)

				return nil, errWrapper
			}

			return generictype.NewGenericPrimitive(primitiveType), errWrapper
		}

		errWrapper.Add(errmsg.ExpectedPrimitiveButFound(kind))

		return nil, errWrapper
	}

	errWrapper.Add(defaulterr.UnexpectedValueInEncoder)

	return nil, errWrapper
}

func encodeMap(mapValue reflect.Value) (*generictype.GenericMap, *reflecterr.Wrapper) {
	encodeMapErr := reflecterr.New()

	resultEntrySlice := make([]*generictype.KeyValuePair, mapValue.Len())
	mapIter := mapValue.MapRange()

	i := 0

	for mapIter.Next() {
		key, encodeAnyErrForKey := encodeAny(mapIter.Key())

		if !encodeAnyErrForKey.IsEmpty() {
			encodeMapErr.Extend(encodeAnyErrForKey)

			continue
		}

		value, encodeAnyErrForValue := encodeAny(mapIter.Value())

		if !encodeAnyErrForValue.IsEmpty() {
			encodeMapErr.Extend(encodeAnyErrForKey)

			continue
		}

		resultEntrySlice[i] = &generictype.KeyValuePair{
			Key:   key,
			Value: value,
		}

		i++
	}

	genericMap := &generictype.GenericMap{
		ResultKeyValuePairSlice: &resultEntrySlice,
		ReflectionType:          mapValue.Kind().String(),
	}

	return genericMap, encodeMapErr
}

func encodeSlice(sliceValue reflect.Value) (*generictype.GenericSlice, *reflecterr.Wrapper) {
	encodeSliceErr := reflecterr.New()

	if sliceValue.Kind() != reflect.Slice {
		encodeSliceErr.Add(errmsg.ExpectedButFound(reflect.Slice, sliceValue.Kind()))

		return nil, encodeSliceErr
	}

	sliceLen := sliceValue.Len()
	sliceCap := sliceValue.Cap()

	resultSlice := make([]*generictype.Arbitrary, sliceLen, sliceCap)

	for i := 0; i < sliceLen; i++ {
		value := sliceValue.Index(i)
		any, errEncodeAnyForValue := encodeAny(value)

		if !errEncodeAnyForValue.IsEmpty() {
			encodeSliceErr.Extend(errEncodeAnyForValue)

			continue
		}

		resultSlice[i] = any
	}

	genericSlice := &generictype.GenericSlice{
		ResultSlice:    &resultSlice,
		ReflectionType: sliceValue.Kind().String(),
	}

	return genericSlice, encodeSliceErr
}

func encodeStruct(structValue reflect.Value) (*generictype.GenericStruct, *reflecterr.Wrapper) {
	encodeStructErr := reflecterr.New()

	structType := structValue.Type()
	structNumFields := structType.NumField()

	resultMap := make(map[string]*generictype.Arbitrary, structNumFields)

	for i := 0; i < structNumFields; i++ {
		value := structValue.Field(i)
		fieldName := structType.Field(i).Name

		encodedValue, errEncodeAnyForValue := encodeAny(value)

		if !errEncodeAnyForValue.IsEmpty() {
			encodeStructErr.Extend(errEncodeAnyForValue)

			continue
		}

		resultMap[fieldName] = encodedValue
	}

	genericStruct := &generictype.GenericStruct{
		ResultMap:      &resultMap,
		ReflectionType: structType.Kind().String(),
	}

	return genericStruct, encodeStructErr
}

// Encode returns generic serialized data
func Encode(anyObj interface{}) (*generictype.Arbitrary, *reflecterr.Wrapper) {
	rv := reflect.ValueOf(anyObj)
	encodedValue, errWrapper := encodeAny(rv)

	return encodedValue, errWrapper
}
