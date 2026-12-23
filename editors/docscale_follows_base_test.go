package editors_test

// External test package: these tests run under themes.Light(), and themes
// imports editors, so an internal test cannot import themes. They read the
// paint path through the exports in bodysize_check_test.go
// (ParagraphEmForTest, CodeBlockEmForTest, RuneOffsetsForTest).
//
// The Go-flavor line is laid out in PlainTextFlavor: GoFlavor (editors/golang)
// reports ModeMonospace like it, and the document scale reads only the mode
// (metricsFor), so both paint at the same em. Importing editors/golang here
// would register GoFlavor in this package's test binary and break
// TestFlavorForKind_LeafKindsDegradeWithoutImport.

import (
	"math"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// docScaleSource holds a body paragraph, an H1, an H2 and an H6, in that
// block order.
const docScaleSource = "Body text\n\n# One\n\n## Two\n\n###### Six"

// installDocTheme sets the UI scale and then the theme (a theme is built at
// the scale it reads), restoring the previous scale and theme on cleanup.
func installDocTheme(t *testing.T, scale float64, th func() *theme.Theme) {
	t.Helper()
	prevTheme, prevScale := theme.Active(), render.UIScale()
	t.Cleanup(func() {
		render.SetUIScale(prevScale)
		theme.SetTheme(prevTheme)
	})
	render.SetUIScale(scale)
	theme.SetTheme(th())
}

// lightAtBase is the Light theme rebuilt at the given BaseFontSize.
func lightAtBase(base int) func() *theme.Theme {
	return func() *theme.Theme {
		tk := themes.LightTokens()
		tk.BaseFontSize = base
		return themes.Build(tk)
	}
}

// documentEms lays out docScaleSource in a markdown editor and returns the em
// each paragraph paints at, keyed by header level (0 for the body paragraph).
func documentEms(t *testing.T) map[int]float64 {
	t.Helper()
	fl := editors.MarkdownFlavor{}
	e := editors.NewEditorFromSource("e", docScaleSource, fl)
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 2000, H: 600})
	ems := map[int]float64{}
	for _, kid := range e.Doc.Children() {
		p, ok := kid.(*editors.ParagraphNode)
		if !ok {
			t.Fatalf("block is %T, want *editors.ParagraphNode", kid)
		}
		level, _ := p.Attr("headerLevel").(int)
		ems[level] = editors.ParagraphEmForTest(p, fl)
	}
	for _, level := range []int{0, 1, 2, 6} {
		if _, ok := ems[level]; !ok {
			t.Fatalf("no paragraph with header level %d in %q (got %v)", level, docScaleSource, ems)
		}
	}
	return ems
}

// goLineEm lays out one Go line in a monospace flavor (see the note at the top
// of the file) and returns the em it paints at, plus its laid-out rune offsets.
func goLineEm(t *testing.T, src string) (float64, []int) {
	t.Helper()
	fl := editors.PlainTextFlavor{}
	e := editors.NewEditorFromSource("g", src, fl)
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 4000, H: 200})
	p, ok := e.Doc.Children()[0].(*editors.ParagraphNode)
	if !ok {
		t.Fatalf("Go line block is %T, want *editors.ParagraphNode", e.Doc.Children()[0])
	}
	return editors.ParagraphEmForTest(p, fl), editors.RuneOffsetsForTest(e, 0)
}

func emNear(got, want float64) bool { return math.Abs(got-want) <= 1e-9 }

// TestDocumentSizesUnchangedAtDefault pins that moving the paragraph onto
// documentBodyRatio × the Body em changed nothing at the default theme and UI
// scale 1: every document em equals the old fixed-15 convention's, and a
// paragraph and a Go line lay out at the same rune offsets.
func TestDocumentSizesUnchangedAtDefault(t *testing.T) {
	installDocTheme(t, 1, themes.Light)

	ems := documentEms(t)
	codeEm := editors.CodeBlockEmForTest(editors.MarkdownFlavor{})
	goEm, _ := goLineEm(t, "x := 1")
	for _, tc := range []struct {
		name      string
		got, want float64
	}{
		{"paragraph", ems[0], 15},
		{"H1", ems[1], 30},
		{"H2", ems[2], 26.25},
		{"H6", ems[6], 15},
		{"code block", codeEm, 13.125},
		{"Go-flavor line", goEm, 12},
	} {
		if !emNear(tc.got, tc.want) {
			t.Errorf("%s em = %v, want %v (unchanged from the fixed-15 paragraph)", tc.name, tc.got, tc.want)
		}
	}

	// Rune offsets recorded at the base commit (c5a9ae2, before this plan:
	// Editor.BodyFontSize 0 → 15px paragraph, monospace docScale 1) under
	// themes.Light() at UI scale 1, through RuneOffsetsForTest. The Go line's
	// offsets are the same in GoFlavor and PlainTextFlavor at the base commit.
	const para = "Reading text, kerned: AVATAR Wolf."
	// v0.3.0 is the base commit's text engine; v0.3.5 sets the same text wider
	// (internal/typesetting).
	wantPara := typesetting.Pick(map[string][]int{
		"v0.3.0": {0, 10, 18, 27, 35, 39, 47, 56, 60, 66, 73, 81, 88, 91, 94, 103, 111, 116, 124, 133, 142, 146, 150, 158, 167, 175, 182, 192, 202, 206, 219, 228, 232, 237, 240},
		"v0.3.5": {0, 10, 18, 27, 36, 39, 48, 57, 61, 66, 75, 84, 90, 93, 96, 104, 113, 118, 127, 136, 145, 149, 153, 161, 170, 178, 185, 195, 205, 209, 222, 231, 235, 241, 244},
	})
	e := editors.NewEditorFromSource("e", para, editors.MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 4000, H: 200})
	if got := editors.RuneOffsetsForTest(e, 0); !reflect.DeepEqual(got, wantPara) {
		t.Errorf("paragraph rune offsets = %v, want %v (base commit)", got, wantPara)
	}

	const goSrc = "func main() { x := 1 }"
	wantGo := []int{0, 7, 14, 21, 28, 35, 42, 49, 56, 63, 70, 77, 84, 91, 98, 105, 112, 119, 126, 133, 140, 147, 154}
	if _, got := goLineEm(t, goSrc); !reflect.DeepEqual(got, wantGo) {
		t.Errorf("Go line rune offsets = %v, want %v (base commit)", got, wantGo)
	}
}

// TestDocumentFollowsBaseFontSize pins the owner decision (2026-11-25): the
// paragraph em is 1.25 × the Body role's em at any BaseFontSize, headings and
// code keep their ratios to the paragraph, and a monospace (Go) line paints at
// the Body em itself.
func TestDocumentFollowsBaseFontSize(t *testing.T) {
	for _, tc := range []struct {
		base         int
		bodyEm, para float64
	}{
		{16, 10.5, 13.125},
		{18, 12, 15},
		{22, 14.25, 17.8125},
	} {
		installDocTheme(t, 1, lightAtBase(tc.base))
		ui := render.UIEm()
		if !emNear(ui, tc.bodyEm) {
			t.Errorf("base %d: Body em (render.UIEm) = %v, want %v", tc.base, ui, tc.bodyEm)
		}
		ems := documentEms(t)
		if !emNear(ems[0], 1.25*ui) || !emNear(ems[0], tc.para) {
			t.Errorf("base %d: paragraph em = %v, want 1.25 × Body em %v = %v", tc.base, ems[0], ui, tc.para)
		}
		if want := 2.0 * ems[0]; !emNear(ems[1], want) {
			t.Errorf("base %d: H1 em = %v, want 2.0 × paragraph = %v", tc.base, ems[1], want)
		}
		if got, want := editors.CodeBlockEmForTest(editors.MarkdownFlavor{}), 0.875*ems[0]; !emNear(got, want) {
			t.Errorf("base %d: code block em = %v, want 0.875 × paragraph = %v", tc.base, got, want)
		}
		if got, _ := goLineEm(t, "x := 1"); !emNear(got, ui) {
			t.Errorf("base %d: Go-flavor line em = %v, want the Body em %v", tc.base, got, ui)
		}
	}
}

// TestDocumentScaleIndependentOfUIScale pins that the document is a ratio of
// two physical ems: at UI scale 2 the paragraph's logical em (physical ÷
// scale) equals its logical em at scale 1, where the old logical-15-over-
// physical-BaseEm convention halved it.
func TestDocumentScaleIndependentOfUIScale(t *testing.T) {
	logical := map[float64]float64{}
	for _, scale := range []float64{1, 2} {
		installDocTheme(t, scale, themes.Light)
		logical[scale] = documentEms(t)[0] / scale
	}
	if !emNear(logical[2], logical[1]) {
		t.Errorf("paragraph logical em at UI scale 2 = %v, want %v (its logical em at scale 1)", logical[2], logical[1])
	}
}
