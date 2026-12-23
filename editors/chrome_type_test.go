package editors

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bodyRem is the Body role's Rem the theme builder installs
// (themes/normalize_type.go); FontSize = round(BaseFontSize × bodyRem).
const bodyRem = 0.875

// chromeTheme installs a theme whose Body role carries the FontSize the theme
// builder would materialize at BaseFontSize base (18 is the default: Body 16,
// the reference em), with opaque chrome colours so painted text is visible,
// restoring the previous theme on cleanup. (editors cannot import themes.)
func chromeTheme(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	th := &theme.Theme{}
	th.Tokens.BaseFontSize = base
	th.Tokens.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{
		Rem:      bodyRem,
		FontSize: int(math.Round(float64(base) * bodyRem)),
	}
	ink := color.RGBA{R: 20, G: 20, B: 20, A: 255}
	paper := color.RGBA{R: 250, G: 250, B: 250, A: 255}
	th.Tokens.OnSurface = ink
	th.Tokens.OnSurfaceVariant = ink
	th.Tokens.SurfaceHighest = paper
	th.Tokens.SurfaceHigh = color.RGBA{R: 235, G: 235, B: 235, A: 255}
	th.Tokens.SurfaceLow = color.RGBA{R: 245, G: 245, B: 245, A: 255}
	th.Tokens.OutlineVariant = color.RGBA{R: 180, G: 180, B: 180, A: 255}
	th.Editor.CompletionSurface = paper
	th.Editor.CompletionBorder = color.RGBA{R: 180, G: 180, B: 180, A: 255}
	th.Editor.CompletionHighlight = color.RGBA{R: 210, G: 225, B: 250, A: 255}
	th.Editor.CompletionLabel = ink
	th.Editor.CompletionDetail = color.RGBA{R: 90, G: 90, B: 90, A: 255}
	th.Editor.HoverPopupSurface = paper
	th.Editor.HoverPopupBorder = color.RGBA{R: 180, G: 180, B: 180, A: 255}
	th.Editor.HoverPopupText = ink
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// chromeCompletionEditor is an editor laid out with a two-item completion
// popup open at the document start.
func chromeCompletionEditor(t *testing.T) *Editor {
	t.Helper()
	e := completionTestEditor("e")
	t.Cleanup(e.Close)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
	leaf := LeavesInOrder(e.Doc)[0]
	e.completion = &completionState{
		Items: []CompletionItem{
			{Label: "interface", Kind: CompletionKeyword},
			{Label: "index", Kind: CompletionKeyword},
		},
		AnchorPos: Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	return e
}

// chromeFindEditor is an editor laid out with the find bar open on a query
// that matches twice (count "1/2").
func chromeFindEditor(t *testing.T) *Editor {
	t.Helper()
	withDispatcher(t)
	e := NewEditorFromSource("e", "foo bar\nfoo baz\nqux", PlainTextFlavor{})
	t.Cleanup(e.Close)
	layoutEditor(e)
	e.OpenFind()
	e.findUpdateQuery("foo")
	if got := len(e.find.Matches); got != 2 {
		t.Fatalf("find matches = %d, want 2", got)
	}
	return e
}

// imagesEqual reports the first differing pixel of a and b, if any.
func imagesEqual(a, b *image.RGBA) (image.Point, bool) {
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return image.Pt(x, y), false
			}
		}
	}
	return image.Point{}, true
}

// TestChromeTextAttrIsBodyMono pins chrome text's face: the Body role's size
// in the monospace face, Proportional so the family is honoured.
func TestChromeTextAttrIsBodyMono(t *testing.T) {
	chromeTheme(t, 18)
	attr := chromeTextAttr()
	if want := theme.Active().Tokens.UITextStyles[theme.UITextStyleBody].FontSize; attr.FontSize != want {
		t.Errorf("FontSize = %d, want Body's %d", attr.FontSize, want)
	}
	if attr.Family != render.FamilyMono {
		t.Errorf("Family = %v, want %v", attr.Family, render.FamilyMono)
	}
	if !attr.Proportional {
		t.Error("Proportional = false, want true (mono selected via Family)")
	}
}

// TestEditorChromeUnchangedAtDefault pins that at the default base the chrome
// paints exactly as the old reference-em path did: the completion popup's rows
// and the find bar's count are pixel-identical to render.DrawBasicText at the
// same positions, and the popup is rows × render.BasicTextHeight tall (its
// rows carry no padding).
func TestEditorChromeUnchangedAtDefault(t *testing.T) {
	chromeTheme(t, 18)

	if h, a := chromeTextMetrics(); h != render.BasicTextHeight || a != render.BasicTextBaseline {
		t.Fatalf("chromeTextMetrics = (%d, %d), want the reference (%d, %d)",
			h, a, render.BasicTextHeight, render.BasicTextBaseline)
	}

	// Completion popup: paint it, then paint a reference with the labels
	// blanked and drawn back through DrawBasicText at the row positions.
	e := chromeCompletionEditor(t)
	x, y, w, h, rows, ok := e.completionRect()
	if !ok || rows != 2 {
		t.Fatalf("completionRect ok=%v rows=%d, want an open 2-row popup", ok, rows)
	}
	if want := rows * render.BasicTextHeight; h != want {
		t.Errorf("popup height = %d, want %d (rows × BasicTextHeight)", h, want)
	}
	got := canvas.NewCPUSurface(600, 300)
	e.paintCompletion(got)

	labels := []string{e.completion.Items[0].Label, e.completion.Items[1].Label}
	e.completion.Items[0].Label, e.completion.Items[1].Label = "", ""
	if x2, y2, w2, h2, _, _ := e.completionRect(); x2 != x || y2 != y || w2 != w || h2 != h {
		t.Fatalf("blanking labels moved the popup: (%d,%d,%d,%d) vs (%d,%d,%d,%d)", x2, y2, w2, h2, x, y, w, h)
	}
	ref := canvas.NewCPUSurface(600, 300)
	e.paintCompletion(ref)
	for i, l := range labels {
		render.DrawBasicText(ref, l, x+completionPopupHorizPadding(),
			y+i*render.BasicTextHeight+render.BasicTextBaseline, theme.Active().Editor.CompletionLabel)
	}
	if p, same := imagesEqual(got.Image(), ref.Image()); !same {
		t.Errorf("completion popup differs from the DrawBasicText reference at %v", p)
	}

	// Find bar: paint it, then repaint the count's box in a copy and draw
	// the count back through DrawBasicText at the same position.
	f := chromeFindEditor(t)
	fgot := canvas.NewCPUSurface(600, 300)
	f.paintFindBar(fgot)
	fref := canvas.NewCPUSurface(600, 300)
	f.paintFindBar(fref)
	r := f.findBarLayout()
	const count = "1/2"
	ctw := render.MeasureRichText(count, chromeTextAttr())
	tx := r.Count.X + (r.Count.W-ctw)/2
	fref.FillRect(image.Rect(tx, r.Count.Y, tx+ctw+1, r.Count.Y+r.Count.H), theme.Active().Tokens.SurfaceHighest)
	render.DrawBasicText(fref, count, tx,
		r.Count.Y+(r.Count.H-render.BasicTextHeight)/2+render.BasicTextBaseline, theme.Active().Tokens.OnSurfaceVariant)
	if p, same := imagesEqual(fgot.Image(), fref.Image()); !same {
		t.Errorf("find-bar count differs from the DrawBasicText reference at %v", p)
	}
}

// TestEditorChromeFollowsBaseFontSize pins that the chrome follows the
// theme's type scale: at BaseFontSize 22 (Body FontSize 19) the completion
// row and the hover popup's line are chromeTextMetrics' height, taller than
// at the default, and the find-bar count paints at MeasureRichText's width in
// the chrome face, wider than the reference em.
func TestEditorChromeFollowsBaseFontSize(t *testing.T) {
	hoverHeight := func() int {
		e := chromeCompletionEditor(t)
		e.hoverState = &hoverPopupState{Lines: []string{"func Foo()", "docs"}}
		_, _, _, h, ok := e.hoverPopupRect()
		if !ok {
			t.Fatal("hoverPopupRect: no popup")
		}
		return h
	}

	chromeTheme(t, 18)
	defRow := completionPopupRowHeight()
	defHover := hoverHeight()
	defCount := render.MeasureRichText("1/2", chromeTextAttr())

	chromeTheme(t, 22)
	if fs := chromeTextAttr().FontSize; fs != 19 {
		t.Fatalf("Body FontSize at base 22 = %d, want 19", fs)
	}
	lineH, _ := chromeTextMetrics()
	if row := completionPopupRowHeight(); row != lineH {
		t.Errorf("completion row height = %d, want chromeTextMetrics height %d", row, lineH)
	}
	if lineH <= defRow {
		t.Errorf("chrome line height %d at base 22, want > %d at the default", lineH, defRow)
	}
	if got, want := hoverHeight(), 2*lineH+2*hoverPopupPadding(); got != want {
		t.Errorf("hover popup height = %d, want %d (2 lines × %d + padding)", got, want, lineH)
	}
	if hh := hoverHeight(); hh <= defHover {
		t.Errorf("hover popup height %d at base 22, want > %d at the default", hh, defHover)
	}

	// The find-bar count: its painted ink fits the chrome face's measure and
	// is wider than the default's measure.
	f := chromeFindEditor(t)
	surf := canvas.NewCPUSurface(600, 300)
	f.paintFindBar(surf)
	r := f.findBarLayout()
	want := render.MeasureRichText("1/2", chromeTextAttr())
	if want <= defCount {
		t.Errorf("count width %d at base 22, want > %d at the default", want, defCount)
	}
	img := surf.Image()
	bg := theme.Active().Tokens.SurfaceHighest
	minX, maxX := math.MaxInt, -1
	for yy := r.Count.Y; yy < r.Count.Y+r.Count.H; yy++ {
		for xx := r.Count.X; xx < r.Count.X+r.Count.W; xx++ {
			if img.RGBAAt(xx, yy) != bg {
				minX, maxX = min(minX, xx), max(maxX, xx)
			}
		}
	}
	if maxX < 0 {
		t.Fatal("find-bar count painted no ink")
	}
	tx := r.Count.X + (r.Count.W-want)/2
	if minX < tx || maxX >= tx+want+1 {
		t.Errorf("count ink spans [%d, %d], want inside [%d, %d) (MeasureRichText %d from x %d)",
			minX, maxX, tx, tx+want+1, want, tx)
	}
	if inkW := maxX - minX + 1; inkW <= defCount-2 {
		t.Errorf("count ink width %d at base 22, want wider than the default's ~%d", inkW, defCount)
	}
}

// TestEditorDocumentTextUnaffected guards that the chrome change did not touch
// the document path: under the default theme a body paragraph's rune offsets
// and a code block's line height equal those recorded at this plan's base
// commit. (Document scaling is type-editor-doc-scale's.)
func TestEditorDocumentTextUnaffected(t *testing.T) {
	chromeTheme(t, 18)
	e := NewEditorFromSource("e", "Hello, wide world", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 2000, H: 200})
	lo, ok := e.layoutCache[e.Doc.Children()[0].NodeID()]
	if !ok {
		t.Fatal("no layout for the body paragraph")
	}
	// The base commit's offsets are v0.3.0's; v0.3.5 shapes the same text one
	// to two pixels wider along the line (internal/typesetting).
	wantOffsets := typesetting.Pick(map[string][]int{
		"v0.3.0": {0, 11, 19, 23, 27, 35, 38, 42, 54, 58, 66, 75, 79, 91, 99, 104, 108, 117},
		"v0.3.5": {0, 11, 19, 23, 27, 36, 39, 42, 55, 58, 67, 76, 80, 92, 101, 106, 110, 119},
	})
	if !reflect.DeepEqual(lo.RuneOffsets, wantOffsets) {
		t.Errorf("paragraph RuneOffsets = %v, want %v (base commit)", lo.RuneOffsets, wantOffsets)
	}
	lineH, _, _ := codeBlockLine(metricsFor(MarkdownFlavor{}))
	if want := 20; lineH != want {
		t.Errorf("code block line height = %d, want %d (base commit)", lineH, want)
	}
}
