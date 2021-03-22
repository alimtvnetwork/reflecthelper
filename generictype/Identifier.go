package generictype

type Identifier byte

func (typ Identifier) String() string {
	if !IsTypeValid(typ) {
		return genericTypeIdentifierStrings[unknownType]
	}

	return genericTypeIdentifierStrings[typ]
}
