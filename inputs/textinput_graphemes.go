package inputs

import "github.com/ricochet2200/glimmer/render"

// Caret movement, deletion and every click hit-test in this package walk the
// text by *visible character* — a grapheme cluster as the eye counts it — and
// only convert to a code point index for the fields. A family emoji, a flag
// and a combining accent are each one visible character but several code
// points, so a caret that steps one code point at a time lands inside them.
//
// Every step snaps its result back to a boundary with render.SnapGrapheme: a
// source that produced a boundary (lineStart, a word jump, a selection edge)
// is untouched, and one that can land mid-character is pulled back to the
// character's start. The steps themselves live next to the code they serve:
// the key handling in textinput_edit.go, the hit-test in textinput_caret.go.

// snapCaretBack is prev at a grapheme boundary. It differs from
// render.PrevGrapheme (which steps a whole character) by one code point, then
// snaps: a boundary index before prev stays put, and an index inside a
// character lands on that character's start.
func snapCaretBack(t *TextInput, prev int) int {
	if prev <= 0 {
		return 0
	}
	if prev > len(t.caretRunes()) {
		prev = len(t.caretRunes())
	}
	return render.SnapGrapheme(t.caretRunes(), prev-1)
}

// snapCaretFwd is next at a grapheme boundary: the same rule walked forward.
// A boundary index at or after next stays put; an index inside a character
// lands on that character's end.
func snapCaretFwd(t *TextInput, next int) int {
	rs := t.caretRunes()
	if next <= 0 {
		return 0
	}
	if next >= len(rs) {
		return len(rs)
	}
	return render.SnapGrapheme(rs, next)
}

// caretStepFwd is the caret one visible character forward: the next
// cluster boundary after the current one. From inside a cluster this is the
// cluster's end, so a press steps the whole character rather than stopping
// between two of its code points.
func caretStepFwd(t *TextInput) int {
	return render.NextGrapheme(t.caretRunes(), t.caretPos)
}

// caretStepBack is the caret one visible character back: the nearest
// cluster boundary strictly before the current one. From inside a cluster
// this is the cluster's start.
func caretStepBack(t *TextInput) int {
	return render.PrevGrapheme(t.caretRunes(), t.caretPos)
}

// caretRunes is the code point view every caret and deletion step below reads
// through: the value itself.
func (t *TextInput) caretRunes() []rune { return []rune(t.text) }
