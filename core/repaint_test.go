package core

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestRepaint_BubblesToParent locks in Repaint's documented "bubble to
// ancestors" contract — used for changes that may affect a parent's
// chrome (Add/Remove child, SetVisible, layout-affecting changes).
func TestRepaint_BubblesToParent(t *testing.T) {
	parent := NewBaseWidget("p")
	parent.clearRepaint()
	child := NewBaseWidget("c")
	child.clearRepaint()
	parent.AddChild(child)
	parent.clearRepaint() // AddChild marks parent — reset for this test
	child.Repaint()
	if !child.NeedsRepaint() {
		t.Errorf("Repaint did not mark self")
	}
	if !parent.NeedsRepaint() {
		t.Errorf("Repaint did not bubble to parent")
	}
}

// TestRepaintSelf_DoesNotBubble guards the optimisation behind the new
// non-bubbling variant: per-frame animation ticks and hover updates use
// RepaintSelf so a leaf change doesn't invalidate every ancestor.
func TestRepaintSelf_DoesNotBubble(t *testing.T) {
	parent := NewBaseWidget("p")
	child := NewBaseWidget("c")
	parent.AddChild(child)
	parent.clearRepaint()
	child.clearRepaint()
	child.RepaintSelf()
	if !child.NeedsRepaint() {
		t.Errorf("RepaintSelf did not mark self")
	}
	if parent.NeedsRepaint() {
		t.Errorf("RepaintSelf bubbled to parent: this defeats the optimisation")
	}
}

// TestResolveStyle_CachesIdenticalInputs confirms the per-widget style
// cache reuses the resolved struct when neither (b.style, themeStyle)
// pointer has changed — the case that fires every frame for a stable
// widget. Returning the same pointer means the merge + clone happened
// only once.
func TestResolveStyle_CachesIdenticalInputs(t *testing.T) {
	w := NewBaseWidget("w")
	red := color.RGBA{R: 0xff, A: 0xff}
	w.SetStyle(&render.Style{TextColor: &red})
	themeStyle := &render.Style{BorderWidth: 2}
	first := w.ResolveStyle(themeStyle)
	second := w.ResolveStyle(themeStyle)
	if first != second {
		t.Errorf("expected cached pointer reuse: first=%p second=%p", first, second)
	}
}

// TestResolveStyle_RebuildsOnSetStyle ensures the cache is invalidated
// when the widget's explicit style is replaced — otherwise stale style
// would keep painting after a style change.
func TestResolveStyle_RebuildsOnSetStyle(t *testing.T) {
	w := NewBaseWidget("w")
	themeStyle := &render.Style{BorderWidth: 1}
	w.SetStyle(&render.Style{BorderRadius: 2})
	first := w.ResolveStyle(themeStyle)
	w.SetStyle(&render.Style{BorderRadius: 8}) // different radius
	second := w.ResolveStyle(themeStyle)
	if first == second {
		t.Errorf("SetStyle did not invalidate the cache: still returning %p", first)
	}
	if second.BorderRadius != 8 {
		t.Errorf("post-SetStyle resolved radius = %d, want 8", second.BorderRadius)
	}
}

// TestResolveStyle_RebuildsOnThemeStylePointerChange covers a theme
// swap: a fresh themeStyle pointer must trigger re-resolution even
// when b.style is unchanged.
func TestResolveStyle_RebuildsOnThemeStylePointerChange(t *testing.T) {
	w := NewBaseWidget("w")
	w.SetStyle(&render.Style{BorderRadius: 4})
	themeA := &render.Style{BorderWidth: 1}
	themeB := &render.Style{BorderWidth: 5}
	first := w.ResolveStyle(themeA)
	second := w.ResolveStyle(themeB)
	if first == second {
		t.Errorf("themeStyle change did not invalidate cache")
	}
	if second.BorderWidth != 5 {
		t.Errorf("post-theme-swap BorderWidth = %d, want 5", second.BorderWidth)
	}
}
