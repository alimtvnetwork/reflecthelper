package reflectcast

import "unicode"

func toUnexportedField(fieldName string) (string, error) {
	if len(fieldName) == 0 {
		return "", newCastError(errFieldIsEmpty)
	}

	fieldNameRune := []rune(fieldName)
	// make the first char lowercase
	fieldNameRune[0] = unicode.ToLower(fieldNameRune[0])

	return string(fieldNameRune), nil
}
