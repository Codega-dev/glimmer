package core

import "testing"

// fakeLeaf is a minimal widget for path tests: an ID plus a parent link.
type fakeLeaf struct {
	*BaseWidget
}

func newFakeLeaf(id string) *fakeLeaf {
	l := &fakeLeaf{BaseWidget: NewBaseWidget(id)}
	l.SetSelf(l)
	return l
}

// fakeStack mimics a StackedWidget's shape for path tests: only the active
// page is exposed via Children, while AllChildren exposes every page, so
// FindByID resolves widgets on inactive pages.
type fakeStack struct {
	*BaseWidget
	pages  []Widget
	active int
}

func newFakeStack(id string) *fakeStack {
	s := &fakeStack{BaseWidget: NewBaseWidget(id)}
	s.SetSelf(s)
	return s
}

func (s *fakeStack) AddPage(w Widget) {
	if w != nil {
		w.SetParent(s)
	}
	s.pages = append(s.pages, w)
}

func (s *fakeStack) Children() []Widget {
	if s.active >= 0 && s.active < len(s.pages) && s.pages[s.active] != nil {
		return []Widget{s.pages[s.active]}
	}
	return nil
}

func (s *fakeStack) AllChildren() []Widget {
	var out []Widget
	for _, p := range s.pages {
		if p != nil {
			out = append(out, p)
		}
	}
	return out
}

// fakeRevealer records RevealChild calls.
type fakeRevealer struct {
	*BaseWidget
	calls []Widget
}

func newFakeRevealer(id string) *fakeRevealer {
	r := &fakeRevealer{BaseWidget: NewBaseWidget(id)}
	r.SetSelf(r)
	return r
}

func (r *fakeRevealer) RevealChild(child Widget) bool {
	r.calls = append(r.calls, child)
	return true
}

func TestPath_Order(t *testing.T) {
	root := newFakeLeaf("root")
	mid := newFakeLeaf("mid")
	leaf := newFakeLeaf("leaf")
	root.AddChild(mid)
	mid.AddChild(leaf)

	got := Path(leaf)
	if len(got) != 3 || got[0] != Widget(root) || got[1] != Widget(mid) || got[2] != Widget(leaf) {
		t.Fatalf("Path(leaf) = %v, want [root mid leaf]", PathIDs(leaf))
	}
	if ids := PathIDs(leaf); len(ids) != 3 || ids[0] != "root" || ids[1] != "mid" || ids[2] != "leaf" {
		t.Errorf("PathIDs(leaf) = %v, want [root mid leaf]", ids)
	}
	// A root's path is itself alone.
	if got := Path(root); len(got) != 1 || got[0] != Widget(root) {
		t.Errorf("Path(root) has %d entries, want 1", len(got))
	}
	if Path(nil) != nil || PathIDs(nil) != nil {
		t.Error("Path/PathIDs(nil) should be nil")
	}
}

func TestPageOf_Nearest(t *testing.T) {
	root := newFakeLeaf("root")
	mid := newFakeLeaf("page-mid")
	leaf := newFakeLeaf("leaf")
	root.AddChild(mid)
	mid.AddChild(leaf)

	isPage := func(w Widget) bool { return w.ID() == "page-mid" || w.ID() == "root" }
	if got := PageOf(leaf, isPage); got != Widget(mid) {
		t.Errorf("PageOf(leaf) = %v, want the nearer page-mid", got.ID())
	}
	if got := PageOf(mid, isPage); got != Widget(mid) {
		t.Errorf("PageOf(page-mid) should return itself, got %v", got.ID())
	}
	if got := PageOf(leaf, func(Widget) bool { return false }); got != nil {
		t.Errorf("PageOf with no match = %v, want nil", got.ID())
	}
	if PageOf(nil, isPage) != nil {
		t.Error("PageOf(nil) should be nil")
	}
}

func TestPath_InactivePage(t *testing.T) {
	// A TabView-like shape: the stack exposes only the active page via
	// Children, but the inactive page keeps its parent link.
	root := newFakeLeaf("root")
	stack := newFakeStack("stack")
	page0 := newFakeLeaf("page0")
	page1 := newFakeLeaf("page1")
	target := newFakeLeaf("target")
	root.AddChild(stack)
	stack.AddPage(page0)
	stack.AddPage(page1)
	page1.AddChild(target)
	stack.active = 0 // target sits on the inactive page

	// FindByID still resolves the inactive widget through AllChildren.
	if got := FindByID(root, "target"); got != Widget(target) {
		t.Fatalf("FindByID missed the widget on the inactive page (got %v)", got)
	}
	// And its path runs through the stack, so a reveal walk can select it.
	want := []string{"root", "stack", "page1", "target"}
	ids := PathIDs(target)
	if len(ids) != len(want) {
		t.Fatalf("PathIDs(target) = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("PathIDs(target) = %v, want %v", ids, want)
		}
	}
}

func TestRevealer_WalkOrder(t *testing.T) {
	// The nav.Reveal contract: walk Path from the top, calling each
	// Revealer ancestor with the next widget on the path.
	top := newFakeRevealer("top")
	inner := newFakeRevealer("inner")
	leaf := newFakeLeaf("leaf")
	top.AddChild(inner)
	inner.AddChild(leaf)

	path := Path(leaf)
	for i := 0; i < len(path)-1; i++ {
		if rv, ok := path[i].(Revealer); ok {
			rv.RevealChild(path[i+1])
		}
	}
	if len(top.calls) != 1 || top.calls[0] != Widget(inner) {
		t.Errorf("top saw %v, want [inner]", top.calls)
	}
	if len(inner.calls) != 1 || inner.calls[0] != Widget(leaf) {
		t.Errorf("inner saw %v, want [leaf]", inner.calls)
	}
}
