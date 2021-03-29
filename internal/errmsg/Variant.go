package errmsg

import "fmt"

type Variant string

var (
	FieldIsNotPresentIn  Variant = "field is not present in %q"
	FieldIsNotExportedIn Variant = "field is not exported in %q"
	FieldIsNilIn         Variant = "field is nil in %q"
	FieldTypeMismatch    Variant = "field is of type %q in %q but %q in %q"
	InvalidModel         Variant = "model is invalid"
	FieldIsEmpty         Variant = "field is empty"
)

func (receiver *Variant) String() string {
	return *(*string)(receiver)
}

func (receiver *Variant) Value() string {
	return *(*string)(receiver)
}

func (receiver *Variant) Error(params ...interface{}) error {
	return fmt.Errorf(receiver.Value(), params...)
}
