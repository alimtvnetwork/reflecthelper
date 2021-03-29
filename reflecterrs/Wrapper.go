package reflecterrs

import (
	"errors"
	"fmt"
	"strings"

	"gitlab.com/evatix-go/reflecthelper/internal/consts"
)

type Wrapper struct {
	items    *[]error
	lastErr  error
	hasError bool
}

func (errWrapper *Wrapper) IsEmpty() bool {
	return !errWrapper.hasError
}

func (errWrapper *Wrapper) Add(err error) {
	if err == nil {
		return
	}

	*errWrapper.items = append(*errWrapper.items, err)
	errWrapper.lastErr = err
	errWrapper.hasError = true
}

func (errWrapper *Wrapper) Extend(other *Wrapper) {
	if other.IsEmpty() {
		return
	}

	*errWrapper.items = append(*errWrapper.items, *other.items...)
	errWrapper.lastErr = other.lastErr
	// we should set errWrapper.hasError = errWrapper.hasError || other.hasError
	// but as we've checked earlier, other must not be empty here
	// so we can safely set true
	errWrapper.hasError = true
}

func (errWrapper *Wrapper) LastErr() error {
	return errWrapper.lastErr
}

func (errWrapper *Wrapper) Length() int {
	if !errWrapper.hasError {
		return 0
	}

	return len(*errWrapper.items)
}

func (errWrapper *Wrapper) Strings() *[]string {
	if errWrapper.IsEmpty() {
		return nil
	}

	numErrors := errWrapper.Length()
	errStrings := make([]string, numErrors)

	for i := 0; i < numErrors; i++ {
		errStrings[i] = (*errWrapper.items)[i].Error()
	}

	return &errStrings
}

func (errWrapper *Wrapper) String() string {
	errStrings := errWrapper.Strings()

	if errStrings == nil {
		return ""
	}

	return strings.Join(
		*errStrings,
		consts.UnixNewLine)
}

func (errWrapper *Wrapper) Handle() {
	if errWrapper.IsEmpty() {
		return
	}

	panic(errWrapper.String())
}

func (errWrapper *Wrapper) HandleWithMsg(newMessage string) {
	if errWrapper.IsEmpty() {
		return
	}

	message := fmt.Sprint(newMessage, consts.UnixNewLine, errWrapper.String())

	panic(message)
}

func (errWrapper *Wrapper) GetAsSingleError() error {
	return errors.New(errWrapper.String())
}
