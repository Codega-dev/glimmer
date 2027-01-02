package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// Measure reports the declared stack's natural size.
//
// **invariant:** natural height is content height — composer plus transcript
// rows plus any visible accessory and the gaps between them — clamped to the
// constraint, never the offered maximum. Claiming MaxH (as an earlier version
// did) manufactures overflow in any scrollable parent that lays children out
// at full content height — a dialog body measured 1956px of room and the chat
// claimed it all, pushing its siblings out of view (before layouts kept
// non-stretch children at their natural size, the shrink pass took the
// deficit out of every sibling instead: a title label went 18px → 9px). The
// Min.H floor still guarantees a legible collapsed chat.
func (c *Chat) Measure(cons render.Constraints) render.Size {
	c.syncAccessorySlot()
	sz := c.BaseWidget.Measure(cons)
	// Width is the offer: the transcript used to claim it and the Chat is a
	// fill-width widget, so a short composer must not narrow it. Only height
	// is content-sized.
	if cons.MaxW > 0 {
		sz.W = c.ClampToHints(render.Size{W: cons.MaxW, H: sz.H}, cons).W
	}
	return sz
}

// Layout places the declared stack (Build) after fixing the two size caps
// that are behaviour rather than structure: the composer grows with its
// multiline input (capped by ChatInputMaxRows) but never past half the
// widget, so the transcript stays visible; the drawer (the accessory
// wrapper) takes its measured height but never more than half the space
// above the composer, so the transcript stays readable however tall the
// host's widget grows. Both, and the dock that holds them with no gap
// between, are handed to the stacks as pinned heights for this pass only —
// the stacks still do all the placing, and a long transcript, which would
// otherwise be shrunk against them, gives up its own height instead.
//
// The dropdowns (.composer.options) are the bar's one shrinkable child: Build
// declares them StretchH 1, and this pass caps their Max.W at their natural
// width, so a wide bar leaves them at their content width (the spacer takes
// the spare room and pushes Compact and Send to the end) while a narrow bar
// takes its shortfall out of them alone, down to the floor their StretchH
// ComboBoxes publish. The buttons keep their natural width either way.
func (c *Chat) Layout(r render.Rect) {
	c.syncAccessorySlot()
	optPin := pinMaxWidth(c.optBar, c.optBar.Measure(render.Constraints{}).W)
	defer optPin.release()
	gap := c.stackGap()
	pad := c.composerBox.EffectivePadding()
	c.strip.fitChips(r.W - pad.Left - pad.Right)
	compH := min(c.composerBox.Measure(render.Constraints{MaxW: r.W, MaxH: r.H / 2}).H, r.H)
	dockH := compH
	pins := []*pinnedHeight{pinHeight(c.composerBox, compH)}
	if c.accessorySlot.IsVisible() {
		limit := max(0, r.H-compH-gap) / 2
		accH := min(c.accessorySlot.Measure(render.Constraints{MaxW: r.W, MaxH: limit}).H, limit)
		// The wrapper has no vertical padding, so the panel inside it is
		// held to the same height.
		pins = append(pins, pinHeight(c.accessorySlot, accH), pinHeight(c.accessoryPanel, accH))
		dockH += accH
	}
	pins = append(pins, pinHeight(c.dock, dockH))
	c.BaseWidget.Layout(r)
	for _, p := range pins {
		p.release()
	}
	c.layoutDataError()
}

// stackGap is the declared gap of the Chat's stack.
func (c *Chat) stackGap() int {
	if vl, ok := c.LayoutEngine().(*layout.VerticalLayout); ok {
		return vl.Spacing
	}
	return 0
}

// pinnedHeight remembers a widget's height hints while Layout holds it at an
// exact height.
type pinnedHeight struct {
	w        core.Widget
	min, max int
	// ct and its saved content-floor state: a Container publishes a derived
	// minimum from every Measure, and one taken while pinned would otherwise
	// become the authored floor and stop the composer shrinking back.
	ct                        *Container
	authoredMin, publishedMin render.Size
}

// pinHeight holds w to exactly h (zero leaves it unpinned) until release.
func pinHeight(w core.Widget, h int) *pinnedHeight {
	hints := &w.Base().Hints
	p := &pinnedHeight{w: w, min: hints.Min.H, max: hints.Max.H}
	if ct, ok := w.(*Container); ok {
		p.ct, p.authoredMin, p.publishedMin = ct, ct.authoredMin, ct.publishedMin
	}
	if h > 0 {
		hints.Min.H, hints.Max.H = h, h
	}
	return p
}

func (p *pinnedHeight) release() {
	hints := &p.w.Base().Hints
	hints.Min.H, hints.Max.H = p.min, p.max
	if p.ct != nil {
		p.ct.authoredMin, p.ct.publishedMin = p.authoredMin, p.publishedMin
	}
}

// pinnedMaxWidth remembers a widget's Max.W while Layout caps it.
type pinnedMaxWidth struct {
	w   core.Widget
	max int
}

// pinMaxWidth caps w's Max.W at wd (zero, or an authored Max.W already
// narrower, leaves it as it is) until release.
func pinMaxWidth(w core.Widget, wd int) *pinnedMaxWidth {
	hints := &w.Base().Hints
	p := &pinnedMaxWidth{w: w, max: hints.Max.W}
	if wd > 0 && (hints.Max.W == 0 || wd < hints.Max.W) {
		hints.Max.W = wd
	}
	return p
}

func (p *pinnedMaxWidth) release() { p.w.Base().Hints.Max.W = p.max }
