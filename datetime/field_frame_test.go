package datetime

// Plan 693: DateField, TimeField, DateTimeField and the range pickers' fields
// draw through TextInput's frame — no hand-drawn chrome, the same variants,
// sizes, states and API as every other field. Every test runs in Light and
// Dark on a CPU surface pre-filled with the ground token.

import (
	"image"
	"image/color"
	"math"
	"sort"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// frameThemes runs fn under Light and Dark, restoring the theme active before
// it.
func frameThemes(t *testing.T, fn func(t *testing.T, tok theme.Tokens)) {
	t.Helper()
	for _, th := range []struct {
		name string
		mk   func() *theme.Theme
	}{{"light", themes.Light}, {"dark", themes.Dark}} {
		t.Run(th.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(th.mk())
			defer theme.SetTheme(prev)
			fn(t, theme.Active().Tokens)
		})
	}
}

func frameGround() color.RGBA { return theme.Active().Tokens.SurfaceDim }

// frameDue is the value every frame test shows: "11/27/2026" in the default
// short-date layout.
var frameDue = time.Date(2026, time.November, 27, 0, 0, 0, 0, time.Local)

// framePaint lays w out at r and paints it on a surface of r's extent (plus
// r's offset) pre-filled with the ground token.
func framePaint(w core.Widget, r render.Rect) *image.RGBA {
	w.Layout(r)
	s := canvas.NewCPUSurface(r.X+r.W, r.Y+r.H)
	s.FillRect(s.Bounds(), frameGround())
	w.Draw(s)
	return s.Image()
}

func frameNear(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol && d(a.A, b.A) <= tol
}

// frameBoxRows is the first and last row in column x that differs from the
// ground: the frame's top and bottom edge when x is clear of the label, the
// helper and the rounded corners.
func frameBoxRows(img *image.RGBA, x int) (top, bottom int) {
	top, bottom = -1, -1
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		if !frameNear(img.RGBAAt(x, y), frameGround(), 2) {
			if top < 0 {
				top = y
			}
			bottom = y
		}
	}
	return top, bottom
}

// frameContrast is the largest luminance distance from the ground inside r:
// how strongly the ink there stands out, in Light and Dark alike.
func frameContrast(img *image.RGBA, r image.Rectangle) float64 {
	lum := func(c color.RGBA) float64 { return 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B) }
	g := lum(frameGround())
	best := 0.0
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if d := math.Abs(lum(img.RGBAAt(x, y)) - g); d > best {
				best = d
			}
		}
	}
	return best
}

// frameDiff counts the pixels outside skip where a and b differ.
func frameDiff(a, b *image.RGBA, skip image.Rectangle) (n int, first image.Point) {
	first = image.Pt(-1, -1)
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if image.Pt(x, y).In(skip) {
				continue
			}
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				if n == 0 {
					first = image.Pt(x, y)
				}
				n++
			}
		}
	}
	return n, first
}

// valueArea is the content rect the frame laid the segments out at, grown by
// a pixel for glyph anti-aliasing: the one region where a field and a
// TextInput differ by design.
func valueArea(f *segmentedField) image.Rectangle {
	b := f.view.Bounds()
	return image.Rect(b.X-1, b.Y-1, b.X+b.W+1, b.Y+b.H+1)
}

// frameRef is the TextInput a field is compared against: the same label,
// helper, variant and Size, and a value (so its label floats, as the
// segments float the field's).
func frameRef(label, helper string, v theme.TextInputVariant, sz theme.TextInputSize) *inputs.TextInput {
	ti := inputs.NewTextInput("ref")
	ti.SetLabel(label)
	ti.SetHelperText(helper)
	ti.SetText("x")
	ti.SetVariant(v)
	ti.SetSize(sz)
	return ti
}

// frameFields builds a DateField, TimeField and DateTimeField, each with a
// value.
func frameFields() []struct {
	name string
	w    core.Widget
	seg  *segmentedField
} {
	d := NewDateField("due-d")
	d.SetValue(frameDue)
	tf := NewTimeField("due-t")
	tf.SetValue(time.Date(2026, 1, 1, 14, 30, 0, 0, time.UTC))
	dt := NewDateTimeField("due-dt")
	dt.SetValue(time.Date(2026, time.November, 27, 14, 30, 0, 0, time.UTC))
	return []struct {
		name string
		w    core.Widget
		seg  *segmentedField
	}{
		{"DateField", d, d.segmentedField},
		{"TimeField", tf, tf.segmentedField},
		{"DateTimeField", dt, dt.segmentedField},
	}
}

// TestDateFieldsDrawThroughFrame: a DateField, TimeField and DateTimeField
// with a label, helper text and a value render, outside the value area, the
// pixels an Outlined TextInput with the same label, helper and Size renders
// at the same bounds — ring, notch gap, label row and helper row. The box is
// 40 / 24 / 48 at Medium / Small / Large with the segments' Body line centred
// in it (4 / 4 at Small); a labelled Small Filled field keeps its Caption
// label row above the box, as a TextInput does; TimeField is as tall as
// DateField.
func TestDateFieldsDrawThroughFrame(t *testing.T) {
	frameThemes(t, func(t *testing.T, tok theme.Tokens) {
		sizes := []struct {
			name string
			size theme.TextInputSize
			box  int
		}{
			{"medium", theme.TextInputSizeMedium, tok.Space(10)},
			{"small", theme.TextInputSizeSmall, tok.Space(6)},
			{"large", theme.TextInputSizeLarge, tok.Space(12)},
		}
		for _, sz := range sizes {
			heights := map[string]int{}
			for _, tc := range frameFields() {
				what := tc.name + " " + sz.name
				tc.seg.SetLabel("Due")
				tc.seg.SetHelperText("Pick a date")
				tc.seg.SetSize(sz.size)
				m := tc.w.Measure(render.Constraints{})
				heights[tc.name] = m.H
				r := render.Rect{X: 10, Y: 6, W: m.W, H: m.H}
				img := framePaint(tc.w, r)

				ref := frameRef("Due", "Pick a date", theme.TextInputOutlined, sz.size)
				if rm := ref.Measure(render.Constraints{}); rm.H != m.H {
					t.Errorf("%s: measured %d tall, the TextInput with the same label, helper and Size %d", what, m.H, rm.H)
				}
				refImg := framePaint(ref, r)
				if n, at := frameDiff(img, refImg, valueArea(tc.seg)); n > 0 {
					t.Errorf("%s: %d pixels outside the value area differ from the Outlined TextInput's (first at %v: %v, want %v)",
						what, n, at, img.RGBAAt(at.X, at.Y), refImg.RGBAAt(at.X, at.Y))
				}

				top, bottom := frameBoxRows(img, r.X+r.W-8)
				if got := bottom - top + 1; got != sz.box {
					t.Errorf("%s: box %d tall, want %d", what, got, sz.box)
				}
				v := tc.seg.view.Bounds()
				if v.H != render.UITextHeight {
					t.Errorf("%s: value area %d tall, want one Body line %d", what, v.H, render.UITextHeight)
				}
				above, below := v.Y-top, bottom+1-(v.Y+v.H)
				if want := (sz.box - render.UITextHeight) / 2; above != want || below != sz.box-render.UITextHeight-want {
					t.Errorf("%s: value line sits %d / %d inside the box, want %d / %d", what, above, below, want, sz.box-render.UITextHeight-want)
				}
			}
			if heights["TimeField"] != heights["DateField"] {
				t.Errorf("%s: TimeField %d tall, DateField %d (no extra unit)", sz.name, heights["TimeField"], heights["DateField"])
			}
		}

		// A labelled Small Filled field: the Caption label row above the 24
		// box, the TextInput's pixels there.
		f := NewDateField("sf")
		f.SetValue(frameDue)
		f.SetLabel("Due")
		f.SetVariant(theme.TextInputFilled)
		f.SetSize(theme.TextInputSizeSmall)
		m := f.Measure(render.Constraints{})
		r := render.Rect{W: m.W, H: m.H}
		img := framePaint(f, r)
		ref := frameRef("Due", "", theme.TextInputFilled, theme.TextInputSizeSmall)
		if rm := ref.Measure(render.Constraints{}); rm.H != m.H {
			t.Errorf("small filled: %d tall, the TextInput %d", m.H, rm.H)
		}
		refImg := framePaint(ref, r)
		top, bottom := frameBoxRows(img, r.W-8)
		refTop, _ := frameBoxRows(refImg, r.W-8)
		if got := bottom - top + 1; got != tok.Space(6) {
			t.Errorf("small filled: box %d tall, want 24", got)
		}
		if top <= 0 || top != refTop {
			t.Errorf("small filled: box top %d, want the TextInput's %d (a label row above the box)", top, refTop)
		}
		if n, at := frameDiff(img, refImg, image.Rect(0, top, r.W, r.H)); n > 0 {
			t.Errorf("small filled: %d label-row pixels differ from the TextInput's (first at %v)", n, at)
		}
		if frameContrast(img, image.Rect(0, 0, r.W, top)) < 40 {
			t.Error("small filled: no label ink above the box")
		}
	})
}

// TestDateFieldVariants: ApplyVariant Filled draws the Filled frame (the
// fill, the underline, the label inside the fill), Bare the cell face with
// the 2px ring only when focused or in error, and the three fields ship
// exactly TextInput's field variants (names and summaries), and nothing
// else.
func TestDateFieldVariants(t *testing.T) {
	frameThemes(t, func(t *testing.T, tok theme.Tokens) {
		// The field faces: the builtins that pin the frame's Variant. (A
		// TextInput also ships Password, which pins Type — a text shape, not
		// a field face.)
		builtins := func(base string) []string {
			var out []string
			for _, v := range catalog.VariantsFor(base) {
				if !v.BuiltIn || len(v.FieldOverrides) != 1 || v.FieldOverrides[0].Field != "Variant" {
					continue
				}
				out = append(out, v.Name+": "+v.Summary)
			}
			sort.Strings(out)
			return out
		}
		want := builtins("TextInput")
		if len(want) == 0 {
			t.Fatal("TextInput has no builtin variants")
		}
		for _, base := range []string{"DateField", "TimeField", "DateTimeField"} {
			got := builtins(base)
			if all := catalog.VariantsFor(base); len(all) != len(got) {
				t.Errorf("%s ships %d variants, want only the %d field faces", base, len(all), len(got))
			}
			if len(got) != len(want) {
				t.Errorf("%s variants = %v, want TextInput's %v", base, got, want)
				continue
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("%s variants = %v, want TextInput's %v", base, got, want)
					break
				}
			}
		}

		// Filled: the Filled TextInput's fill and underline, the label inside
		// the fill (nothing above the box).
		f := NewDateField("fv")
		f.SetValue(frameDue)
		f.SetLabel("Due")
		if err := catalog.ApplyVariant(f, "DateField", "Filled"); err != nil {
			t.Fatalf("ApplyVariant Filled: %v", err)
		}
		if f.Variant() != theme.TextInputFilled {
			t.Fatalf("Variant after Filled = %v", f.Variant())
		}
		m := f.Measure(render.Constraints{})
		r := render.Rect{W: m.W, H: m.H}
		img := framePaint(f, r)
		ref := frameRef("", "", theme.TextInputFilled, theme.TextInputSizeMedium)
		refImg := framePaint(ref, r)
		top, bottom := frameBoxRows(img, r.W-8)
		if top != 0 || bottom-top+1 != tok.Space(10) {
			t.Errorf("filled: box rows %d..%d, want a 40 box from the top (label inside the fill)", top, bottom)
		}
		mid := (top + bottom) / 2
		if got, want := img.RGBAAt(r.W-8, mid), refImg.RGBAAt(r.W-8, mid); got != want || frameNear(want, frameGround(), 2) {
			t.Errorf("filled: fill %v, want the Filled TextInput's %v", got, want)
		}
		if got, want := img.RGBAAt(r.W/2, bottom), refImg.RGBAAt(r.W/2, bottom); got != want {
			t.Errorf("filled: underline %v, want the Filled TextInput's %v", got, want)
		}
		v := f.view.Bounds()
		if frameContrast(img, image.Rect(v.X, top, r.W/2, v.Y)) < 40 {
			t.Error("filled: no label ink inside the fill above the value")
		}

		// Bare: no ring at rest, the 2px ring when focused or in error.
		b := NewDateField("bv")
		b.SetValue(frameDue)
		if err := catalog.ApplyVariant(b, "DateField", "Bare"); err != nil {
			t.Fatalf("ApplyVariant Bare: %v", err)
		}
		if b.Variant() != theme.TextInputBare {
			t.Fatalf("Variant after Bare = %v", b.Variant())
		}
		bm := b.Measure(render.Constraints{})
		br := render.Rect{W: bm.W, H: bm.H}
		ring := func(img *image.RGBA) [2]color.RGBA {
			return [2]color.RGBA{img.RGBAAt(0, bm.H/2), img.RGBAAt(1, bm.H/2)}
		}
		if got := ring(framePaint(b, br)); !frameNear(got[0], frameGround(), 2) || !frameNear(got[1], frameGround(), 2) {
			t.Errorf("bare at rest: edge %v, want the ground (no ring)", got)
		}
		b.OnFocus(&core.FocusEvent{Gained: true})
		for i, px := range ring(framePaint(b, br)) {
			if !frameNear(px, tok.Primary, 3) {
				t.Errorf("bare focused: ring pixel %d = %v, want Primary %v", i, px, tok.Primary)
			}
		}
		b.OnFocus(&core.FocusEvent{Gained: false})
		b.SetError(true)
		for i, px := range ring(framePaint(b, br)) {
			if !frameNear(px, tok.Error, 3) {
				t.Errorf("bare in error: ring pixel %d = %v, want Error %v", i, px, tok.Error)
			}
		}
	})
}

// TestDateFieldStates: hover darkens the ring to OnSurface; read-only shows
// the OutlineVariant ring, refuses digits, Up / Down cycling and Backspace /
// Delete clearing (the field has no clear adornment to refuse), still moves
// between segments, and does not hover; disabled dims the value, the label
// and the helper row, which stays; error shows the 2px Error ring and the
// error text, as a TextInput in error does.
func TestDateFieldStates(t *testing.T) {
	frameThemes(t, func(t *testing.T, tok theme.Tokens) {
		mk := func() *DateField {
			f := NewDateField("st")
			f.SetValue(frameDue)
			f.SetLabel("Due")
			f.SetHelperText("Pick a date")
			return f
		}
		f := mk()
		m := f.Measure(render.Constraints{})
		r := render.Rect{W: m.W, H: m.H}
		img := framePaint(f, r)
		top, bottom := frameBoxRows(img, r.W-8)
		mid := (top + bottom) / 2
		if got := img.RGBAAt(0, mid); !frameNear(got, tok.Outline, 3) {
			t.Errorf("rest: ring %v, want Outline %v", got, tok.Outline)
		}

		// Hover, over the segments: the frame's hover outline.
		f.view.OnHover(&core.HoverEvent{Entered: true})
		if got := framePaint(f, r).RGBAAt(0, mid); !frameNear(got, tok.OnSurface, 3) {
			t.Errorf("hovered: ring %v, want OnSurface %v", got, tok.OnSurface)
		}
		f.view.OnHover(&core.HoverEvent{Entered: false})

		// Read-only.
		ro := mk()
		ro.SetReadOnly(true)
		roImg := framePaint(ro, r)
		if got := roImg.RGBAAt(0, mid); !frameNear(got, tok.OutlineVariant, 3) {
			t.Errorf("read-only: ring %v, want OutlineVariant %v", got, tok.OutlineVariant)
		}
		ro.view.OnHover(&core.HoverEvent{Entered: true})
		if got := framePaint(ro, r).RGBAAt(0, mid); !frameNear(got, tok.OutlineVariant, 3) {
			t.Errorf("read-only hovered: ring %v, want the unhovered OutlineVariant %v", got, tok.OutlineVariant)
		}
		ro.OnFocus(&core.FocusEvent{Gained: true})
		start := ro.focused
		for _, r := range "15" {
			ro.OnTextInput(r)
		}
		for _, k := range []core.Key{core.KeyArrowUp, core.KeyArrowDown, core.KeyBackspace, core.KeyDelete} {
			ro.OnKeyDown(&core.KeyEvent{Key: k})
		}
		if !ro.Value().Equal(frameDue) {
			t.Errorf("read-only: value %v after typing, cycling and clearing, want %v", ro.Value(), frameDue)
		}
		ro.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
		if ro.focused == start {
			t.Error("read-only: Right did not move to the next segment")
		}

		// Disabled: value, label and helper dimmed; the helper row stays.
		dis := mk()
		dis.SetEnabled(false)
		if dm := dis.Measure(render.Constraints{}); dm.H != m.H {
			t.Errorf("disabled: %d tall, want %d (the helper row stays)", dm.H, m.H)
		}
		disImg := framePaint(dis, r)
		v := f.view.Bounds()
		regions := []struct {
			what string
			rect image.Rectangle
		}{
			{"value", image.Rect(v.X, v.Y, v.X+v.W, v.Y+v.H)},
			{"label", image.Rect(v.X, 0, r.W/2, top)},
			{"helper", image.Rect(0, bottom+1, r.W, r.H)},
		}
		for _, rg := range regions {
			on, off := frameContrast(img, rg.rect), frameContrast(disImg, rg.rect)
			if off == 0 {
				t.Errorf("disabled: the %s is not shown", rg.what)
			}
			if off >= on {
				t.Errorf("disabled: %s contrast %.0f, want under the enabled field's %.0f", rg.what, off, on)
			}
		}

		// Error: the 2px Error ring and the error text, as a TextInput in
		// error paints them.
		e := mk()
		e.SetErrorText("Too early")
		e.SetError(true)
		eImg := framePaint(e, r)
		for x := 0; x < 2; x++ {
			if got := eImg.RGBAAt(x, mid); !frameNear(got, tok.Error, 3) {
				t.Errorf("error: ring pixel (%d,%d) = %v, want Error %v", x, mid, got, tok.Error)
			}
		}
		ref := frameRef("Due", "Pick a date", theme.TextInputOutlined, theme.TextInputSizeMedium)
		ref.SetErrorText("Too early")
		ref.SetError(true)
		refImg := framePaint(ref, r)
		if n, at := frameDiff(eImg, refImg, valueArea(e.segmentedField)); n > 0 {
			t.Errorf("error: %d pixels outside the value area differ from the TextInput in error (first at %v)", n, at)
		}
	})
}

// TestDateFieldClickPicksSegment: a press over the day segment of
// "11/27/2026", delivered as the dispatcher would (to the segments, then up
// the parent chain), focuses the day segment in every variant and size: the
// hit test reads the content rect the frame laid out, not a fixed inset.
func TestDateFieldClickPicksSegment(t *testing.T) {
	frameThemes(t, func(t *testing.T, tok theme.Tokens) {
		for _, v := range []theme.TextInputVariant{theme.TextInputOutlined, theme.TextInputFilled, theme.TextInputBare} {
			for _, sz := range []theme.TextInputSize{theme.TextInputSizeSmall, theme.TextInputSizeMedium, theme.TextInputSizeLarge} {
				f := NewDateField("ck")
				f.SetFormat("01/02/2006")
				f.SetValue(frameDue)
				f.SetLabel("Due")
				f.SetVariant(v)
				f.SetSize(sz)
				m := f.Measure(render.Constraints{})
				f.Layout(render.Rect{X: 30, Y: 20, W: m.W, H: m.H})

				day := -1
				x := f.view.Bounds().X
				var dayX int
				for i, s := range f.segments {
					w := render.MeasureUITextWidth(f.segmentText(i, s))
					if s.kind == segDay {
						day, dayX = i, x+w/2
						break
					}
					x += w
				}
				if day < 0 {
					t.Fatal("no day segment in 01/02/2006")
				}
				vb := f.view.Bounds()
				ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: dayX, Y: vb.Y + vb.H/2}}
				var hit core.Widget = f.view
				for w := hit; w != nil && !ev.Handled; w = w.Parent() {
					if cb := w.Base().OnMouseDown; cb != nil {
						cb(ev)
					}
				}
				if !ev.Handled || f.focused != day {
					t.Errorf("variant %v size %v: click at x=%d focused segment %d (handled %v), want the day segment %d",
						v, sz, dayX, f.focused, ev.Handled, day)
				}
			}
		}
	})
}

// TestDateFieldCatalogAPI: the DateField registration carries
// inputs.FieldSpecs' names and no Disabled or Bare, and Enabled=false or
// ReadOnly=true set through the catalog changes the render as it does for a
// TextInput.
func TestDateFieldCatalogAPI(t *testing.T) {
	frameThemes(t, func(t *testing.T, tok theme.Tokens) {
		fields, features := inputs.FieldSpecs(func(core.Widget) *inputs.TextInput { return nil }, nil)
		spec, ok := catalog.Get("DateField")
		if !ok {
			t.Fatal("DateField is not in the catalog")
		}
		have := map[string]bool{}
		for _, f := range append(append(append([]catalog.FieldSpec{}, spec.Fields...), spec.Features...), spec.Style...) {
			have[f.Name] = true
		}
		for _, f := range append(append([]catalog.FieldSpec{}, fields...), features...) {
			if !have[f.Name] {
				t.Errorf("DateField registration lacks the shared spec %q", f.Name)
			}
		}
		for _, gone := range []string{"Disabled", "Bare"} {
			if have[gone] {
				t.Errorf("DateField still registers %q", gone)
			}
		}

		tiSpec, _ := catalog.Get("TextInput")
		set := func(s catalog.Widget, w core.Widget, name string, v any) {
			t.Helper()
			fs, ok := s.LookupField(name)
			if !ok {
				t.Fatalf("%s: no %s spec", s.Name, name)
			}
			fs.Set(w, v)
		}
		for _, c := range []struct {
			name string
			v    any
		}{{"Enabled", false}, {"ReadOnly", true}} {
			f := NewDateField("cat")
			f.SetValue(frameDue)
			f.SetLabel("Due")
			f.SetHelperText("Pick a date")
			m := f.Measure(render.Constraints{})
			r := render.Rect{W: m.W, H: m.H}
			before := framePaint(f, r)
			set(spec, f, c.name, c.v)
			after := framePaint(f, r)
			ref := frameRef("Due", "Pick a date", theme.TextInputOutlined, theme.TextInputSizeMedium)
			set(tiSpec, ref, c.name, c.v)
			refImg := framePaint(ref, r)
			if n, _ := frameDiff(before, after, valueArea(f.segmentedField)); n == 0 {
				t.Errorf("%s=%v through the catalog did not change the render", c.name, c.v)
			}
			if n, at := frameDiff(after, refImg, valueArea(f.segmentedField)); n > 0 {
				t.Errorf("%s=%v: %d pixels outside the value area differ from the TextInput's (first at %v)", c.name, c.v, n, at)
			}
		}
	})
}

// TestRangePickerFieldsFollowPicker: a Desktop DateRangePicker's Variant,
// Size, ReadOnly and Enabled reach both its fields (their Start / End labels
// stay), as do the Time and DateTime range pickers' and both flavours of the
// responsive picker's; the catalog's range-picker features drive the same.
func TestRangePickerFieldsFollowPicker(t *testing.T) {
	frameThemes(t, func(t *testing.T, tok theme.Tokens) {
		check := func(what string, fs []*segmentedField, v theme.TextInputVariant, sz theme.TextInputSize, ro, en bool) {
			t.Helper()
			if len(fs) == 0 {
				t.Fatalf("%s: no fields", what)
			}
			for i, f := range fs {
				if f.Variant() != v || f.Size() != sz || f.ReadOnly() != ro || f.Enabled() != en {
					t.Errorf("%s field %d: variant %v size %v read-only %v enabled %v, want %v %v %v %v",
						what, i, f.Variant(), f.Size(), f.ReadOnly(), f.Enabled(), v, sz, ro, en)
				}
			}
		}

		d := NewDateRangePickerDesktop("rp")
		d.SetVariant(theme.TextInputFilled)
		d.SetSize(theme.TextInputSizeSmall)
		d.SetReadOnly(true)
		desk := []*segmentedField{d.StartField.segmentedField, d.EndField.segmentedField}
		check("desktop", desk, theme.TextInputFilled, theme.TextInputSizeSmall, true, true)
		if d.StartField.Label() != "Start" || d.EndField.Label() != "End" {
			t.Errorf("labels %q / %q, want Start / End", d.StartField.Label(), d.EndField.Label())
		}
		d.SetEnabled(false)
		check("desktop disabled", desk, theme.TextInputFilled, theme.TextInputSizeSmall, true, false)
		if d.Variant() != theme.TextInputFilled || d.Size() != theme.TextInputSizeSmall || !d.ReadOnly() || d.Enabled() {
			t.Error("desktop: the picker's getters do not report what was set")
		}

		tp := NewTimeRangePicker("tp")
		tp.SetVariant(theme.TextInputBare)
		tp.SetSize(theme.TextInputSizeLarge)
		check("time", []*segmentedField{tp.StartField.segmentedField, tp.EndField.segmentedField}, theme.TextInputBare, theme.TextInputSizeLarge, false, true)

		dtp := NewDateTimeRangePicker("dtp")
		dtp.SetReadOnly(true)
		dtp.SetEnabled(false)
		check("date-time", []*segmentedField{dtp.StartField.segmentedField, dtp.EndField.segmentedField}, theme.TextInputOutlined, theme.TextInputSizeMedium, true, false)

		// The catalog's responsive picker: both flavours follow.
		spec, _ := catalog.Get("DateRangePicker")
		auto := spec.New("auto").(*DateRangePicker)
		for _, c := range []struct {
			name string
			v    any
		}{{"Variant", theme.TextInputFilled}, {"Size", theme.TextInputSizeLarge}, {"ReadOnly", true}} {
			fs, ok := spec.LookupField(c.name)
			if !ok {
				t.Fatalf("DateRangePicker: no %s feature", c.name)
			}
			fs.Set(auto, c.v)
			if got := fs.Get(auto); got != c.v {
				t.Errorf("DateRangePicker %s Get = %v, want %v", c.name, got, c.v)
			}
		}
		var all []*segmentedField
		for _, part := range auto.parts {
			all = append(all, part.(*DateRangePicker).fields()...)
		}
		if len(all) != 3 {
			t.Fatalf("auto: %d fields across the flavours, want 3 (Mobile summary + Desktop start and end)", len(all))
		}
		check("auto", all, theme.TextInputFilled, theme.TextInputSizeLarge, true, true)
	})
}
