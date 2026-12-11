package inputs

import (
	"testing"
)

// TestSwatchPickerRegistersSelf: NewSwatchPicker's SetSelf(s) makes a child's
// Parent() the *SwatchPicker, not its *core.BaseWidget.
func TestSwatchPickerRegistersSelf(t *testing.T) {
	p := NewSwatchPicker("p")
	if len(p.Children()) == 0 {
		t.Fatal("picker has no children")
	}
	ch := p.Children()[0]
	if _, ok := ch.Parent().(*SwatchPicker); !ok {
		t.Fatalf("child.Parent() = %T, want *SwatchPicker", ch.Parent())
	}
}
