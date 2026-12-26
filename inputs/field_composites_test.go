package inputs_test

// Plan 692: NumberInput, ComboBox, ColorField, SpaceField and ChipInput are
// fields. They draw through TextInput's frame with one state API, their
// steppers hide when they cannot act, and ChipInput has a label and helper
// text. Every test runs in Light and Dark on a CPU surface pre-filled with the
// ground token.

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// compositeThemes runs fn under Light and Dark, restoring the theme active
// before it.
func compositeThemes(t *testing.T, fn func(t *testing.T)) {
	t.Helper()
	for _, th := range []struct {
		name string
		mk   func() *theme.Theme
	}{{"light", themes.Light}, {"dark", themes.Dark}} {
		t.Run(th.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(th.mk())
			defer theme.SetTheme(prev)
			fn(t)
		})
	}
}

func compositeGround() color.RGBA { return theme.Active().Tokens.SurfaceDim }

// compositePaint lays w out at its natural height for width and paints it on
// a surface pre-filled with the ground token.
func compositePaint(w core.Widget, width int) *image.RGBA {
	sz := w.Measure(render.Constraints{MaxW: width})
	w.Layout(render.Rect{W: width, H: sz.H})
	s := canvas.NewCPUSurface(width, sz.H)
	s.FillRect(image.Rect(0, 0, width, sz.H), compositeGround())
	w.Draw(s)
	return s.Image()
}

func compositeNear(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol && d(a.A, b.A) <= tol
}

// compositeInk reports whether a pixel differs visibly from the ground.
func compositeInk(c color.RGBA) bool { return !compositeNear(c, compositeGround(), 8) }

// compositeBoxRows is the first and last inked row in column x: the frame's
// top and bottom border when nothing else (label, helper) is drawn there.
// Callers scan a column clear of the rounded corners (compositeEdgeX).
func compositeBoxRows(img *image.RGBA, x int) (top, bottom int) {
	top, bottom = -1, -1
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		if compositeInk(img.RGBAAt(x, y)) {
			if top < 0 {
				top = y
			}
			bottom = y
		}
	}
	return top, bottom
}

// compositeEdgeX is a column near the right edge of a width-wide field but
// clear of its rounded corners, so the top and bottom border rows are inked.
func compositeEdgeX(width int) int { return width - 8 }

func compositeButtonHeight(s theme.ButtonSize) int {
	b := inputs.NewButton("b", "OK")
	b.SetSize(s)
	return b.Measure(render.Constraints{}).H
}

// compositeSmallBox is fieldBoxFloor(Small): the dense 24dp field box
// (fieldSmallHeightUnits = 6 grid units).
func compositeSmallBox() int { return theme.Active().Tokens.Space(6) }

// compositeChipBox is a chip field's Small box: one Small chip (6 units) plus
// Space(1) above and below.
func compositeChipBox() int {
	tok := theme.Active().Tokens
	return tok.Space(6) + 2*tok.Space(1)
}

func compositeCombo(id string, mode string) *inputs.ComboBox {
	cb := inputs.NewComboBox(id, []string{"Apple", "Banana", "Cherry"})
	switch mode {
	case "autocomplete":
		cb.SetComboVariant(inputs.ComboAutocomplete)
		cb.SetSelected(0, true)
	case "multiple":
		cb.Multiple = true
		cb.ChipDisplay = true
		cb.SetSelected(0, true)
		cb.SetSelected(1, true)
	case "multiple-empty":
		cb.Multiple = true
		cb.ChipDisplay = true
	}
	return cb
}

func compositeNumber(id string, style inputs.NumberInputStyle) *inputs.NumberInput {
	n := inputs.NewNumberInput(id)
	n.SetSpinnerStyle(style)
	return n
}

func compositeChips(id string, vals ...string) *inputs.ChipInput {
	c := inputs.NewChipInput(id)
	c.SetValues(vals)
	return c
}

// TestCompositeFieldsShareFrameHeight: at Medium and Large every composite
// field draws a box as tall as a Button of the same size; at Small the frame's
// 24 box, except the chip fields (ChipInput, Multiple ComboBox), which are one
// Small chip row + 2 × Space(1) = 32 with and without chips. The Spinner
// buttons are squares of the box height with the matching Button Size, and no
// stepper makes a Small NumberInput taller than 24.
func TestCompositeFieldsShareFrameHeight(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		sizes := []struct {
			name string
			size theme.TextInputSize
			btn  theme.ButtonSize
		}{
			{"small", theme.TextInputSizeSmall, theme.ButtonSizeSmall},
			{"medium", theme.TextInputSizeMedium, theme.ButtonSizeMedium},
			{"large", theme.TextInputSizeLarge, theme.ButtonSizeLarge},
		}
		type sized interface {
			core.Widget
			SetSize(theme.TextInputSize)
		}
		cases := []struct {
			name string
			mk   func() sized
			chip bool
		}{
			{"numberinput-plain", func() sized { return compositeNumber("n", inputs.NumberInputPlain) }, false},
			{"numberinput-spinner", func() sized { return compositeNumber("n", inputs.NumberInputSpinner) }, false},
			{"numberinput-adornment", func() sized { return compositeNumber("n", inputs.NumberInputAdornment) }, false},
			{"combobox-select", func() sized { return compositeCombo("cb", "select") }, false},
			{"combobox-autocomplete", func() sized { return compositeCombo("cb", "autocomplete") }, false},
			{"combobox-multiple", func() sized { return compositeCombo("cb", "multiple") }, true},
			{"combobox-multiple-empty", func() sized { return compositeCombo("cb", "multiple-empty") }, true},
			{"colorfield", func() sized { return inputs.NewColorField("cf") }, false},
			{"spacefield", func() sized { return inputs.NewSpaceField("sf") }, false},
			{"chipinput", func() sized { return compositeChips("ci", "ann") }, true},
			{"chipinput-empty", func() sized { return compositeChips("ci") }, true},
		}
		const width = 300
		for _, sz := range sizes {
			want := compositeSmallBox()
			chipWant := compositeChipBox()
			if sz.size != theme.TextInputSizeSmall {
				want = compositeButtonHeight(sz.btn)
				chipWant = want
			}
			for _, tc := range cases {
				w := tc.mk()
				w.SetSize(sz.size)
				img := compositePaint(w, width)
				top, bottom := compositeBoxRows(img, width/2)
				exp := want
				if tc.chip {
					exp = chipWant
				}
				if got := bottom - top + 1; top < 0 || got != exp {
					t.Errorf("%s at %s: box %d tall (rows %d..%d), want %d", tc.name, sz.name, got, top, bottom, exp)
				}
				n, ok := w.(*inputs.NumberInput)
				if !ok {
					continue
				}
				if sz.size == theme.TextInputSizeSmall {
					if h := n.Measure(render.Constraints{}).H; h != want {
						t.Errorf("%s at small: Measure H %d, want %d — a stepper made the field taller", tc.name, h, want)
					}
				}
				if n.SpinnerStyle != inputs.NumberInputSpinner {
					continue
				}
				for _, id := range []string{"n_up", "n_dn"} {
					b := core.FindByID(n, id).(*inputs.Button)
					if bb := b.Bounds(); bb.W != want || bb.H != want {
						t.Errorf("%s at %s: %s is %dx%d, want a %d square", tc.name, sz.name, id, bb.W, bb.H, want)
					}
					if b.Size != sz.btn {
						t.Errorf("%s at %s: %s Button Size %v, want %v", tc.name, sz.name, id, b.Size, sz.btn)
					}
				}
			}
		}
	})
}

// compositeFieldState is one row of the shared-API check: the field specs set
// through the catalog, in order.
type compositeFieldState struct {
	name string
	set  []struct {
		field string
		v     any
	}
}

func compositeStates() []compositeFieldState {
	type fv = struct {
		field string
		v     any
	}
	base := []fv{{"Label", "Name"}, {"HelperText", "Help"}, {"Required", true}}
	return []compositeFieldState{
		{"labelled", base},
		{"error", append(append([]fv{}, base...), fv{"Error", true}, fv{"ErrorText", "Bad"})},
		{"disabled", append(append([]fv{}, base...), fv{"Enabled", false})},
		{"readonly", append(append([]fv{}, base...), fv{"ReadOnly", true})},
	}
}

func compositeApply(t *testing.T, w core.Widget, base string, st compositeFieldState) {
	t.Helper()
	for _, s := range st.set {
		fs, ok := catalog.FieldSpecFor(base, s.field)
		if !ok {
			t.Fatalf("%s: no %s field spec", base, s.field)
		}
		fs.Set(w, s.v)
	}
}

// TestCompositeFieldsShareAPI: every catalog-registered field registers the
// shared FieldSpecs (same names, labels, defaults), and setting the field
// state through the catalog changes the rendered frame — its left border and
// its label row — exactly as it changes a TextInput set up the same way.
func TestCompositeFieldsShareAPI(t *testing.T) {
	sharedFields, sharedFeatures := inputs.FieldSpecs(func(core.Widget) *inputs.TextInput { return nil }, nil)
	shared := append(append([]catalog.FieldSpec{}, sharedFields...), sharedFeatures...)
	bases := []struct {
		base string
		mk   func() core.Widget
	}{
		{"TextInput", func() core.Widget { ti := inputs.NewTextInput("ti"); ti.SetText("1"); return ti }},
		{"NumberInput", func() core.Widget { return inputs.NewNumberInput("n") }},
		{"ComboBox", func() core.Widget { return compositeCombo("cb", "select") }},
		{"ColorField", func() core.Widget { return inputs.NewColorField("cf") }},
		{"ChipInput", func() core.Widget { return compositeChips("ci", "ann") }},
	}
	for _, b := range bases {
		reg, ok := catalog.Get(b.base)
		if !ok {
			t.Fatalf("%s not registered", b.base)
		}
		have := map[string]catalog.FieldSpec{}
		for _, f := range append(append([]catalog.FieldSpec{}, reg.Fields...), reg.Features...) {
			have[f.Name] = f
		}
		for _, s := range shared {
			f, ok := have[s.Name]
			if !ok {
				t.Errorf("%s: no %s field spec", b.base, s.Name)
				continue
			}
			if f.Label != s.Label || f.Default != s.Default || f.Type != s.Type {
				t.Errorf("%s.%s: label %q default %v type %v, want the shared %q %v %v", b.base, s.Name, f.Label, f.Default, f.Type, s.Label, s.Default, s.Type)
			}
		}
	}
	compositeThemes(t, func(t *testing.T) {
		const width = 240
		for _, st := range compositeStates() {
			ref := bases[0].mk()
			compositeApply(t, ref, "TextInput", st)
			refImg := compositePaint(ref, width)
			boxTop, boxBottom := compositeBoxRows(refImg, compositeEdgeX(width))
			if boxTop < 0 {
				t.Fatalf("%s: reference TextInput drew no frame", st.name)
			}
			for _, b := range bases[1:] {
				w := b.mk()
				compositeApply(t, w, b.base, st)
				img := compositePaint(w, width)
				// The left border at the box's vertical middle.
				mid := (boxTop + boxBottom) / 2
				for x := 0; x < 2; x++ {
					if got, want := img.RGBAAt(x, mid), refImg.RGBAAt(x, mid); !compositeNear(got, want, 3) {
						t.Errorf("%s %s: border pixel (%d,%d) = %v, want the TextInput's %v", b.base, st.name, x, mid, got, want)
					}
				}
				// The label row: the floated label in the notch and the top
				// border either side of it.
				bad := 0
				for y := 0; y <= boxTop+1; y++ {
					for x := 0; x < width/2; x++ {
						if !compositeNear(img.RGBAAt(x, y), refImg.RGBAAt(x, y), 3) {
							bad++
						}
					}
				}
				if bad > 0 {
					t.Errorf("%s %s: %d label-row pixels differ from the TextInput's", b.base, st.name, bad)
				}
			}
		}
	})
}

// compositeInkCount counts the inked pixels of r.
func compositeInkCount(img *image.RGBA, r image.Rectangle) int {
	n := 0
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if compositeInk(img.RGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

// compositeSinglePaintInk is the ink count of text painted once in the
// Caption role in col on the ground.
func compositeSinglePaintInk(text string, col color.RGBA) int {
	caption := theme.UIText(theme.UITextStyleCaption)
	capH, capA := theme.UITextMetrics(theme.UITextStyleCaption)
	w := render.MeasureRichText(text, caption) + 8
	s := canvas.NewCPUSurface(w, capH+4)
	s.FillRect(image.Rect(0, 0, w, capH+4), compositeGround())
	render.DrawRichStyledText(s, text, 4, 2+capA, col, caption)
	return compositeInkCount(s.Image(), s.Image().Bounds())
}

// TestNumberSpinnerHelperPaintedOnce: a Spinner NumberInput's helper row is
// painted once, by the frame: its ink matches one Caption paint of the text
// (a doubled paint overprints offset glyph edges and adds ink), and with an
// error the error text replaces it, once.
func TestNumberSpinnerHelperPaintedOnce(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		tok := theme.Active().Tokens
		check := func(n *inputs.NumberInput, text string, col color.RGBA) {
			t.Helper()
			img := compositePaint(n, 280)
			// The up button's rounded right corner clears the last row of
			// its box, so scan the field's right border, not the edge.
			_, boxBottom := compositeBoxRows(img, 280-2*40-2)
			got := compositeInkCount(img, image.Rect(0, boxBottom+1, 280, img.Bounds().Dy()))
			want := compositeSinglePaintInk(text, col)
			if diff := got - want; diff*50 > want || -diff*50 > want {
				t.Errorf("supporting row %q: %d ink pixels, want one Caption paint's %d (±2%%)", text, got, want)
			}
		}
		n := compositeNumber("n", inputs.NumberInputSpinner)
		n.SetRange(0, 100)
		n.SetHelperText("Between 0 and 100")
		check(n, "Between 0 and 100", tok.OnSurfaceVariant)
		n.SetErrorText("Too big")
		n.SetError(true)
		check(n, "Too big", tok.Error)
	})
}

// TestSteppersHideWhenInert: a read-only or disabled Spinner or Adornment
// NumberInput shows no step button and no chevron column — the steppers are
// hidden, so the field paints exactly as a Plain NumberInput in the same
// state — and the Spinner's frame spans the full width.
func TestSteppersHideWhenInert(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		const width = 240
		inert := map[string]func(*inputs.NumberInput){
			"readonly": func(n *inputs.NumberInput) { n.SetReadOnly(true) },
			"disabled": func(n *inputs.NumberInput) { n.SetEnabled(false) },
		}
		for name, apply := range inert {
			plain := compositeNumber("n", inputs.NumberInputPlain)
			apply(plain)
			plainImg := compositePaint(plain, width)
			for _, style := range []inputs.NumberInputStyle{inputs.NumberInputSpinner, inputs.NumberInputAdornment} {
				n := compositeNumber("n", style)
				apply(n)
				img := compositePaint(n, width)
				for _, c := range n.Children() {
					if b, ok := c.(*inputs.Button); ok && b.IsVisible() {
						t.Errorf("style %v %s: step button %s is visible", style, name, b.ID())
					}
				}
				if n.Input().EndAdornment != nil {
					t.Errorf("style %v %s: the chevron column is still in the end slot", style, name)
				}
				if got := n.Input().Bounds().W; got != width {
					t.Errorf("style %v %s: frame W %d, want the full %d", style, name, got, width)
				}
				if img.Bounds() != plainImg.Bounds() {
					t.Errorf("style %v %s: painted %v, Plain painted %v", style, name, img.Bounds(), plainImg.Bounds())
					continue
				}
				bad := 0
				for y := 0; y < img.Bounds().Dy(); y++ {
					for x := 0; x < width; x++ {
						if !compositeNear(img.RGBAAt(x, y), plainImg.RGBAAt(x, y), 3) {
							bad++
						}
					}
				}
				if bad > 0 {
					t.Errorf("style %v %s: %d pixels differ from a Plain field — a stepper glyph still paints", style, name, bad)
				}
			}
		}
	})
}

// compositePeakContrast is the glyph pixel of r farthest from the ground (by
// luminance) and its luminance: the darkest pixel on a light ground, the
// lightest on a dark one.
func compositePeakContrast(img *image.RGBA, r image.Rectangle) (contrast, lum float64) {
	lumOf := func(c color.RGBA) float64 { return 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B) }
	g := lumOf(compositeGround())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			l := lumOf(img.RGBAAt(x, y))
			c := l - g
			if c < 0 {
				c = -c
			}
			if c > contrast {
				contrast, lum = c, l
			}
		}
	}
	return contrast, lum
}

// TestStepperDimsOnlyAtItsLimit: with Min 0 and Max 10, at 10 only + is
// disabled, at 0 only −, at 5 neither; the disabled glyph is fainter than the
// enabled one in both themes — its peak pixel sits closer to the ground, so on
// the Light ground its darkest pixel is lighter (the harness bug painted it
// darker, in full-strength OnSurface).
func TestStepperDimsOnlyAtItsLimit(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		n := compositeNumber("n", inputs.NumberInputSpinner)
		n.SetRange(0, 10)
		up := core.FindByID(n, "n_up").(*inputs.Button)
		dn := core.FindByID(n, "n_dn").(*inputs.Button)
		for _, tc := range []struct {
			v      float64
			up, dn bool
		}{{10, false, true}, {0, true, false}, {5, true, true}} {
			n.SetValue(tc.v)
			if up.Enabled != tc.up || dn.Enabled != tc.dn {
				t.Errorf("value %v: + enabled %v, − enabled %v; want %v, %v", tc.v, up.Enabled, dn.Enabled, tc.up, tc.dn)
			}
		}
		light := !theme.IsDarkGround(theme.Active().Tokens)
		glyph := func(b *inputs.Button) image.Rectangle {
			bb := b.Bounds()
			return image.Rect(bb.X+3, bb.Y+3, bb.X+bb.W-3, bb.Y+bb.H-3)
		}
		n.SetValue(10)
		img := compositePaint(n, 240)
		offC, offL := compositePeakContrast(img, glyph(up))
		onC, onL := compositePeakContrast(img, glyph(dn))
		if offC == 0 || onC == 0 {
			t.Fatalf("no glyph ink: disabled %v enabled %v", offC, onC)
		}
		if offC >= onC {
			t.Errorf("disabled + glyph contrast %.1f, want below the enabled − glyph's %.1f", offC, onC)
		}
		if light && offL <= onL {
			t.Errorf("light: disabled + darkest glyph pixel luminance %.1f, want lighter than the enabled − glyph's %.1f", offL, onL)
		}
	})
}

// TestComboInertNoPopup: a disabled and a read-only ComboBox ignore a click,
// Down, Enter, Alt+Down and SetExpanded / Open; publish nothing; and show no
// chevron, clear ✕ or chip ✕, even hovered. A read-only trigger's text can
// still be selected and copied.
func TestComboInertNoPopup(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		const width = 300
		for _, state := range []string{"disabled", "readonly"} {
			for _, mode := range []string{"select", "autocomplete", "multiple"} {
				cb := compositeCombo("cb", mode)
				if state == "disabled" {
					cb.SetEnabled(false)
				} else {
					cb.SetReadOnly(true)
				}
				published := 0
				cb.SubscribeChanged(func(inputs.ComboChangeEvent) { published++ })
				before := compositePaint(cb, width)
				b := cb.Bounds()
				centre := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				if cb.OnMouseDown != nil {
					cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: centre})
				}
				for _, ev := range []core.KeyEvent{{Key: core.KeyArrowDown}, {Key: core.KeyEnter}, {Key: core.KeyArrowDown, Modifiers: core.ModAlt}} {
					ev := ev
					if cb.OnKeyDown != nil {
						cb.OnKeyDown(&ev)
					}
					ev2 := ev
					if cb.Trigger().OnKeyDown != nil {
						cb.Trigger().OnKeyDown(&ev2)
					}
				}
				cb.SetExpanded(true)
				cb.Open()
				if cb.Expanded() || cb.Popup() != nil {
					t.Errorf("%s %s: the combo opened", state, mode)
				}
				if published != 0 {
					t.Errorf("%s %s: published %d changes", state, mode, published)
				}
				// No chevron or clear ✕: the trailing slot paints nothing.
				if end := cb.Trigger().EndAdornment; end != nil {
					eb := end.Bounds()
					if n := compositeInkCount(before, image.Rect(eb.X, eb.Y, eb.X+eb.W, eb.Y+eb.H)); n > 0 {
						t.Errorf("%s %s: %d ink pixels in the trailing slot — the chevron or clear ✕ shows", state, mode, n)
					}
					if mm := end.Base().OnMouseMove; mm != nil {
						mm(&core.MouseMoveEvent{Pos: render.Point{X: eb.X + eb.W/2, Y: eb.Y + eb.H/2}})
					}
					if h := end.Base().OnHover; h != nil {
						h(&core.HoverEvent{Entered: true})
					}
				}
				// No chip ✕ on hover: hovering a chip changes nothing.
				if start := cb.Trigger().StartAdornment; start != nil {
					sb := start.Bounds()
					if mm := start.Base().OnMouseMove; mm != nil {
						mm(&core.MouseMoveEvent{Pos: render.Point{X: sb.X + 12, Y: sb.Y + sb.H/2}})
					}
				}
				after := compositePaint(cb, width)
				bad := 0
				for y := 0; y < after.Bounds().Dy() && y < before.Bounds().Dy(); y++ {
					for x := 0; x < width; x++ {
						if !compositeNear(after.RGBAAt(x, y), before.RGBAAt(x, y), 3) {
							bad++
						}
					}
				}
				if bad > 0 {
					t.Errorf("%s %s: hovering the trailing slot and a chip changed %d pixels — a ✕ appeared", state, mode, bad)
				}
			}
		}
		// A read-only trigger's value can still be selected and copied.
		clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
		cb := compositeCombo("cb", "select")
		cb.SetSelected(0, true)
		cb.SetReadOnly(true)
		compositePaint(cb, width)
		trig := cb.Trigger()
		trig.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
		if got := trig.SelectedText(); got != "Apple" {
			t.Errorf("read-only trigger Ctrl+A selected %q, want Apple", got)
		}
		trig.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
		if s, _ := clipboard.GetClipboard(); s != "Apple" {
			t.Errorf("read-only trigger Ctrl+C copied %q, want Apple", s)
		}
	})
}

// TestComboStyleFieldsDraw: the ComboBox's style fields reach the drawn
// trigger — BorderColor set to the Error token through the catalog draws at
// the left border, and Fill set to SurfaceHighest draws inside the box.
func TestComboStyleFieldsDraw(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		tok := theme.Active().Tokens
		cb := compositeCombo("cb", "select")
		for name, v := range map[string]any{
			"BorderColor": theme.TokenColor(theme.ColorError),
			"Fill":        theme.TokenColor(theme.ColorSurfaceHighest),
		} {
			fs, ok := catalog.FieldSpecFor("ComboBox", name)
			if !ok {
				t.Fatalf("no ComboBox %s field spec", name)
			}
			fs.Set(cb, v)
		}
		img := compositePaint(cb, 240)
		top, bottom := compositeBoxRows(img, compositeEdgeX(240))
		mid := (top + bottom) / 2
		if got := img.RGBAAt(0, mid); !compositeNear(got, tok.Error, 3) {
			t.Errorf("left border pixel = %v, want the Error token %v", got, tok.Error)
		}
		if got := img.RGBAAt(4, mid); !compositeNear(got, tok.SurfaceHighest, 3) {
			t.Errorf("inside pixel = %v, want the SurfaceHighest fill %v", got, tok.SurfaceHighest)
		}
	})
}

// TestColorFieldStates: a disabled or read-only ColorField opens no picker
// from its swatch; an error shows the frame's 2px Error ring and the error
// text.
func TestColorFieldStates(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		tok := theme.Active().Tokens
		for name, apply := range map[string]func(*inputs.ColorField){
			"disabled": func(f *inputs.ColorField) { f.SetEnabled(false) },
			"readonly": func(f *inputs.ColorField) { f.SetReadOnly(true) },
		} {
			f := inputs.NewColorField("cf")
			apply(f)
			compositePaint(f, 240)
			sw := core.FindByID(f, "cf_sw")
			if sw == nil {
				t.Fatalf("%s: no swatch", name)
			}
			sb := sw.Bounds()
			ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: sb.X + sb.W/2, Y: sb.Y + sb.H/2}}
			sw.Base().OnMouseDown(ev)
			f.DesignActivate()
			if f.DialogOpen() {
				t.Errorf("%s: the swatch opened the picker", name)
			}
		}
		f := inputs.NewColorField("cf")
		f.SetError(true)
		f.SetErrorText("Not a colour")
		img := compositePaint(f, 240)
		// The right-edge column holds only the frame: the error text below
		// it ends well short of that edge.
		top, bottom := compositeBoxRows(img, compositeEdgeX(240))
		mid := (top + bottom) / 2
		for x := 0; x < 2; x++ {
			if got := img.RGBAAt(x, mid); !compositeNear(got, tok.Error, 3) {
				t.Errorf("error ring pixel (%d,%d) = %v, want Error %v (2px ring)", x, mid, got, tok.Error)
			}
		}
		if got := compositeInkCount(img, image.Rect(0, bottom+1, 240, img.Bounds().Dy())); got == 0 {
			t.Error("no error text below the field")
		}
		want := compositeSinglePaintInk("Not a colour", tok.Error)
		if got := compositeInkCount(img, image.Rect(0, bottom+1, 240, img.Bounds().Dy())); got*50 < want*49 || got*50 > want*51 {
			t.Errorf("error row ink %d, want one paint of the error text %d (±2%%)", got, want)
		}
	})
}

// TestChipInputIsAField: a ChipInput with a label, helper and two chips draws
// TextInput's frame — the label in the notch and the helper row match a
// TextInput's, the box is 40 at Medium (32 at Small with or without chips),
// the frame takes the hover outline over a chip, the 2px Primary ring while
// the entry is focused and the 2px Error ring plus the refusal text after a
// refused entry; read-only hides the entry and every ✕; the Filled variant
// draws the Filled look.
func TestChipInputIsAField(t *testing.T) {
	compositeThemes(t, func(t *testing.T) {
		tok := theme.Active().Tokens
		const width = 300
		mk := func() *inputs.ChipInput {
			c := compositeChips("ci", "ann", "bob")
			c.SetLabel("To")
			c.SetHelperText("Press Enter to add")
			return c
		}
		ref := inputs.NewTextInput("ti")
		ref.SetText("x")
		ref.SetLabel("To")
		ref.SetHelperText("Press Enter to add")
		refImg := compositePaint(ref, width)
		refTop, _ := compositeBoxRows(refImg, compositeEdgeX(width))

		c := mk()
		img := compositePaint(c, width)
		top, bottom := compositeBoxRows(img, compositeEdgeX(width))
		if got := bottom - top + 1; got != compositeButtonHeight(theme.ButtonSizeMedium) {
			t.Errorf("box %d tall at %dpx, want 40", got, width)
		}
		if top != refTop {
			t.Errorf("box top %d, want the TextInput's %d (label row)", top, refTop)
		}
		if img.Bounds() != refImg.Bounds() {
			t.Fatalf("painted %v, the TextInput with the same label and helper painted %v", img.Bounds(), refImg.Bounds())
		}
		diff := func(r image.Rectangle) int {
			n := 0
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					if !compositeNear(img.RGBAAt(x, y), refImg.RGBAAt(x, y), 3) {
						n++
					}
				}
			}
			return n
		}
		if n := diff(image.Rect(0, 0, width/2, top+2)); n > 0 {
			t.Errorf("label row: %d pixels differ from the TextInput's notched label", n)
		}
		if n := diff(image.Rect(0, bottom+1, width, img.Bounds().Dy())); n > 0 {
			t.Errorf("helper row: %d pixels differ from the TextInput's Caption helper", n)
		}
		mid := (top + bottom) / 2

		// Hover over a chip: the frame's hover outline.
		chip := core.FindByID(c, "ci-chip-0").(*inputs.Chip)
		chip.Base().OnHover(&core.HoverEvent{Entered: true})
		img = compositePaint(c, width)
		if got := img.RGBAAt(0, mid); !compositeNear(got, tok.OnSurface, 3) {
			t.Errorf("hovered chip: frame border %v, want the hover outline %v", got, tok.OnSurface)
		}
		chip.Base().OnHover(&core.HoverEvent{Entered: false})

		// Focus: the 2px Primary ring.
		entry := core.FindByID(c, "ci-text").(*inputs.TextInput)
		entry.OnFocus(&core.FocusEvent{Gained: true})
		img = compositePaint(c, width)
		for x := 0; x < 2; x++ {
			if got := img.RGBAAt(x, mid); !compositeNear(got, tok.Primary, 3) {
				t.Errorf("focused: ring pixel (%d,%d) = %v, want Primary %v", x, mid, got, tok.Primary)
			}
		}

		// A refused entry: the 2px Error ring and the refusal text.
		c.SetValidator(func(s string) error {
			return errNotAnAddress
		})
		for _, r := range "zed" {
			entry.OnTextInput(r)
		}
		entry.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
		if !c.Invalid() {
			t.Fatal("the refused entry did not mark the field")
		}
		img = compositePaint(c, width)
		for x := 0; x < 2; x++ {
			if got := img.RGBAAt(x, mid); !compositeNear(got, tok.Error, 3) {
				t.Errorf("refused: ring pixel (%d,%d) = %v, want Error %v", x, mid, got, tok.Error)
			}
		}
		want := compositeSinglePaintInk(errNotAnAddress.Error(), tok.Error)
		if got := compositeInkCount(img, image.Rect(0, bottom+1, width, img.Bounds().Dy())); got*50 < want*49 || got*50 > want*51 {
			t.Errorf("refused: error row ink %d, want one paint of the refusal text %d (±2%%)", got, want)
		}
		entry.OnFocus(&core.FocusEvent{Gained: false})

		// Small: 32 with or without chips.
		for _, vals := range [][]string{nil, {"ann"}} {
			s := compositeChips("cs", vals...)
			s.SetSize(theme.TextInputSizeSmall)
			sImg := compositePaint(s, width)
			st, sb := compositeBoxRows(sImg, compositeEdgeX(width))
			if got := sb - st + 1; got != compositeChipBox() {
				t.Errorf("small with %d chips: box %d tall, want %d", len(vals), got, compositeChipBox())
			}
		}

		// Read-only: no entry, no ✕.
		ro := mk()
		ro.SetReadOnly(true)
		if core.FindByID(ro, "ci-text").Base().IsVisible() {
			t.Error("read-only: the entry is visible")
		}
		for _, id := range []string{"ci-chip-0", "ci-chip-1"} {
			if core.FindByID(ro, id).(*inputs.Chip).Deletable {
				t.Errorf("read-only: %s still shows its ✕", id)
			}
		}

		// The Filled variant draws the Filled look: the field's fill.
		fc := compositeChips("cf", "ann")
		if err := catalog.ApplyVariant(fc, "ChipInput", "Filled"); err != nil {
			t.Fatalf("ApplyVariant Filled: %v", err)
		}
		if fc.Variant() != theme.TextInputFilled {
			t.Fatalf("Variant after ApplyVariant Filled = %v", fc.Variant())
		}
		fref := inputs.NewTextInput("tf")
		fref.SetVariant(theme.TextInputFilled)
		fImg, frImg := compositePaint(fc, width), compositePaint(fref, width)
		ft, fb := compositeBoxRows(frImg, compositeEdgeX(width))
		fy := (ft + fb) / 2
		if got, want := fImg.RGBAAt(width-6, fy), frImg.RGBAAt(width-6, fy); !compositeNear(got, want, 3) || !compositeInk(want) {
			t.Errorf("Filled: inside pixel %v, want the Filled TextInput's fill %v", got, want)
		}
	})
}

type chipRefusal string

func (e chipRefusal) Error() string { return string(e) }

const errNotAnAddress = chipRefusal("Not an address")

// TestSpaceFieldForwardsFieldAPI: in Custom mode a SpaceField's Variant, Size
// and Enabled reach both the rung ComboBox and the px NumberInput.
func TestSpaceFieldForwardsFieldAPI(t *testing.T) {
	sf := inputs.NewSpaceField("sf")
	sf.SetSpaceValue(theme.RawSpace(13))
	sf.SetVariant(theme.TextInputFilled)
	sf.SetSize(theme.TextInputSizeSmall)
	sf.SetEnabled(false)
	combo := core.FindByID(sf, "sf_combo").(*inputs.ComboBox)
	num := core.FindByID(sf, "sf_px").(*inputs.NumberInput)
	if !num.IsVisible() {
		t.Fatal("Custom mode should show the px input")
	}
	if combo.Variant() != theme.TextInputFilled || num.Variant() != theme.TextInputFilled {
		t.Errorf("Variant: combo %v, num %v; want Filled for both", combo.Variant(), num.Variant())
	}
	if combo.Size() != theme.TextInputSizeSmall || num.Size() != theme.TextInputSizeSmall {
		t.Errorf("Size: combo %v, num %v; want Small for both", combo.Size(), num.Size())
	}
	if combo.Enabled() || num.Enabled() {
		t.Errorf("Enabled: combo %v, num %v; want false for both", combo.Enabled(), num.Enabled())
	}
	if sf.Variant() != theme.TextInputFilled || sf.Enabled() {
		t.Errorf("SpaceField getters: Variant %v Enabled %v", sf.Variant(), sf.Enabled())
	}
}
