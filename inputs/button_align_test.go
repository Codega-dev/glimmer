package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func alignLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func alignDarkTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Dark())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func within1(a, b int) bool {
	if a > b {
		return a-b <= 1
	}
	return b-a <= 1
}

// paintButton lays b out at w×h from the origin and draws it headlessly.
func paintButton(b *inputs.Button, w, h int) *image.RGBA {
	b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	b.Draw(s)
	return s.Image()
}

// paintEmptyButton paints the same chrome with no content: the same variant
// and size, empty text and no icons, laid out at the same bounds. Diffing
// against it isolates the content ink (text + icons + spinner) from the
// button's own fill and border.
func paintEmptyButton(variant theme.ButtonVariant, size theme.ButtonSize, w, h int) *image.RGBA {
	e := inputs.NewButton("empty", "")
	e.SetVariant(variant)
	e.SetSize(size)
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	e.Draw(s)
	return s.Image()
}

// contentBox is the bounding box of pixels where full differs from empty, or
// the empty rect when they paint identically.
func contentBox(full, empty *image.RGBA) render.Rect {
	b := full.Bounds()
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if full.RGBAAt(x, y) != empty.RGBAAt(x, y) {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return render.Rect{}
	}
	return render.Rect{X: minX, Y: minY, W: maxX - minX + 1, H: maxY - minY + 1}
}

// contentBoxIn is contentBox restricted to columns [x0, x1).
func contentBoxIn(full, empty *image.RGBA, x0, x1 int) render.Rect {
	b := full.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := x0; x < x1; x++ {
			if full.RGBAAt(x, y) != empty.RGBAAt(x, y) {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return render.Rect{}
	}
	return render.Rect{X: minX, Y: minY, W: maxX - minX + 1, H: maxY - minY + 1}
}
 
// findTips returns every ToolTip hosted beneath b.
func findTips(b *inputs.Button) []*inputs.ToolTip {
	var out []*inputs.ToolTip
	for _, c := range b.Children() {
		if tip, ok := c.(*inputs.ToolTip); ok {
			out = append(out, tip)
		}
	}
	return out
}

func TestButton_LabelCentredWhenWiderThanContent(t *testing.T) {
	alignLightTheme(t)
	variants := []theme.ButtonVariant{theme.ButtonFilled, theme.ButtonOutlined, theme.ButtonText, theme.ButtonTab}
	for _, v := range variants {
		b := inputs.NewButton("b", "Hello")
		b.SetVariant(v)
		if v == theme.ButtonTab {
			b.Checkable = true
		}
		const w, h = 240, 40
		full := paintButton(b, w, h)
		empty := paintEmptyButton(v, b.Size, w, h)
		ink := contentBox(full, empty)
		if ink.IsEmpty() {
			t.Fatalf("variant %v: no content ink at %dx%d", v, w, h)
		}
		if got, want := ink.X+ink.W/2, w/2; !within1(got, want) {
			t.Errorf("variant %v: ink centre x = %d, want within 1px of %d (ink %+v)", v, got, want, ink)
		}
	}
	// FullWidth measured with a MaxW grant lays out at the grant with centred ink.
	b := inputs.NewButton("fw", "Hello")
	b.SetVariant(theme.ButtonFilled)
	b.SetFullWidth(true)
	sz := b.Measure(render.Constraints{MaxW: 300})
	if sz.W != 300 {
		t.Fatalf("FullWidth measured width = %d, want 300", sz.W)
	}
	full := paintButton(b, sz.W, sz.H)
	empty := paintEmptyButton(theme.ButtonFilled, b.Size, sz.W, sz.H)
	ink := contentBox(full, empty)
	if ink.IsEmpty() {
		t.Fatal("FullWidth button painted no content ink")
	}
	if got, want := ink.X+ink.W/2, sz.W/2; !within1(got, want) {
		t.Errorf("FullWidth ink centre x = %d, want within 1px of %d (ink %+v)", got, want, ink)
	}
}

func TestButton_LabelCentredWhenWiderThanContentDark(t *testing.T) {
	alignDarkTheme(t)
	b := inputs.NewButton("b", "Hello")
	b.SetVariant(theme.ButtonFilled)
	const w, h = 240, 40
	ink := contentBox(paintButton(b, w, h), paintEmptyButton(theme.ButtonFilled, b.Size, w, h))
	if ink.IsEmpty() {
		t.Fatal("dark theme: no content ink")
	}
	if got, want := ink.X+ink.W/2, w/2; !within1(got, want) {
		t.Errorf("dark theme: ink centre x = %d, want within 1px of %d (ink %+v)", got, want, ink)
	}
}

func TestButton_IconAndLabelCentredAsGroup(t *testing.T) {
	alignLightTheme(t)
	// A button with a leading icon tightens its left padding (MUI
	// startIcon), so the padded-box centre sits left of the bounds centre.
	// The group centres in the padded box — the Label contract — which is
	// what this pins.
	check := func(b *inputs.Button, w, h int, name string) {
		t.Helper()
		full := paintButton(b, w, h)
		empty := paintEmptyButton(b.Variant, b.Size, w, h)
		lead, end := b.Label.IconRect(), b.Label.EndIconRect()
		if lead.IsEmpty() {
			t.Fatalf("%s has no leading icon rect", name)
		}
		// Text lives between the icons: restrict the diff there so the
		// icons themselves never pollute the text box.
		x0 := lead.X + lead.W
		x1 := w
		if !end.IsEmpty() {
			x1 = end.X
		}
		textInk := contentBoxIn(full, empty, x0, x1)
		if textInk.IsEmpty() {
			t.Fatalf("%s painted no text ink between the icons", name)
		}
		groupL, groupR := lead.X, lead.X+lead.W
		if textInk.X < groupL {
			groupL = textInk.X
		}
		if r := textInk.X + textInk.W; r > groupR {
			groupR = r
		}
		if !end.IsEmpty() {
			if end.X < groupL {
				groupL = end.X
			}
			if r := end.X + end.W; r > groupR {
				groupR = r
			}
		}
		b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		padL, padR := 0, 0
		if st := b.EffectiveStyle(); st != nil {
			padL, padR = st.Padding.Left, st.Padding.Right
		}
		want := padL + (w-padL-padR)/2
		if got := (groupL + groupR) / 2; !within1(got, want) {
			t.Errorf("%s group centre = %d, want within 1px of padded-box centre %d [%d,%d)", name, got, want, groupL, groupR)
		}
	}
	// Start icon + label.
	b := inputs.NewButton("b", "Save")
	b.SetVariant(theme.ButtonFilled)
	b.SetStartIcon(theme.IconSave)
	check(b, 240, 40, "icon+label")
	// Start icon + label + end icon.
	b2 := inputs.NewButton("b2", "Upload")
	b2.SetVariant(theme.ButtonFilled)
	b2.SetStartIcon("cloud")
	b2.SetEndIcon(theme.IconArrowForward)
	check(b2, 240, 40, "icon+label+icon")
}

func TestButton_LoadingKeepsSpinnerCentred(t *testing.T) {
	alignLightTheme(t)
	b := inputs.NewButton("b", "Submit with a long label")
	b.SetVariant(theme.ButtonFilled)
	b.SetLoading(true)
	const w, h = 240, 40
	ink := contentBox(paintButton(b, w, h), paintEmptyButton(theme.ButtonFilled, b.Size, w, h))
	if ink.IsEmpty() {
		t.Fatal("loading button painted no spinner ink")
	}
	// The spinner is 20px; assert the ink sits inside that centred square
	// (proving no label ink, which would spill far wider) rather than the
	// arc's own bounding box being pixel-centred.
	const spinner = 20
	cx, cy := w/2, h/2
	if ink.X < cx-spinner/2-1 || ink.X+ink.W > cx+spinner/2+1 {
		t.Errorf("loading ink %+v escapes the centred %dpx spinner square x [%d,%d]", ink, spinner, cx-spinner/2, cx+spinner/2)
	}
	if ink.Y < cy-spinner/2-1 || ink.Y+ink.H > cy+spinner/2+1 {
		t.Errorf("loading ink %+v escapes the centred %dpx spinner square y [%d,%d]", ink, spinner, cy-spinner/2, cy+spinner/2)
	}
	if ink.W > spinner+2 {
		t.Errorf("loading content width = %d, want a small centred spinner (<=%dpx), not label ink", ink.W, spinner)
	}
}

func TestButton_ExplicitLeftAlignIsKept(t *testing.T) {
	alignLightTheme(t)
	b := inputs.NewButton("b", "Hello")
	b.SetVariant(theme.ButtonFilled)
	b.Label.Align = inputs.TextAlignLeft
	const w, h = 240, 40
	ink := contentBox(paintButton(b, w, h), paintEmptyButton(theme.ButtonFilled, b.Size, w, h))
	if ink.IsEmpty() {
		t.Fatal("explicit left button painted no content ink")
	}
	b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	padLeft := 0
	if st := b.EffectiveStyle(); st != nil {
		padLeft = st.Padding.Left
	}
	if !within1(ink.X, padLeft) {
		t.Errorf("explicit left ink starts at x = %d, want Padding.Left %d", ink.X, padLeft)
	}
}

func TestButton_NaturalWidthUnchanged(t *testing.T) {
	alignLightTheme(t)
	// Label-only: the button adds no width beyond the label's own natural width.
	b := inputs.NewButton("b", "Hello")
	labelW := b.Label.Measure(render.Constraints{}).W
	btnW := b.Measure(render.Constraints{}).W
	if btnW != labelW {
		t.Errorf("label-only natural width: button = %d, label = %d (centring must not change sizing)", btnW, labelW)
	}
	// Icon + label: same contract.
	b2 := inputs.NewButton("b2", "Save")
	b2.SetStartIcon(theme.IconSave)
	labelW2 := b2.Label.Measure(render.Constraints{}).W
	btnW2 := b2.Measure(render.Constraints{}).W
	if btnW2 != labelW2 {
		t.Errorf("icon+label natural width: button = %d, label = %d (centring must not change sizing)", btnW2, labelW2)
	}
}

func TestButton_SqueezedLabelEllipsisesWithTooltip(t *testing.T) {
	alignLightTheme(t)
	const full = "Export every selected record to a spreadsheet"
	b := inputs.NewButton("export", full)
	b.SetVariant(theme.ButtonFilled)
	const w = 60
	h := b.Measure(render.Constraints{}).H
	if h <= 0 {
		h = 40
	}
	img := paintButton(b, w, h)
	empty := paintEmptyButton(theme.ButtonFilled, b.Size, w, h)
	ink := contentBox(img, empty)
	if ink.IsEmpty() {
		t.Fatal("squeezed button painted no content ink")
	}
	b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	padL, padR := 0, 0
	if st := b.EffectiveStyle(); st != nil {
		padL, padR = st.Padding.Left, st.Padding.Right
	}
	if ink.X < padL-1 {
		t.Errorf("squeezed ink starts at x = %d, want within the left padding %d", ink.X, padL)
	}
	if right := ink.X + ink.W; right > w-padR+1 {
		t.Errorf("squeezed ink paints to x = %d, want within the right padding edge %d", right, w-padR)
	}
	tips := findTips(b)
	if len(tips) != 1 {
		t.Fatalf("squeezed button hosts %d tooltips, want exactly one", len(tips))
	}
	if tips[0].Text != full {
		t.Errorf("overflow tooltip = %q, want the full label %q", tips[0].Text, full)
	}
	// A declared tooltip wins over the overflow text.
	b.SetTooltip("Export")
	b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	b.Draw(s)
	tips = findTips(b)
	if len(tips) != 1 {
		t.Fatalf("declared tooltip: hosts %d tooltips, want exactly one", len(tips))
	}
	if tips[0].Text != "Export" {
		t.Errorf("declared tooltip = %q, want %q", tips[0].Text, "Export")
	}
}
