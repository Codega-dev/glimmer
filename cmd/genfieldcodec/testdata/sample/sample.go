// Package sample is the fixture genfieldcodec's tests generate codecs for.
package sample

// Cents is a named integer type: the codec converts to it.
type Cents int

// Line is an exported struct covering every settable kind.
type Line struct {
	Product string
	Qty     int
	Small   int8
	Big     uint64
	Price   Cents
	Ratio   float64
	Paid    bool   `glimmer:"settled"`
	Secret  string `glimmer:"-"`
	Tags    []string
}

// item is an unexported struct.
type item struct {
	name  string
	count uint16
}

// dup maps two fields to one name.
type dup struct {
	A string `glimmer:"x"`
	B string `glimmer:"x"`
}

// notStruct is not a struct.
type notStruct int

// none has no settable field.
type none struct{ Tags []string }

// SetItem exposes the generated unexported codec to tests.
func SetItem(name string, count uint16, field, text string) (string, uint16, error) {
	it := item{name, count}
	err := itemSetField(&it, field, text)
	return it.name, it.count, err
}
