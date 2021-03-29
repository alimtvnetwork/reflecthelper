package reflectfield

type SimpleHashset struct {
	items *map[string]bool
}

func NewSimpleHashset(capacity int) *SimpleHashset {
	newMap := make(map[string]bool, capacity)

	return &SimpleHashset{items: &newMap}
}

func EmptySimpleHashset() *SimpleHashset {
	return NewSimpleHashset(0)
}

func (receiver *SimpleHashset) Add(item string) *SimpleHashset {
	(*receiver.items)[item] = true

	return receiver
}

func (receiver *SimpleHashset) Adds(items ...string) *SimpleHashset {
	if items == nil {
		return receiver
	}

	for _, item := range items {
		(*receiver.items)[item] = true
	}

	return receiver
}

func (receiver *SimpleHashset) Remove(item string) *SimpleHashset {
	delete(*receiver.items, item)

	return receiver
}

func (receiver *SimpleHashset) Has(item string) bool {
	return (*receiver.items)[item] == true
}

func (receiver *SimpleHashset) IsEmpty() bool {
	return receiver.Length() == 0
}

func (receiver *SimpleHashset) HasItems() bool {
	return receiver.Length() > 0
}

func (receiver *SimpleHashset) Length() int {
	if receiver.items == nil {
		return 0
	}

	return len(*receiver.items)
}
