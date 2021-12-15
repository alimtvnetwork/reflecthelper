package reflectreq

import (
	"reflect"

	"gitlab.com/evatix-go/reflecthelper/reflectfield"
)

type childResponseOf struct{}

func (it *childResponseOf) Tags(
	request *ChildFieldTagsExpectationRequest,
) *ChildFieldTagsResponse {
	fieldsMap := reflectfield.
		New.
		StructFieldsMap.
		AnyDefault(request.RawInputStruct)

	foundQueriesMap, missingElements := fieldsMap.
		FieldNameQuery().
		MultipleToTagsMap(
			request.FieldNameQueries()...)

	mismatchMap := make(
		map[string]reflect.StructTag,
		request.Length()/3)

	for fieldQueryKey, actualTag := range foundQueriesMap {
		expectedTag := request.FieldsNameQueryRequestMap[fieldQueryKey]

		if expectedTag == string(actualTag) {
			continue
		}

		// not matching
		mismatchMap[fieldQueryKey] = actualTag
	}

	return &ChildFieldTagsResponse{
		InputType:      fieldsMap.Type,
		FoundItemsMap:  foundQueriesMap,
		MissingQueries: missingElements,
		MismatchFields: mismatchMap,
		IsOkay: len(missingElements) == 0 &&
			len(mismatchMap) == 0,
	}
}

func (it *childResponseOf) TagsString(
	request *ChildFieldTagsExpectationRequest,
) *ChildFieldTagsStringResponse {
	fieldsMap := reflectfield.
		New.
		StructFieldsMap.
		AnyDefault(request.RawInputStruct)

	foundQueriesMap, missingElements := fieldsMap.
		FieldNameQuery().
		MultipleToTagsMap(
			request.FieldNameQueries()...)

	mismatchMap := make(
		map[string]string,
		request.Length()/3)

	foundQueriesActualMap := make(
		map[string]string,
		request.Length())

	for fieldQueryKey, actualTag := range foundQueriesMap {
		expectedTag := request.FieldsNameQueryRequestMap[fieldQueryKey]
		actualString := string(actualTag)
		if expectedTag == actualString {
			continue
		}

		// not matching
		mismatchMap[fieldQueryKey] = actualString
	}

	for s, tag := range foundQueriesMap {
		foundQueriesActualMap[s] = string(tag)
	}

	return &ChildFieldTagsStringResponse{
		InputType:      fieldsMap.Type,
		FoundItemsMap:  foundQueriesActualMap,
		MissingQueries: missingElements,
		MismatchFields: mismatchMap,
		IsOkay: len(missingElements) == 0 &&
			len(mismatchMap) == 0,
	}
}

func (it *childResponseOf) Types(
	request *ChildFieldTypesExpectationRequest,
) *ChildFieldTypesResponse {
	fieldsMap := reflectfield.
		New.
		StructFieldsMap.
		AnyDefault(request.RawInputStruct)

	foundQueriesMap, missingElements := fieldsMap.
		FieldNameQuery().
		MultipleToTypeMap(
			request.FieldNameQueries()...)

	mismatchMap := make(
		map[string]reflect.Type,
		request.Length()/3)

	for fieldQueryKey, reflectType := range foundQueriesMap {
		requestedType := request.FieldsNameQueryRequestMap[fieldQueryKey]

		if requestedType == reflectType {
			continue
		}

		// not matching
		mismatchMap[fieldQueryKey] = reflectType
	}

	return &ChildFieldTypesResponse{
		InputType:      fieldsMap.Type,
		FoundItemsMap:  foundQueriesMap,
		MissingQueries: missingElements,
		MismatchFields: mismatchMap,
		IsOkay: len(missingElements) == 0 &&
			len(mismatchMap) == 0,
	}
}

func (it *childResponseOf) AllValues(
	request *ChildFieldValuesExpectationRequest,
) *ChildFieldValuesResponse {
	return it.ValuesUsingFunc(
		defaultAllValueGetter,
		request)
}

func (it *childResponseOf) PublicValues(
	request *ChildFieldValuesExpectationRequest,
) *ChildFieldValuesResponse {
	return it.ValuesUsingFunc(
		defaultPublicValueGetter,
		request)
}

func (it *childResponseOf) ValuesUsingFunc(
	valuesProcessorFunc func(wrapper *reflectfield.Wrapper) (val interface{}),
	request *ChildFieldValuesExpectationRequest,
) *ChildFieldValuesResponse {
	fieldsMap := reflectfield.
		New.
		StructFieldsMap.
		AnyDefault(request.RawInputStruct)

	foundQueriesMap, missingElements := fieldsMap.
		FieldNameQuery().
		MultipleToValuesMap(
			valuesProcessorFunc,
			request.FieldNameQueries()...)

	mismatchMap := make(
		map[string]interface{},
		request.Length()/3)

	for fieldQueryKey, actualOrCurrentValue := range foundQueriesMap {
		requestedValue := request.FieldsNameQueryRequestMap[fieldQueryKey]

		if requestedValue == actualOrCurrentValue {
			continue
		}

		// not matching
		mismatchMap[fieldQueryKey] = actualOrCurrentValue
	}

	return &ChildFieldValuesResponse{
		InputType:      fieldsMap.Type,
		FoundItemsMap:  foundQueriesMap,
		MissingQueries: missingElements,
		MismatchFields: mismatchMap,
		IsOkay: len(missingElements) == 0 &&
			len(mismatchMap) == 0,
	}
}
