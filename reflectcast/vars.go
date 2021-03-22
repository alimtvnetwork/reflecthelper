package reflectcast

type errMessageType string

var (
	errFieldIsNotPresentIn  errMessageType = "field is not present in %q"
	errFieldIsNotExportedIn errMessageType = "field is not exported in %q"
	errFieldIsNilIn         errMessageType = "field is nil in %q"
	errFieldTypeMismatch    errMessageType = "field is of type %q in %q but %q in %q"
	errInvalidModel         errMessageType = "model is invalid"
	errFieldIsEmpty         errMessageType = "field is empty"
)
