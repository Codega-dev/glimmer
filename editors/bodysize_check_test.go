package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestEditorBodyLargerThanUIChrome verifies the deliberate split: editor
// document body renders larger than UI chrome (reading text vs glanceable
// chrome), by documentBodyRatio: the document paragraph em is 1.25 × the UI
// Body em (render.UIEm), which is the chrome's em. Both use the same sans
// face, so the width ratio equals the em ratio, at any BaseFontSize.
func TestEditorBodyLargerThanUIChrome(t *testing.T) {
	const s = "The quick brown fox jumps over the lazy dog"
	e := NewEditorFromSource("e", s, MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 4000, H: 200}) // wide enough: no wrap

	para := e.Doc.Children()[0]
	lo, ok := e.layoutCache[para.NodeID()]
	if !ok || len(lo.RuneOffsets) == 0 {
		t.Fatalf("no layout/offsets for body paragraph")
	}
	bodyW := lo.RuneOffsets[len(lo.RuneOffsets)-1] // editor body advance
	uiW := render.MeasureUITextWidth(s)            // UI chrome (label) advance

	if bodyW <= uiW {
		t.Fatalf("editor body width %d should exceed UI chrome %d (editor must read larger than chrome)", bodyW, uiW)
	}
	// Ratio should track documentBodyRatio (paragraph em / Body em, 1.25 at
	// the default); allow a little slack for integer font-size rounding.
	want := documentBodyRatio
	got := float64(bodyW) / float64(uiW)
	if got < want-0.06 || got > want+0.06 {
		t.Errorf("body/chrome width ratio %.3f, want ~%.3f (documentBodyRatio)", got, want)
	}
}

// The exports below are the window docscale_follows_base_test.go reads the
// paint path through: that test runs under themes.Light(), and themes imports
// editors, so it lives in package editors_test and cannot reach the
// unexported helpers. Each computes its value the way paint and layout do.

// ParagraphEmForTest is the em paragraph p's runs rasterize at under flavor
// fl, as ParagraphNode.Paint sets TextAttr.EmPx: render.BaseEm() × the
// paragraph's header scale × the flavor's document scale.
func ParagraphEmForTest(p *ParagraphNode, fl Flavor) float64 {
	return render.BaseEm() * p.paragraphHeaderScale() * metricsFor(fl).docScale()
}

// CodeBlockEmForTest is the em a code block's text rasterizes at under flavor
// fl: the EmPx of codeBlockLine's TextAttr, which measure, paint and the caret
// all read.
func CodeBlockEmForTest(fl Flavor) float64 {
	_, _, attr := codeBlockLine(metricsFor(fl))
	return attr.EmPx
}

// RuneOffsetsForTest is block i's laid-out rune offsets in e's layout cache —
// the X of each rune that paint positions glyphs at and the caret indexes —
// or nil when the block has no layout.
func RuneOffsetsForTest(e *Editor, i int) []int {
	kids := e.Doc.Children()
	if i < 0 || i >= len(kids) {
		return nil
	}
	lo, ok := e.layoutCache[kids[i].NodeID()]
	if !ok {
		return nil
	}
	return lo.RuneOffsets
}
