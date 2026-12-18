package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
)

func TestContainerLayoutKindStack(t *testing.T) {
	c := NewContainer("stack")
	c.SetLayoutKind(LayoutStack)
	if _, ok := c.LayoutEngine().(*layout.StackLayout); !ok {
		t.Fatalf("SetLayoutKind(LayoutStack) installed %T, want *layout.StackLayout", c.LayoutEngine())
	}
	if got := c.LayoutKind(); got != LayoutStack {
		t.Fatalf("LayoutKind() = %v, want %v", got, LayoutStack)
	}

	c2 := NewContainer("stack2")
	c2.SetLayout(layout.NewStackLayout())
	if got := c2.LayoutKind(); got != LayoutStack {
		t.Fatalf("LayoutKind() = %v, want %v", got, LayoutStack)
	}
}
