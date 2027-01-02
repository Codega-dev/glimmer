package layoutcheck

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// rowRoot lays children out in a HorizontalLayout at the given rect.
func rowRoot(id string, kids []core.Widget, r render.Rect) core.Widget {
	root := core.NewBaseWidget(id)
	root.SetLayout(layout.NewHorizontalLayout(8))
	for _, k := range kids {
		root.AddChild(k)
	}
	root.Layout(r)
	return root
}

func TestLabelOffIcon(t *testing.T) {
	l := inputs.NewLabel("l", "Name")
	icon := inputs.NewLabel("icon", "")
	icon.IconName = "home"
	root := rowRoot("row", []core.Widget{l, icon}, render.Rect{W: 300, H: 40})
	// Shift the label's painted line 4px below the icon's centre by
	// giving the icon a taller box centred on the row.
	icon.Layout(render.Rect{X: 0, Y: 0, W: 24, H: 24})
	// The icon is a TextPainter with no text, so it is judged by its
	// bounds (centre 12); the label's painted line is centred in its
	// box at Y+ (24-16)/2 = 16, centre 24: 4px below the icon... place
	// the label 4px lower than the aligned position (Y=4, centre 16
	// vs icon centre 12).
	l.Layout(render.Rect{X: 32, Y: 4, W: 80, H: 24})
	_ = root
	if got := MisalignedRows(root); len(got) != 1 {
		t.Fatalf("MisalignedRows = %v, want one finding", got)
	} else if got[0].Distance != 4 {
		t.Fatalf("Distance = %d, want 4", got[0].Distance)
	}
}

func TestButtonOffFieldBox(t *testing.T) {
	f := inputs.NewTextInput("f")
	f.SetLabel("Email")
	b := inputs.NewButton("b", "Save")
	root := rowRoot("row", []core.Widget{f, b}, render.Rect{W: 400, H: 80})
	f.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 60})
	// The field's alignment box is its bounds less the AlignBoxer
	// insets; derive its centre from them so the test holds under any
	// theme, then place the 36px button 4px above that centre.
	top, bottom := f.AlignInsets(200)
	boxCentre := top + (60-top-bottom)/2
	b.Layout(render.Rect{X: 208, Y: boxCentre - 4 - 18, W: 80, H: 36})
	if got := MisalignedRows(root); len(got) != 1 {
		t.Fatalf("MisalignedRows = %v, want one finding", got)
	} else if got[0].Distance != 4 {
		t.Fatalf("Distance = %d, want 4 (field box centre vs button frame)", got[0].Distance)
	}
}

func TestNameOffAvatar(t *testing.T) {
	a := inputs.NewAvatar("a", "AB")
	l := inputs.NewLabel("l", "Alice")
	root := rowRoot("row", []core.Widget{a, l}, render.Rect{W: 300, H: 50})
	a.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
	// The avatar is judged by its frame (centre 20); the name's
	// painted line is centred in its 24px box at Y 8..24, centre 16:
	// 4px above... place it 6px above the frame centre: Y 0, line
	// Y 4..20, centre 14.
	l.Layout(render.Rect{X: 48, Y: 2, W: 80, H: 24})
	if got := MisalignedRows(root); len(got) != 1 {
		t.Fatalf("MisalignedRows = %v, want one finding", got)
	} else if got[0].Distance != 6 {
		t.Fatalf("Distance = %d, want 6", got[0].Distance)
	}
}

func TestSilentAlignedFieldAndButton(t *testing.T) {
	f := inputs.NewTextInput("f")
	f.SetLabel("Email")
	b := inputs.NewButton("b", "Save")
	root := rowRoot("row", []core.Widget{f, b}, render.Rect{W: 400, H: 80})
	// Lay out naturally: the row centres the button on the field's box.
	root.Layout(render.Rect{W: 400, H: 80})
	if got := MisalignedRows(root); len(got) != 0 {
		t.Fatalf("MisalignedRows = %v, want none", got)
	}
}

func TestSilentTwoLineTextBesideAvatar(t *testing.T) {
	a := inputs.NewAvatar("a", "AB")
	l := inputs.NewLabel("l", "First line\nSecond line")
	root := rowRoot("row", []core.Widget{a, l}, render.Rect{W: 300, H: 60})
	a.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
	l.Layout(render.Rect{X: 48, Y: 10, W: 120, H: 40})
	if got := MisalignedRows(root); len(got) != 0 {
		t.Fatalf("MisalignedRows = %v, want none (two-line text)", got)
	}
}

func TestSilentTallPanelBesideLabel(t *testing.T) {
	p := core.NewBaseWidget("panel")
	l := inputs.NewLabel("l", "Hi")
	root := rowRoot("row", []core.Widget{p, l}, render.Rect{W: 300, H: 100})
	p.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 80})
	l.Layout(render.Rect{X: 108, Y: 10, W: 60, H: 20})
	if got := MisalignedRows(root); len(got) != 0 {
		t.Fatalf("MisalignedRows = %v, want none (tall panel)", got)
	}
}

func TestSilentDiagramCanvas(t *testing.T) {
	w, ok := view.Specimen("shapes")
	if !ok {
		t.Fatal("no shapes specimen")
	}
	w.Layout(render.Rect{W: 820, H: 360})
	if got := MisalignedRows(w); len(got) != 0 {
		t.Fatalf("MisalignedRows = %v, want none on diagram canvas", got)
	}
}
