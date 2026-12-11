package dialogs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/theme"
)

// opticalFakeAction is a dialog action with an invisible container: it reports
// a label inset through OpticalPad, standing in for a Text-variant
// inputs.Button (which dialogs must not import) in the trailing-action
// geometry tests.
type opticalFakeAction struct {
	*fakeContent
	pad int
}

func (o *opticalFakeAction) OpticalPad() int { return o.pad }

func TestDialogInsetIsXLOnEverySide(t *testing.T) {
	// Titled dialog: the title line, the content sides, the trailing action
	// and the space below the actions all sit 24px (InsetUnitXL) from the card
	// edge; the content-to-action and inter-action gaps stay 8px
	// (GapUnitDefault).
	d := NewDialog("d")
	d.Title = "Title"
	d.SetContent(newFakeContent("body", 200, 100))
	a1 := newFakeContent("a1", 80, dlgBtnH())
	a2 := newFakeContent("a2", 80, dlgBtnH())
	d.AddAction(a1)
	d.AddAction(a2)
	d.Show(800, 600)
	card := d.Bounds()
	bodyB := d.effectiveContent().Bounds()

	if got := dlgTitleTopPad(); got != 24 {
		t.Errorf("title line top - card top = %d, want 24", got)
	}
	if got := dlgEdgeInset(); got != 24 {
		t.Errorf("dlgEdgeInset = %d, want 24 (InsetUnitXL)", got)
	}
	if got := bodyB.X - card.X; got != 24 {
		t.Errorf("body left - card left = %d, want 24", got)
	}
	if got := card.Right() - bodyB.Right(); got != 24 {
		t.Errorf("card right - body right = %d, want 24", got)
	}
	for i, a := range []*fakeContent{a1, a2} {
		if got := card.Bottom() - a.Bounds().Bottom(); got != 24 {
			t.Errorf("card bottom - action %d bottom = %d, want 24", i, got)
		}
	}
	if got := a1.Bounds().Y - bodyB.Bottom(); got != 8 {
		t.Errorf("action top - body bottom = %d, want 8", got)
	}
	if got := a2.Bounds().X - a1.Bounds().Right(); got != 8 {
		t.Errorf("gap between actions = %d, want 8", got)
	}
	d.Close()

	// Untitled dialog: 24px above the content and 24px below the actions.
	u := NewDialog("u")
	u.SetContent(newFakeContent("body", 200, 100))
	ua := newFakeContent("a", 80, dlgBtnH())
	u.AddAction(ua)
	u.Show(800, 600)
	ucard := u.Bounds()
	ubody := u.effectiveContent().Bounds()
	if got := ubody.Y - ucard.Y; got != 24 {
		t.Errorf("untitled body top - card top = %d, want 24", got)
	}
	if got := ucard.Bottom() - ua.Bounds().Bottom(); got != 24 {
		t.Errorf("untitled card bottom - action bottom = %d, want 24", got)
	}
	u.Close()

	// A dialog wider than the screen keeps 16px (ScreenMarginUnits) from each
	// edge.
	if got := dlgScreenMargin(); got != 16 {
		t.Errorf("dlgScreenMargin = %d, want 16", got)
	}
	w := NewDialog("w")
	w.MaxWidthVariant = DialogMaxWidthNone
	w.SetContent(newFakeContent("wide", 5000, 100))
	w.Show(800, 600)
	wcard := w.Bounds()
	if got := wcard.X; got != 16 {
		t.Errorf("wide dialog left = %d, want 16", got)
	}
	if got := wcard.Right(); got != 800-16 {
		t.Errorf("wide dialog right = %d, want %d", got, 800-16)
	}
	w.Close()
}

func TestDialogTrailingTextActionLabelOnInset(t *testing.T) {
	// A trailing action with an invisible container reports its label inset
	// through OpticalPad: the dialog pulls the box outward by the pad so the
	// label's edge lands on the 24px inset.
	d := NewDialog("d")
	d.Title = "Title"
	d.SetContent(newFakeContent("body", 200, 100))
	plain := newFakeContent("a1", 80, dlgBtnH())
	trailing := &opticalFakeAction{fakeContent: newFakeContent("a2", 80, dlgBtnH()), pad: 12}
	d.AddAction(plain)
	d.AddAction(trailing)
	d.Show(800, 600)
	card := d.Bounds()
	if got, want := trailing.Bounds().Right(), card.Right()-24+trailing.OpticalPad(); got != want {
		t.Errorf("trailing Text box right = %d, want card right - 24 + OpticalPad = %d", got, want)
	}
	if got := trailing.Bounds().X - plain.Bounds().Right(); got != 8 {
		t.Errorf("gap before trailing Text action = %d, want 8", got)
	}
	d.Close()

	// A trailing action that paints a container (Filled-like) lands its box
	// edge on the 24px inset: no optical shift.
	f := NewDialog("f")
	f.Title = "Title"
	f.SetContent(newFakeContent("body", 200, 100))
	fplain := newFakeContent("a1", 80, dlgBtnH())
	ftrailing := newFakeContent("a2", 80, dlgBtnH())
	f.AddAction(fplain)
	f.AddAction(ftrailing)
	f.Show(800, 600)
	fcard := f.Bounds()
	if got := fcard.Right() - ftrailing.Bounds().Right(); got != 24 {
		t.Errorf("trailing Filled box right inset = %d, want 24", got)
	}
	f.Close()
}

func TestDialogFooterDividerMeetsBand(t *testing.T) {
	// Distinctive card + divider tones so the divider row is unambiguous.
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SurfaceHigh:    color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff},
		OutlineVariant: color.RGBA{R: 0xff, G: 0x00, B: 0xff, A: 0xff},
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	d := NewDialog("d")
	d.Title = "Long"
	c := newFakeContent("c", 200, 5000)
	d.SetContent(c)
	d.AddAction(newFakeContent("ok", 80, dlgBtnH()))
	d.Show(800, 600)
	t.Cleanup(d.Close)

	if d.contentH <= d.bodyRect.H {
		t.Fatalf("setup: contentH=%d should overflow bodyH=%d", d.contentH, d.bodyRect.H)
	}
	// For the default 40px action the layout band still equals dlgActionsH.
	if got := d.actionsBandH(); got != dlgActionsH() {
		t.Fatalf("actionsBandH=%d != dlgActionsH=%d, want equal for a default action", got, dlgActionsH())
	}

	surf := canvas.NewCPUSurface(800, 600)
	surf.FillRect(surf.Bounds(), shapeBackdrop)
	d.drawSurface(surf)
	img := surf.Image()

	card := d.Bounds()
	divY := card.Bottom() - d.actionsBandH()
	divCol := theme.Active().Tokens.OutlineVariant
	for x := card.X + 10; x < card.Right()-10; x++ {
		if got := img.RGBAAt(x, divY); got != divCol {
			t.Fatalf("divider row y=%d: pixel x=%d = %v, want OutlineVariant %v", divY, x, got, divCol)
		}
	}
}
