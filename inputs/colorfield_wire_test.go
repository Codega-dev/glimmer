package inputs

import (
	"testing"
)

// TestColorField_WireResolvesBuildIds pins the Build/wire split: every
// widget Build() declares must resolve to a live field, or clicks and
// subscriptions attach to nil. A missing FindByID rebind panics, so this
// fails loudly rather than rendering a dead field.
func TestColorField_WireResolvesBuildIds(t *testing.T) {
	f := NewColorField("wire")
	if f.input == nil {
		t.Error("input not resolved from Build")
	}
	if f.swatch == nil {
		t.Error("swatch not resolved from Build")
	}
	if f.hash == nil {
		t.Error("hash not resolved from Build")
	}
}
