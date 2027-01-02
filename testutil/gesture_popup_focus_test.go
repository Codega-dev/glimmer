package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// newPopupGestureDispatcher is newGestureDispatcher plus the real popup
// layer, so popups opened by the script live on the same layer the
// application attaches.
func newPopupGestureDispatcher(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	d, si := newGestureDispatcher(t)
	d.AttachPopupLayer(popup.NewLayer())
	return d, si
}

// chainContains reports whether w or any ancestor of w is target.
func chainContains(w, target core.Widget) bool {
	for x := w; x != nil; x = x.Parent() {
		if x == target {
			return true
		}
	}
	return false
}

// coverPopup is a bare registered popup that covers a point, used to make a
// second popup cover the first popup's centre.
type coverPopup struct {
	*core.BaseWidget
}

func (c *coverPopup) OnDismiss()          {}
func (c *coverPopup) Draw(canvas.Surface) {}

// TestGesture_ComboInPopoverKeepsFocusWhenListCoversCentre: a ComboBox in
// autocomplete mode inside a tall Popover opens its list over the Popover's
// centre point. The Popover is still open, so a click on the trigger and the
// typing after it must keep focus inside the ComboBox. Judging the Popover by
// a hit test at its centre reads the covering list as "closed" and drops the
// focus one frame after the click.
func TestGesture_ComboInPopoverKeepsFocusWhenListCoversCentre(t *testing.T) {
	const w, h = 400, 400
	host := inputs.NewContainer("combo-pop-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	anchor := inputs.NewButton("combo-pop-anchor", "Open")
	host.AddChild(anchor)
	host.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

	combo := inputs.NewComboBox("combo-in-pop", []string{
		"Apple", "Apricot", "Banana", "Avocado", "Cherry",
		"Grape", "Kiwi", "Lemon", "Mango", "Peach",
	})
	combo.SetComboVariant(inputs.ComboAutocomplete)
	inner := inputs.NewContainer("combo-pop-inner")
	inner.SetVariant(theme.ContainerPlain)
	inner.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	inner.AddChild(combo)
	inner.AddChild(NewFakeLeaf("combo-pop-filler", 200, 320))

	pop := inputs.NewPopover("outer-pop", anchor, inner)
	d, si := newPopupGestureDispatcher(t)
	pop.Show()
	pop.Layout(render.Rect{})
	cx, cy := centre(combo)
	// The open list must cover the Popover's centre for this test to exercise
	// the covered-centre case; checked after the click below.

	var focusAtWait core.Widget
	observe := func(f Frame) {
		if f.Index == 5 { // third wait frame after the click
			focusAtWait = d.Focused()
		}
	}
	steps := clickAt(cx, cy)
	steps = append(steps,
		Step{Kind: GestureWait, Frames: 3},
		Step{Kind: GestureType, Text: "ap"},
		Step{Kind: GestureWait, Frames: 1},
	)
	for _, p := range RunGesture(t, host, w, h, Gesture{Steps: steps}, observe, d, si) {
		t.Error(p)
	}

	// The dropdown is the newest registered popup; its bounds must cover the
	// outer Popover's centre, or the test did not build the covered-centre
	// layout it claims.
	ws := popup.Widgets()
	if len(ws) < 2 {
		t.Fatalf("want the outer Popover and the dropdown registered, got %d popups", len(ws))
	}
	centrePt := render.Point{X: pop.Bounds().X + pop.Bounds().W/2, Y: pop.Bounds().Y + pop.Bounds().H/2}
	if !ws[len(ws)-1].Bounds().ContainsPoint(centrePt) {
		t.Fatalf("dropdown bounds %v do not cover the Popover centre %v; layout does not exercise the covered-centre case", ws[len(ws)-1].Bounds(), centrePt)
	}
	if focusAtWait == nil || !chainContains(focusAtWait, combo) {
		t.Fatalf("three frames after the click focus = %v, want a widget inside the ComboBox", focusAtWait)
	}
	if got := combo.Trigger().Text(); got != "ap" {
		t.Fatalf("ComboBox typed text = %q, want %q", got, "ap")
	}
}

// TestGesture_RichTooltipActionKeepsFocus: a rich tooltip's action button
// takes focus on press and must still hold it three frames later. The button
// lives on the popup layer, detached from the page tree, so the stale-target
// sweep must judge it by the card's registration, not by a hit test at the
// card's centre — here a second popup covers that centre.
func TestGesture_RichTooltipActionKeepsFocus(t *testing.T) {
	const w, h = 400, 300
	host := inputs.NewContainer("rich-tip-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	anchor := inputs.NewButton("rich-tip-anchor", "Anchor")
	host.AddChild(anchor)
	host.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

	action := inputs.NewButton("rich-tip-action", "Learn more")
	tt := inputs.AttachRichToolTip(anchor, "Rich title", "Supporting paragraph that explains the thing.", action)

	d, si := newPopupGestureDispatcher(t)
	tt.Open()
	// Position the card once (its Draw lays out the action row), as the
	// app's per-frame popup draw does.
	drawPopups := func() {
		surf := canvas.NewCPUSurface(w, h)
		d.DrawOverlays(surf)
	}
	drawPopups()
	if action.Bounds().W <= 0 || action.Bounds().H <= 0 {
		t.Fatalf("action button has no bounds after the card draw: %v", action.Bounds())
	}
	ax, ay := centre(action)
	// A second registered popup covering the card's centre and the action
	// row's centre: judging the card (or the row, whose chain the action
	// hangs from) by a hit test at either centre would read it as closed,
	// so the press must be judged by registration instead.
	card := popup.Widgets()[0]
	row := action.Parent()
	cardCentre := render.Point{X: card.Bounds().X + card.Bounds().W/2, Y: card.Bounds().Y + card.Bounds().H/2}
	rowCentre := render.Point{X: row.Bounds().X + row.Bounds().W/2, Y: row.Bounds().Y + row.Bounds().H/2}
	cover := &coverPopup{BaseWidget: core.NewBaseWidget("rich-tip-cover")}
	cover.SetBounds(render.Rect{
		X: min(cardCentre.X, rowCentre.X) - 20, Y: min(cardCentre.Y, rowCentre.Y) - 20,
		W: max(cardCentre.X, rowCentre.X) - min(cardCentre.X, rowCentre.X) + 40,
		H: max(cardCentre.Y, rowCentre.Y) - min(cardCentre.Y, rowCentre.Y) + 40,
	})
	popup.ShowPopup(cover)
	t.Cleanup(func() { popup.DismissPopup(cover) })

	steps := clickAt(ax, ay)
	steps = append(steps, Step{Kind: GestureWait, Frames: 3})
	for _, p := range RunGesture(t, host, w, h, Gesture{Steps: steps}, func(Frame) { drawPopups() }, d, si) {
		t.Error(p)
	}
	if got := d.Focused(); got != core.Widget(action) {
		t.Fatalf("three frames after the press focus = %v, want the action button", got)
	}
}
