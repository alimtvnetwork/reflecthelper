package reflectcast

import "fmt"

func newCastError(errMsg errMessageType, params ...interface{}) error {
	return fmt.Errorf(string(errMsg), params...)
}
