package reflectfield

import (
	"reflect"
	"strings"
	"sync"

	"gitlab.com/evatix-go/reflecthelper/internal/consts"
	"gitlab.com/evatix-go/reflecthelper/internal/errmsg"
	"gitlab.com/evatix-go/reflecthelper/isreflect"
	"gitlab.com/evatix-go/reflecthelper/reflecterrs"
	"gitlab.com/evatix-go/reflecthelper/reflectkind"
)

// TranspiledPublicNames represents transpiled public names,
// for private field also the TranspiledPublicNames will be available here.
//
// TranspiledPrivateNames represents transpiled private names,
// for public field also the TranspiledPrivateNames will be available here.
//
// Warning:
// Field names will be overwritten if they only differ by the first char
//  Example:
//  type S struct {
//      a int
//      A string
//      Foo byte
//      foo string
//  }
//  TranspiledPrivateNames will only contain "a", "foo"
//  TranspiledPublicNames will only contain "A", "Foo"
type FieldsMap struct {
	WrappersMap            *map[string]*Wrapper
	FieldsMap              *map[string]*reflect.StructField
	Wrappers               *[]*Wrapper
	FieldNames             *[]string
	nullFields             *[]string
	FieldNamesMap          *map[string]int
	TranspiledPublicNames  *map[string]int
	TranspiledPrivateNames *map[string]int
	Length                 int
	StructValue            reflect.Value
	Type                   reflect.Type
	IsValid                bool
	IsNil                  bool
	Kind                   reflect.Kind
	KindEnhance            reflectkind.Enhance
	IsPointer              bool
	IsInterface            bool
	HasAnyNils             bool
}

// level -1 : represent unlimited loops to get `*****ToValue` to `ToValue`
func NewFieldsMapUsingReflectVal(structValue reflect.Value, level int) *FieldsMap {
	structValueKind := structValue.Kind()
	hasLevel := level > consts.Invalid
	isNil := isreflect.Null(structValue)
	isPtr := structValueKind == reflect.Ptr
	isInterface := structValueKind == reflect.Interface

	// reducing ****ToValue to ToValue
	for structValueKind == reflect.Ptr || structValueKind == reflect.Interface {
		structValue = structValue.Elem()
		// mutating dangerous code
		structValueKind = structValue.Kind()

		level--
		if hasLevel && level <= 0 {
			break
		}
	}

	kindEnhance := reflectkind.Enhance(structValueKind)
	// getting structType later (after reduction), because if value if ptr
	// then structType will be of type `*T` where `T` is struct type
	// and later `structType.NumField()` call will fail
	structType := structValue.Type()

	if !structValue.IsValid() || structValueKind != reflect.Struct {
		// invalid
		newMap := make(map[string]*Wrapper, 0)
		return &FieldsMap{
			WrappersMap: &newMap,
			Length:      0,
			Type:        structType,
			IsValid:     false,
			IsNil:       isNil,
			Kind:        structValueKind,
			KindEnhance: kindEnhance,
			IsPointer:   isPtr,
			IsInterface: isInterface,
			HasAnyNils:  false,
		}
	}

	hasAnyNils := false
	structNumFields := structType.NumField()

	if structNumFields == 0 {
		// invalid
		newMap := make(map[string]*Wrapper, 0)
		return &FieldsMap{
			WrappersMap: &newMap,
			Length:      0,
			Type:        structType,
			IsValid:     false,
			IsNil:       isNil,
			Kind:        structValueKind,
			KindEnhance: kindEnhance,
			IsPointer:   isPtr,
			IsInterface: isInterface,
			HasAnyNils:  false,
		}
	}

	wrappersMap := make(map[string]*Wrapper, structNumFields)
	wrappersSlice := make([]*Wrapper, structNumFields)
	fieldsMap := make(map[string]*reflect.StructField, structNumFields)
	fieldsNames := make([]string, structNumFields)
	publicNames := make(map[string]int, structNumFields)
	privateNames := make(map[string]int, structNumFields)
	fieldNamesMap := make(map[string]int, structNumFields)

	wg := sync.WaitGroup{}
	wg.Add(structNumFields)

	processorFunc := func(index int) {
		fieldType := structType.Field(index)
		fieldValue := structValue.Field(index)
		wrapper := NewWrapper(
			&fieldType,
			fieldValue,
			index)

		name := wrapper.Name
		fieldsNames[index] = name
		wrappersSlice[index] = wrapper

		wg.Done()
	}

	for i := 0; i < structNumFields; i++ {
		go processorFunc(i)
	}

	wg.Wait()

	// requires sync call
	for index, wrapper := range wrappersSlice {
		name := wrapper.Name
		publicName := wrapper.PublicName
		privateName := wrapper.PrivateName
		publicNames[publicName] = index
		privateNames[privateName] = index
		fieldsMap[name] = wrapper.FieldType
		fieldNamesMap[name] = index
		wrappersMap[name] = wrapper

		if isreflect.Null(wrapper.Value) {
			hasAnyNils = true
		}
	}

	return &FieldsMap{
		WrappersMap:            &wrappersMap,
		FieldsMap:              &fieldsMap,
		Wrappers:               &wrappersSlice,
		FieldNames:             &fieldsNames,
		nullFields:             nil,
		FieldNamesMap:          &fieldNamesMap,
		TranspiledPublicNames:  &publicNames,
		TranspiledPrivateNames: &privateNames,
		Length:                 structNumFields,
		StructValue:            structValue,
		Type:                   structType,
		IsValid:                true,
		IsNil:                  isNil,
		Kind:                   structValueKind,
		KindEnhance:            kindEnhance,
		IsPointer:              isPtr,
		IsInterface:            isInterface,
		HasAnyNils:             hasAnyNils,
	}
}

// level -1 : represent unlimited loops to get `*****ToValue` to `ToValue`
func NewFieldsMap(structInput interface{}, level int) *FieldsMap {
	structValue := reflect.ValueOf(structInput)

	return NewFieldsMapUsingReflectVal(structValue, level)
}

func NewFieldsMapForMany(level int, inputs ...interface{}) *[]*FieldsMap {
	if inputs == nil {
		return nil
	}

	length := len(inputs)
	list := make([]*FieldsMap, length)
	wg := &sync.WaitGroup{}
	wg.Add(level)

	for i := 0; i < length; i++ {
		go func(index int) {
			list[index] = NewFieldsMap(inputs[index], level)

			wg.Done()
		}(i)
	}

	wg.Wait()

	return &list
}

func (fm *FieldsMap) IsEmpty() bool {
	return !fm.IsValid
}

func (fm *FieldsMap) HasItems() bool {
	return fm.IsValid
}

func (fm *FieldsMap) HasField(fieldName string) bool {
	if !fm.IsValid {
		return false
	}

	_, has := (*fm.FieldNamesMap)[fieldName]

	return has
}

func (fm *FieldsMap) HasFields(fieldNames ...string) bool {
	if !fm.IsValid || fieldNames == nil {
		return false
	}

	for _, name := range fieldNames {
		_, has := (*fm.FieldNamesMap)[name]

		if !has {
			return false
		}
	}

	return true
}

func (fm *FieldsMap) HasFieldsByPublicNames(publicNames ...string) bool {
	if !fm.IsValid || publicNames == nil {
		return false
	}

	for _, name := range publicNames {
		_, has := (*fm.TranspiledPublicNames)[name]

		if !has {
			return false
		}
	}

	return true
}

func (fm *FieldsMap) HasFieldsByPrivateNames(privateNames ...string) bool {
	if !fm.IsValid || privateNames == nil {
		return false
	}

	for _, name := range privateNames {
		_, has := (*fm.TranspiledPrivateNames)[name]

		if !has {
			return false
		}
	}

	return true
}

// Returns nil if not invalid or empty or not found
func (fm *FieldsMap) GetWrapperByPublicName(fieldName string) *Wrapper {
	if !fm.IsValid {
		return nil
	}

	publicNameIndex, has := (*fm.TranspiledPublicNames)[fieldName]

	if has {
		return (*fm.Wrappers)[publicNameIndex]
	}

	return nil
}

// Returns nil if not invalid or empty or not found
func (fm *FieldsMap) GetWrapperByPrivateName(fieldName string) *Wrapper {
	if !fm.IsValid {
		return nil
	}

	publicNameIndex, has := (*fm.TranspiledPrivateNames)[fieldName]

	if has {
		return (*fm.Wrappers)[publicNameIndex]
	}

	return nil
}

// Returns nil if not invalid or empty or not found
func (fm *FieldsMap) GetWrapper(fieldName string) *Wrapper {
	if !fm.IsValid {
		return nil
	}

	return (*fm.WrappersMap)[fieldName]
}

// Returns nil if not invalid or empty or not found
func (fm *FieldsMap) GetWrapperUsingIndex(index int) *Wrapper {
	if !fm.IsValid {
		return nil
	}

	return (*fm.Wrappers)[index]
}

func (fm *FieldsMap) GetFilteredWrappers(
	processorFunc func(
		index int,
		wrapper *Wrapper,
	) (isBreak, isTake bool),
) *[]*Wrapper {
	length := fm.Length
	wrappers := make([]*Wrapper, 0, length)

	for i := 0; i < length; i++ {
		wrapper := (*fm.Wrappers)[i]
		isBreak, isTake := processorFunc(i, wrapper)

		if isTake {
			wrappers = append(wrappers, wrapper)
		}

		if isBreak {
			break
		}
	}

	return &wrappers
}

func (fm *FieldsMap) ProcessWrappers(
	processorFunc func(
		index int,
		wrapper *Wrapper,
		errorsWrappers *reflecterrs.Wrapper,
	),
) *reflecterrs.Wrapper {
	emptyErrors := reflecterrs.Empty()

	if !fm.IsValid {
		return emptyErrors
	}

	length := fm.Length
	for i := 0; i < length; i++ {
		processorFunc(
			i,
			(*fm.Wrappers)[i],
			emptyErrors)
	}

	return emptyErrors
}

// returns nil if no nil fields
func (fm *FieldsMap) ErrorOfNullFields() error {
	if !fm.HasAnyNils {
		return nil
	}

	nullFields := fm.NullFields()
	nilFieldsNamesAsCsv := strings.Join(
		*nullFields,
		consts.Comma)

	return errmsg.
		FieldIsNilIn.Error(
		nilFieldsNamesAsCsv)
}

func (fm *FieldsMap) PanicOnNilFields() {
	if !fm.HasAnyNils {
		return
	}

	err := fm.ErrorOfNullFields()

	panic(err)
}

func (fm *FieldsMap) GetErrorForNilField(name string) error {
	if !fm.HasAnyNils {
		return nil
	}

	wrapper := (*fm.WrappersMap)[name]

	if wrapper != nil && wrapper.IsNil() {
		return errmsg.
			FieldIsNilIn.Error(
			name)
	}

	return nil
}

func (fm *FieldsMap) PanicOnSpecificField(name string) {
	if !fm.HasAnyNils {
		return
	}

	err := fm.GetErrorForNilField(name)

	if err != nil {
		panic(err)
	}
}

func (fm *FieldsMap) NullFields() *[]string {
	if fm.nullFields != nil {
		return fm.nullFields
	}

	if !fm.HasAnyNils {
		fm.nullFields = &[]string{}

		return fm.nullFields
	}

	fields := make([]string, 0, fm.Length)

	for _, wrapper := range *fm.Wrappers {
		if wrapper.IsNil() {
			fields = append(fields, wrapper.Name)
		}
	}

	return &fields
}

func (fm *FieldsMap) ValStringUsingFunc(
	processorFunc func(index int, wrapper *Wrapper) string,
) *[]string {
	length := fm.Length
	list := make([]string, length)
	wg := &sync.WaitGroup{}
	wg.Add(length)

	for i := 0; i < length; i++ {
		go func(index int) {
			list[index] = processorFunc(
				index,
				(*fm.Wrappers)[index])

			wg.Done()
		}(i)
	}

	wg.Wait()

	return &list
}

func (fm *FieldsMap) ValInterfacesUsingFunc(
	processorFunc func(index int, wrapper *Wrapper) interface{},
) *[]interface{} {
	length := fm.Length
	list := make([]interface{}, length)
	wg := &sync.WaitGroup{}
	wg.Add(length)

	for i := 0; i < length; i++ {
		go func(index int) {
			list[index] = processorFunc(
				index,
				(*fm.Wrappers)[index])

			wg.Done()
		}(i)
	}

	wg.Wait()

	return &list
}

func (fm *FieldsMap) ValInterfaces() *[]interface{} {
	length := fm.Length
	list := make([]interface{}, length)
	wg := sync.WaitGroup{}

	processorFunc := func(index int, wrapper *Wrapper) {
		list[index] = wrapper.ValueOrPointerValue()
		wg.Done()
	}

	wg.Add(length)

	for i := 0; i < length; i++ {
		go processorFunc(i, (*fm.Wrappers)[i])
	}

	wg.Wait()

	return &list
}
