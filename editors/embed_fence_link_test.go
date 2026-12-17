package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// fenceLinkEditor parses a document with a fence embed at the top and a
// heading far below the fold, laid out in a short viewport.
func fenceLinkEditor(t *testing.T, editable bool) (*Editor, *fenceStub) {
	t.Helper()
	rec := registerFence(t, "fence-link")
	src := "```fence-link\nbody\n```\n\nfiller one\n\nfiller two\n\nfiller three\n\nfiller four\n\nfiller five\n\n# Target Heading\n\nafter\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.SetEditable(editable)
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
	e.Draw(core.NewOffscreenSurface(320, 80))
	if len(rec.built) == 0 {
		t.Fatal("fence embed was not built")
	}
	return e, rec.built[0]
}

// TestFenceHost_FollowLinkAnchorScrolls: a same-page #anchor from an embed
// scrolls the editor, read-only and editable, and does not reach subscribers.
func TestFenceHost_FollowLinkAnchorScrolls(t *testing.T) {
	for _, editable := range []bool{false, true} {
		e, stub := fenceLinkEditor(t, editable)
		n := 0
		e.SubscribeLinkActivated(func(core.LinkTarget) { n++ })
		before := e.ScrollOffset()
		stub.host.FollowLink("#target-heading")
		e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
		e.Draw(core.NewOffscreenSurface(320, 80))
		if after := e.ScrollOffset(); after <= before {
			t.Errorf("editable=%v: scroll offset %d -> %d, want increase", editable, before, after)
		}
		if n != 0 {
			t.Errorf("editable=%v: anchor reached subscribers %d times, want 0", editable, n)
		}
	}
}

// TestFenceHost_FollowLinkPublishes: an external target reaches the host's
// link handler, classified as a clicked text link would be.
func TestFenceHost_FollowLinkPublishes(t *testing.T) {
	for _, editable := range []bool{false, true} {
		e, stub := fenceLinkEditor(t, editable)
		var got core.LinkTarget
		n := 0
		e.SubscribeLinkActivated(func(tg core.LinkTarget) { got = tg; n++ })
		stub.host.FollowLink("https://example.com")
		if n != 1 || got.Href != "https://example.com" || got.Kind != core.LinkExternal {
			t.Errorf("editable=%v: got %d x %+v, want 1 x external https", editable, n, got)
		}
	}
}

// TestFenceHost_FollowLinkUnwiredIsSafe: an unwired host and a nil host
// drop the call without panicking.
func TestFenceHost_FollowLinkUnwiredIsSafe(t *testing.T) {
	(&fenceHost{}).FollowLink("#x")
	var h *fenceHost
	h.FollowLink("#x")
	var iface FenceEmbedHost = h
	iface.FollowLink("https://example.com")
}
