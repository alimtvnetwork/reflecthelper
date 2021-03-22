package generictype

const (
	// ResultMapEntrySlice for Map
	ResultKeyValuePairSlice string = "ResultKeyValuePairSlice"

	// ReflectionType for all generic types
	ReflectionType string = "ReflectionType"

	// ResultSlice for generic slice type
	ResultSlice string = "ResultSlice"

	// ResultMap for generic struct
	ResultMap string = "ResultMap"

	// Key for KeyValuePair Key
	Key string = "Key"

	// Value for KeyValuePair Value and primitive types
	Value string = "Value"

	// ThisType
	ThisType string = "ThisType"
)

// identifier types
const (
	dummyStart Identifier = iota
	MapType
	StructType
	SliceType
	PrimitiveType
	dummyEnd
	unknownType
)
