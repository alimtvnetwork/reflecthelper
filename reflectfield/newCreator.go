package reflectfield

type newCreator struct {
	FieldsMap     *newFieldsMapCreator
	Wrapper       *newWrapperCreator
	SimpleWrapper *newSimpleWrapperCreator
	SimpleHashset *newSimpleHashsetCreator
	MethodWrapper *newMethodWrapperCreator
}
