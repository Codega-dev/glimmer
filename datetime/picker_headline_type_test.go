package datetime

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// headlineBaseline is where drawChrome puts a portrait toolbar headline in
// role v: centred in the band without a subtitle, anchored toward the bottom
// below the caption with one.
func headlineBaseline(tok theme.Tokens, v theme.UITextStyleVariant, subtitle bool) (top, baseline int) {
	th, tb := theme.UITextMetrics(v)
	ty := (tok.PickerToolbarHeight-th)/2 + tb
	if subtitle {
		ty = tok.PickerToolbarHeight - tok.Space(3) - th + tb
	}
	return ty - tb, ty
}

// TestPickerHeadlineIsHeadlineRole pins the picker headline to the Headline
// text role (Plan 655): a static date picker's headline rows equal a
// Headline-role reference painted at the same baseline, and a narrow time
// picker whose headline does not fit steps down to a smaller role whose ink
// stays inside the toolbar.
func TestPickerHeadlineIsHeadlineRole(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens
	pad := tok.Space(4)

	// ── Static date picker: the headline is the Headline role. ──
	p := NewDatePickerStatic("dp")
	p.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	if p.Title == "" {
		t.Fatal("static date picker has no headline")
	}
	sz := p.Measure(render.Constraints{})
	p.Layout(render.Rect{W: sz.W, H: sz.H})
	if avail := sz.W - 2*pad; pickerHeadlineRole(p.Title, avail) != theme.UITextStyleHeadline {
		t.Fatalf("headline %q does not fit %dpx at its natural width; the date case must exercise Headline", p.Title, avail)
	}
	got := canvas.NewCPUSurface(sz.W, sz.H)
	p.Draw(got)

	top, base := headlineBaseline(tok, theme.UITextStyleHeadline, p.Subtitle != "")
	th, _ := theme.UITextMetrics(theme.UITextStyleHeadline)
	ref := canvas.NewCPUSurface(sz.W, sz.H)
	ref.FillRect(image.Rect(0, top, sz.W, top+th), tok.Primary)
	render.DrawRichStyledText(ref, p.Title, pad, base, tok.OnPrimary, theme.UIText(theme.UITextStyleHeadline))

	gi, ri := got.Image(), ref.Image()
	inked := 0
	for y := top; y < top+th; y++ {
		for x := 0; x < sz.W; x++ {
			g, r := gi.RGBAAt(x, y), ri.RGBAAt(x, y)
			if g != r {
				t.Fatalf("headline row %d differs from the Headline-role reference at x=%d: got %v, want %v", y, x, g, r)
			}
			if r != tok.Primary {
				inked++
			}
		}
	}
	if inked == 0 {
		t.Fatal("reference headline painted no ink; the comparison proves nothing")
	}

	// ── Narrow time picker: the headline steps down and stays inside. ──
	tp := NewTimePickerStaticKind("tp", ClockDigital)
	tp.SetValue(time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC))
	if tp.Title == "" {
		t.Fatal("static time picker has no headline")
	}
	tsz := tp.Measure(render.Constraints{})
	w := tsz.W
	if hw := render.MeasureRichText(tp.Title, theme.UIText(theme.UITextStyleHeadline)); w-2*pad >= hw {
		w = hw + 2*pad - 4 // force a toolbar the Headline role does not fit
	}
	tp.Layout(render.Rect{W: w, H: tsz.H})
	role := pickerHeadlineRole(tp.Title, w-2*pad)
	if role == theme.UITextStyleHeadline {
		t.Fatalf("headline %q in a %dpx toolbar kept the Headline role; want a step down", tp.Title, w)
	}
	if role != theme.UITextStyleBody {
		if rw := render.MeasureRichText(tp.Title, theme.UIText(role)); rw > w-2*pad {
			t.Errorf("stepped-down role %d measures %d, wider than the %dpx available", role, rw, w-2*pad)
		}
	}

	// Paint onto a surface wider than the picker so ink past its edge would
	// show, and find the headline's rightmost ink in its rows.
	const extra = 40
	sentinel := color.RGBA{R: 0xFF, G: 0x00, B: 0xFF, A: 0xFF}
	surf := canvas.NewCPUSurface(w+extra, tsz.H)
	surf.FillRect(image.Rect(0, 0, w+extra, tsz.H), sentinel)
	tp.Draw(surf)
	img := surf.Image()
	rtop, _ := headlineBaseline(tok, role, tp.Subtitle != "")
	rh, _ := theme.UITextMetrics(role)
	right := -1
	for y := rtop; y < rtop+rh && y < tok.PickerToolbarHeight; y++ {
		for x := 0; x < w+extra; x++ {
			c := img.RGBAAt(x, y)
			if x >= w && c != sentinel {
				t.Fatalf("pixel (%d, %d) = %v outside the %dpx picker", x, y, c, w)
			}
			if x < w && c != tok.Primary && c != sentinel {
				right = max(right, x)
			}
		}
	}
	if right < 0 {
		t.Fatal("narrow headline painted no ink")
	}
	if right >= w-pad {
		t.Errorf("headline ink reaches x=%d, into the %dpx right padding of a %dpx toolbar", right, pad, w)
	}
}
