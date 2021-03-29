package reflectptrs

import "reflect"

// Pointer : (*[]CastingType)(unsafe.Pointer(reflectValueOfAny.Pointer())) will return the casted type
//  (*[]CastingType)(unsafe.Pointer(Info.Pointer)) will return the casted type
type Info struct {
	IsPointer    bool
	ReflectValue reflect.Value
	// (*[]CastingType)(unsafe.Pointer(reflectValueOfAny.Pointer())) will return the casted type
	Pointer   *uintptr
	Kind      reflect.Kind
	IsInvalid bool
}

// returns nil or reflect.Indirect(receiver.ReflectValue)
//
// if not ptr or invalid then returns nil
func (receiver *Info) GetIndirectOrPointerValue() *reflect.Value {
	if receiver.IsInvalid || !receiver.IsPointer {
		return nil
	}

	reflectValueOfPtr := reflect.Indirect(receiver.ReflectValue)

	return &reflectValueOfPtr
}

func (receiver *Info) GetIndirectType() reflect.Type {
	if receiver.IsInvalid || !receiver.IsPointer {
		return nil
	}

	return reflect.Indirect(receiver.ReflectValue).Type()
}

func (receiver *Info) GetReducedResultUsingFunc(
	isKindSkipFunc func(kind reflect.Kind) bool,
) *ReducedResult {
	if receiver.IsInvalid {
		return nil
	}

	return ReflectValReduceToValUsingFunc(
		&receiver.ReflectValue,
		isKindSkipFunc)
}

func (receiver *Info) GetReducedResultUsingFuncMaxTries(
	maxTries int,
	isKindSkipFunc func(kind reflect.Kind) bool,
) *ReducedResult {
	if receiver.IsInvalid {
		return nil
	}

	return ReflectValReduceToValUsingFuncMaxTries(
		&receiver.ReflectValue,
		isKindSkipFunc,
		maxTries)
}

func (receiver *Info) GetReducedResult() *ReducedResult {
	if receiver.IsInvalid {
		return nil
	}

	return ReflectValReduceToVal(
		&receiver.ReflectValue)
}

func (receiver *Info) GetReducedResultUsingMaxTry(maxTries int) *ReducedResult {
	if receiver.IsInvalid {
		return nil
	}

	return ReflectValReduceToValUsingMaxTries(
		&receiver.ReflectValue,
		maxTries)
}
