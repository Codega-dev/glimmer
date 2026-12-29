package editors

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/nav"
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

// onePageHost is a nav.PageHost double holding a single page.
type onePageHost struct{ page core.Widget }

func (h onePageHost) PageCount() int                        { return 1 }
func (h onePageHost) PageAt(int) core.Widget                { return h.page }
func (h onePageHost) Active() int                           { return 0 }
func (h onePageHost) Select(int)                            {}
func (h onePageHost) SubscribePageChanged(func(int)) func() { return func() {} }

// TestEditorAppLinkPublishesAndOpens: an app URL ("#/…") in a document is
// published once as LinkApp and opened through nav.Open, reaching the app's
// route — it is not treated as a heading anchor and never scrolls.
func TestEditorAppLinkPublishesAndOpens(t *testing.T) {
	r := nav.New(onePageHost{page: core.NewBaseWidget("home")})
	var rests [][]string
	r.HandleRoute("tickets", func(rest []string) error {
		rests = append(rests, rest)
		return nil
	})
	nav.SetDefault(r)
	defer nav.SetDefault(nil)

	src := "# Section One\n\n# Tickets\n\nsee [t](#/tickets/t-1)\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))
	if len(e.linkRegions) == 0 {
		t.Fatal("no link regions recorded after Draw")
	}

	var got []core.LinkTarget
	e.SubscribeLinkActivated(func(tg core.LinkTarget) { got = append(got, tg) })
	before := e.ScrollOffset()

	ev := clickFirstLink(e, false)
	e.OnMouseDown(ev)

	if len(got) != 1 || got[0].Kind != core.LinkApp || got[0].Href != "#/tickets/t-1" {
		t.Fatalf("published %+v, want exactly one LinkApp #/tickets/t-1", got)
	}
	if len(rests) != 1 || !reflect.DeepEqual(rests[0], []string{"t-1"}) {
		t.Fatalf("route received %q, want one call with [t-1]", rests)
	}
	if after := e.ScrollOffset(); after != before {
		t.Errorf("app link scrolled %d → %d, want no scroll", before, after)
	}
}

// TestScrollToAnchorBeforeLayout: the host path "load other-page.md and go
// to its section" — a scroll requested after Reload and before any Layout
// (the layout cache is still empty) is remembered and applied by the next
// Layout, once.
func TestScrollToAnchorBeforeLayout(t *testing.T) {
	src := "# Intro\n\nlead paragraph\n\nfiller one\n\nfiller two\n\nfiller three\n\nfiller four\n\n# Target Heading\n\nafter the heading\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.Reload(src)
	if !e.ScrollToAnchor("target-heading") {
		t.Fatal("ScrollToAnchor before layout reported no match")
	}
	// Short viewport so the heading is below the fold and scrolling is observable.
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))
	if off := e.ScrollOffset(); off <= 0 {
		t.Errorf("scroll offset after deferred anchor = %d, want > 0", off)
	}
}

// TestScrollToAnchorUnknown: an unknown fragment and an empty fragment both
// report false and leave the scroll offset unchanged.
func TestScrollToAnchorUnknown(t *testing.T) {
	src := "# Section One\n\nbody text\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
	e.Draw(core.NewOffscreenSurface(320, 200))
	before := e.ScrollOffset()

	for _, frag := range []string{"no-such-heading", "", "#", "  #  "} {
		if e.ScrollToAnchor(frag) {
			t.Errorf("ScrollToAnchor(%q) reported a match, want false", frag)
		}
	}
	if after := e.ScrollOffset(); after != before {
		t.Errorf("scroll offset moved %d → %d on unmatched fragments", before, after)
	}
}

// TestScrollToAnchorDroppedByReload: a request remembered before layout
// belonged to the old document — a second Reload whose document has no such
// heading leaves it unapplied.
func TestScrollToAnchorDroppedByReload(t *testing.T) {
	withTarget := "# Target Heading\n\nfiller one\n\nfiller two\n\nfiller three\n"
	without := "# Other Heading\n\nfiller one\n\nfiller two\n\nfiller three\n"
	e := NewEditorFromSource("e", withTarget, MarkdownFlavor{})
	defer e.Close()
	e.Reload(withTarget)
	if !e.ScrollToAnchor("target-heading") {
		t.Fatal("setup: pre-layout request did not match the old document")
	}
	e.Reload(without)
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))
	if off := e.ScrollOffset(); off != 0 {
		t.Errorf("dropped anchor applied after the second Reload: offset = %d, want 0", off)
	}
}

// TestDuplicateHeadingAnchors: repeated heading text is numbered in
// document order — the first "Notes" keeps the slug, the second gains -1 —
// and each number reaches its own heading.
func TestDuplicateHeadingAnchors(t *testing.T) {
	src := "# Intro\n\nlead paragraph\n\nfiller one\n\nfiller two\n\n# Notes\n\nfirst notes body\n\nfiller three\n\nfiller four\n\n# Notes\n\nsecond notes body\n\nfiller five\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))

	if !e.ScrollToAnchor("notes") {
		t.Fatal("first 'Notes' heading not found by slug 'notes'")
	}
	first := e.ScrollOffset()
	if !e.ScrollToAnchor("notes-1") {
		t.Fatal("second 'Notes' heading not found by slug 'notes-1'")
	}
	second := e.ScrollOffset()
	if second <= first {
		t.Errorf("duplicate headings landed at the same place: first=%d second=%d, want second > first", first, second)
	}
}

// TestNestedHeadingAnchor: a heading inside a block quote is found — the
// search walks the whole document tree, not only the top-level blocks.
func TestNestedHeadingAnchor(t *testing.T) {
	src := "# Intro\n\nlead paragraph\n\nfiller one\n\n> # Quoted Heading\n>\n> quoted body text\n\nfiller two\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))

	if !e.ScrollToAnchor("quoted-heading") {
		t.Fatal("heading inside a block quote not found by ScrollToAnchor")
	}
	if off := e.ScrollOffset(); off <= 0 {
		t.Errorf("scroll offset = %d, want > 0 (the quoted heading sits below the fold)", off)
	}
}

func TestHeadings(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("# Tide _tables_\n\n> ## `mooring_line` & more\n\n- ### Über uns\n\n## Tide tables\n\n## 🤝\n\n## ![Anchor](icon:anchor) Mooring\n")
	want := []Heading{
		{Level: 1, Text: "Tide tables", Anchor: "tide-tables"},
		{Level: 2, Text: "mooring_line & more", Anchor: "mooring_line--more"},
		{Level: 3, Text: "Über uns", Anchor: "über-uns"},
		{Level: 2, Text: "Tide tables", Anchor: "tide-tables-1"},
		{Level: 2, Text: "🤝"},
		{Level: 2, Text: "Mooring", Anchor: "mooring"},
	}
	got := Headings(doc)
	if len(got) != len(want) {
		t.Fatalf("%d headings, want %d: %+v", len(got), len(want), got)
	}
	for i, h := range got {
		if h.Node == nil {
			t.Errorf("heading %d has no node", i)
		}
		if h.Node = nil; h != want[i] {
			t.Errorf("heading %d = %+v, want %+v", i, h, want[i])
		}
	}
}
