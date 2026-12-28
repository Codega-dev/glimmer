package dialogs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const longDialogTitle = "Epic 1200 — the Designer and Designs pages become one page, with designs listed beside the files, design tickets as tabs and a Notes tab"

// A title wider than the card wraps inside it, loses no word, and pushes the
// body down by the extra lines.
func TestDialogLongTitleWraps(t *testing.T) {
	restoreBaseTheme(t, 18)
	d := NewDialog("d")
	d.Title = longDialogTitle
	d.SetContent(newFakeContent("body", 300, 200))
	d.Show(800, 600)
	t.Cleanup(d.Close)

	card := d.Bounds()
	lines := d.titleLines(card.W)
	if len(lines) < 2 {
		t.Fatalf("title wrapped to %d lines in a %d px card, want at least 2", len(lines), card.W)
	}
	attr := theme.UIText(theme.UITextStyleTitle)
	for _, l := range lines {
		if w := render.MeasureRichText(l, attr); w > card.W-2*d.Padding {
			t.Errorf("line %q is %d px, wider than the %d px inside the card", l, w, card.W-2*d.Padding)
		}
	}
	if got := strings.Join(strings.Fields(strings.Join(lines, " ")), " "); got != longDialogTitle {
		t.Errorf("wrapped title reads %q", got)
	}
	line, _ := theme.UITextMetrics(theme.UITextStyleTitle)
	if got, want := d.effectiveContent().Bounds().Y-card.Y, dlgTitleH()+(len(lines)-1)*line; got != want {
		t.Errorf("body starts %d below the card top, want %d", got, want)
	}
	if runs := d.PaintedText(); len(runs) != 1 || runs[0].NaturalW > runs[0].Box.W || runs[0].NaturalH > runs[0].Box.H {
		t.Errorf("painted title overflows its box: %+v", runs)
	}
}

// A title that changes while the dialog is open re-sizes the frame, so the
// body never sits under a second title line.
func TestDialogTitleChangedWhileOpenResizes(t *testing.T) {
	restoreBaseTheme(t, 18)
	d := NewDialog("d")
	d.Title = "Short"
	d.SetContent(newFakeContent("body", 300, 200))
	d.Show(800, 600)
	t.Cleanup(d.Close)
	before := d.Bounds().H
	d.Title = longDialogTitle
	d.Update()
	card := d.Bounds()
	line, _ := theme.UITextMetrics(theme.UITextStyleTitle)
	extra := (len(d.titleLines(card.W)) - 1) * line
	if extra <= 0 || card.H != before+extra {
		t.Errorf("height %d after the title grew by %d, was %d", card.H, extra, before)
	}
}

// A header action keeps its place: the title wraps before reaching it.
func TestDialogTitleStopsBeforeHeaderAction(t *testing.T) {
	restoreBaseTheme(t, 18)
	d := NewDialog("d")
	d.Title = longDialogTitle
	d.SetContent(newFakeContent("body", 300, 200))
	d.AddHeaderAction(newFakeContent("x", 40, 40))
	d.Show(800, 600)
	t.Cleanup(d.Close)
	if tr, a := d.titleRect(), d.HeaderActions[0].Bounds(); tr.X+tr.W > a.X {
		t.Errorf("title box ends at %d, past the header action at %d", tr.X+tr.W, a.X)
	}
}
