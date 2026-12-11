package core

import (
	"testing"
)

// outerWidget embeds *BaseWidget and is the type we want a child's
// Parent() to return. Before SetSelf existed, AddChild called
// w.SetParent(b) where b was the embedded *BaseWidget — so type
// assertions to *outerWidget on a child's parent chain silently
// failed. SetSelf makes the constructor-side fix explicit and
// testable.
type outerWidget struct {
	*BaseWidget
	tag string
}

func newOuterWidget(id, tag string) *outerWidget {
	w := &outerWidget{BaseWidget: NewBaseWidget(id), tag: tag}
	w.SetSelf(w)
	return w
}

// TestBaseWidget_SetSelf_PointsChildrenAtOuter is the regression
// guard for the outer-self bug: an embedded BaseWidget's AddChild
// used to install itself (the inner *BaseWidget) as the child's
// parent. Container widgets that wanted descendants to see the
// outer concrete type — to dispatch CursorTransformer, DropTarget,
// ScreenSpaceTransformer, ... lookups on the parent chain — had to
// override AddChild to repair the SetParent call. SetSelf is the
// framework's centralised fix; every constructor that needs it
// calls SetSelf(self) once, and inherited AddChild does the rest.
func TestBaseWidget_SetSelf_PointsChildrenAtOuter(t *testing.T) {
	parent := newOuterWidget("p", "outer")
	child := NewBaseWidget("c")

	parent.AddChild(child)

	got, ok := child.Parent().(*outerWidget)
	if !ok {
		t.Fatalf("child.Parent() = %T, want *outerWidget — SetSelf must make inherited AddChild install the outer type", child.Parent())
	}
	if got.tag != "outer" {
		t.Errorf("child.Parent().tag = %q, want %q", got.tag, "outer")
	}
}

// TestBaseWidget_NoSetSelf_FallsBackToBaseWidget pins the historical
// behaviour for widgets that don't call SetSelf — the child's parent
// is the embedded *BaseWidget. This keeps the change non-breaking
// for the dozens of widgets that don't need outer-type access.
func TestBaseWidget_NoSetSelf_FallsBackToBaseWidget(t *testing.T) {
	parent := NewBaseWidget("p")
	child := NewBaseWidget("c")

	parent.AddChild(child)

	if got := child.Parent(); got != Widget(parent) {
		t.Errorf("child.Parent() = %p, want %p (the BaseWidget itself)", got, parent)
	}
}

// TestBaseWidget_SetSelf_InsertChildAndSetChildren confirms the
// other child-mutation entry points honour the registered self too —
// not just AddChild. Drag-and-drop uses InsertChild; programmatic
// rebuilds use SetChildren; both must respect the outer type.
func TestBaseWidget_SetSelf_InsertChildAndSetChildren(t *testing.T) {
	parent := newOuterWidget("p", "outer")
	c1 := NewBaseWidget("c1")
	c2 := NewBaseWidget("c2")

	parent.InsertChild(c1, 0)
	if _, ok := c1.Parent().(*outerWidget); !ok {
		t.Errorf("InsertChild: c1.Parent() = %T, want *outerWidget", c1.Parent())
	}

	parent.SetChildren([]Widget{c2})
	if _, ok := c2.Parent().(*outerWidget); !ok {
		t.Errorf("SetChildren: c2.Parent() = %T, want *outerWidget", c2.Parent())
	}
}
