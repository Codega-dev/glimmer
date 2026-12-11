package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// renderSegmented lays f out at its natural size and draws it on a
// headless CPU surface, returning the image and the measured size.
func renderSegmented(f *segmentedField) (*canvas.CPUSurface, render.Size) {
	sz := f.Measure(render.Constraints{})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	f.Draw(surf)
	return surf, sz
}

// paintedWidth sums the UI-face widths of what the field actually paints
// right now — the same segmentText drawSegmentsIn measures per segment.
func paintedWidth(f *segmentedField) int {
	w := 0
	for i, s := range f.segments {
		w += render.MeasureUITextWidth(f.segmentText(i, s))
	}
	return w
}

func TestSegmentedField_ContentWidthCoversWidestPaintedText(t *testing.T) {
	pm := time.Date(2026, time.September, 28, 23, 59, 0, 0, time.UTC)
	valueds := []struct {
		name string
		base *segmentedField
	}{
		{"date", NewDateField("d").segmentedField},
		{"time", NewTimeField("t").segmentedField},
		{"datetime", NewDateTimeField("dt").segmentedField},
	}
	for _, tc := range valueds {
		// Empty: the placeholder capitals are wider than zeros.
		if got := tc.base.contentWidth(); got < paintedWidth(tc.base) {
			t.Errorf("%s empty: contentWidth() = %d; want >= painted %d",
				tc.name, got, paintedWidth(tc.base))
		}
		// Valued with long digits and PM.
		tc.base.SetValue(pm)
		if got := tc.base.contentWidth(); got < paintedWidth(tc.base) {
			t.Errorf("%s valued: contentWidth() = %d; want >= painted %d",
				tc.name, got, paintedWidth(tc.base))
		}
	}
	// Long-month layouts must cover the widest locale month name.
	loc := timefmt.ActiveLocale()
	widestMonth := 0
	for _, n := range loc.MonthNames {
		if w := render.MeasureUITextWidth(n); w > widestMonth {
			widestMonth = w
		}
	}
	longDate := NewDateField("ld")
	longDate.SetFormat(LayoutLongDate)
	longDate.SetValue(pm)
	if got := longDate.contentWidth(); got < widestMonth {
		t.Errorf("long date: contentWidth() = %d; want >= widest month %d", got, widestMonth)
	}
	if got := longDate.contentWidth(); got < paintedWidth(longDate.segmentedField) {
		t.Errorf("long date valued: contentWidth() = %d; want >= painted %d",
			got, paintedWidth(longDate.segmentedField))
	}
	january := NewDateField("jd")
	january.SetFormat("January 2, 2006")
	january.SetValue(pm)
	if got := january.contentWidth(); got < widestMonth {
		t.Errorf("january layout: contentWidth() = %d; want >= widest month %d", got, widestMonth)
	}
}

// TestDateField_EmptyPlaceholderFitsItsBox: the placeholder is the only ink
// in the value area the frame lays out for the segments (the view's
// bounds), and its rightmost column stays inside that rect, so contentWidth
// covers the placeholder capitals. Re-pinned from the hand-drawn box at
// Y=12..52 to the frame's content rect.
func TestDateField_EmptyPlaceholderFitsItsBox(t *testing.T) {
	f := NewDateField("d")
	surf, sz := renderSegmented(f.segmentedField)
	img := surf.Image()
	vb := f.view.Bounds()
	if vb.W <= 0 || vb.H <= 0 {
		t.Fatalf("the frame laid the segments out at %v", vb)
	}
	rightmost := -1
	for y := vb.Y; y < vb.Y+vb.H; y++ {
		// Stop short of the right border (1px) and its anti-aliasing.
		for x := vb.X; x < sz.W-2; x++ {
			if img.RGBAAt(x, y).A != 0 && x > rightmost {
				rightmost = x
			}
		}
	}
	if rightmost < 0 {
		t.Fatal("no placeholder ink found inside the value area")
	}
	if lim := vb.X + vb.W; rightmost > lim {
		t.Errorf("placeholder rightmost ink column = %d; want <= the value area's right edge %d (%v)",
			rightmost, lim, vb)
	}
}

// TestSegmentedField_SupportingTextUsesCaptionScale: the frame's helper row
// is the Caption line + 2 and paints the helper at the Caption measure below
// the box. A disabled field keeps the row (the frame dims it) instead of
// dropping it. Re-pinned from the hand-drawn row at fieldBottom 52.
func TestSegmentedField_SupportingTextUsesCaptionScale(t *testing.T) {
	caption := theme.UIText(theme.UITextStyleCaption)
	capH, _ := theme.UITextMetrics(theme.UITextStyleCaption)
	f := NewDateField("d")
	plainH := f.Measure(render.Constraints{}).H
	f.SetHelperText("Pick a date")
	gotH := f.Measure(render.Constraints{}).H
	wantRow := capH + 2
	if gotH-plainH != wantRow {
		t.Errorf("helper row = %d; want Caption line height+2 = %d", gotH-plainH, wantRow)
	}
	inkSpan := func() (minX, maxX int) {
		surf, _ := renderSegmented(f.segmentedField)
		img := surf.Image()
		minX, maxX = -1, -1
		// The unlabelled box is the top plainH rows; the row is below it.
		for y := plainH; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if img.RGBAAt(x, y).A != 0 {
					if minX < 0 || x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		return minX, maxX
	}
	minX, maxX := inkSpan()
	if minX < 0 {
		t.Fatal("no supporting-text ink found below the field box")
	}
	wantW := render.MeasureRichText("Pick a date", caption)
	if d := (maxX - minX + 1) - wantW; d < -2 || d > 2 {
		t.Errorf("supporting ink width = %d; want Caption measure %d (±2)", maxX-minX+1, wantW)
	}
	// Disabled keeps the helper row, dimmed by the frame.
	f.SetEnabled(false)
	if h := f.Measure(render.Constraints{}).H; h != gotH {
		t.Errorf("disabled with HelperText: Measure().H = %d; want %d (the row stays)", h, gotH)
	}
	if minX, _ := inkSpan(); minX < 0 {
		t.Error("disabled: the helper row paints no ink")
	}
}

// TestSegmentedField_OutlineStraightEdgeIsFullCoverage: the frame's 1px
// Outlined ring is crisp — full-coverage Outline on the straight top and
// left edges, nothing just inside them. Re-pinned from the hand-drawn ring
// at Y=12 to the frame's box, which starts at the top of an unlabelled field.
func TestSegmentedField_OutlineStraightEdgeIsFullCoverage(t *testing.T) {
	tok := theme.Active().Tokens
	f := NewDateField("d")
	surf, sz := renderSegmented(f.segmentedField)
	img := surf.Image()
	for _, p := range []struct {
		what string
		x, y int
	}{{"top edge", sz.W / 2, 0}, {"left edge", 0, sz.H / 2}} {
		px := img.RGBAAt(p.x, p.y)
		if px.A != 255 {
			t.Errorf("%s pixel alpha = %d; want 255 (full coverage)", p.what, px.A)
		}
		if px.R != tok.Outline.R || px.G != tok.Outline.G || px.B != tok.Outline.B {
			t.Errorf("%s pixel RGB = %02x%02x%02x; want Outline %02x%02x%02x",
				p.what, px.R, px.G, px.B, tok.Outline.R, tok.Outline.G, tok.Outline.B)
		}
	}
	if inside := img.RGBAAt(sz.W/2, 1); inside.A != 0 {
		t.Errorf("pixel just inside the top edge alpha = %d; want 0 (a 1px stroke)", inside.A)
	}
}

// TestSegmentedField_LabelNotchLeavesNoBorderBehindLabel: resting and
// focused, a labelled DateField's floated label and its notch — every row
// down to just below the top border — are the pixels an Outlined TextInput
// with the same label and focus paints: the frame's notch is a cleared gap,
// so no border survives behind the label. Re-pinned from the hand-drawn
// notch at Y=12 to the frame's.
func TestSegmentedField_LabelNotchLeavesNoBorderBehindLabel(t *testing.T) {
	for _, focused := range []bool{false, true} {
		f := NewDateField("d")
		f.SetLabel("Birthday")
		f.OnFocus(&core.FocusEvent{Gained: focused})
		surf, sz := renderSegmented(f.segmentedField)
		img := surf.Image()

		ref := inputs.NewTextInput("ref")
		ref.SetLabel("Birthday")
		ref.SetText("x") // a value floats the label, as the segments do
		ref.SetFocused(focused)
		ref.Measure(render.Constraints{})
		ref.Layout(render.Rect{W: sz.W, H: sz.H})
		rs := canvas.NewCPUSurface(sz.W, sz.H)
		ref.Draw(rs)
		want := rs.Image()

		// The box top: the first inked row in a column clear of the label
		// and the rounded corners.
		top := -1
		for y := 0; y < sz.H && top < 0; y++ {
			if img.RGBAAt(sz.W-8, y).A != 0 {
				top = y
			}
		}
		if top < 0 {
			t.Fatalf("focused=%v: no top border found", focused)
		}
	scan:
		for y := 0; y < top+3; y++ {
			for x := 0; x < sz.W; x++ {
				if g, w := img.RGBAAt(x, y), want.RGBAAt(x, y); g != w {
					t.Errorf("focused=%v: label row pixel (%d,%d) = %v, want the TextInput's %v", focused, x, y, g, w)
					break scan
				}
			}
		}
	}
}
