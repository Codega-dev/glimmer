package testutil

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

type scrollingBox struct{ *FakeContainer }

func (scrollingBox) ScrollsX() bool { return true }
func (scrollingBox) ScrollsY() bool { return true }

func laid(parent interface{ SetBounds(render.Rect) }, child *FakeLeaf, pr, cr render.Rect) {
	parent.SetBounds(pr)
	child.Layout(cr)
}

func TestClippedContentReportsOverflow(t *testing.T) {
	leaf := NewFakeLeaf("kid", 50, 50)
	p := NewFakeContainer("col", leaf)
	laid(p, leaf, render.Rect{W: 100, H: 100}, render.Rect{W: 100, H: 101})
	got := ClippedContent(p)
	if len(got) != 1 || !strings.Contains(got[0], "col > kid y by 1 px") {
		t.Fatalf("want a 1px y finding, got %v", got)
	}
	leaf.Layout(render.Rect{X: 0, W: 120, H: 50})
	if got := ClippedContent(p); len(got) != 1 || !strings.Contains(got[0], "x by 20") {
		t.Fatalf("want an x finding, got %v", got)
	}
}

func TestClippedContentSkipsScrollingAxis(t *testing.T) {
	leaf := NewFakeLeaf("kid", 50, 50)
	p := scrollingBox{NewFakeContainer("col", leaf)}
	laid(p, leaf, render.Rect{W: 100, H: 100}, render.Rect{W: 100, H: 300})
	if got := ClippedContent(p); len(got) != 0 {
		t.Fatalf("scrolling parent reported: %v", got)
	}
}

func TestClippedContentSkipsInvisibleChildren(t *testing.T) {
	leaf := NewFakeLeaf("kid", 50, 50)
	p := NewFakeContainer("col", leaf)
	laid(p, leaf, render.Rect{W: 100, H: 100}, render.Rect{W: 100, H: 300})
	leaf.SetVisible(false)
	if got := ClippedContent(p); len(got) != 0 {
		t.Fatalf("invisible child reported: %v", got)
	}
}
