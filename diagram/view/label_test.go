package view

import (
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func labelOf(raw string, markdown bool) *richLabel {
	return newRichLabel("l", diagram.Text{Raw: raw, Markdown: markdown}, false, false)
}

// words returns the words of every row, in order.
func words(l *richLabel) [][]string {
	var out [][]string
	for _, row := range l.rows {
		var r []string
		for _, p := range row {
			if p.label != nil {
				r = append(r, p.label.Text)
			}
		}
		out = append(out, r)
	}
	return out
}

func find(l *richLabel, word string) *piece {
	for _, p := range l.all {
		if p.label != nil && p.label.Text == word {
			return p
		}
	}
	return nil
}

// TestLabel_RunsAndBreaks: a break in any spelling starts a row, runs keep
// their attributes, and a row is as tall as one line of body text.
func TestLabel_RunsAndBreaks(t *testing.T) {
	for _, raw := range []string{"one<br>two", "one<BR/>two", "one<br />two", `one\ntwo`, "one\ntwo"} {
		l := labelOf(raw, false)
		sz := l.Measure(render.Constraints{})
		got := words(l)
		if len(got) != 2 || got[0][0] != "one" || got[1][0] != "two" {
			t.Errorf("%q: rows %v, want [[one] [two]]", raw, got)
		}
		one := labelOf("one", false).Measure(render.Constraints{})
		if sz.H != 2*one.H {
			t.Errorf("%q: height %d, want two lines of %d", raw, sz.H, one.H)
		}
	}

	l := labelOf("<b>bold</b> <i>ital</i> plain <b><i>both</i></b>", false)
	l.Measure(render.Constraints{})
	for word, want := range map[string][2]bool{"bold": {true, false}, "ital": {false, true}, "plain": {false, false}, "both": {true, true}} {
		p := find(l, word)
		if p == nil {
			t.Fatalf("no word %q", word)
		}
		if p.label.TextAttr.Bold != want[0] || p.label.TextAttr.Italic != want[1] {
			t.Errorf("%q: bold=%v italic=%v, want %v", word, p.label.TextAttr.Bold, p.label.TextAttr.Italic, want)
		}
	}
	// A bold run draws at the bold weight, not just the flag.
	if w := find(l, "bold").label.TextAttr.Weight; w < 600 {
		t.Errorf("bold weight %d", w)
	}
}

// TestLabel_SubAndSuperScripts: the small face, shifted off the line, and the
// row grows to hold the shift.
func TestLabel_SubAndSuperScripts(t *testing.T) {
	plain := labelOf("H2O", false)
	l := labelOf("H<sub>2</sub>O x<sup>2</sup>", false)
	sz := l.Measure(render.Constraints{})
	if base := plain.Measure(render.Constraints{}); sz.H <= base.H {
		t.Errorf("height %d, want more than a plain line's %d", sz.H, base.H)
	}
	sub, sup, h := find(l, "2"), l.all[len(l.all)-1], find(l, "H")
	if sub.script != scriptSub || sup.script != scriptSuper {
		t.Fatalf("scripts: %v %v", sub.script, sup.script)
	}
	if !(sup.y < h.y && sub.y > h.y) {
		t.Errorf("super y=%d, body y=%d, sub y=%d: want super above body above sub", sup.y, h.y, sub.y)
	}
	body := theme.Active().Tokens.UITextStyles[theme.UITextStyleBody].FontSize
	small := theme.Active().Tokens.UITextStyles[theme.UITextStyleLabel].FontSize
	if sub.label.TextAttr.FontSize != small || h.label.TextAttr.FontSize != body {
		t.Errorf("sizes: sub %d body %d, want the Label role %d and the Body role %d", sub.label.TextAttr.FontSize, h.label.TextAttr.FontSize, small, body)
	}
}

// TestLabel_LinkRun: a link run is underlined and takes the primary tone.
func TestLabel_LinkRun(t *testing.T) {
	l := labelOf(`go <a href="#x">there</a>`, false)
	l.Measure(render.Constraints{})
	link, plain := find(l, "there"), find(l, "go")
	if !link.label.TextAttr.Underline || plain.label.TextAttr.Underline {
		t.Errorf("underline: link %v plain %v", link.label.TextAttr.Underline, plain.label.TextAttr.Underline)
	}
	if link.label.TextColor != theme.TokenColor(theme.ColorPrimary) {
		t.Errorf("link colour %+v, want the Primary token", link.label.TextColor)
	}
	// Tinting the label leaves the link tone alone.
	l.SetTextColor(theme.Active().Tokens.Error)
	if link.label.TextColor != theme.TokenColor(theme.ColorPrimary) || plain.label.TextColor.IsZero() {
		t.Errorf("SetTextColor: link %+v plain %+v", link.label.TextColor, plain.label.TextColor)
	}
}

// TestLabel_MarkdownWraps: a markdown label wraps at Space(50) and parses
// bold and italic; a plain label of the same text stays on one line.
func TestLabel_MarkdownWraps(t *testing.T) {
	const long = "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron"
	limit := theme.Active().Tokens.Space(wrapMult)

	md := labelOf(long, true)
	sz := md.Measure(render.Constraints{})
	if len(md.rows) < 2 || sz.W > limit {
		t.Errorf("markdown: %d rows, width %d, want a wrap at %d", len(md.rows), sz.W, limit)
	}
	for i, w := range md.rowW {
		if w > limit {
			t.Errorf("row %d is %d wide, over %d", i, w, limit)
		}
	}
	// No row starts or ends on a gap.
	for i, row := range md.rows {
		if row[0].label == nil || row[len(row)-1].label == nil {
			t.Errorf("row %d begins or ends on a gap", i)
		}
	}

	plain := labelOf(long, false)
	if psz := plain.Measure(render.Constraints{}); len(plain.rows) != 1 || psz.W <= limit {
		t.Errorf("plain: %d rows, width %d: want one unwrapped line wider than %d", len(plain.rows), psz.W, limit)
	}

	em := labelOf("a **b** and *c* and __d__ and _e_", true)
	em.Measure(render.Constraints{})
	for w, want := range map[string][2]bool{"b": {true, false}, "c": {false, true}, "d": {true, false}, "e": {false, true}, "a": {}} {
		a := find(em, w).label.TextAttr
		if a.Bold != want[0] || a.Italic != want[1] {
			t.Errorf("%q: bold=%v italic=%v, want %v", w, a.Bold, a.Italic, want)
		}
	}

	// A narrow offer wraps tighter than Space(50).
	narrow := labelOf(long, true)
	narrow.Measure(render.Constraints{MaxW: limit / 2})
	if narrow.size.W > limit/2 && len(narrow.rows) > 1 {
		// A single word wider than the offer may overflow; a row of several may not.
		for i, row := range narrow.rows {
			if narrow.rowW[i] > limit/2 && len(row) > 1 {
				t.Errorf("row %d: %d wide, over the offered %d", i, narrow.rowW[i], limit/2)
			}
		}
	}
}

// TestLabel_RowsAreCentred: after Layout a shorter line sits in the middle of
// the widest one.
func TestLabel_RowsAreCentred(t *testing.T) {
	l := labelOf("a much longer first line<br>short", false)
	sz := l.Measure(render.Constraints{})
	l.Layout(render.Rect{X: 10, Y: 20, W: sz.W, H: sz.H})
	short := find(l, "short").label.Bounds()
	if want := 10 + (sz.W-short.W)/2; short.X != want {
		t.Errorf("short line at x=%d, want %d", short.X, want)
	}
	first := find(l, "a").label.Bounds()
	if first.X != 10 {
		t.Errorf("widest line at x=%d, want its left edge 10", first.X)
	}
	if short.Y <= first.Y {
		t.Errorf("second line y=%d is not below the first y=%d", short.Y, first.Y)
	}
}

// TestLabel_ChildrenAreInert: the words never take a click or a hover from the
// node that owns them.
func TestLabel_ChildrenAreInert(t *testing.T) {
	l := labelOf("one two<br><b>three</b>", false)
	for _, ch := range l.Children() {
		if !ch.Base().Inert {
			t.Errorf("word %q is not inert", ch.ID())
		}
	}
}

// TestLabel_EmptyLine: a blank line still takes a row, and an empty label is empty.
func TestLabel_EmptyLine(t *testing.T) {
	l := labelOf("a<br><br>b", false)
	l.Measure(render.Constraints{})
	if len(l.rows) != 3 {
		t.Errorf("rows %d, want 3", len(l.rows))
	}
	if !labelOf("", false).IsEmpty() || labelOf("x", false).IsEmpty() {
		t.Errorf("IsEmpty is wrong")
	}
}
