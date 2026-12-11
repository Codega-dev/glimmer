package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// clickAt builds a left mouse-down at the centre of the first recorded link
// region (absolute coords: bounds-local + Bounds()), optionally with Ctrl.
func clickFirstLink(e *Editor, ctrl bool) *core.MouseEvent {
	r := e.linkRegions[0].rect
	ev := &core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: e.Bounds().X + r.X + r.W/2, Y: e.Bounds().Y + r.Y + r.H/2},
	}
	if ctrl {
		ev.Modifiers = core.ModCtrl
	}
	return ev
}

// TestClickFollowsLink_ReadOnly: in a view-only editor a plain click on an
// inline link publishes the classified target.
func TestClickFollowsLink_ReadOnly(t *testing.T) {
	e := NewEditorFromSource("e", "see [Docs](https://example.com) please", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
	e.Draw(core.NewOffscreenSurface(320, 120))

	if len(e.linkRegions) == 0 {
		t.Fatal("no link regions recorded after Draw — link run not painted")
	}
	var got core.LinkTarget
	n := 0
	e.SubscribeLinkActivated(func(tg core.LinkTarget) { got = tg; n++ })

	ev := clickFirstLink(e, false)
	e.OnMouseDown(ev)

	if !ev.Handled {
		t.Error("click on link not handled (fell through to caret)")
	}
	if n != 1 || got.Href != "https://example.com" || got.Kind != core.LinkExternal {
		t.Fatalf("LinkActivated fired %d× with %+v, want 1× external https", n, got)
	}
}

// TestClickPlacesCaretWhenEditing: while editing, a plain click on a link does
// NOT navigate (it places the caret); Ctrl+click navigates.
func TestClickPlacesCaretWhenEditing(t *testing.T) {
	e := NewEditorFromSource("e", "see [Docs](https://example.com) please", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
	e.Draw(core.NewOffscreenSurface(320, 120))
	if len(e.linkRegions) == 0 {
		t.Fatal("no link regions recorded after Draw")
	}

	n := 0
	e.SubscribeLinkActivated(func(core.LinkTarget) { n++ })

	plain := clickFirstLink(e, false)
	e.OnMouseDown(plain)
	if n != 0 {
		t.Errorf("plain click while editing navigated (%d), want caret placement only", n)
	}

	ctrl := clickFirstLink(e, true)
	e.OnMouseDown(ctrl)
	if n != 1 {
		t.Errorf("Ctrl+click while editing fired %d×, want 1", n)
	}
	if !ctrl.Handled {
		t.Error("Ctrl+click on link not handled")
	}
}

// TestAnchorClickScrollsNotPublished: an in-document anchor link scrolls to the
// matching heading and is NOT published (the editor resolves it itself).
func TestAnchorClickScrollsNotPublished(t *testing.T) {
	src := "# Section One\n\n# Target Heading\n\njump to [there](#target-heading)\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	// Short viewport so the heading is below the fold and scrolling is observable.
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))
	if len(e.linkRegions) == 0 {
		t.Fatal("no link regions recorded after Draw")
	}

	n := 0
	e.SubscribeLinkActivated(func(core.LinkTarget) { n++ })
	before := e.ScrollOffset()

	ev := clickFirstLink(e, false)
	e.OnMouseDown(ev)

	if n != 0 {
		t.Errorf("anchor link published %d× — anchors must be resolved internally", n)
	}
	if e.ScrollOffset() == before {
		t.Errorf("anchor click did not scroll (offset stayed %d)", before)
	}
}

func TestSlugifyHeading(t *testing.T) {
	cases := map[string]string{
		"Target Heading":    "target-heading",
		"  Hello, World!  ": "hello-world",
		"API v2.0 (beta)":   "api-v20-beta",
		"already-a-slug":    "already-a-slug",
	}
	for in, want := range cases {
		if got := slugifyHeading(in); got != want {
			t.Errorf("slugifyHeading(%q) = %q, want %q", in, got, want)
		}
	}
}
