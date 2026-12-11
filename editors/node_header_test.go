package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestParagraphHeaderScale_FromTextStyle pins the linkage between editor
// heading sizes and the theme's EditorTextStyles table. Markdown H1/H2/H3 read
// FontSize from EditorTextStyleH1/H2/H3, so a theme that retunes those variants
// moves the editor's headings with it — the regression guard against reverting
// to hardcoded scale multipliers.
func TestParagraphHeaderScale_FromTextStyle(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	// A theme with known heading sizes. Use round multiples of the base
	// text height so the expected scales are exact.
	base := render.BasicTextHeight
	th := &theme.Theme{}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleH1] = theme.TextStyle{FontSize: base * 3}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleH2] = theme.TextStyle{FontSize: base * 2}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleH3] = theme.TextStyle{FontSize: base}
	theme.SetTheme(th)

	cases := []struct {
		level int
		want  float64
	}{
		{0, 1.0}, // not a heading
		{1, 3.0}, // H1 = 3× base
		{2, 2.0}, // H2 = 2× base
		{3, 1.0}, // H3 = 1× base
		{4, 1.0}, // H4 unset (FontSize 0) → body-scale fallback
	}
	for _, tc := range cases {
		p := NewParagraphNode()
		if tc.level > 0 {
			p.SetAttr("headerLevel", tc.level)
		}
		if got := p.paragraphHeaderScale(); got != tc.want {
			t.Errorf("headerLevel %d: scale = %v, want %v", tc.level, got, tc.want)
		}
	}
}

// TestParagraphHeaderScale_ZeroTextStyleFallsBackToBody guards the
// fallback: a theme that never populated the heading variants (FontSize
// 0) must not collapse headings to a zero-height scale — it falls back
// to body scale (1.0) rather than dividing by an unset size.
func TestParagraphHeaderScale_ZeroTextStyleFallsBackToBody(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(&theme.Theme{}) // empty: all TextStyle FontSize == 0

	p := NewParagraphNode()
	p.SetAttr("headerLevel", 1)
	if got := p.paragraphHeaderScale(); got != 1.0 {
		t.Errorf("unset text style: scale = %v, want 1.0 fallback", got)
	}
}
