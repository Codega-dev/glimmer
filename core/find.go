package core

import "fmt"

// MustFind walks the widget tree from root and returns the widget with the
// given id, type-asserted to T. Panics if the id is not found or the widget
// is the wrong type — both indicate a generator bug or a bad hand-edit.
func MustFind[T Widget](root Widget, id string) T {
	w := FindByID(root, id)
	if w == nil {
		panic(fmt.Sprintf("core.MustFind: no widget with id %q", id))
	}
	t, ok := w.(T)
	if !ok {
		panic(fmt.Sprintf("core.MustFind: widget %q is not the expected type", id))
	}
	return t
}
