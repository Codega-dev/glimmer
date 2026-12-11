package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// This file is package inputs_test so it can build the real default theme
// (themes imports inputs; see textinput_required_test.go).

// typeTheme installs the default light theme at base (0 keeps the default 18)
// and restores the previous theme after the test.
func typeTheme(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	tk := themes.LightTokens()
	if base > 0 {
		tk.BaseFontSize = base
	}
	theme.SetTheme(themes.Build(tk))
}

func typeField(v theme.TextInputVariant, label, helper string) *inputs.TextInput {
	ti := inputs.NewTextInput("f")
	ti.SetVariant(v)
	if label != "" {
		ti.SetLabel(label)
	}
	if helper != "" {
		ti.SetHelperText(helper)
	}
	return ti
}

func typeHeight(ti *inputs.TextInput) int { return ti.Measure(render.Constraints{}).H }

// typePaint lays ti out at its natural height and w wide and paints it on a
// fresh CPU surface.
func typePaint(ti *inputs.TextInput, w int) *image.RGBA {
	h := typeHeight(ti)
	ti.Layout(render.Rect{W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	ti.Draw(s)
	return s.Image()
}

// typeSameRect reports the first pixel of r that differs between got and want.
func typeSameRect(t *testing.T, what string, got, want *image.RGBA, r image.Rectangle) {
	t.Helper()
	r = r.Intersect(got.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if g, w := got.RGBAAt(x, y), want.RGBAAt(x, y); g != w {
				t.Errorf("%s: pixel (%d,%d) = %v, want the role reference's %v (rect %v)", what, x, y, g, w, r)
				return
			}
		}
	}
}

func typeCaption() (render.TextAttr, int, int) {
	h, a := theme.UITextMetrics(theme.UITextStyleCaption)
	return theme.UIText(theme.UITextStyleCaption), h, a
}

// TestTextInputRolesAtDefault pins the field's text roles at the default theme:
// the floated label and the helper row are the Caption role (line height,
// reserve and pixels), and the resting label is the Body role.
func TestTextInputRolesAtDefault(t *testing.T) {
	typeTheme(t, 0)
	caption, capH, capA := typeCaption()

	if got := typeHeight(typeField(theme.TextInputOutlined, "", "")); got != 40 {
		t.Errorf("Outlined unlabelled = %d, want 40", got)
	}
	// Plan 690: one height per size, so a Medium Filled field is the Medium
	// button's 40 with or without a label (4 / 14 / 16 / 6 labelled).
	if got := typeHeight(typeField(theme.TextInputFilled, "", "")); got != 40 {
		t.Errorf("Filled unlabelled = %d, want 40", got)
	}
	if got := typeHeight(typeField(theme.TextInputBare, "", "")); got != 20 {
		t.Errorf("Bare unlabelled = %d, want 20", got)
	}
	reserve := (capH + 1) / 2
	labelled := typeHeight(typeField(theme.TextInputOutlined, "Project name", ""))
	if want := 40 + reserve; labelled != want || want != 47 {
		t.Errorf("Outlined labelled = %d, want 40 + (Caption line %d + 1)/2 = %d (expected 47)", labelled, capH, want)
	}
	withHelper := typeHeight(typeField(theme.TextInputOutlined, "Project name", "Lowercase"))
	if want := 40 + reserve + capH + 2; withHelper != want || want != 63 {
		t.Errorf("Outlined labelled with helper = %d, want %d + Caption line + 2 = %d (expected 63)", withHelper, 40+reserve, want)
	}
	filledHelper := typeHeight(typeField(theme.TextInputFilled, "Project name", "Lowercase"))
	if want := 40 + capH + 2; filledHelper != want || want != 56 {
		t.Errorf("Filled labelled with helper = %d, want 40 + Caption line + 2 = %d (expected 56)", filledHelper, want)
	}
	if got := typeHeight(typeField(theme.TextInputFilled, "Project name", "")); got != 40 {
		t.Errorf("Filled labelled = %d, want 40 (every Medium Filled field is the same height)", got)
	}

	tok := theme.Active().Tokens
	padL := tok.Space(4)
	const w = 240

	// Focused and floated: the label is Caption, centred on the top border
	// over its notch; the helper row below the field is Caption too.
	ti := typeField(theme.TextInputOutlined, "Project name", "Lowercase")
	ti.SetFocused(true)
	got := typePaint(ti, w)

	ref := canvas.NewCPUSurface(got.Bounds().Dx(), got.Bounds().Dy())
	labelW := render.MeasureRichText("Project name", caption) + 4
	notch := image.Rect(padL-2, 0, padL-2+labelW, capH)
	// The notch is a cleared gap (Plan 678): the reference leaves it
	// transparent, as the field's own layer does.
	floatY := reserve - capH/2 + capA
	render.DrawRichStyledText(ref, "Project name", padL, floatY, tok.Primary, caption)
	helperTop := reserve + 40
	render.DrawRichStyledText(ref, "Lowercase", padL, helperTop+capA, tok.OnSurfaceVariant, caption)
	refImg := ref.Image()
	typeSameRect(t, "floated label row", got, refImg, notch)
	typeSameRect(t, "helper row", got, refImg, image.Rect(0, helperTop, w, helperTop+capH))

	// Resting: an unfocused empty field paints its label inside the field in
	// the Body role, at the value's baseline.
	rest := typeField(theme.TextInputOutlined, "Project name", "")
	got = typePaint(rest, w)
	body := theme.UIText(theme.UITextStyleBody)
	bodyH, bodyA := theme.UITextMetrics(theme.UITextStyleBody)
	pad := theme.FieldPadding(tok)
	top := reserve + pad.Top
	restRect := image.Rect(padL-2, top, padL+render.MeasureRichText("Project name", body)+2, top+bodyH)
	ref = canvas.NewCPUSurface(got.Bounds().Dx(), got.Bounds().Dy())
	// The outlined body is transparent (Plan 678): nothing under the label.
	render.DrawRichStyledText(ref, "Project name", padL, top+bodyA, tok.OnSurfaceVariant, body)
	typeSameRect(t, "resting label row", got, ref.Image(), restRect)
}

// TestTextInputFollowsBaseFontSize: at BaseFontSize 22 the field keeps the
// Medium floor while the Body line fits it (Plan 690: one height per size,
// the Medium button's), the helper row grows with Caption, and the notch is
// the Caption label's width.
func TestTextInputFollowsBaseFontSize(t *testing.T) {
	typeTheme(t, 22)
	caption, capH, _ := typeCaption()
	bodyH, _ := theme.UITextMetrics(theme.UITextStyleBody)

	want := 40
	if grown := bodyH + 2*theme.Active().Tokens.Space(1); grown > want {
		want = grown
	}
	if got := typeHeight(typeField(theme.TextInputOutlined, "", "")); got != want {
		t.Errorf("Outlined at base 22 = %d, want max(Medium floor 40, Body line %d + 2 × Space(1)) = %d", got, bodyH, want)
	}
	labelled := typeHeight(typeField(theme.TextInputOutlined, "Name", ""))
	withHelper := typeHeight(typeField(theme.TextInputOutlined, "Name", "Lowercase"))
	if got, want := withHelper-labelled, capH+2; got != want {
		t.Errorf("helper row at base 22 = %d, want Caption line + 2 = %d", got, want)
	}
	two := typeField(theme.TextInputOutlined, "Name", "Lowercase letters\nand digits")
	if got, want := typeHeight(two)-labelled, 2*capH+2; got != want {
		t.Errorf("two-line helper row at base 22 = %d, want 2 × Caption line + 2 = %d", got, want)
	}

	// The notch: the run of cleared (transparent) pixels that interrupts the
	// top border. Its ends are the 2px halo either side of the label, so the
	// label's own ink never reaches them.
	ti := typeField(theme.TextInputOutlined, "Name", "")
	ti.SetFocused(true)
	img := typePaint(ti, 240)
	tok := theme.Active().Tokens
	borderY := (capH + 1) / 2
	isFill := func(c color.RGBA) bool { return c.A == 0 }
	first, last := -1, -1
	for x := tok.Space(2); x < 200; x++ {
		if isFill(img.RGBAAt(x, borderY)) {
			if first < 0 {
				first = x
			}
			last = x
		}
	}
	if first < 0 {
		t.Fatal("no notch found in the top border")
	}
	if got, want := last-first+1, render.MeasureRichText("Name", caption)+4; got != want {
		t.Errorf("notch width at base 22 = %d, want MeasureRichText(label, Caption) + 4 = %d", got, want)
	}
}

// TestNumberInputHelperIsCaption: a Spinner-style NumberInput's helper row is
// the frame's own (Plan 692: the frame paints it once, under the box between
// the step buttons): Caption's line height + 2, its text in the Caption role at
// the frame's padding.
func TestNumberInputHelperIsCaption(t *testing.T) {
	typeTheme(t, 0)
	caption, capH, capA := typeCaption()
	tok := theme.Active().Tokens
	fieldH := tok.Space(10) // numberInputHeight(): the outlined field's 40dp

	n := inputs.NewNumberInput("n")
	n.SetSpinnerStyle(inputs.NumberInputSpinner)
	n.SetVariant(theme.TextInputOutlined)
	n.SetHelperText("Up to 9 jobs")
	sz := n.Measure(render.Constraints{})
	if want := fieldH + capH + 2; sz.H != want {
		t.Fatalf("Spinner NumberInput with helper = %d tall, want the frame's box %d + Caption line + 2 = %d", sz.H, fieldH, want)
	}
	n.Layout(render.Rect{W: sz.W, H: sz.H})
	s := canvas.NewCPUSurface(sz.W, sz.H)
	n.Draw(s)
	img := s.Image()

	inkTop, inkBottom := -1, -1
	for y := fieldH; y < sz.H; y++ {
		for x := 0; x < sz.W; x++ {
			if img.RGBAAt(x, y).A != 0 {
				if inkTop < 0 {
					inkTop = y
				}
				inkBottom = y
				break
			}
		}
	}
	if inkTop < 0 {
		t.Fatal("no helper ink below the field")
	}
	if h := inkBottom - inkTop + 1; h > capH {
		t.Errorf("helper ink is %d tall, want at most Caption's line height %d", h, capH)
	}

	ref := canvas.NewCPUSurface(sz.W, sz.H)
	// The frame starts at the − button's right edge (a square of the box)
	// and paints the helper at its own padding.
	render.DrawRichStyledText(ref, "Up to 9 jobs", fieldH+tok.Space(4), fieldH+capA, tok.OnSurfaceVariant, caption)
	typeSameRect(t, "NumberInput helper row", img, ref.Image(), image.Rect(0, fieldH, sz.W, sz.H))
}
