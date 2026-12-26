package inputs_test

// Field-frame conformance (Plan 690): TextInput's frame is Outlined by
// default, 40 / 24 / 48 tall (Medium and Large like the buttons, Small a
// dense 24px box), hovers, has a read-only state and a Material 3 disabled
// state, and can host a composer's content.
//
// Every case runs under themes.Light() and themes.Dark() with the theme
// restored afterwards, paints on a canvas.NewCPUSurface the size of the
// laid-out bounds pre-filled with the ground token, and derives its numbers
// from the theme tokens (never from the implementation under test).

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func fieldTheme(t *testing.T, name string, mk func() *theme.Theme, fn func(*testing.T, theme.Tokens)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		prev := theme.Active()
		theme.SetTheme(mk())
		t.Cleanup(func() { theme.SetTheme(prev) })
		fn(t, theme.Active().Tokens)
	})
}

func fieldThemes(t *testing.T, fn func(*testing.T, theme.Tokens)) {
	t.Helper()
	fieldTheme(t, "light", themes.Light, fn)
	fieldTheme(t, "dark", themes.Dark, fn)
}

// paintField lays w out at its natural size (or width when positive) on a
// CPU surface pre-filled with the ground token and returns the image.
func paintField(w *inputs.TextInput, tok theme.Tokens, width int) (*image.RGBA, render.Size) {
	sz := w.Measure(render.Constraints{})
	if width > 0 {
		sz = w.Measure(render.Constraints{MaxW: width})
		sz.W = width
	}
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	s := canvas.NewCPUSurface(sz.W, sz.H)
	g := tok.SurfaceDim
	for y := 0; y < sz.H; y++ {
		for x := 0; x < sz.W; x++ {
			s.Image().SetRGBA(x, y, g)
		}
	}
	w.Draw(s)
	return s.Image(), sz
}

// compositeOver is src-over-dst in 8-bit, mirroring draw.Over on the CPU
// surface, so expectations can name the blended colour of a translucent
// chrome token over its background.
func compositeOver(src, dst color.RGBA) color.RGBA {
	if src.A == 0 {
		return dst
	}
	if src.A == 0xff {
		return src
	}
	a := float64(src.A) / 255
	mix := func(s, d uint8) uint8 { return uint8(float64(s)*a + float64(d)*(1-a) + 0.5) }
	return color.RGBA{R: mix(src.R, dst.R), G: mix(src.G, dst.G), B: mix(src.B, dst.B), A: 0xff}
}

// strokeOver is the colour of a 1px transparent-body outline stroke pixel on
// a straight edge: the border rasterizes inside the box, so the stroke covers
// the edge pixel fully and the pixel is the token composited over the
// background (a translucent token blends; an opaque one is itself).
func strokeOver(token, bg color.RGBA) color.RGBA {
	return compositeOver(token, bg)
}

func channelDiff(a, b color.RGBA) int {
	dr := int(a.R) - int(b.R)
	if dr < 0 {
		dr = -dr
	}
	dg := int(a.G) - int(b.G)
	if dg < 0 {
		dg = -dg
	}
	db := int(a.B) - int(b.B)
	if db < 0 {
		db = -db
	}
	m := dr
	if dg > m {
		m = dg
	}
	if db > m {
		m = db
	}
	return m
}

func withinPx(a, b color.RGBA, tol int) bool { return channelDiff(a, b) <= tol }

// differingSpan returns first/last row in [y0,y1) whose centre-column pixel
// differs from the ground by more than tol per channel.
func differingSpan(img *image.RGBA, ground color.RGBA, tol, y0, y1 int) (int, int) {
	cx := img.Bounds().Dx() / 2
	first, last := -1, -1
	for y := y0; y < y1; y++ {
		if !withinPx(img.RGBAAt(cx, y), ground, tol) {
			if first < 0 {
				first = y
			}
			last = y
		}
	}
	return first, last
}

// fieldFloors returns the three single-line box floors from the button's
// unit constants, the construction both widgets share.
func fieldFloors(tok theme.Tokens) (small, medium, large int) {
	return tok.Space(6), tok.Space(10), tok.Space(12)
}

func TestFieldBoxHeights(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		smallFloor, mediumFloor, largeFloor := fieldFloors(tok)
		body := render.UITextHeight
		cap, _ := theme.UITextMetrics(theme.UITextStyleCaption)

		btnM := inputs.NewButton("box-bm", "Go")
		btnL := inputs.NewButton("box-bl", "Go")
		btnL.SetSize(theme.ButtonSizeLarge)
		btnS := inputs.NewButton("box-bs", "Go")
		btnS.SetSize(theme.ButtonSizeSmall)
		if got := btnM.Measure(render.Constraints{}).H; got != mediumFloor {
			t.Fatalf("Medium button measures %d, want floor %d", got, mediumFloor)
		}
		if got := btnL.Measure(render.Constraints{}).H; got != largeFloor {
			t.Fatalf("Large button measures %d, want floor %d", got, largeFloor)
		}
		smallBtnH := btnS.Measure(render.Constraints{}).H

		mkField := func(variant theme.TextInputVariant, size theme.TextInputSize, label string) *inputs.TextInput {
			f := inputs.NewTextInput("box-f")
			f.SetVariant(variant)
			f.SetSize(size)
			if label != "" {
				f.SetLabel(label)
				f.SetText("hi")
			}
			return f
		}
		// boxTop is where the drawn box starts: the notch reserve for a
		// labelled Outlined field, the fixed Caption label row for a
		// labelled Small Filled field, else the surface top.
		boxTop := func(variant theme.TextInputVariant, size theme.TextInputSize, labelled bool) int {
			if !labelled {
				return 0
			}
			if variant == theme.TextInputOutlined {
				if size == theme.TextInputSizeSmall {
					return cap + tok.Space(0.5) // fixed Caption row, like Small Filled
				}
				return (cap + 1) / 2
			}
			if variant == theme.TextInputFilled && size == theme.TextInputSizeSmall {
				return cap + tok.Space(0.5)
			}
			return 0
		}
		check := func(variant theme.TextInputVariant, size theme.TextInputSize, labelled bool, wantBox int) {
			f := mkField(variant, size, "")
			if labelled {
				f.SetLabel("Label")
				f.SetText("hi")
			}
			img, sz := paintField(f, tok, 0)
			top := boxTop(variant, size, labelled)
			first, last := differingSpan(img, tok.SurfaceDim, 3, top, sz.H)
			if first != top || last != top+wantBox-1 {
				t.Errorf("variant %v size %v labelled %v: drawn box rows [%d..%d], want [%d..%d] (%d tall)",
					variant, size, labelled, first, last, top, top+wantBox-1, wantBox)
			}
			_ = body
		}
		// Medium and Large: every box is exactly the button height.
		for _, size := range []theme.TextInputSize{theme.TextInputSizeMedium, theme.TextInputSizeLarge} {
			floor := mediumFloor
			if size == theme.TextInputSizeLarge {
				floor = largeFloor
			}
			check(theme.TextInputOutlined, size, false, floor)
			check(theme.TextInputOutlined, size, true, floor)
			check(theme.TextInputFilled, size, false, floor)
			check(theme.TextInputFilled, size, true, floor)
			if h := mkField(theme.TextInputOutlined, size, "").Measure(render.Constraints{}).H; h != floor {
				t.Errorf("size %v unlabelled Outlined measures %d, want %d", size, h, floor)
			}
		}
		// Small: every box is the dense 24px box, shorter than the Small button.
		for _, labelled := range []bool{false, true} {
			for _, variant := range []theme.TextInputVariant{theme.TextInputOutlined, theme.TextInputFilled} {
				check(variant, theme.TextInputSizeSmall, labelled, smallFloor)
			}
		}
		if smallFloor >= smallBtnH {
			t.Errorf("Small box %d should be shorter than the Small button %d", smallFloor, smallBtnH)
		}
		// A labelled Small Filled field stacks its fixed Caption row above
		// the box: label row + 24px box overall.
		slf := mkField(theme.TextInputFilled, theme.TextInputSizeSmall, "L")
		_, slsz := paintField(slf, tok, 0)
		wantLabelRow := cap + tok.Space(0.5)
		if slsz.H != wantLabelRow+smallFloor {
			t.Errorf("labelled Small Filled measures %d, want label row %d + box %d", slsz.H, wantLabelRow, smallFloor)
		}
		// Medium Filled label padding, measured on the CPU surface: the
		// floated label row starts topPad under the fill's top edge and the
		// value's baseline sits topPad + cap + ascent below it, where topPad
		// and botPad split the slack per the frame formula.
		mf := mkField(theme.TextInputFilled, theme.TextInputSizeMedium, "L")
		mf.SetText("H")
		mimg, _ := paintField(mf, tok, 0)
		wantFill := cap + body + tok.Space(2.5)
		if mediumFloor > wantFill {
			wantFill = mediumFloor
		}
		slack := wantFill - cap - body
		topPad := slack/2 - tok.Space(0.25)
		if topPad < tok.Space(1) {
			topPad = tok.Space(1)
		}
		botPad := slack - topPad
		padL := tok.Space(4)
		// Ink is found by tone distance from the fill (the whole box
		// differs from the ground): the fill is the sampled interior pixel.
		fillPx := mimg.RGBAAt(100, 20)
		inkIn := func(y0, y1 int) (first, last int) {
			first, last = -1, -1
			for y := y0; y < y1; y++ {
				for x := padL; x < padL+40; x++ {
					if channelDiff(mimg.RGBAAt(x, y), fillPx) > 12 {
						if first < 0 {
							first = y
						}
						last = y
						break
					}
				}
			}
			return first, last
		}
		firstLabel, lastLabel := inkIn(0, topPad+cap)
		if firstLabel < topPad-1 || firstLabel > topPad+1 {
			t.Errorf("Medium Filled floated label starts at row %d, want ~topPad %d", firstLabel, topPad)
		}
		// The floated label's foot sits just above its baseline: the draw
		// seam's 2px top gap plus the floated baseline (ink occupies the
		// rows above the baseline row itself).
		_, capAscent := theme.UITextMetrics(theme.UITextStyleCaption)
		if wantFoot := 2 + capAscent - 1; lastLabel != wantFoot {
			t.Errorf("Medium Filled floated label foot at row %d, want %d", lastLabel, wantFoot)
		}
		_, lastValue := inkIn(topPad+cap, topPad+cap+body)
		// The value stems end just above the value baseline: topPad + cap +
		// ascent, same ink-above-baseline convention.
		if wantBase := topPad + cap + render.UITextBaseline - 1; lastValue != wantBase {
			t.Errorf("Medium Filled value baseline row %d, want %d (topPad %d + cap %d + ascent %d)",
				lastValue, wantBase, topPad, cap, render.UITextBaseline)
		}
		t.Logf("Medium Filled label pads: top %d bottom %d (box %d)", topPad, botPad, wantFill)

		// A Small Outlined field labelled "NAME" with the caps-only value
		// "MAX" keeps at least 2 clear pixel rows between the floated
		// label's ink and the value's ink (interior column, away from the
		// ring, so only glyph ink counts).
		sm := inputs.NewTextInput("box-sm-caps")
		sm.SetVariant(theme.TextInputOutlined)
		sm.SetSize(theme.TextInputSizeSmall)
		sm.SetLabel("NAME")
		sm.SetText("MAX")
		simg, _ := paintField(sm, tok, 0)
		inkCol := padL + 2
		var labelRows, valueRows []int
		split := cap + tok.Space(0.5) // fixed Caption row above the box
		for y := 0; y < simg.Bounds().Dy(); y++ {
			if withinPx(simg.RGBAAt(inkCol, y), tok.SurfaceDim, 3) {
				continue
			}
			if y < split {
				labelRows = append(labelRows, y)
			} else {
				valueRows = append(valueRows, y)
			}
		}
		if len(labelRows) == 0 || len(valueRows) == 0 {
			t.Fatalf("caps field: label rows %v value rows %v, want both non-empty", labelRows, valueRows)
		}
		if gap := valueRows[0] - labelRows[len(labelRows)-1] - 1; gap < 2 {
			t.Errorf("caps field: %d clear rows between label ink %v and value ink %v, want >= 2", gap, labelRows, valueRows)
		}

		// A Small password field with text and RevealToggle (eye showing)
		// stays 24: the eye is a Small Icon Button, the icon 16px.
		pw := inputs.NewTextInput("box-pw")
		pw.SetVariant(theme.TextInputOutlined)
		pw.SetSize(theme.TextInputSizeSmall)
		pw.SetType(theme.TextInputTypePassword)
		pw.SetRevealToggle(true)
		pw.SetText("secret")
		if h := pw.Measure(render.Constraints{}).H; h != smallFloor {
			t.Errorf("Small password with eye measures %d, want %d", h, smallFloor)
		}
		_, pwsz := paintField(pw, tok, 0)
		if pwsz.H != smallFloor {
			t.Errorf("Small password with eye lays out %d tall, want %d", pwsz.H, smallFloor)
		}
		for _, ch := range pw.Children() {
			if b, ok := ch.(*inputs.Button); ok {
				if bh := b.Measure(render.Constraints{}).H; bh > smallFloor {
					t.Errorf("Small eye button measures %d, want <= %d", bh, smallFloor)
				}
			}
		}

		// A 3-row multiline Medium box stays 72, a 3-row Small box is 56.
		for _, tc := range []struct {
			size theme.TextInputSize
			want int
		}{
			{theme.TextInputSizeMedium, 3*body + 2*tok.Space(3)},
			{theme.TextInputSizeSmall, 3*body + 2*tok.Space(1)},
		} {
			ml := inputs.NewTextInput("box-ml")
			ml.SetVariant(theme.TextInputOutlined)
			ml.SetSize(tc.size)
			ml.Multiline = true
			ml.MinRows = 3
			if h := ml.Measure(render.Constraints{}).H; h != tc.want {
				t.Errorf("3-row multiline size %v measures %d, want %d", tc.size, h, tc.want)
			}
		}

		// Bare keeps its cell height: no floor, no label row, no chrome
		// at rest (edges stay ground; the value text still paints).
		bare := inputs.NewTextInput("box-bare")
		bare.SetVariant(theme.TextInputBare)
		bare.SetText("cell")
		bimg, bsz := paintField(bare, tok, 0)
		if want := 2*tok.Space(0.5) + body; bsz.H != want {
			t.Errorf("Bare measures %d, want cell height %d", bsz.H, want)
		}
		// The value text starts at pad 2 and stays inside rows 2..17,
		// so the x=0 column and the top/bottom rows catch any chrome
		// without touching text ink.
		for y := 0; y < bsz.H; y++ {
			if !withinPx(bimg.RGBAAt(0, y), tok.SurfaceDim, 3) {
				t.Errorf("Bare paints chrome at (0,%d), want none at rest", y)
			}
		}
		for x := 0; x < bsz.W; x++ {
			for _, y := range []int{0, bsz.H - 1} {
				if !withinPx(bimg.RGBAAt(x, y), tok.SurfaceDim, 3) {
					t.Errorf("Bare paints chrome at (%d,%d), want none at rest", x, y)
				}
			}
		}
	})
}

func TestFieldDefaultIsOutlined(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		if got := inputs.NewTextInput("def-ti").Variant(); got != theme.TextInputOutlined {
			t.Errorf("NewTextInput variant = %v, want Outlined", got)
		}
		if got := inputs.NewNumberInput("def-n").Variant(); got != theme.TextInputOutlined {
			t.Errorf("NewNumberInput variant = %v, want Outlined", got)
		}
		cb := inputs.NewComboBox("def-cb", []string{"a"})
		if got := cb.Trigger().Variant(); got != theme.TextInputOutlined {
			t.Errorf("NewComboBox trigger variant = %v, want Outlined", got)
		}
		for _, name := range []string{"TextInput", "NumberInput", "ComboBox"} {
			w, ok := catalog.Get(name)
			if !ok {
				t.Fatalf("catalog has no %q", name)
			}
			found := false
			for _, f := range w.Features {
				if f.Name != "Variant" {
					continue
				}
				found = true
				if f.Default != theme.TextInputOutlined {
					t.Errorf("%s catalog Variant default = %v, want Outlined", name, f.Default)
				}
			}
			if !found {
				t.Errorf("%s catalog has no Variant feature", name)
			}
		}
		f := inputs.NewTextInput("def-apply")
		if err := catalog.ApplyVariant(f, "TextInput", "Filled"); err != nil {
			t.Fatalf("ApplyVariant Filled: %v", err)
		}
		if f.Variant() != theme.TextInputFilled {
			t.Errorf("after ApplyVariant Filled, variant = %v, want Filled", f.Variant())
		}
	})
}

func TestFieldHoverDarkensOutline(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		ground := tok.SurfaceDim
		// An Outlined field's left-edge border pixel goes Outline ->
		// OnSurface on hover (50% stroke coverage over the ground).
		f := inputs.NewTextInput("hov-f")
		f.SetVariant(theme.TextInputOutlined)
		f.SetText("hi")
		img, _ := paintField(f, tok, 0)
		midY := img.Bounds().Dy() / 2
		normalPx := img.RGBAAt(0, midY)
		if want := strokeOver(tok.Outline, ground); !withinPx(normalPx, want, 4) {
			t.Errorf("resting border = %v, want Outline stroke %v", normalPx, want)
		}
		f.OnHover(&core.HoverEvent{Entered: true})
		himg, _ := paintField(f, tok, 0)
		hoverPx := himg.RGBAAt(0, midY)
		if want := strokeOver(tok.OnSurface, ground); !withinPx(hoverPx, want, 4) {
			t.Errorf("hovered border = %v, want OnSurface stroke %v", hoverPx, want)
		}
		if withinPx(normalPx, hoverPx, 4) {
			t.Errorf("hover did not change the border pixel: %v", hoverPx)
		}
		f.OnHover(&core.HoverEvent{Entered: false})
		limg, _ := paintField(f, tok, 0)
		if !bytes.Equal(img.Pix, limg.Pix) {
			t.Errorf("unhover did not restore the resting render")
		}
		// Hovering the password eye adornment keeps the field hovered:
		// the dispatcher only notifies the deepest hit widget, so the
		// frame chains the adornment's hover into its own state.
		pw := inputs.NewTextInput("hov-pw")
		pw.SetVariant(theme.TextInputOutlined)
		pw.SetType(theme.TextInputTypePassword)
		pw.SetRevealToggle(true)
		pw.SetText("secret")
		if _, pwsz := paintField(pw, tok, 0); pwsz.H == 0 {
			t.Fatalf("password field laid out empty")
		}
		var eye *inputs.Button
		for _, ch := range pw.Children() {
			if b, ok := ch.(*inputs.Button); ok {
				eye = b
			}
		}
		if eye == nil {
			t.Fatalf("password field has no eye button child")
		}
		pimg, _ := paintField(pw, tok, 0)
		pmidY := pimg.Bounds().Dy() / 2
		eye.OnHover(&core.HoverEvent{Entered: true})
		eimg, _ := paintField(pw, tok, 0)
		if want := strokeOver(tok.OnSurface, ground); !withinPx(eimg.RGBAAt(0, pmidY), want, 4) {
			t.Errorf("eye-hovered border = %v, want OnSurface stroke %v", eimg.RGBAAt(0, pmidY), want)
		}
		// A Filled field's underline turns OnSurface and its fill takes
		// the render hover layer.
		ff := inputs.NewTextInput("hov-ff")
		ff.SetVariant(theme.TextInputFilled)
		ff.SetText("hi")
		fimg, fsz := paintField(ff, tok, 0)
		fillPx := fimg.RGBAAt(fsz.W/2, fsz.H/2)
		if !withinPx(fillPx, tok.SurfaceHigh, 2) {
			t.Errorf("resting Filled fill = %v, want SurfaceHigh %v", fillPx, tok.SurfaceHigh)
		}
		underPx := fimg.RGBAAt(fsz.W/2, fsz.H-1)
		if !withinPx(underPx, tok.OnSurfaceVariant, 2) {
			t.Errorf("resting Filled underline = %v, want OnSurfaceVariant %v", underPx, tok.OnSurfaceVariant)
		}
		ff.OnHover(&core.HoverEvent{Entered: true})
		fhimg, _ := paintField(ff, tok, 0)
		if got := fhimg.RGBAAt(fsz.W/2, fsz.H-1); !withinPx(got, tok.OnSurface, 2) {
			t.Errorf("hovered Filled underline = %v, want OnSurface %v", got, tok.OnSurface)
		}
		if got, want := fhimg.RGBAAt(fsz.W/2, fsz.H/2), render.HoverColor(tok.SurfaceHigh); !withinPx(got, want, 2) {
			t.Errorf("hovered Filled fill = %v, want HoverColor %v", got, want)
		}
		// A read-only or disabled field's pixels do not change on hover.
		ro := inputs.NewTextInput("hov-ro")
		ro.SetVariant(theme.TextInputOutlined)
		ro.SetText("hi")
		ro.SetReadOnly(true)
		rimg, _ := paintField(ro, tok, 0)
		ro.OnHover(&core.HoverEvent{Entered: true})
		roimg, _ := paintField(ro, tok, 0)
		if !bytes.Equal(rimg.Pix, roimg.Pix) {
			t.Errorf("read-only field changed on hover")
		}
		dis := inputs.NewTextInput("hov-dis")
		dis.SetVariant(theme.TextInputOutlined)
		dis.SetText("hi")
		dis.SetEnabled(false)
		dimg, _ := paintField(dis, tok, 0)
		dis.OnHover(&core.HoverEvent{Entered: true})
		disimg, _ := paintField(dis, tok, 0)
		if !bytes.Equal(dimg.Pix, disimg.Pix) {
			t.Errorf("disabled field changed on hover")
		}
	})
}

func fieldMinMaxLum(img *image.RGBA) (dark, light color.RGBA) {
	dark, light = color.RGBA{A: 0xff}, color.RGBA{A: 0xff}
	dLum, lLum := 3.0, -1.0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			px := img.RGBAAt(x, y)
			l := render.RelLuminance(px)
			if l < dLum {
				dLum, dark = l, px
			}
			if l > lLum {
				lLum, light = l, px
			}
		}
	}
	return dark, light
}

func TestFieldReadOnlyLook(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		ground := tok.SurfaceDim
		mk := func(readonly bool) *inputs.TextInput {
			f := inputs.NewTextInput("ro-look")
			f.SetVariant(theme.TextInputOutlined)
			f.SetText("hi")
			if readonly {
				f.SetReadOnly(true)
			}
			return f
		}
		// The read-only ring is OutlineVariant; the value keeps full
		// strength: the darkest (light) / lightest (dark) pixel equals the
		// enabled field's.
		roImg, _ := paintField(mk(true), tok, 0)
		enImg, _ := paintField(mk(false), tok, 0)
		midY := roImg.Bounds().Dy() / 2
		if want := strokeOver(tok.OutlineVariant, ground); !withinPx(roImg.RGBAAt(0, midY), want, 4) {
			t.Errorf("read-only border = %v, want OutlineVariant stroke %v", roImg.RGBAAt(0, midY), want)
		}
		roDark, roLight := fieldMinMaxLum(roImg)
		enDark, enLight := fieldMinMaxLum(enImg)
		// On the light theme the value is the darkest ink; on dark, the lightest.
		if render.RelLuminance(ground) > 0.5 {
			if roDark != enDark {
				t.Errorf("read-only darkest pixel %v != enabled %v (value dimmed)", roDark, enDark)
			}
		} else if roLight != enLight {
			t.Errorf("read-only lightest pixel %v != enabled %v (value dimmed)", roLight, enLight)
		}
		if bytes.Equal(roImg.Pix, enImg.Pix) {
			t.Errorf("read-only render is byte-identical to normal (want a distinct ring)")
		}
		dis := mk(false)
		dis.SetEnabled(false)
		disImg, _ := paintField(dis, tok, 0)
		if bytes.Equal(roImg.Pix, disImg.Pix) {
			t.Errorf("read-only render is byte-identical to disabled (want distinct states)")
		}
		// Focused read-only: 2px OutlineVariant ring, and no caret pixel
		// after 100 Updates (a blink phase where a caret would paint).
		fr := mk(true)
		fr.SetFocused(true)
		for i := 0; i < 100; i++ {
			fr.Update()
		}
		frImg, _ := paintField(fr, tok, 0)
		// The 2px focused-read-only ring paints solid at the edge.
		if got := frImg.RGBAAt(0, midY); !withinPx(got, tok.OutlineVariant, 3) {
			t.Errorf("focused read-only border = %v, want OutlineVariant %v", got, tok.OutlineVariant)
		}
		// No caret after 100 Updates: with empty text the caret column
		// (padL, value rows) holds ground in the read-only render and
		// OnSurface in the enabled blink-on render.
		caretX := tok.Space(4)
		fr2 := mk(true)
		fr2.SetText("")
		fr2.SetFocused(true)
		for i := 0; i < 100; i++ {
			fr2.Update()
		}
		cimg, _ := paintField(fr2, tok, 0)
		for _, y := range []int{12, 20, 27} {
			if got := cimg.RGBAAt(caretX, y); !withinPx(got, ground, 3) {
				t.Errorf("read-only caret pixel (%d,%d) = %v, want ground (no caret)", caretX, y, got)
			}
		}
		en2 := mk(false)
		en2.SetText("")
		en2.SetFocused(true)
		eimg, _ := paintField(en2, tok, 0)
		for _, y := range []int{12, 20, 27} {
			if got := eimg.RGBAAt(caretX, y); !withinPx(got, tok.OnSurface, 3) {
				t.Errorf("enabled caret pixel (%d,%d) = %v, want OnSurface (blink-on reference)", caretX, y, got)
			}
		}
	})
}

func TestFieldReadOnlySelectsAndCopies(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		stub := clipboard.NewStubClipboard()
		clipboard.SetClipboardAPI(stub)
		t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

		f := inputs.NewTextInput("ro-edit")
		f.SetVariant(theme.TextInputOutlined)
		f.SetText("alpha beta")
		f.SetReadOnly(true)
		f.Layout(render.Rect{W: 220, H: f.Measure(render.Constraints{}).H})

		published := []string{}
		unsub := f.SubscribeChanged(func(s string) { published = append(published, s) })
		defer unsub()

		// Double-click inside "beta" selects the word: sweep the click
		// across the text row instead of assuming glyph advances.
		padL := tok.Space(4)
		textW := render.MeasureUITextWidth("alpha beta")
		midY := f.Bounds().H / 2
		found := false
		for x := padL; x <= padL+textW; x++ {
			f.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: midY}})
			if f.SelectedText() == "beta" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("double-click never selected beta, got %q", f.SelectedText())
		}
		// Ctrl+A selects all, Ctrl+C copies it to the clipboard.
		f.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
		if a, b := f.SelectionRange(); a != 0 || b != 10 {
			t.Errorf("Ctrl+A selected [%d,%d), want [0,10)", a, b)
		}
		f.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
		if got, err := stub.Get(); err != nil || got != "alpha beta" {
			t.Errorf("clipboard = %q, err %v, want alpha beta", got, err)
		}
		// Editing keys leave the text unchanged and publish nothing.
		f.OnTextInput('x')
		f.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
		if _, err := stub.Get(); err == nil {
			_ = stub.Set("ZZZ")
		}
		f.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
		f.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl})
		f.OnKeyDown(&core.KeyEvent{Key: core.KeyX, Modifiers: core.ModCtrl})
		if f.Text() != "alpha beta" {
			t.Errorf("read-only text changed to %q", f.Text())
		}
		if len(published) != 0 {
			t.Errorf("read-only published %d changes: %v", len(published), published)
		}
		// Masked Password text still refuses copy, but selects.
		pf := inputs.NewTextInput("ro-pw")
		pf.SetVariant(theme.TextInputOutlined)
		pf.SetType(theme.TextInputTypePassword)
		pf.SetText("s3cret")
		pf.SetReadOnly(true)
		pf.Layout(render.Rect{W: 220, H: pf.Measure(render.Constraints{}).H})
		pf.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
		if a, b := pf.SelectionRange(); a != 0 || b != 6 {
			t.Errorf("masked Ctrl+A selected [%d,%d), want [0,6)", a, b)
		}
		_ = stub.Set("")
		pf.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
		if got, _ := stub.Get(); got != "" {
			t.Errorf("masked copy put %q on the clipboard, want nothing", got)
		}
	})
}

func TestFieldDisabledLighterThanPage(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		ground := tok.SurfaceDim
		disCol := render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
		for _, variant := range []theme.TextInputVariant{theme.TextInputOutlined, theme.TextInputFilled} {
			f := inputs.NewTextInput("dis-f")
			f.SetVariant(variant)
			if variant == theme.TextInputFilled {
				f.SetText("hi")
			}
			f.SetEnabled(false)
			img, sz := paintField(f, tok, 0)
			cx, midY := sz.W/2, sz.H/2
			if variant == theme.TextInputFilled {
				// The disabled fill is fainter than the enabled fill and
				// lighter than the ground in both themes.
				got := img.RGBAAt(cx, midY)
				if l, lg, lf := render.RelLuminance(got), render.RelLuminance(ground), render.RelLuminance(tok.SurfaceHigh); !(l > lg && l < lf) {
					t.Errorf("Filled disabled interior lum %v, want between ground %v and enabled fill %v (pixel %v)", l, lg, lf, got)
				}
			} else {
				// The disabled Outlined ring is OnSurface at the
				// disabled-container opacity over the ground (stroke blend).
				inner := compositeOver(render.WithOpacity(tok.OnSurface, render.DisabledContainerOpacity), ground)
				if got := img.RGBAAt(0, midY); !withinPx(got, strokeOver(inner, ground), 4) {
					t.Errorf("Outlined disabled border = %v, want %v", got, strokeOver(inner, ground))
				}
			}
		}
		// Label and value ink of both variants is OnSurface at the
		// disabled-content opacity over the field's own background.
		for _, variant := range []theme.TextInputVariant{theme.TextInputOutlined, theme.TextInputFilled} {
			for _, tc := range []struct {
				name  string
				label string
				text  string
			}{
				{"label", "Email", ""},
				{"value", "", "hi"},
			} {
				f := inputs.NewTextInput("dis-ink")
				f.SetVariant(variant)
				if tc.label != "" {
					f.SetLabel(tc.label)
				}
				if tc.text != "" {
					f.SetText(tc.text)
				}
				f.SetEnabled(false)
				img, sz := paintField(f, tok, 0)
				// The field's own background: sampled interior for Filled,
				// the ground for the transparent Outlined body.
				bg := ground
				if variant == theme.TextInputFilled {
					bg = img.RGBAAt(sz.W/2, sz.H/2)
				}
				want := compositeOver(disCol, bg)
				// Value/idle-label rows: the middle band of the surface.
				topBand, botBand := sz.H/2-10, sz.H/2+10
				if topBand < 0 {
					topBand = 0
				}
				if botBand > sz.H {
					botBand = sz.H
				}
				best := 1 << 30
				var bestPx color.RGBA
				for y := topBand; y < botBand; y++ {
					for x := 0; x < sz.W; x++ {
						px := img.RGBAAt(x, y)
						if d := channelDiff(px, want); d < best {
							best, bestPx = d, px
						}
					}
				}
				if best > 3 {
					t.Errorf("%v %s: closest ink %v diff %d from %v (bg %v)", variant, tc.name, bestPx, best, want, bg)
				}
			}
		}
	})
}

func TestComposerTriggerKeepsNormalLook(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		ground := tok.SurfaceDim
		ref := inputs.NewTextInput("ref-f")
		ref.SetVariant(theme.TextInputOutlined)
		ref.SetText("hello")
		refImg, _ := paintField(ref, tok, 0)
		refMidY := refImg.Bounds().Dy() / 2
		refBorder := refImg.RGBAAt(0, refMidY)
		if want := strokeOver(tok.Outline, ground); !withinPx(refBorder, want, 4) {
			t.Fatalf("reference border = %v, want Outline stroke %v", refBorder, want)
		}
		// ComboBox trigger: normal look, no typing.
		cb := inputs.NewComboBox("cmp-cb", []string{"x"})
		cb.Trigger().SetText("hello")
		tr := cb.Trigger()
		before := tr.Text()
		tr.OnTextInput('!')
		tr.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
		if tr.Text() != before {
			t.Errorf("ComboBox trigger typed: %q -> %q", before, tr.Text())
		}
		sz := cb.Measure(render.Constraints{})
		cb.Layout(render.Rect{W: sz.W, H: sz.H})
		s := canvas.NewCPUSurface(sz.W, sz.H)
		for y := 0; y < sz.H; y++ {
			for x := 0; x < sz.W; x++ {
				s.Image().SetRGBA(x, y, ground)
			}
		}
		cb.Draw(s)
		tb := tr.Bounds()
		trBorder := s.Image().RGBAAt(tb.X, tb.Y+tb.H/2)
		if !withinPx(trBorder, refBorder, 4) {
			t.Errorf("ComboBox trigger border = %v, want reference %v", trBorder, refBorder)
		}
		// Token-bound ColorField: normal look, no typing.
		cf := inputs.NewColorField("cmp-cf")
		cf.SetColorRef(theme.EncodeColorRef(theme.ThemePaletteName, "Primary"))
		csz := cf.Measure(render.Constraints{})
		cf.Layout(render.Rect{W: csz.W, H: csz.H})
		cs := canvas.NewCPUSurface(csz.W, csz.H)
		for y := 0; y < csz.H; y++ {
			for x := 0; x < csz.W; x++ {
				cs.Image().SetRGBA(x, y, ground)
			}
		}
		cf.Draw(cs)
		cimg := cs.Image()
		if got := cimg.RGBAAt(0, csz.H/2); !withinPx(got, refBorder, 4) {
			t.Errorf("token-bound ColorField border = %v, want reference %v", got, refBorder)
		}
		if got := cf.Value(); got == "" {
			t.Errorf("token-bound ColorField shows no token name")
		}
	})
}

// fieldContentBox is a fixed-size composer content stand-in: it paints a
// solid test colour and records clicks.
type fieldContentBox struct {
	*core.BaseWidget
	w, h    int
	clicked bool
	fill    color.RGBA
}

func newFieldContentBox(id string, w, h int, fill color.RGBA) *fieldContentBox {
	b := &fieldContentBox{BaseWidget: core.NewBaseWidget(id), w: w, h: h, fill: fill}
	b.SetSelf(b)
	b.OnMouseDown = func(ev *core.MouseEvent) { b.clicked = true }
	return b
}

func (b *fieldContentBox) Measure(render.Constraints) render.Size {
	return render.Size{W: b.w, H: b.h}
}

func (b *fieldContentBox) Layout(r render.Rect) { b.SetBounds(r) }

func (b *fieldContentBox) Draw(s canvas.Surface) {
	s.FillRect(image.Rect(b.Bounds().X, b.Bounds().Y, b.Bounds().X+b.Bounds().W, b.Bounds().Y+b.Bounds().H), b.fill)
}

func TestFieldContentSlot(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		ground := tok.SurfaceDim
		padL := tok.Space(4)
		red := color.RGBA{R: 0xd0, G: 0x20, B: 0x20, A: 0xff}

		f := inputs.NewTextInput("slot-f")
		f.SetVariant(theme.TextInputOutlined)
		content := newFieldContentBox("slot-c", 60, 24, red)
		f.SetContent(content)
		if f.Content() != core.Widget(content) {
			t.Fatalf("Content() did not return the installed widget")
		}
		img, sz := paintField(f, tok, 0)
		// One row of 24px content fits the Medium floor (24 + 2 × Space(1)
		// = 32 < 40), so the box stays 40.
		if sz.H != tok.Space(10) {
			t.Errorf("content field measures %d, want floor %d", sz.H, tok.Space(10))
		}
		// Laid out inside the horizontal padding between the adornments
		// (60 wide from padL), centred vertically in the 40 box.
		cb := content.Bounds()
		if cb.X != padL || cb.W != 60 || cb.H != 24 {
			t.Errorf("content bounds = %+v, want X %d W 60 H 24", cb, padL)
		}
		if wantY := (tok.Space(10) - 24) / 2; cb.Y != wantY {
			t.Errorf("content Y = %d, want centred %d", cb.Y, wantY)
		}
		// A click on the value area, driven through the dispatcher's
		// hit-test from the frame as root, reaches the content.
		d := dispatch.NewDispatcher()
		at := dispatch.WidgetToScreenPoint(f, render.Point{X: cb.X + cb.W/2, Y: cb.Y + cb.H/2})
		d.SimulateClick(f, core.MouseButtonLeft, at, core.Modifiers(0), time.Now())
		if !content.clicked {
			t.Errorf("click on the frame's value area did not reach the content")
		}
		// Drawn after the chrome, and the frame paints no text,
		// placeholder or caret over it: every pixel of the content rect is
		// the content fill.
		for y := cb.Y; y < cb.Y+cb.H; y++ {
			for x := cb.X; x < cb.X+cb.W; x++ {
				if got := img.RGBAAt(x, y); got != red {
					t.Fatalf("content pixel (%d,%d) = %v, want fill %v (frame overpainted it)", x, y, got, red)
				}
			}
		}
		// The label floats while content owns the value area.
		f.SetLabel("L")
		f.SetText("")
		f.SetPlaceholder("ph")
		limg, _ := paintField(f, tok, 0)
		notchInk := false
		for y := 0; y < 5 && !notchInk; y++ {
			for x := padL; x < padL+48; x++ {
				if !withinPx(limg.RGBAAt(x, y), ground, 3) {
					notchInk = true
					break
				}
			}
		}
		if !notchInk {
			t.Errorf("no label ink above the box with content set (label should float)")
		}
		// The focused ring follows SetFocused: focus is the host's.
		f.SetFocused(true)
		fimg, _ := paintField(f, tok, 0)
		if got := fimg.RGBAAt(0, fimg.Bounds().Dy()/2); !withinPx(got, tok.Primary, 3) {
			t.Errorf("content-field focused border = %v, want Primary %v", got, tok.Primary)
		}
		// A 3-row content grows the box like a multiline field.
		tall := inputs.NewTextInput("slot-tall")
		tall.SetVariant(theme.TextInputOutlined)
		tall.SetContent(newFieldContentBox("slot-tall-c", 60, 48, red))
		if h := tall.Measure(render.Constraints{}).H; h != 48+2*tok.Space(1) {
			t.Errorf("3-row content box measures %d, want %d", h, 48+2*tok.Space(1))
		}
		// At Small the same 24-tall content makes the box 32, and a
		// 16-tall content leaves it 24.
		s24 := inputs.NewTextInput("slot-s24")
		s24.SetVariant(theme.TextInputOutlined)
		s24.SetSize(theme.TextInputSizeSmall)
		s24.SetContent(newFieldContentBox("slot-s24-c", 60, 24, red))
		if h := s24.Measure(render.Constraints{}).H; h != 24+2*tok.Space(1) {
			t.Errorf("Small 24-tall content box measures %d, want 32", h)
		}
		s16 := inputs.NewTextInput("slot-s16")
		s16.SetVariant(theme.TextInputOutlined)
		s16.SetSize(theme.TextInputSizeSmall)
		s16.SetContent(newFieldContentBox("slot-s16-c", 60, 16, red))
		if h := s16.Measure(render.Constraints{}).H; h != tok.Space(6) {
			t.Errorf("Small 16-tall content box measures %d, want %d", h, tok.Space(6))
		}
		// Clearing the content restores the text surface.
		f.SetContent(nil)
		if f.Content() != nil {
			t.Errorf("SetContent(nil) did not clear the slot")
		}
		f.SetText("back")
		if f.Text() != "back" {
			t.Errorf("text surface did not restore after clearing content")
		}
	})
}

func TestFieldSpecsShared(t *testing.T) {
	fieldThemes(t, func(t *testing.T, tok theme.Tokens) {
		ti := inputs.NewTextInput("spec-ti")
		fields, features := inputs.FieldSpecs(func(w core.Widget) *inputs.TextInput { return ti }, nil)
		if len(fields) != 3 || len(features) != 8 {
			t.Fatalf("FieldSpecs = %d fields + %d features, want 3 + 8", len(fields), len(features))
		}
		var names []string
		for _, f := range append(append([]catalog.FieldSpec{}, fields...), features...) {
			names = append(names, f.Name)
		}
		want := []string{"Label", "HelperText", "ErrorText", "Variant", "Size", "Required", "ValidationMessage", "ValidateOn", "Error", "Enabled", "ReadOnly"}
		for i := range want {
			if names[i] != want[i] {
				t.Fatalf("FieldSpecs names = %v, want %v", names, want)
			}
		}
		w, ok := catalog.Get("TextInput")
		if !ok {
			t.Fatalf("catalog has no TextInput")
		}
		have := map[string]bool{}
		for _, f := range append(append([]catalog.FieldSpec{}, w.Fields...), w.Features...) {
			have[f.Name] = true
		}
		for _, n := range want {
			if !have[n] {
				t.Errorf("TextInput catalog registration lacks shared spec %q", n)
			}
		}
		// Setting ReadOnly through the catalog paints the read-only ring.
		ti2 := inputs.NewTextInput("spec-ro")
		ti2.SetVariant(theme.TextInputOutlined)
		ti2.SetText("hi")
		var roSpec *catalog.FieldSpec
		for i, f := range w.Features {
			if f.Name == "ReadOnly" {
				roSpec = &w.Features[i]
			}
		}
		if roSpec == nil {
			t.Fatalf("TextInput catalog has no ReadOnly feature")
		}
		roSpec.Set(ti2, true)
		if !ti2.ReadOnly {
			t.Errorf("ReadOnly spec Set did not flip the field")
		}
		img, _ := paintField(ti2, tok, 0)
		midY := img.Bounds().Dy() / 2
		if want := strokeOver(tok.OutlineVariant, tok.SurfaceDim); !withinPx(img.RGBAAt(0, midY), want, 4) {
			t.Errorf("catalog ReadOnly border = %v, want OutlineVariant stroke %v", img.RGBAAt(0, midY), want)
		}
	})
}

// plainTooltipProbe renders a plain tooltip the way the tooltip tests drive
// one (AttachToolTip on an anchor, hover past the delay, DrawAnchored) onto a
// ground-filled 120x60 CPU surface.
func plainTooltipProbe(t *testing.T, tok theme.Tokens) *image.RGBA {
	t.Helper()
	parent := inputs.NewLabel("tip-p", "anchor")
	parent.Layout(render.Rect{W: 100, H: 30})
	s := canvas.NewCPUSurface(120, 60)
	g := tok.SurfaceDim
	for y := 0; y < 60; y++ {
		for x := 0; x < 120; x++ {
			s.Image().SetRGBA(x, y, g)
		}
	}
	tt := inputs.AttachToolTip(parent, "hello")
	tt.HoverDelay = 1
	parent.OnHover(&core.HoverEvent{Entered: true})
	tt.Update()
	if !tt.Visible() {
		t.Fatalf("tooltip did not show after hover delay")
	}
	tt.DrawAnchored(s, render.Rect{X: 10, Y: 30, W: 60, H: 14}, "hello")
	return s.Image()
}

// plainTooltipBaseSHA256 is the SHA-256 of plainTooltipProbe's pixels on the
// base, glimmer main before Plan 690 (the tooltip's corner read
// theme.FieldRadius = RadiusXS), per theme. Computed by running the probe
// against main's inputs/tooltip.go and theme.FieldRadius, and checked equal
// to this branch's render. Retiring FieldRadius must not move a tooltip
// pixel. A later change that legitimately repaints the plain tooltip (its
// tokens, font or shadow) re-derives these from the probe.
var plainTooltipBaseSHA256 = map[string]string{
	"light": "a2880a31a7e858f1a11d60f8a1faeb62c7ec708e5e820fb0c643bbb70b6ae9f3",
	"dark":  "5c9d27aac52db4c48b48ec96b95a7024301700cabd1b998c9914cda13e04fbfc",
}

// plainTooltipSHA256 is one digest per go-text/typesetting release
// (internal/typesetting): the tooltip's text is drawn by it, so v0.3.5 sets the
// same words at other advances and the pixels differ from the base's, which is
// v0.3.0's. The v0.3.5 digests are the probe's output with the corner and
// colours as at the base; only the text moved.
var plainTooltipSHA256 = map[string]map[string]string{
	"v0.3.0": plainTooltipBaseSHA256,
	"v0.3.5": {
		"light": "a378e8f5783c1c846d3fe1f99baadfaddc51ff8a4bf60eb7f924575c1ddf93c6",
		"dark":  "754ef95d962fbe9507a0851cb6fc47fce10ca94cfaad66e44eb417d9986051bb",
	},
}

func TestFieldRadiusRetired(t *testing.T) {
	for _, th := range []struct {
		name string
		mk   func() *theme.Theme
	}{{"light", themes.Light}, {"dark", themes.Dark}} {
		fieldTheme(t, th.name, th.mk, func(t *testing.T, tok theme.Tokens) {
			if got := theme.OutlinedField(tok, tok.Outline, 1).BorderRadius; got != theme.RadiusMd {
				t.Errorf("OutlinedField radius = %d, want RadiusMd %d", got, theme.RadiusMd)
			}
			ff := theme.FilledField(tok, tok.SurfaceHigh)
			if ff.BorderRadiusTL != theme.RadiusMd || ff.BorderRadiusTR != theme.RadiusMd {
				t.Errorf("FilledField top radius = %d/%d, want RadiusMd %d", ff.BorderRadiusTL, ff.BorderRadiusTR, theme.RadiusMd)
			}
			// The plain tooltip's render is byte-identical to the base (and
			// not vacuously: it paints).
			img := plainTooltipProbe(t, tok)
			ink := false
			for i := 0; i+3 < len(img.Pix) && !ink; i += 4 {
				c := color.RGBA{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2], A: img.Pix[i+3]}
				ink = !withinPx(c, tok.SurfaceDim, 3)
			}
			if !ink {
				t.Fatalf("plain tooltip painted no ink")
			}
			if got, want := fmt.Sprintf("%x", sha256.Sum256(img.Pix)), typesetting.Pick(plainTooltipSHA256)[th.name]; got != want {
				t.Errorf("plain tooltip render sha256 = %s, want the base's %s (the tooltip repainted)", got, want)
			}
		})
	}
}
