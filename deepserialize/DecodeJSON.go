package deepserialize

import (
	"encoding/json"

	"gitlab.com/evatix-go/reflecthelper/deepserialize/jsondeserialize"
	"gitlab.com/evatix-go/reflecthelper/reflecterr"
)

// DecodeJSON decodes raw data to object
//
// The raw data must be the marshalled JSON version of generic types
func DecodeJSON(data []byte, actualObj interface{}) *reflecterr.Wrapper {
	var any interface{}
	err := json.Unmarshal(data, &any)

	errDecodeJSON := reflecterr.New()
	if err != nil {
		errDecodeJSON.Add(err)

		return errDecodeJSON
	}

	return jsondeserialize.Decode(actualObj, any)
}
