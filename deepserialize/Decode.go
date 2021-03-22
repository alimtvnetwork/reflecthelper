package deepserialize

import (
	"gitlab.com/evatix-go/reflecthelper/deepserialize/serializer"
	"gitlab.com/evatix-go/reflecthelper/reflecterr"
)

// Decode decodes generic type data to real object
func Decode(actualObj, encodedValue interface{}) *reflecterr.Wrapper {
	return serializer.Decode(actualObj, encodedValue)
}
