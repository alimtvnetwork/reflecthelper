package defaulterr

import "errors"

var (
	TypeMismatchMapType       = errors.New("this type is not holding a map type")
	TypeMismatchSliceType     = errors.New("this type is not holding a slice type")
	TypeMismatchStructType    = errors.New("this type is not holding a struct type")
	TypeMismatchPrimitiveType = errors.New("this type is not holding a primitive type")

	// generic map errors
	GenericMapIsNil = errors.New("generic map is nil")

	// generic struct errors
	GenericStructIsNil = errors.New("generic struct is nil")

	GenericSliceIsNil = errors.New("generic slice is nil")

	ExpectedPtrToGenericType = errors.New("expected ptr to generic type")

	UnexpectedValueInEncoder = errors.New("unexpected value in encoder")

	// json-map errors
	ErrNoTypeInfo      = errors.New("json-map does not contain valid type info")
	ErrInvalidType     = errors.New("json-map contains invalid type")
	ErrNotAValidSlice  = errors.New("json-map does not contain a valid slice")
	ErrNotAValidMap    = errors.New("json-map does not contain a valid map")
	ErrNotAValidStruct = errors.New("json-map does not contain a valid struct")

	// Serializer error
	ErrEncodingInvalidType = errors.New("encoding invalid type")

	// Deserializer error
	ErrDecodeInvalidType = errors.New("decode invalid type")

	// Capacity error
	ErrCapacityCantBeNegative = errors.New("capacity can't be negative")
)
