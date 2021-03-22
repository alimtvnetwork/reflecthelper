package reflectcast

import "unicode"

func toExportedField(fieldName string) (string, error) {
	if len(fieldName) == 0 {
		return "", newCastError(errFieldIsEmpty)
	}

	fieldNameRune := []rune(fieldName)
	// make the first char uppercase
	fieldNameRune[0] = unicode.ToUpper(fieldNameRune[0])

	return string(fieldNameRune), nil
}
