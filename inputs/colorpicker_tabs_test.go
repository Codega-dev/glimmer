package inputs

import (
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// firstSwatchRef returns a token ref that resolves against whatever palettes
// are registered, so these tests hold with or without a built theme loaded.
func firstSwatchRef(t *testing.T) string {
	t.Helper()
	pals := theme.Palettes()
	if len(pals) == 0 || len(pals[0].Swatches) == 0 {
		t.Skip("no palettes registered")
	}
	return theme.EncodeColorRef(pals[0].Name, pals[0].Swatches[0].Name)
}

// TestColorPicker_TabIsTheMode is the core of the two-tab design: the active
// tab decides whether Apply emits a token ref or a literal, replacing the old
// "Link to token" switch.
func TestColorPicker_TabIsTheMode(t *testing.T) {
	d := NewColorPickerDialog("p")
	d.ensureBuilt()
	d.selectedRef = firstSwatchRef(t)

	d.tabview.Select(pickerTabThemes)
	if !d.linked {
		t.Error("selecting the Themes tab should put the picker in link mode")
	}
	ref, ok := d.appliedRef()
	if !ok || ref != d.selectedRef {
		t.Errorf("Themes tab should apply the ref %q, got %q ok=%v", d.selectedRef, ref, ok)
	}

	d.tabview.Select(pickerTabCustom)
	if d.linked {
		t.Error("selecting the Custom tab should leave link mode")
	}
	if _, ok := d.appliedRef(); ok {
		t.Error("Custom tab must apply a literal, never a ref")
	}
}

// TestColorPicker_NoThemesTabWhenLinkingDisabled guards the no-dead-controls
// rule: callers that only accept literals get the Custom surface alone — the
// Themes tab is removed and the tab strip collapses (StripHeight 0).
func TestColorPicker_NoThemesTabWhenLinkingDisabled(t *testing.T) {
	d := NewColorPickerDialog("p")
	d.AllowLink = false
	d.ensureBuilt()

	if d.tabview.RailLen() != 1 {
		t.Errorf("AllowLink=false should leave a single tab, got %d", d.tabview.RailLen())
	}
	if d.tabview.StripHeight != 0 {
		t.Error("AllowLink=false should collapse the tab strip (StripHeight 0)")
	}
	if d.tabview.Active() != pickerTabCustom {
		t.Errorf("body should rest on Custom, got panel %d", d.tabview.Active())
	}
	// Even a stale selection cannot smuggle a ref out.
	d.linked = true
	d.selectedRef = firstSwatchRef(t)
	if _, ok := d.appliedRef(); ok {
		t.Error("AllowLink=false must never apply a ref")
	}
}

// TestColorPicker_UnresolvableRefFallsBackToLiteral pins the second invariant:
// a caller never receives a ref that no longer resolves.
func TestColorPicker_UnresolvableRefFallsBackToLiteral(t *testing.T) {
	d := NewColorPickerDialog("p")
	d.ensureBuilt()
	d.tabview.Select(pickerTabThemes)
	d.selectedRef = theme.EncodeColorRef("NoSuchPalette", "NoSuchSwatch")
	if _, ok := d.appliedRef(); ok {
		t.Error("an unresolvable ref must fall back to the literal")
	}
}

// TestColorPicker_SwatchPickKeepsAlpha confirms picking a token adopts its RGB
// but leaves the transparency the user already dialled in.
func TestColorPicker_SwatchPickKeepsAlpha(t *testing.T) {
	d := NewColorPickerDialog("p")
	d.ensureBuilt()
	d.chooser.SetColor(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x40})
	d.tabview.Select(pickerTabThemes)

	if len(d.swatches.tiles) == 0 {
		t.Skip("no swatches registered")
	}
	tile := d.swatches.tiles[0]
	tile.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{}})

	got := d.chooser.Color()
	if got.A != 0x40 {
		t.Errorf("swatch pick changed alpha: got %d, want 0x40", got.A)
	}
	if got.R != tile.col.R || got.G != tile.col.G || got.B != tile.col.B {
		t.Errorf("swatch pick did not adopt the swatch RGB: got %v want %v", got, tile.col)
	}
	if ref, ok := d.appliedRef(); !ok || ref != tile.ref {
		t.Errorf("swatch pick should select ref %q, got %q ok=%v", tile.ref, ref, ok)
	}
}

// TestColorPicker_EditingCustomBreaksTheLink checks that touching the wheel
// while on the Custom tab drops any inherited token binding — the value is the
// user's now, not the token's.
func TestColorPicker_EditingCustomBreaksTheLink(t *testing.T) {
	d := NewColorPickerDialog("p")
	d.ensureBuilt()
	d.selectedRef = firstSwatchRef(t)
	d.tabview.Select(pickerTabCustom)

	d.chooser.SetColor(color.RGBA{R: 0x7f, G: 0x10, B: 0x90, A: 0xff})
	if d.selectedRef != "" {
		t.Errorf("editing on the Custom tab should clear the ref, still %q", d.selectedRef)
	}
}

// TestColorPickerDialog_PagesAreInset pins the tab-page inset: both the
// Custom (chooser) and Themes pages sit Space(InsetUnitSm) inside the tab
// content frame, so the wheel, the status label and the first swatch row
// never start flush on its edge.
func TestColorPickerDialog_PagesAreInset(t *testing.T) {
	applyDefaultTheme(t)
	d := NewColorPickerDialog("inset")
	d.ensureBuilt()
	pad := theme.Active().Tokens.Space(theme.InsetUnitSm)

	d.tabview.Select(pickerTabCustom)
	d.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 700})
	stack := d.tabview.stack.Bounds()
	if stack.IsEmpty() {
		t.Fatalf("tab content rect is empty after layout")
	}
	if top := d.chooser.wheel.Bounds().Y - stack.Y; top < pad {
		t.Errorf("chooser wheel top is %dpx inside the tab content, want >= Space(InsetUnitSm) = %d", top, pad)
	}
	if left := d.chooser.wheel.Bounds().X - stack.X; left < pad {
		t.Errorf("chooser wheel left is %dpx inside the tab content, want >= Space(InsetUnitSm) = %d", left, pad)
	}

	d.tabview.Select(pickerTabThemes)
	d.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 700})
	stack = d.tabview.stack.Bounds()
	if left := d.status.Bounds().X - stack.X; left < pad {
		t.Errorf("themes status label starts %dpx inside the tab content, want >= Space(InsetUnitSm) = %d", left, pad)
	}
	if len(d.swatches.tiles) == 0 {
		t.Fatal("no swatch tiles to check the first row against")
	}
	if top := d.swatches.tiles[0].Bounds().Y - stack.Y; top < pad {
		t.Errorf("first swatch row starts %dpx inside the tab content, want >= Space(InsetUnitSm) = %d", top, pad)
	}
}

// TestAlphaSlider_LeftTransparentRightOpaque pins the track's orientation and
// that it publishes exactly what the marker lands on.
func TestAlphaSlider_LeftTransparentRightOpaque(t *testing.T) {
	a := newAlphaSlider("a")
	a.Layout(render.Rect{X: 10, Y: 0, W: 100, H: cwAlphaH()})
	a.SetColor(color.RGBA{R: 0x20, G: 0x40, B: 0x60, A: 0x80})

	var pub []float64
	a.SubscribeChanged(func(v float64) { pub = append(pub, v) })

	a.setFromPoint(render.Point{X: 10, Y: 5}) // left edge
	if a.Alpha() != 0 {
		t.Errorf("left edge -> alpha %d, want 0", a.Alpha())
	}
	a.setFromPoint(render.Point{X: 109, Y: 5}) // right edge
	if a.Alpha() != 255 {
		t.Errorf("right edge -> alpha %d, want 255", a.Alpha())
	}
	if len(pub) != 2 || pub[0] != 0 || pub[1] != 255 {
		t.Errorf("published %v, want [0 255]", pub)
	}
}

// TestColorWheelChooser_AlphaRowHiddenWhenDisabled confirms ShowAlpha=false
// removes the row rather than rendering a dead one.
func TestColorWheelChooser_AlphaRowHiddenWhenDisabled(t *testing.T) {
	c := NewColorWheelChooser("c")
	c.ShowAlpha = false
	r := render.Rect{X: 0, Y: 0, W: 300, H: 340}
	c.Layout(r)
	if c.alpha.Bounds().W > 0 && c.alpha.Bounds().X >= r.X {
		t.Errorf("alpha track should be collapsed off-bounds, got %+v", c.alpha.Bounds())
	}
	if c.alphaRowHeight() != 0 {
		t.Errorf("alpha row height should be 0 when hidden, got %d", c.alphaRowHeight())
	}
}

// TestSwatchPicker_SectionsFollowGroups checks a grouped palette breaks into
// one labelled section per group, in order.
func TestSwatchPicker_SectionsFollowGroups(t *testing.T) {
	s := NewSwatchPicker("s")
	s.SetPalettes([]theme.Palette{{Name: "Theme", Swatches: []theme.Swatch{
		{Name: "A", Group: "Brand"},
		{Name: "B", Group: "Brand"},
		{Name: "C", Group: "Status"},
	}}})

	if len(s.sections) != 2 {
		t.Fatalf("got %d sections, want 2: %+v", len(s.sections), s.sections)
	}
	if s.sections[0].title != "Brand" || s.sections[0].count != 2 {
		t.Errorf("section 0 = %+v, want Brand x2", s.sections[0])
	}
	if s.sections[1].title != "Status" || s.sections[1].count != 1 {
		t.Errorf("section 1 = %+v, want Status x1", s.sections[1])
	}
	if len(s.headers) != 2 {
		t.Errorf("got %d headers, want one per titled section", len(s.headers))
	}
	if len(s.tiles) != 3 {
		t.Errorf("got %d tiles, want 3", len(s.tiles))
	}
}

// TestSwatchPicker_UngroupedSinglePaletteHasNoHeaders keeps a plain palette
// from growing a pointless caption.
func TestSwatchPicker_UngroupedSinglePaletteHasNoHeaders(t *testing.T) {
	s := NewSwatchPicker("s")
	s.SetPalettes([]theme.Palette{{Name: "Only", Swatches: []theme.Swatch{
		{Name: "A"}, {Name: "B"},
	}}})
	if s.showHeaders {
		t.Error("a single ungrouped palette should show no headers")
	}
	if len(s.headers) != 0 {
		t.Errorf("got %d headers, want 0", len(s.headers))
	}
}

// TestContrastRatio_KnownPairs pins the WCAG maths the Themes tab reports.
func TestContrastRatio_KnownPairs(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	black := color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}

	if got := contrastRatio(white, black); math.Abs(got-21) > 0.05 {
		t.Errorf("white/black contrast = %.3f, want 21", got)
	}
	if got := contrastRatio(white, white); math.Abs(got-1) > 0.001 {
		t.Errorf("identical colours contrast = %.3f, want 1", got)
	}
	if a, b := contrastRatio(white, black), contrastRatio(black, white); math.Abs(a-b) > 1e-9 {
		t.Errorf("contrast should be symmetric, got %.6f vs %.6f", a, b)
	}
}

// TestWCAGGrade_Boundaries pins the grade thresholds.
func TestWCAGGrade_Boundaries(t *testing.T) {
	cases := []struct {
		ratio float64
		want  string
	}{
		{21, "AAA"}, {7, "AAA"}, {6.9, "AA"}, {4.5, "AA"},
		{4.4, "AA Large"}, {3, "AA Large"}, {2.9, "Fail"}, {1, "Fail"},
	}
	for _, c := range cases {
		if got := wcagGrade(c.ratio); got != c.want {
			t.Errorf("wcagGrade(%.2f) = %q, want %q", c.ratio, got, c.want)
		}
	}
}
