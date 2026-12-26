package scenes_test

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
	_ "github.com/ricochet2200/glimmer/scenes/all"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestNamesAreUnique enforces the registry's key invariant. A duplicate name is
// not cosmetic: the shot harness writes one PNG per name, so the later scene
// silently overwrites the earlier one's image and that variant is never
// reviewed by anyone — and Lookup, which the designer's bug preview uses to
// build "the widget this finding is about", can only ever return one of them.
// Two such collisions were live when the registry was introduced, each hiding
// a scene that had been rendered and discarded for months.
func TestNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenes.All() {
		if seen[s.Name] {
			t.Errorf("duplicate scene name %q — one of the two is rendered and thrown away", s.Name)
		}
		seen[s.Name] = true
	}
}

// TestScenesAreConstructible catches a scene whose factory panics or returns
// nothing. The shot harness would fail loudly on its next run, but the bug
// preview embeds these in a live GUI, where a nil widget is a blank panel that
// reads as a broken preview rather than a broken scene.
func TestScenesAreConstructible(t *testing.T) {
	all := scenes.All()
	if len(all) == 0 {
		t.Fatal("no scenes registered")
	}
	for _, s := range all {
		if s.Make == nil {
			t.Errorf("%s: nil factory", s.Name)
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: factory panicked: %v", s.Name, r)
				}
			}()
			if w := s.Make(); w == nil {
				t.Errorf("%s: factory returned nil", s.Name)
			}
		}()
	}
}

// TestLookupFindsAKnownScene pins the contract the bug preview depends on:
// a shot name recorded on a finding resolves back to the configured widget.
func TestLookupFindsAKnownScene(t *testing.T) {
	if _, ok := scenes.Lookup("button-filled"); !ok {
		t.Error(`scenes.Lookup("button-filled") failed — the audit records this shot name on findings`)
	}
	if _, ok := scenes.Lookup("no-such-scene"); ok {
		t.Error("Lookup invented a scene for an unknown name")
	}
}

// findAccordion walks w depth-first and returns the first accordion.
func findAccordion(w core.Widget) *inputs.Accordion {
	if a, ok := w.(*inputs.Accordion); ok {
		return a
	}
	for _, ch := range w.Children() {
		if a := findAccordion(ch); a != nil {
			return a
		}
	}
	return nil
}

// TestChatThinkingCollapsedFoldsTheReasoning requires the collapsed scene to
// hold a collapsed accordion and to render different bytes from the expanded
// transcript.
func TestChatThinkingCollapsedFoldsTheReasoning(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	collapsed, ok := scenes.Lookup("chat-thinking-collapsed")
	if !ok {
		t.Fatal("Lookup(chat-thinking-collapsed) failed")
	}
	transcript, ok := scenes.Lookup("chat-transcript")
	if !ok {
		t.Fatal("Lookup(chat-transcript) failed")
	}
	acc := findAccordion(collapsed.Make())
	if acc == nil {
		t.Fatal("chat-thinking-collapsed holds no accordion")
	}
	if acc.Expanded {
		t.Error("chat-thinking-collapsed accordion is expanded, want collapsed")
	}
	a := scenes.Render(collapsed)
	b := scenes.Render(transcript)
	if bytes.Equal(a.Pix, b.Pix) {
		t.Error("chat-thinking-collapsed renders byte-identical to chat-transcript")
	}
}

// TestDrawerPermanentHasContent requires the drawer scene to carry children
// and to render differently from a bare open drawer of the same size.
func TestDrawerPermanentHasContent(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	s, ok := scenes.Lookup("drawer-permanent")
	if !ok {
		t.Fatal("Lookup(drawer-permanent) failed")
	}
	if n := len(s.Make().Children()); n == 0 {
		t.Fatal("drawer-permanent has no children, want navigation content")
	}
	bare := scenes.Scene{Name: "bare", W: s.W, H: s.H, Make: func() core.Widget {
		d := inputs.NewDrawer("bare")
		d.SetVariant(inputs.DrawerPermanent)
		d.Open = true
		d.Size = 200
		return d
	}}
	a := scenes.Render(s)
	b := scenes.Render(bare)
	if bytes.Equal(a.Pix, b.Pix) {
		t.Error("drawer-permanent renders byte-identical to a bare open drawer")
	}
}

// TestDrawerPermanentHeadingAlignsWithRows requires the drawer scene's
// heading text to start at the same x as the first row's label text.
func TestDrawerPermanentHeadingAlignsWithRows(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	s, ok := scenes.Lookup("drawer-permanent")
	if !ok {
		t.Fatal("Lookup(drawer-permanent) failed")
	}
	root := scenes.Place(s)

	var heading *inputs.Label
	var firstRow *inputs.Button
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		switch v := w.(type) {
		case *inputs.Label:
			if v.ID() == "d.heading" {
				heading = v
			}
		case *inputs.Button:
			if firstRow == nil && v.ID() == "d.inbox" {
				firstRow = v
			}
		}
		for _, c := range w.Children() {
			walk(c)
		}
	}
	walk(root)
	if heading == nil {
		t.Fatal("drawer-permanent has no heading label")
	}
	if firstRow == nil {
		t.Fatal("drawer-permanent has no first row button")
	}
	if heading.TextRect().X != firstRow.TextRect().X {
		t.Errorf("heading text starts at x=%d, first row text at x=%d; want equal",
			heading.TextRect().X, firstRow.TextRect().X)
	}
}

// TestBackdropShowsAnUnderlay requires the backdrop render to show content
// through the scrim: at least three distinct colours inside the middle
// third, where a flat scrim would give one.
func TestBackdropShowsAnUnderlay(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	s, ok := scenes.Lookup("backdrop")
	if !ok {
		t.Fatal("Lookup(backdrop) failed")
	}
	img := scenes.Render(s)
	b := img.Bounds()
	top, bottom := b.Min.Y+b.Dy()/3, b.Min.Y+2*b.Dy()/3
	seen := map[color.RGBA]struct{}{}
	for y := top; y < bottom; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			seen[img.RGBAAt(x, y)] = struct{}{}
		}
	}
	if len(seen) < 3 {
		t.Errorf("backdrop middle third has %d distinct colours, want at least 3", len(seen))
	}
}
