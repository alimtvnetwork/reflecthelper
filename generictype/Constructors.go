package generictype

func NewGenericMap(value *GenericMap) *Arbitrary {
	return &Arbitrary{
		GenericMap: value,
		ThisType:   MapType,
	}
}

func NewGenericSlice(value *GenericSlice) *Arbitrary {
	return &Arbitrary{
		GenericSlice: value,
		ThisType:     SliceType,
	}
}

func NewGenericStruct(value *GenericStruct) *Arbitrary {
	return &Arbitrary{
		GenericStruct: value,
		ThisType:      StructType,
	}
}

func NewGenericPrimitive(value *GenericPrimitive) *Arbitrary {
	return &Arbitrary{
		GenericPrimitive: value,
		ThisType:         PrimitiveType,
	}
}
