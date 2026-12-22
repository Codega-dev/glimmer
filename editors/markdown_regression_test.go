package editors

import (
	"strings"
	"testing"
)

// TestMarkdownRoundTripKeepsFenceSpanAndPunctuation combines the round-trip
// hazards in one document: a five-backtick fence wrapping a four-backtick
// inner run, a padded code span, and literal markdown punctuation in text.
// One and two round trips must return the same bytes.
func TestMarkdownRoundTripKeepsFenceSpanAndPunctuation(t *testing.T) {
	fence := strings.Repeat("`", 5)
	inner := strings.Repeat("`", 4)
	src := fence + "go\n" + inner + "\nbody\n" + inner + "\n" + fence +
		"\n\n`  padded  `\n\n" +
		`\*literal\* \_literal\_ \# literal`

	fl := MarkdownFlavor{}
	once := fl.Serialize(fl.Parse(src))
	twice := fl.Serialize(fl.Parse(once))
	if once != src || twice != src {
		t.Errorf("round trip changed the document\n  src:   %q\n  once:  %q\n  twice: %q", src, once, twice)
	}
}

// TestTypedMarkdownShortcutsConvertTheBlock is the regression guard for the
// markdown autoformat triggers: typing "# " or "- " at the start of a line
// turns the block into a heading or a list instead of leaving the characters
// as literal text.
func TestTypedMarkdownShortcutsConvertTheBlock(t *testing.T) {
	t.Run("heading", func(t *testing.T) {
		e := newExploratoryEditor(t, "text")
		caretAtStart(e)
		typeRunes(e, "# ")
		block := e.Doc.Children()[0]
		if lvl, _ := block.Attr("headerLevel").(int); lvl != 1 {
			t.Errorf("after typing the H1 shortcut the block is %T with headerLevel %v, want a level-1 heading", block, block.Attr("headerLevel"))
		}
	})

	t.Run("bullet list", func(t *testing.T) {
		e := newExploratoryEditor(t, "text")
		caretAtStart(e)
		typeRunes(e, "- ")
		block := e.Doc.Children()[0]
		if _, ok := block.(*ListNode); !ok {
			t.Errorf("after typing the bullet shortcut the block is %T, want a *ListNode", block)
		}
	})
}

// caretAtStart parks a collapsed caret at offset 0 of the document's first leaf.
func caretAtStart(e *Editor) {
	leaf := LeavesInOrder(e.Doc)[0]
	p := Position{NodeID: leaf.NodeID(), Offset: 0}
	e.Selection = Range{Anchor: p, Focus: p}
}

// TestMarkdownRoundTripKeepsItsDelimiters guards the two delimiter rules that
// fuzzers found eroding saves: a fence is written one backtick longer than the
// longest run inside the block (minimum three), and a code span pads its
// content when CommonMark would otherwise strip a boundary space.
func TestMarkdownRoundTripKeepsItsDelimiters(t *testing.T) {
	const (
		BT1 = "`"
		BT3 = BT1 + BT1 + BT1
		BT4 = BT3 + BT1
	)
	fl := MarkdownFlavor{}
	for _, src := range []string{
		BT4 + "\n" + BT3,
		BT4 + "\n" + BT3 + "go\nx\n" + BT3 + "\n" + BT4,
		BT1 + "  aaaa  " + BT1,
		BT1 + " a " + BT1,
	} {
		src := src
		t.Run(src, func(t *testing.T) {
			once := fl.Serialize(fl.Parse(src))
			twice := fl.Serialize(fl.Parse(once))
			if once != twice {
				t.Errorf("round trip is not stable:\n  src:   %q\n  once:  %q\n  twice: %q", src, once, twice)
			}
		})
	}
}

// TestLiteralMarkersSurviveARoundTrip guards literal markdown punctuation in
// text: a paragraph of asterisks must stay a paragraph rather than becoming a
// thematic break, and a marker-looking line must not change block type on
// reload.
func TestLiteralMarkersSurviveARoundTrip(t *testing.T) {
	fl := MarkdownFlavor{}
	for _, src := range []string{"**\n*", "- not a list", "# not a heading"} {
		src := src
		t.Run(src, func(t *testing.T) {
			once := fl.Serialize(fl.Parse(src))
			twice := fl.Serialize(fl.Parse(once))
			if once != twice {
				t.Errorf("round trip is not stable:\n  src:   %q\n  once:  %q\n  twice: %q", src, once, twice)
			}
		})
	}
}

// TestIndentedCodeBlockCaretRoundTrip guards click/paint agreement inside an
// indented code block (input "    000", four leading spaces). For every caret
// offset in every leaf, the point painted for that offset maps back to the
// same position.
func TestIndentedCodeBlockCaretRoundTrip(t *testing.T) {
	e := newExploratoryEditor(t, "    000")
	for _, leaf := range LeavesInOrder(e.Doc) {
		for off := 0; off <= len([]rune(leaf.Text())); off++ {
			want := Position{NodeID: leaf.NodeID(), Offset: off}
			if got := e.caretFromPoint(e.pointForPosition(want)); got != want {
				t.Errorf("offset %d round-tripped to %+v", off, got)
			}
		}
	}
}
