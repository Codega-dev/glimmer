package editors

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// editorRems mirrors the Rem defaults normalizeTypeTokens installs: the
// owner-approved editor ratios to Paragraph (H1 2.0 … Code 0.875).
var editorRems = map[theme.EditorTextStyleVariant]float64{
	theme.EditorTextStyleH1:        2.0,
	theme.EditorTextStyleH2:        1.75,
	theme.EditorTextStyleH3:        1.5,
	theme.EditorTextStyleH4:        1.25,
	theme.EditorTextStyleH5:        1.125,
	theme.EditorTextStyleH6:        1.0,
	theme.EditorTextStyleParagraph: 1.0,
	theme.EditorTextStyleCode:      0.875,
}

// baseTheme installs a theme whose editor roles carry the Rem defaults and
// the FontSize values the theme builder would materialize at the given base
// (FontSize = round(base × Rem)), restoring the previous theme on cleanup.
func baseTheme(t *testing.T, baseSize int) {
	t.Helper()
	prev := theme.Active()
	th := &theme.Theme{}
	th.Tokens.BaseFontSize = baseSize
	for v, rem := range editorRems {
		th.Tokens.EditorTextStyles[v] = theme.TextStyle{
			Rem:      rem,
			FontSize: int(math.Round(float64(baseSize) * rem)),
		}
	}
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestEditorRolesAreParagraphRatios pins the editor's contract: heading,
// code-block and inline-code scales are ratios to the Paragraph role, so
// moving BaseFontSize never moves the editor. Equal at base 16, 18 and 22,
// and equal to the owner's ratios (H1 2.0, H2 1.75, H3 1.5, H4 1.25, H5 1.125,
// H6 1.0, Code 0.875 × doc scale).
func TestEditorRolesAreParagraphRatios(t *testing.T) {
	want := map[int]float64{1: 2.0, 2: 1.75, 3: 1.5, 4: 1.25, 5: 1.125, 6: 1.0}
	scales := map[int]map[int]float64{}
	for _, base := range []int{16, 18, 22} {
		baseTheme(t, base)
		m := metricsFor(MarkdownFlavor{})
		scales[base] = map[int]float64{}
		for level, ratio := range want {
			p := NewParagraphNode()
			p.SetAttr("headerLevel", level)
			if got := p.paragraphHeaderScale(); got != ratio {
				t.Errorf("base %d: H%d paragraphHeaderScale = %v, want %v", base, level, got, ratio)
			}
			scales[base][level] = p.paragraphHeaderScale()
		}
		if got, want := codeBlockScale(m), 0.875*m.docScale(); got != want {
			t.Errorf("base %d: codeBlockScale = %v, want 0.875 × doc scale %v", base, got, want)
		}
		// Inline code inside an H2, built the way inline_code_test.go does.
		e := NewEditorFromSource("e", "## head `mmmm` head", MarkdownFlavor{})
		e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
		kids := e.Doc.Children()
		if len(kids) == 0 {
			t.Fatalf("base %d: editor has no blocks", base)
		}
		p, ok := kids[0].(*ParagraphNode)
		if !ok {
			t.Fatalf("base %d: first block is %T", base, kids[0])
		}
		if got, want := p.codeSizeRatio(), 1.75; got != want {
			t.Errorf("base %d: H2 codeSizeRatio = %v, want %v", base, got, want)
		}
		if got, want := p.inlineCodeScale(m), 0.875*1.75*m.docScale(); got != want {
			t.Errorf("base %d: H2 inlineCodeScale = %v, want %v", base, got, want)
		}
		e.Close()
	}
	for level, ratio := range want {
		if scales[16][level] != scales[18][level] || scales[18][level] != scales[22][level] {
			t.Errorf("H%d scale moves with base: 16→%v 18→%v 22→%v, want %v",
				level, scales[16][level], scales[18][level], scales[22][level], ratio)
		}
	}

	// At base 18 the painted ems are today's: paragraph 15, H1 30, code 13.125.
	baseTheme(t, 18)
	m := metricsFor(MarkdownFlavor{})
	paraEm := render.BaseEm() * m.docScale()
	h1 := NewParagraphNode()
	h1.SetAttr("headerLevel", 1)
	h1Em := render.BaseEm() * h1.paragraphHeaderScale() * m.docScale()
	codeEm := render.BaseEm() * codeBlockScale(m)
	type emCase struct {
		name string
		got  float64
		want float64
	}
	for _, tc := range []emCase{
		{"paragraph", paraEm, 15},
		{"H1", h1Em, 30},
		{"code", codeEm, 13.125},
	} {
		if math.Abs(tc.got-tc.want) > 1e-9 {
			t.Errorf("%s em = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

// TestEditorRoleRatioAuthoredFontSize pins the absolute-size seam: a role
// authored directly (Rem == 0) ratios by FontSize.
func TestEditorRoleRatioAuthoredFontSize(t *testing.T) {
	prev := theme.Active()
	th := &theme.Theme{}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleH1] = theme.TextStyle{Rem: 0, FontSize: 40}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph] = theme.TextStyle{Rem: 0, FontSize: 20}
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })

	if got := editorRoleRatio(theme.EditorTextStyleH1); got != 2.0 {
		t.Errorf("editorRoleRatio(H1) = %v, want 2.0", got)
	}
}
