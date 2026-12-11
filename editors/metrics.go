package editors

import "github.com/ricochet2200/glimmer/render"

// textMetrics answers "how do I measure text for this flavor" in one
// place, so the monospace and proportional paths share node/caret call
// sites instead of branching on Mode() inline everywhere.
//
// It is a value type built cheaply from a Flavor; there are exactly two
// modes (monospace, proportional) and two concrete behaviors below — no
// speculative third, this is a real seam, not a YAGNI hatch.
//
// **invariant:** every measuring method's monospace branch reproduces the
// editor's historical fixed-cell arithmetic exactly at the scale it is given
// (advance = BasicGlyphAdvance, tab = TabVisualWidth cells). docScale's
// monospace branch is 1× the Body em (UIEm / BaseEm), exactly 1 at the
// default BaseFontSize, so monospace flavors are byte-for-byte unchanged there.
type textMetrics struct {
	proportional bool
}

// metricsFor builds the textMetrics for f. A nil flavor — or any flavor
// reporting ModeMonospace — yields the monospace metrics.
func metricsFor(f Flavor) textMetrics {
	return textMetrics{proportional: f != nil && f.Mode() == ModeProportional}
}

// docScale is the editor's document size multiplier for this flavor, over
// the reference em (render.BaseEm): editorDocScale (documentBodyRatio × the
// Body em) for proportional prose, 1× the Body em (UIEm / BaseEm) for
// monospace — so reading text renders larger than UI chrome while code keeps
// the chrome's size, and both follow BaseFontSize. Callers multiply a
// paragraph's header scale by this to get the effective render scale (paint,
// measurement, caret all agree).
func (m textMetrics) docScale() float64 {
	if m.proportional {
		return editorDocScale()
	}
	base := render.BaseEm()
	if base <= 0 {
		return 1
	}
	return render.UIEm() / base
}

// lineHeight returns the visual line height (Ascent+Descent) of one text
// line at the given heading scale (1.0 = body text).
func (m textMetrics) lineHeight(scale float64) int {
	if m.proportional {
		return render.UILineHeightAtScale(scale)
	}
	return render.MainLineHeightAtScale(scale)
}

// baseline returns the baseline offset from a line's top — the y value
// text.Draw expects — at the given heading scale.
func (m textMetrics) baseline(scale float64) int {
	if m.proportional {
		return render.UIBaselineAtScale(scale)
	}
	return render.MainBaselineAtScale(scale)
}

// runWidth returns the total pixel advance of run text s at the given
// scale. Proportional measurement is kerning-aware. Used for unstyled
// chrome (list markers, EOL pad), so it measures in the regular face.
func (m textMetrics) runWidth(s string, scale float64) int {
	if m.proportional {
		return render.MeasureUITextScaled(s, scale, render.FamilySans, render.WeightRegular, false)
	}
	return render.MeasureTextWidthScaled(s, scale)
}

// runeWidths returns the per-rune pixel advance of run text s at the
// given scale, in family fam at the given weight + slant. For proportional
// runs, kerning is folded into each rune's width so a running prefix-sum
// reproduces the pen positions the paint pass uses — measured in the same
// face (family/weight/italic) it paints with, so caret/wrap never diverge.
// For monospace runs every rune is one cell (tabs TabVisualWidth cells);
// the mono cell is weight- and family-stable, so fam/weight are ignored.
//
// This is the single source of per-rune widths: the wrap engine sums them
// for soft-wrap, and the caret model prefix-sums them for caret X / click
// hit-test.
func (m textMetrics) runeWidths(s string, scale float64, fam render.Family, fontFamily string, weight int, italic bool) []int {
	runes := []rune(s)
	w := make([]int, len(runes))
	if m.proportional {
		// A custom (host/Google) family resolves only through a TextAttr, so a
		// role using one measures via RichTextCaretOffsets — same face the paint
		// pass draws with, keeping the caret aligned. Bundled families keep the
		// lighter UICaretOffsets path.
		var offs []int
		if fontFamily != "" {
			offs = render.RichTextCaretOffsets(s, render.TextAttr{
				Proportional: true, Family: fam, FontFamily: fontFamily,
				Weight: weight, Italic: italic, EmPx: render.BaseEm() * scale,
			})
		} else {
			offs = render.UICaretOffsets(s, scale, fam, weight, italic)
		}
		for i := range runes {
			w[i] = offs[i+1] - offs[i]
		}
		return w
	}
	adv := render.MainGlyphAdvanceAtScale(scale)
	for i, r := range runes {
		w[i] = adv
		if r == '\t' {
			w[i] = adv * render.TabVisualWidth
		}
	}
	return w
}

// codeRuneWidths returns the per-rune advance of an inline code run at the
// given scale, in the Code role's face. Fixed-cell monospace flavors keep
// their historical cell arithmetic at that scale; proportional flavors measure
// the role's real face (family, weight, custom family), the face codeAttr
// paints in.
func (m textMetrics) codeRuneWidths(s string, scale float64) []int {
	if !m.proportional {
		return m.runeWidths(s, scale, render.FamilyMono, "", render.WeightRegular, false)
	}
	attr := codeAttr(render.BaseEm() * scale)
	runes := []rune(s)
	w := make([]int, len(runes))
	offs := codeLineOffsets(s, attr)
	for i := range runes {
		w[i] = offs[i+1] - offs[i]
	}
	return w
}
