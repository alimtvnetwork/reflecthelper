package reflectfield

import (
	"fmt"
	"reflect"
	"unsafe"

	"gitlab.com/evatix-go/reflecthelper/internal/consts"
	"gitlab.com/evatix-go/reflecthelper/internal/defaulterr"
	"gitlab.com/evatix-go/reflecthelper/internal/fieldname"
	"gitlab.com/evatix-go/reflecthelper/isreflect"
	"gitlab.com/evatix-go/reflecthelper/reflecttype"
)

type Wrapper struct {
	FieldType   *reflect.StructField
	Value       reflect.Value
	Tag         reflect.StructTag
	Type        reflect.Type
	Name        string
	PublicName  string
	PrivateName string
	IsPublic    bool
	IsPointer   bool
	attributes  *Attributes
	Kind        reflect.Kind
	PkgPath     string
	Index       int
}

func NewWrapper(
	fieldType *reflect.StructField,
	value reflect.Value,
	index int,
) *Wrapper {
	k := value.Kind()
	fieldName := fieldType.Name
	publicName := fieldname.TranspileToPublicMust(fieldName)
	privateName := fieldname.TranspileToPrivateMust(fieldName)

	wrapper := Wrapper{
		FieldType:   fieldType,
		Value:       value,
		Tag:         fieldType.Tag,
		Type:        fieldType.Type,
		Name:        fieldType.Name,
		PublicName:  publicName,
		PrivateName: privateName,
		IsPublic:    fieldType.PkgPath == "",
		IsPointer:   k == reflect.Ptr,
		Kind:        k,
		PkgPath:     fieldType.PkgPath,
		Index:       index,
	}

	return &wrapper
}

func (receiver *Wrapper) Attributes() *Attributes {
	if receiver.attributes != nil {
		return receiver.attributes
	}

	receiver.attributes = newAttrs(receiver.Kind)

	return receiver.attributes
}

func (receiver *Wrapper) ValInterface() interface{} {
	return receiver.Value.Interface()
}

func (receiver *Wrapper) IsNil() bool {
	return isreflect.Null(receiver.Value)
}

func (receiver *Wrapper) IsValid() bool {
	return receiver.Value.IsValid()
}

// ElementValue returns the value that the interface v contains
// or that the pointer v points to.
// It panics if v's Kind is not Interface or Ptr.
// It returns the zero Value if v is nil.
func (receiver *Wrapper) ElementValue() reflect.Value {
	return receiver.Value.Elem()
}

// Expensive operation : Get value of private or public field value
//
// Can panic if it is invalid type.
//
// Returns nil if nil
func (receiver *Wrapper) ValueOrPointerValue() interface{} {
	if receiver.IsNil() {
		return nil
	}

	if !receiver.IsPublic {
		return receiver.PrivateUnsafeValue()
	}

	reducedValue, err := receiver.PointerReduceToValue()

	if err != nil {
		panic(err)
	}

	return reducedValue.Interface()
}

func (receiver *Wrapper) ValForceString() string {
	return fmt.Sprintf(consts.SprintFValueFormat, receiver.ValueOrPointerValue())
}

// Empty string if not string value
func (receiver *Wrapper) SafeValString() string {
	if receiver.Kind != reflect.String {
		return ""
	}

	return receiver.Value.String()
}

func (receiver *Wrapper) SafeValInt(defaultVal int) int {
	if receiver.Kind != reflect.Int {
		return defaultVal
	}

	return int(receiver.Value.Int())
}

func (receiver *Wrapper) SafeValInt64(defaultVal int64) int64 {
	if receiver.Kind != reflect.Int {
		return defaultVal
	}

	return receiver.Value.Int()
}

// Expensive
func (receiver *Wrapper) SafeValUint64(defaultVal uint64) uint64 {
	if !receiver.Attributes().IsUnsignedInteger {
		return defaultVal
	}

	return receiver.Value.Uint()
}

func (receiver *Wrapper) SafeValFloat64(defaultVal float64) float64 {
	if !receiver.Attributes().IsFloatingPoint {
		return defaultVal
	}

	return receiver.Value.Float()
}

func (receiver *Wrapper) PointerReduceToValue() (reflect.Value, error) {
	structValue := receiver.Value
	structValueKind := receiver.Kind

	for structValueKind == reflect.Ptr || structValueKind == reflect.Interface {
		structValue = structValue.Elem()
		// mutating dangerous code
		structValueKind = structValue.Kind()
	}

	if structValueKind == reflect.Invalid {
		return reflecttype.InvalidValue, defaulterr.InvalidTypeCannotReduce
	}

	return structValue, nil
}

func (receiver *Wrapper) PointerReduceToValueUsingMax(maxTries int) (reflect.Value, error) {
	if maxTries == -1 {
		return receiver.PointerReduceToValue()
	}

	structValue := receiver.Value
	structValueKind := receiver.Kind

	for structValueKind == reflect.Ptr || structValueKind == reflect.Interface {
		structValue = structValue.Elem()
		// mutating dangerous code
		structValueKind = structValue.Kind()

		if maxTries <= 0 {
			break
		}

		maxTries--
	}

	if structValueKind == reflect.Invalid {
		return reflecttype.InvalidValue, defaulterr.InvalidTypeCannotReduce
	}

	return structValue, nil
}

// Extremely slow, works for both private and public
//
// Usages unsafe pointer and can panic without valid data.
func (receiver *Wrapper) PrivateUnsafeValue() interface{} {
	elementOfPointer := reflect.NewAt(receiver.FieldType.Type,
		unsafe.Pointer(receiver.Value.UnsafeAddr())).Elem()

	return elementOfPointer.Interface()
}

// Returns nil if not public
//
// TODO check if correct
func (receiver *Wrapper) PublicValue() interface{} {
	if !receiver.IsPublic {
		return nil
	}

	return receiver.Value.Interface()
}
