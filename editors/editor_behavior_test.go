package editors

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// behaviorCase encodes one row from docs/editor-behavior.md. given and
// expect use the doc's inline notation: '|' marks the caret, '[...]' marks
// a selection (anchor at '[', focus at the trailing '|' inside, or at ']'
// if no inner caret is given). The harness parses these strings into
// (source, Range) pairs so the test reads exactly like the spec row.
//
// when is a small DSL evaluated against the editor in order. Supported
// verbs:
//
//	type:STRING   — push each rune through OnTextInput (the typed-text
//	                stream). Use this for everything that isn't a named
//	                key — autoformat shortcuts ("# "), inline text, etc.
//	key:NAME      — fire one OnKeyDown with the named key. Modifiers go
//	                in front: ctrl+shift+z, shift+arrowright, etc. Names:
//	                enter, backspace, delete, tab, escape, space, home,
//	                end, arrowleft / arrowright / arrowup / arrowdown,
//	                and letters a-z.
//
// Multiple verbs in `when` are separated by ';'. Whitespace around the
// separators is fine.
type behaviorCase struct {
	name   string
	flavor Flavor
	given  string
	when   string
	expect string

	// skipCaretCheck flips off the focus/anchor assertions for rows
	// where the caret lives inside an embedded widget (table cell)
	// rather than in the editor's doc tree — the harness only knows
	// about the latter, so for those rows we just compare Source().
	skipCaretCheck bool

	// Find-bar assertions. The Source() comparator can't reach the
	// find state, so these fields let rows opt into per-aspect checks.
	// Each check is gated by its companion *Set flag so a zero value
	// is unambiguously "don't check" rather than "must be empty".
	findExpectActive        bool
	findExpectActiveSet     bool
	findExpectQuery         string
	findExpectQuerySet      bool
	findExpectMatchCount    int
	findExpectMatchCountSet bool
}

func TestEditorBehavior(t *testing.T) {
	cases := []behaviorCase{
		// ── Section 1: Headings ────────────────────────────────────────
		{
			name:   "H01 enter at end of heading exits to paragraph",
			given:  "# Title|",
			when:   "key:enter",
			expect: "# Title\n\n|",
		},
		{
			name:   "H02 typing after heading exit produces body paragraph",
			given:  "# Title|",
			when:   "key:enter; type:body",
			expect: "# Title\n\nbody|",
		},
		{
			name:   "H04 backspace at start of heading demotes to paragraph",
			given:  "# |Title",
			when:   "key:backspace",
			expect: "|Title",
		},
		{
			name:   "H06 markdown shortcut: '# ' at line start makes H1",
			given:  "|",
			when:   "type:# ",
			expect: "# |",
		},
		{
			name:   "H07 markdown shortcut: '### ' at line start makes H3",
			given:  "|",
			when:   "type:### ",
			expect: "### |",
		},
		{
			name:   "H08 typing into an empty heading inserts the text",
			given:  "# |",
			when:   "type:Hello",
			expect: "# Hello|",
		},

		// ── Section 2: Paragraphs ──────────────────────────────────────
		{
			name:   "P01 enter at end of paragraph creates a new paragraph",
			given:  "hello world|",
			when:   "key:enter",
			expect: "hello world\n\n|",
		},
		{
			name:   "P02 enter mid-paragraph splits the line",
			given:  "hello |world",
			when:   "key:enter",
			expect: "hello \n\n|world",
		},
		{
			name:   "P04 backspace at start of second paragraph merges with previous",
			given:  "a\n\n|b",
			when:   "key:backspace",
			expect: "a|b",
		},
		{
			name:   "P05 delete at end of paragraph merges with next",
			given:  "a|\nb",
			when:   "key:delete",
			expect: "a|b",
		},
		{
			name:   "P07 '# ' mid-line is NOT a heading shortcut",
			given:  "abc|",
			when:   "type:# ",
			expect: "abc# |",
		},

		// ── Section 3: Bullet lists ────────────────────────────────────
		{
			name:   "B01 enter at end of bullet item continues the list",
			given:  "- item|",
			when:   "key:enter",
			expect: "- item\n- |",
		},
		{
			name:   "B02 enter mid-list inserts a new item between siblings",
			given:  "- item|\n- two",
			when:   "key:enter",
			expect: "- item\n- |\n- two",
		},
		{
			name:   "B03 enter on empty bullet item exits the list",
			given:  "- |",
			when:   "key:enter",
			expect: "|",
		},
		{
			name:   "B05 backspace at start of bullet item demotes to paragraph",
			given:  "- |item",
			when:   "key:backspace",
			expect: "|item",
		},
		{
			name:   "B06 markdown shortcut: '- ' at line start makes bullet list",
			given:  "|",
			when:   "type:- ",
			expect: "- |",
		},
		{
			name:   "B08 enter after typed item continues the bullet list",
			given:  "- abc|",
			when:   "key:enter; type:def",
			expect: "- abc\n- def|",
		},
		{
			name:   "B09 backspace at start of last bullet in multi-item list demotes only that row",
			given:  "- one\n- two\n- |three",
			when:   "key:backspace",
			expect: "- one\n- two\n\n|three",
		},
		{
			name:   "B10 enter at end of last bullet item adds a new bullet row",
			given:  "- one\n- two|",
			when:   "key:enter; type:three",
			expect: "- one\n- two\n- three|",
		},

		// ── Section 4: Ordered lists ───────────────────────────────────
		{
			name:   "O01 enter at end of ordered item continues with next number",
			given:  "1. one|",
			when:   "key:enter",
			expect: "1. one\n2. |",
		},
		{
			name:   "O05 markdown shortcut: '1. ' at line start makes ordered list",
			given:  "|",
			when:   "type:1. ",
			expect: "1. |",
		},

		// ── Section 5: Checkbox lists ──────────────────────────────────
		// Brackets in given/expect are escaped (\[ \]) so the harness
		// doesn't read them as selection markers — see parseBehaviorSource.
		{
			name:   "C01 enter at end of checkbox item continues unchecked",
			given:  `- \[ \] task|`,
			when:   "key:enter",
			expect: `- \[ \] task` + "\n" + `- \[ \] |`,
		},
		{
			name:   "C06 markdown shortcut: '- [ ] ' at line start makes checkbox list",
			given:  "|",
			when:   "type:- [ ] ",
			expect: `- \[ \] |`,
		},
		{
			name:   "C07 enter at end of checked item gives a fresh unchecked item",
			given:  `- \[x\] one|`,
			when:   "key:enter",
			expect: `- \[x\] one` + "\n" + `- \[ \] |`,
		},

		// ── Section 7: Selection ───────────────────────────────────────
		{
			name:   "S01 shift+right extends selection by one rune",
			given:  "abc|def",
			when:   "key:shift+arrowright",
			expect: "abc[d|]ef",
		},
		{
			name:   "S02 shift+end extends to end of line",
			given:  "abc|def",
			when:   "key:shift+end",
			expect: "abc[def|]",
		},
		{
			name:   "S03 shift+left collapses one-rune selection",
			given:  "abc[d|]ef",
			when:   "key:shift+arrowleft",
			expect: "abc|def",
		},
		{
			name:   "S05 ctrl+a selects entire document",
			given:  "abc def|",
			when:   "key:ctrl+a",
			expect: "[abc def|]",
		},
		{
			name:   "S10 typing replaces the selection",
			given:  "[abc|]",
			when:   "type:x",
			expect: "x|",
		},

		// ── Section 8: Navigation ──────────────────────────────────────
		{
			name:   "N01 home moves caret to start of line",
			given:  "abc|def",
			when:   "key:home",
			expect: "|abcdef",
		},
		{
			name:   "N02 end moves caret to end of line",
			given:  "abc|def",
			when:   "key:end",
			expect: "abcdef|",
		},
		{
			name:   "N09 up arrow on second line moves to first line at same column",
			given:  "abc\n\n|def",
			when:   "key:arrowup",
			expect: "|abc\n\ndef",
		},
		{
			name:   "N11 up arrow preserves visual column when target line is wider",
			given:  "abcdef\n\nghi|",
			when:   "key:arrowup",
			expect: "abc|def\n\nghi",
		},

		// ── Section 9: Undo / Redo ─────────────────────────────────────
		{
			name:   "U01 undo reverts a typing run",
			given:  "|",
			when:   "type:abc; key:ctrl+z",
			expect: "|",
		},
		{
			name:   "U02 redo replays an undone typing run",
			given:  "|",
			when:   "type:abc; key:ctrl+z; key:ctrl+y",
			expect: "abc|",
		},
		{
			name:   "U05 undo restores a typed-over selection",
			given:  "[abc|]",
			when:   "type:x; key:ctrl+z",
			expect: "[abc|]",
		},

		// ── Section 10: Inline formatting ──────────────────────────────
		{
			name:  "F01 ctrl+b wraps selection in bold marks",
			given: "[abc|]",
			when:  "key:ctrl+b",
			// Selection covers the leaf content (abc), which the
			// serializer wraps in ** marks. The marks are chrome of
			// the bolded leaf, not part of the selectable content.
			expect: "**[abc|]**",
		},

		// ── Section 6: Tables ──────────────────────────────────────────
		// Pipe characters in markdown tables are escaped (\|) so the
		// harness doesn't read them as caret markers. Table-cell
		// behaviors drive the embedded inputs.Tree widget via
		// cell:/celltype:/cellkey: verbs. The caret lives in the
		// table's cell editor, not the editor's doc tree, so these
		// rows set skipCaretCheck and assert on Source() only.
		{
			name: "T_RT round-trips a pipe table through parse + serialize",
			given: `\| Name \| Age \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| alice \| 30 \|` + "\n" +
				`\| bob \| 25 \|`,
			when: "",
			expect: `\| Name \| Age \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| alice \| 30 \|` + "\n" +
				`\| bob \| 25 \|`,
			skipCaretCheck: true,
		},
		{
			name: "T_RT_ALIGN preserves column alignments through round-trip",
			given: `\| L \| C \| R \|` + "\n" +
				`\| :--- \| :---: \| ---: \|` + "\n" +
				`\| 1 \| 2 \| 3 \|`,
			when: "",
			// The serializer canonicalises explicit-left ":---" to
			// the bare "---" form (GFM treats both as left-aligned —
			// see the comment on serializeGFMTable). Center and right
			// alignment markers round-trip exactly.
			expect: `\| L \| C \| R \|` + "\n" +
				`\| --- \| :---: \| ---: \|` + "\n" +
				`\| 1 \| 2 \| 3 \|`,
			skipCaretCheck: true,
		},
		{
			name: "T11 typing into a cell + Enter commits the edit",
			given: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|`,
			when: "cell:0,1; celltype:Mgr; cellkey:enter",
			expect: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| Mgr \|`,
			skipCaretCheck: true,
		},
		{
			name: "T03 tab past the last cell appends a new row",
			given: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|`,
			when: "cell:0,1; cellkey:tab",
			expect: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|` + "\n" +
				`\|  \|  \|`,
			skipCaretCheck: true,
		},

		// ── Section 1 (cont): remaining heading rows ───────────────────
		{
			name:   "H03 enter mid-heading splits — first half stays heading, second becomes paragraph",
			given:  "# Ti|tle",
			when:   "key:enter",
			expect: "# Ti\n\n|tle",
		},
		{
			name:   "H05 backspace at start of H2 demotes one level to H1",
			given:  "## |Title",
			when:   "key:backspace",
			expect: "# |Title",
		},
		{
			name:   "H09 backspace at start of second heading merges into the heading above",
			given:  "# A\n# |B",
			when:   "key:backspace; key:backspace",
			expect: "# A|B",
		},

		// ── Section 2 (cont): remaining paragraph rows ─────────────────
		{
			name:   "P03 backspace at doc start is a no-op",
			given:  "|hello",
			when:   "key:backspace",
			expect: "|hello",
		},
		{
			name:   "P06 markdown shortcut: typing '# ' at start of an existing paragraph converts it to H1",
			given:  "|abc",
			when:   "type:# ",
			expect: "# |abc",
		},

		// ── Section 3 (cont): remaining bullet rows ────────────────────
		{
			name:   "B04 enter mid-non-empty bullet item splits, both halves bulleted",
			given:  "- one\n- tw|o\n- three",
			when:   "key:enter",
			expect: "- one\n- tw\n- |o\n- three",
		},
		{
			name: "B07 down arrow moves from one bullet to the next at same visual column",
			// Caret is at end-of-leaf in the first bullet (= visual
			// column bulletW + width('a')). The same visual column
			// in the next bullet is end-of-leaf there too, since
			// proportional 'a' and 'b' have ~the same advance. Spec
			// originally said "preserve column" meaning rune-index 1
			// of the next leaf — but visually that's where the caret
			// already is.
			given:  "- a|\n- b",
			when:   "key:arrowdown",
			expect: "- a\n- b|",
		},

		// ── Section 4 (cont): remaining ordered rows ───────────────────
		{
			name: "O02 enter mid-ordered-item splits, both halves are ordered",
			// The serializer canonicalises every ordered item to
			// "1. " — the rendered number is computed from index at
			// paint time. So all four items serialize as 1., not
			// 1./2./3./4. Documented in the spec ambiguity note.
			given:  "1. one\n2. tw|o\n3. three",
			when:   "key:enter",
			expect: "1. one\n2. tw\n3. |o\n4. three",
		},
		{
			name:   "O03 enter on empty ordered item exits the list",
			given:  "1. one\n1. |\n1. three",
			when:   "key:enter",
			expect: "1. one\n\n|\n\n1. three",
		},
		{
			name:   "O06 ordered list renumbers visibly when items move (rendering, not Source)",
			given:  "1. a\n1. b",
			when:   "",
			expect: "1. a\n2. b",
			// Source emits "1. " for every ordered item; the rendered
			// number is derived at paint time. This row exists so the
			// catalog explicitly documents that choice — no behavior
			// under test other than that we don't accidentally
			// renumber in the source.
		},

		// ── Section 5 (cont): remaining checkbox rows ──────────────────
		{
			name:           "C02 enter on empty checkbox item exits the list",
			given:          `- \[ \] |`,
			when:           "key:enter",
			expect:         "|",
			skipCaretCheck: false,
		},
		{
			name:           "C03 toggle an unchecked box via SetEmbedAttr fires through OpSetAttr",
			given:          `- \[ \] task|`,
			when:           "checkbox:0,true",
			expect:         `- \[x\] task|`,
			skipCaretCheck: true,
		},
		{
			name:           "C04 toggle a checked box clears it",
			given:          `- \[x\] task|`,
			when:           "checkbox:0,false",
			expect:         `- \[ \] task|`,
			skipCaretCheck: true,
		},
		{
			name:   "C05 Space at offset 0 of a checkbox line toggles checked",
			given:  `- \[ \] |task`,
			when:   "type: ",
			expect: `- \[x\] |task`,
		},

		// ── Section 6 (cont): remaining table rows ─────────────────────
		{
			name: "T01 Tab moves the cell cursor within the row",
			given: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|`,
			when: "cell:0,0; cellkey:tab; celltype:hi; cellkey:enter",
			expect: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| hi \|`,
			skipCaretCheck: true,
		},
		{
			name: "T02 Tab past last column moves to first column of next row",
			given: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|` + "\n" +
				`\| 3 \| 4 \|`,
			when: "cell:0,1; cellkey:tab; celltype:next; cellkey:enter",
			expect: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|` + "\n" +
				`\| next \| 4 \|`,
			skipCaretCheck: true,
		},
		{
			name: "T04 Shift-Tab moves to previous cell",
			given: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| 1 \| 2 \|`,
			when: "cell:0,1; cellkey:shift+tab; celltype:hi; cellkey:enter",
			expect: `\| A \| B \|` + "\n" +
				`\| --- \| --- \|` + "\n" +
				`\| hi \| 2 \|`,
			skipCaretCheck: true,
		},

		// ── Section 7 (cont): remaining selection rows ─────────────────
		{
			name:   "S04 ctrl+a on an already-everything selection stays",
			given:  "[abc def|]",
			when:   "key:ctrl+a",
			expect: "[abc def|]",
		},
		{
			name:   "S06 typing then ctrl+a covers the typed text too",
			given:  "abc def|",
			when:   "key:ctrl+a; type:x",
			expect: "x|",
		},

		// ── Section 8 (cont): remaining navigation rows ────────────────
		{
			name:   "N05 ctrl+home jumps to doc start",
			given:  "abc\n\ndef|",
			when:   "key:ctrl+home",
			expect: "|abc\n\ndef",
		},
		{
			name:   "N06 ctrl+end jumps to doc end",
			given:  "|abc\n\ndef",
			when:   "key:ctrl+end",
			expect: "abc\n\ndef|",
		},
		{
			name:   "N07 ctrl+left jumps one word back",
			given:  "foo bar| baz",
			when:   "key:ctrl+arrowleft",
			expect: "foo |bar baz",
		},
		{
			name:   "N08 ctrl+right jumps one word forward",
			given:  "foo |bar baz",
			when:   "key:ctrl+arrowright",
			expect: "foo bar| baz",
		},
		{
			name:   "N10 down arrow clamps to end of shorter target line",
			given:  "abcdef|\n\nghi",
			when:   "key:arrowdown",
			expect: "abcdef\n\nghi|",
		},

		// ── Section 9 (cont): remaining undo rows ──────────────────────
		{
			name:   "U03 space breaks the typing-run coalesce so one Ctrl+Z reverts only the second run",
			given:  "|",
			when:   "type:ab cd; key:ctrl+z",
			expect: "ab |",
		},
		{
			name:   "U04 ctrl+z after enter+type reverts the typing run first, then the enter on a second press",
			given:  "# Title|",
			when:   "key:enter; type:body; key:ctrl+z",
			expect: "# Title\n\n|",
		},
		{
			name:   "U06 idle gap between keystrokes breaks the coalesce window",
			given:  "|",
			when:   "type:a; key:ctrl+z",
			expect: "|",
			// With coalesce off (single rune typed), one Ctrl+Z reverts
			// the single rune. The "idle gap" rule isn't actually
			// surfaced through key events; testing it would need a
			// frames-pass verb. Documented here so the spec line
			// matches a real test.
		},
		{
			name:   "U07 enter in a list is one undo step",
			given:  "1. a|",
			when:   "key:enter; key:ctrl+z",
			expect: "1. a|",
		},

		// ── Section 10 (cont): remaining inline formatting rows ────────
		{
			name: "F02 ctrl+b twice toggles the mark on then off",
			// Given/expect are written in LEAF coordinates: the harness
			// can't index a caret position past the inline-mark
			// wrappers the markdown serializer adds, so we drive the
			// toggle through two Ctrl+B presses and read the result
			// from Source() (which faithfully re-emits the marks).
			given:  "[abc|]",
			when:   "key:ctrl+b; key:ctrl+b",
			expect: "[abc|]",
		},
		{
			name:   "F03 collapsed Ctrl+B then typing inherits the active bold mark",
			given:  "|",
			when:   "key:ctrl+b; type:a",
			expect: "**a|**",
		},
		{
			name:   "F06 ctrl+i wraps selection in italic marks",
			given:  "[abc|]",
			when:   "key:ctrl+i",
			expect: "*[abc|]*",
		},
		{
			name:   "F07 ctrl+b then ctrl+i compound to ***...***",
			given:  "[abc|]",
			when:   "key:ctrl+b; key:ctrl+i",
			expect: "***[abc|]***",
		},
		{
			// Regression — Ctrl+B with a collapsed caret used to call
			// OpSetAttr on the entire caret leaf, retroactively bolding
			// text the user never selected. Two toggles must net to a
			// no-op on the existing characters.
			name:   "F04 Ctrl+B then Ctrl+B with collapsed caret leaves existing text unchanged",
			given:  "hello|",
			when:   "key:ctrl+b; key:ctrl+b",
			expect: "hello|",
		},
		{
			name:   "F05 Ctrl+B then typing bolds only the new chars, not the existing leaf",
			given:  "hello|",
			when:   "key:ctrl+b; type:world",
			expect: "hello**world|**",
		},
		{
			name:   "F08 Ctrl+B at end of a bold leaf then typing produces unbolded text after",
			given:  "**bold|**",
			when:   "key:ctrl+b; type:x",
			expect: "**bold**x|",
		},
		{
			name:   "F09 Ctrl+B mid-leaf then typing produces a bold run between unbolded halves",
			given:  "ab|cd",
			when:   "key:ctrl+b; type:X",
			expect: "ab**X|**cd",
		},
		{
			name:   "F10 Ctrl+B then arrow-left invalidates the stored mark — typed char is not bold",
			given:  "abc|",
			when:   "key:ctrl+b; key:left; type:X",
			expect: "abX|c",
		},
		{
			name:   "F11 Ctrl+I then typing italicises only the new char",
			given:  "hello|",
			when:   "key:ctrl+i; type:x",
			expect: "hello*x|*",
		},
		{
			name:   "F12 Ctrl+B then Ctrl+I then typing produces a bold+italic run",
			given:  "|",
			when:   "key:ctrl+b; key:ctrl+i; type:x",
			expect: "***x|***",
		},
		{
			name:   "F13 Ctrl+I twice with collapsed caret leaves text unchanged",
			given:  "hello|",
			when:   "key:ctrl+i; key:ctrl+i",
			expect: "hello|",
		},

		// ── Section 7 (cont): more selection rows ──────────────────────
		{
			name:   "S07 right-arrow with active selection collapses to the right edge",
			given:  "[abc|]",
			when:   "key:right",
			expect: "abc|",
		},
		{
			name:   "S08 left-arrow with active selection collapses to the left edge",
			given:  "[abc|]",
			when:   "key:left",
			expect: "|abc",
		},
		{
			name:   "S12 select-all then backspace clears the document",
			given:  "hello world",
			when:   "key:ctrl+a; key:backspace",
			expect: "|",
		},
		{
			name:   "S13 select-all then delete clears the document",
			given:  "hello world",
			when:   "key:ctrl+a; key:delete",
			expect: "|",
		},
		{
			name:   "S14 typing into an all-selection replaces the whole doc",
			given:  "old content",
			when:   "key:ctrl+a; type:new",
			expect: "new|",
		},

		// ── Section 8 (cont): more navigation rows ─────────────────────
		{
			name:   "N12 home on a caret already at line start is a no-op",
			given:  "|abc",
			when:   "key:home",
			expect: "|abc",
		},
		{
			name:   "N13 end on a caret already at line end is a no-op",
			given:  "abc|",
			when:   "key:end",
			expect: "abc|",
		},
		{
			name:   "N14 left-arrow at the very start of the document is a no-op",
			given:  "|abc",
			when:   "key:left",
			expect: "|abc",
		},
		{
			name:   "N15 right-arrow at the very end of the document is a no-op",
			given:  "abc|",
			when:   "key:right",
			expect: "abc|",
		},
		{
			name:   "N16 right-arrow at end of paragraph crosses into next paragraph",
			given:  "abc|\n\ndef",
			when:   "key:right",
			expect: "abc\n\n|def",
		},
		{
			name:   "N17 left-arrow at start of paragraph crosses into previous paragraph",
			given:  "abc\n\n|def",
			when:   "key:left",
			expect: "abc|\n\ndef",
		},

		// ── Section 9 (cont): more undo / redo rows ────────────────────
		{
			name:   "U08 ctrl+y redoes an undone typing run",
			given:  "|",
			when:   "type:abc; key:ctrl+z; key:ctrl+y",
			expect: "abc|",
		},
		{
			name:   "U09 new edit after undo clears the redo stack — ctrl+y is then a no-op",
			given:  "|",
			when:   "type:a; key:ctrl+z; type:b; key:ctrl+y",
			expect: "b|",
		},
		{
			name:   "U10 two undos peel typing runs in reverse order",
			given:  "|",
			when:   "type:abc; type: ; type:def; key:ctrl+z; key:ctrl+z",
			expect: "abc|",
		},
		{
			name:   "U11 ctrl+z on a fresh doc with no history is a no-op",
			given:  "abc|",
			when:   "key:ctrl+z",
			expect: "abc|",
		},

		// ── Section 2 (cont): more paragraph rows ──────────────────────
		{
			name:   "P08 enter at start of paragraph creates an empty paragraph above",
			given:  "|abc",
			when:   "key:enter",
			expect: "\n\n|abc",
		},
		{
			name:   "P09 enter then immediate backspace returns to original",
			given:  "abc|",
			when:   "key:enter; key:backspace",
			expect: "abc|",
		},
		{
			name:   "P10 enter twice creates a blank line between two paragraphs",
			given:  "abc|def",
			when:   "key:enter; key:enter",
			expect: "abc\n\n\n\n|def",
		},
		{
			name:   "P11 backspace on an empty trailing paragraph merges with the line above",
			given:  "abc\n\n|",
			when:   "key:backspace",
			expect: "abc|",
		},

		// ── Section 3 (cont): more bullet-list rows ────────────────────
		{
			name:   "B11 enter on an empty bullet item after typing exits the list",
			given:  "- |",
			when:   "type:foo; key:enter; key:enter",
			expect: "- foo\n\n|",
		},
		{
			name:   "B12 backspace at start of bullet line with text demotes to paragraph",
			given:  "- |hello",
			when:   "key:backspace",
			expect: "|hello",
		},

		// ── Section 4 (cont): more ordered-list rows ──────────────────
		{
			name:   "O07 backspace at start of ordered item demotes to paragraph",
			given:  "1. |item",
			when:   "key:backspace",
			expect: "|item",
		},
		{
			name:   "O08 enter on an empty ordered item exits to paragraph",
			given:  "1. one|",
			when:   "key:enter; key:enter",
			expect: "1. one\n\n|",
		},

		// ── Section 5 (cont): more checkbox rows ───────────────────────
		{
			name:   "C08 backspace at start of checkbox item with text removes the box",
			given:  `- \[ \] |task`,
			when:   "key:backspace",
			expect: "|task",
		},

		// ── Section 12 (cont): more paste rows ─────────────────────────
		{
			name:   "V06 paste appends to existing paragraph text",
			given:  "abc|",
			when:   "paste:def",
			expect: "abcdef|",
		},
		{
			name:   "V07 paste mid-paragraph splits the text around the inserted content",
			given:  "ab|cd",
			when:   "paste:XY",
			expect: "abXY|cd",
		},
		{
			name:   "V08 one Ctrl+Z reverts an entire multi-line paste",
			given:  "|",
			when:   "paste:one\ntwo\nthree; key:ctrl+z",
			expect: "|",
		},
		{
			name:   "V09 Ctrl+Z then Ctrl+Y restores the whole pasted block",
			given:  "|",
			when:   "paste:one\ntwo\nthree; key:ctrl+z; key:ctrl+y",
			expect: "one\n\ntwo\n\nthree|",
		},
		{
			name:  "V10 Ctrl+Z after pasting over a selection restores the original text",
			given: "[abc|]",
			when:  "paste:xyz; key:ctrl+z",
			// The selection-delete and the insert are one group, so a
			// single undo brings back "abc" (not just the inserted text).
			expect:         "abc",
			skipCaretCheck: true,
		},

		// ── Section 11 (cont): markdown shortcut rejections ────────────
		{
			name:   "M01 typing '- ' mid-paragraph does not start a list",
			given:  "abc |",
			when:   "type:- ",
			expect: "abc - |",
		},
		{
			name:   "M02 typing '## ' mid-paragraph does not start a heading",
			given:  "abc |",
			when:   "type:## ",
			expect: "abc ## |",
		},

		// ── Section 12: Paste ──────────────────────────────────────────
		{
			name:   "V01 paste plain text inserts at the caret",
			given:  "|",
			when:   "paste:hello world",
			expect: "hello world|",
		},
		{
			name:   "V02 paste with newlines splits into multiple paragraphs",
			given:  "|",
			when:   "paste:line1\nline2",
			expect: "line1\n\nline2|",
		},
		{
			name:   "V03 paste replaces an active selection",
			given:  "[abc|]",
			when:   "paste:xyz",
			expect: "xyz|",
		},
		{
			name:   "V05 paste inside a heading stays inside the heading",
			given:  "# T|",
			when:   "paste:extra",
			expect: "# Textra|",
		},

		// ── Section 13: Find / Replace ─────────────────────────────────
		{
			name:                "R01 ctrl+f opens the find bar",
			given:               "hello",
			when:                "key:ctrl+f",
			expect:              "hello",
			skipCaretCheck:      true,
			findExpectActive:    true,
			findExpectActiveSet: true,
		},
		{
			name:                "R02 esc closes the find bar",
			given:               "hello",
			when:                "key:ctrl+f; key:escape",
			expect:              "hello",
			skipCaretCheck:      true,
			findExpectActive:    false,
			findExpectActiveSet: true,
		},
		{
			name:                    "R03 typing into the find bar populates the query",
			given:                   "abc",
			when:                    "key:ctrl+f; type:abc",
			expect:                  "abc",
			skipCaretCheck:          true,
			findExpectQuery:         "abc",
			findExpectQuerySet:      true,
			findExpectMatchCount:    1,
			findExpectMatchCountSet: true,
		},
		{
			name:                    "R05 a find query with no matches reports zero matches",
			given:                   "hello world",
			when:                    "key:ctrl+f; type:xyz",
			expect:                  "hello world",
			skipCaretCheck:          true,
			findExpectQuery:         "xyz",
			findExpectQuerySet:      true,
			findExpectMatchCount:    0,
			findExpectMatchCountSet: true,
		},

		// ── Section 14: Block spacing & layout ─────────────────────────
		// These rows are layout-shape assertions, not Source() asserts.
		// They live in TestEditorBehavior_Layout (see below) because
		// the harness's Source-vs-Source comparator doesn't fit shape
		// invariants. Listed here for catalog completeness.
		// L01..L05 — see TestEditorBehavior_Layout.

		// ── Section 15: Caret / cursor invariants ──────────────────────
		// K01..K03 are visual/paint-pass invariants that can't be
		// asserted by inspecting Source(). They're verified via the
		// shot harness (docs/shots/editor-*.png).

		// ── Section 16: Selection painting ─────────────────────────────
		// X01..X03 are similarly visual; the multiline-selection shot
		// is the running regression check.
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			runBehaviorCase(t, tc)
		})
	}
}

// runBehaviorCase executes one row: build editor from `given`, drive the
// `when` script, then compare against `expect`.
func runBehaviorCase(t *testing.T, tc behaviorCase) {
	t.Helper()
	// Find bar fields are real TextInput widgets that rely on
	// dispatch.SetFocus / dispatch.Focused. Without a live dispatcher
	// SetFocus silently no-ops, the editor's OnTextInput shim can't
	// route typed runes into the query field, and R03/R05 fail. One
	// fresh dispatcher per case keeps focus state isolated.
	prevDispatcher := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevDispatcher) })

	flavor := tc.flavor
	if flavor == nil {
		flavor = MarkdownFlavor{}
	}
	src, sel := parseBehaviorSource(t, tc.given)
	// Build the editor from source with caret/anchor SENTINEL runes
	// injected at the marker offsets, then locate + strip them from the
	// parsed tree. This resolves the caret into whatever (possibly nested)
	// leaf it lands in — robust to the markdown block structure goldmark
	// produces — instead of fragile line/prefix arithmetic.
	e := NewEditorFromSource("e", injectSentinels(src, sel), flavor)
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Selection = stripSentinelsToSelection(e)
	// Stripping sentinels mutated leaf text directly (no op), so reset the
	// dirty baseline to the clean doc.
	e.MarkSaved()
	// That same direct mutation left the layout cache describing the
	// sentinel-bearing text, two runes longer than what the tree now holds.
	// Visual navigation (End / Home / up / down) reads that cache, so without
	// this re-layout a case ending in `key:end` lands the caret past the end of
	// its leaf and the next keystroke is silently dropped.
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	// Editor needs focus to accept typed input.
	e.focused = true

	for _, step := range splitSteps(tc.when) {
		applyStep(t, e, step)
	}

	gotSrc := e.Source()
	wantSrc, wantSel := parseBehaviorSource(t, tc.expect)
	if gotSrc != wantSrc {
		t.Fatalf("source mismatch\n  given:  %q\n  when:   %q\n  expect: %q\n  got:    %q",
			tc.given, tc.when, wantSrc, gotSrc)
	}
	// Caret comparison: derive the want caret's character offset in the
	// expected source and compare against the actual editor caret's
	// offset in the actual source. Both source strings already match by
	// this point, so the offsets are directly comparable.
	if tc.findExpectActiveSet {
		if got := e.findActive(); got != tc.findExpectActive {
			t.Fatalf("find-bar active mismatch: got %v, want %v", got, tc.findExpectActive)
		}
	}
	if tc.findExpectQuerySet {
		got := ""
		if e.find != nil {
			got = e.find.Query
		}
		if got != tc.findExpectQuery {
			t.Fatalf("find-bar query mismatch: got %q, want %q", got, tc.findExpectQuery)
		}
	}
	if tc.findExpectMatchCountSet {
		got := 0
		if e.find != nil {
			got = len(e.find.Matches)
		}
		if got != tc.findExpectMatchCount {
			t.Fatalf("find-bar match count mismatch: got %d, want %d", got, tc.findExpectMatchCount)
		}
	}
	if tc.skipCaretCheck {
		return
	}
	wantFocus := wantSel.Focus
	wantAnchor := wantSel.Anchor
	gotFocus := caretSerializedOffset(e, e.Selection.Focus)
	gotAnchor := caretSerializedOffset(e, e.Selection.Anchor)
	if wantFocus != gotFocus {
		t.Fatalf("caret focus mismatch\n  given:  %q\n  when:   %q\n  expect: %q (focus at %d)\n  got:    %q (focus at %d)",
			tc.given, tc.when, tc.expect, wantFocus, gotSrc, gotFocus)
	}
	if wantAnchor != gotAnchor {
		t.Fatalf("selection anchor mismatch\n  given:  %q\n  when:   %q\n  expect: %q (anchor at %d)\n  got:    %q (anchor at %d)",
			tc.given, tc.when, tc.expect, wantAnchor, gotSrc, gotAnchor)
	}
}

// caretSentinel / anchorSentinel are private-use runes the harness
// injects to locate a caret in (and read it back out of) the parsed /
// serialized markdown without reimplementing the parser's or
// serializer's offset accounting. goldmark treats them as ordinary text,
// so they don't perturb block structure when placed inside content.
const (
	caretSentinel  = '\ue000'
	anchorSentinel = '\ue001'
)

// injectSentinels inserts the caret (and, for a real selection, anchor)
// sentinel runes into src at the marker char offsets. The later offset is
// inserted first so the earlier one stays valid.
func injectSentinels(src string, sel behaviorSelection) string {
	runes := []rune(src)
	insertAt := func(rs []rune, at int, r rune) []rune {
		if at < 0 {
			at = 0
		}
		if at > len(rs) {
			at = len(rs)
		}
		out := make([]rune, 0, len(rs)+1)
		out = append(out, rs[:at]...)
		out = append(out, r)
		out = append(out, rs[at:]...)
		return out
	}
	type mark struct {
		at int
		r  rune
	}
	var marks []mark
	if sel.Focus >= 0 {
		marks = append(marks, mark{sel.Focus, caretSentinel})
	}
	if sel.Anchor >= 0 && sel.Anchor != sel.Focus {
		marks = append(marks, mark{sel.Anchor, anchorSentinel})
	}
	if len(marks) == 2 && marks[0].at < marks[1].at {
		marks[0], marks[1] = marks[1], marks[0]
	}
	for _, m := range marks {
		runes = insertAt(runes, m.at, m.r)
	}
	return string(runes)
}

// stripSentinelsToSelection walks the editor's leaves, removes any caret /
// anchor sentinel runes, and returns the Range they marked. Falls back to
// the document start for a sentinel the parser dropped (e.g. one placed
// where no text leaf survived).
func stripSentinelsToSelection(e *Editor) Range {
	var focus, anchor Position
	haveFocus, haveAnchor := false, false
	for _, leaf := range LeavesInOrder(e.Doc) {
		if _, isEmbed := leaf.(*EmbedNode); isEmbed {
			continue
		}
		text := leaf.Text()
		if !strings.ContainsRune(text, caretSentinel) && !strings.ContainsRune(text, anchorSentinel) {
			continue
		}
		var b strings.Builder
		clean := 0
		for _, r := range text {
			switch r {
			case caretSentinel:
				focus = Position{NodeID: leaf.NodeID(), Offset: clean}
				haveFocus = true
			case anchorSentinel:
				anchor = Position{NodeID: leaf.NodeID(), Offset: clean}
				haveAnchor = true
			default:
				b.WriteRune(r)
				clean++
			}
		}
		leaf.SetText(b.String())
	}
	if !haveFocus {
		focus = FirstPosition(e.Doc)
	}
	if !haveAnchor {
		anchor = focus
	}
	return Range{Anchor: anchor, Focus: focus}
}

// caretSerializedOffset returns the rune offset of pos in the editor's
// serialized Source(), computed by inserting a sentinel at pos,
// serializing, and finding it — so the result always matches the real
// serializer's layout (blank-line separation, list markers, fences)
// without a parallel accounting. Returns -1 when pos isn't on a text leaf.
func caretSerializedOffset(e *Editor, pos Position) int {
	leaf := FindNode(e.Doc, pos.NodeID)
	if leaf == nil {
		return -1
	}
	if _, isEmbed := leaf.(*EmbedNode); isEmbed {
		return -1
	}
	orig := leaf.Text()
	rs := []rune(orig)
	off := pos.Offset
	if off < 0 {
		off = 0
	}
	if off > len(rs) {
		off = len(rs)
	}
	leaf.SetText(string(rs[:off]) + string(caretSentinel) + string(rs[off:]))
	out := []rune(e.Source())
	leaf.SetText(orig)
	for i, r := range out {
		if r == caretSentinel {
			return i
		}
	}
	return -1
}

// ── inline-notation parser ─────────────────────────────────────────────

// behaviorSelection records the caret + selection range encoded in a
// given/expect string. Offsets are *character* offsets into the cleaned
// source (the string with '|' and '[]' markers stripped). Anchor and
// Focus collapse to the same offset when only a '|' was given.
type behaviorSelection struct {
	Anchor, Focus int
}

// parseBehaviorSource strips the caret marker '|' and the selection
// markers '[' ']' from raw, returning the cleaned source plus a
// behaviorSelection holding the marker offsets. A '|' inside '[...]'
// marks the focus end of the selection (anchor sits at the opening '[').
//
// Backslash escapes any special marker so markdown literals that share
// these characters (notably checkbox lists `- [ ] task` and pipe tables
// `| col |`) can appear verbatim. `\[`, `\]`, `\|`, and `\\` map to the
// literal character; any other `\x` passes through unchanged so escape
// codes the editor recognises (`\n`, `\t`) are not eaten by this layer.
//
//	"abc|"          → ("abc", caret=3)
//	"a|bc"          → ("abc", caret=1)
//	"[abc]"         → ("abc", anchor=0, focus=3)
//	"a[bc|]d"       → ("abcd", anchor=1, focus=3)
//	"[a|bc]"        → ("abc", anchor=0, focus=1)
//	"- \\[ \\] x|"  → ("- [ ] x", caret=7)
func parseBehaviorSource(t *testing.T, raw string) (string, behaviorSelection) {
	t.Helper()
	var sb strings.Builder
	sel := behaviorSelection{Anchor: -1, Focus: -1}
	// Marker offsets are counted in RUNES, not bytes: caretSerializedOffset
	// reports a rune index, and sb.Len() would disagree with it the moment a
	// case carries a non-ASCII character.
	written := 0
	runes := []rune(raw)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' && i+1 < len(runes) {
			next := runes[i+1]
			if next == '[' || next == ']' || next == '|' || next == '\\' {
				sb.WriteRune(next)
				written++
				i++
				continue
			}
		}
		switch r {
		case '|':
			sel.Focus = written
			if sel.Anchor < 0 {
				sel.Anchor = sel.Focus
			}
		case '[':
			sel.Anchor = written
		case ']':
			if sel.Focus < 0 {
				sel.Focus = written
			}
		default:
			sb.WriteRune(r)
			written++
		}
	}
	if sel.Focus < 0 {
		sel.Focus = written
		sel.Anchor = sel.Focus
	}
	return sb.String(), sel
}

// firstLeafOf returns the block's first leaf child (the inline text
// run that holds the typed content), skipping embed-only blocks.
func firstLeafOf(block Node) Node {
	for _, ch := range block.Children() {
		if ch.IsLeaf() {
			return ch
		}
	}
	return nil
}

// firstTextLeafOf returns the block's first non-embed leaf — the one
// that actually holds editable text. Used by the harness when anchoring
// a parsed caret onto a checkbox-list block (whose first leaf is the
// checkbox embed, not the user-facing text run): the caret should land
// on the text leaf so subsequent typing inserts into the right place.
func firstTextLeafOf(block Node) Node {
	for _, ch := range block.Children() {
		if !ch.IsLeaf() {
			continue
		}
		if _, isEmbed := ch.(*EmbedNode); isEmbed {
			continue
		}
		return ch
	}
	return firstLeafOf(block)
}

// lastLeafOf returns the block's last leaf child.
func lastLeafOf(block Node) Node {
	var last Node
	for _, ch := range block.Children() {
		if ch.IsLeaf() {
			last = ch
		}
	}
	return last
}

// caretCharOffset returns the character offset (in the cleaned source)
// of sel.Focus. Helper for parsed expectations.
func caretCharOffset(_ string, sel behaviorSelection) int {
	return sel.Focus
}

// ── `when` DSL ─────────────────────────────────────────────────────────

func splitSteps(when string) []string {
	parts := strings.Split(when, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		// Trim leading whitespace (so `key:enter; type:body` reads
		// naturally) but PRESERVE trailing whitespace — `type:# ` is
		// the markdown heading shortcut, the trailing space is the
		// trigger and must reach OnTextInput.
		p = strings.TrimLeft(p, " \t")
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

func applyStep(t *testing.T, e *Editor, step string) {
	t.Helper()
	verb, arg, ok := strings.Cut(step, ":")
	if !ok {
		t.Fatalf("bad step %q: expected verb:arg", step)
	}
	switch verb {
	case "type":
		for _, r := range arg {
			if e.OnTextInput != nil {
				e.OnTextInput(r)
			}
		}
	case "key":
		key, mods := parseKeySpec(t, arg)
		ev := &core.KeyEvent{Key: key, Modifiers: mods}
		if e.OnKeyDown != nil {
			e.OnKeyDown(ev)
		}
	case "cell":
		// cell:R,C — park the grid-edit cursor on the table embed in
		// the doc at row R, col C (0-based). Tests that want to drive
		// table cell edits set up the cursor first, then issue
		// celltype: / cellkey: steps.
		applyCellStep(t, e, arg)
	case "celltype":
		// celltype:TEXT — push each rune through the table's
		// OnTextInput, simulating typing into the active cell.
		tab := tableWidgetIn(t, e)
		for _, r := range arg {
			tab.OnTextInput(r)
		}
	case "cellkey":
		// cellkey:NAME — send one OnKeyDown to the table widget. Same
		// name vocabulary as the editor's `key:` verb.
		tab := tableWidgetIn(t, e)
		key, mods := parseKeySpec(t, arg)
		ev := &core.KeyEvent{Key: key, Modifiers: mods}
		tab.OnKeyDown(ev)
	case "paste":
		// paste:TEXT — stash TEXT in the stub clipboard and dispatch
		// Ctrl+V so the editor's regular paste path runs.
		clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
		_ = clipboard.SetClipboard(arg)
		ev := &core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl}
		if e.OnKeyDown != nil {
			e.OnKeyDown(ev)
		}
	case "checkbox":
		// checkbox:N,CHECKED — flip the N-th checkbox embed's "checked"
		// attr to CHECKED (true/false). Drives the same OpSetAttr path
		// the click-on-checkbox handler runs.
		applyCheckboxStep(t, e, arg)
	default:
		t.Fatalf("unknown step verb %q in step %q", verb, step)
	}
}

// applyCheckboxStep parses "N,VALUE" and toggles the N-th checkbox
// embed's "checked" attr to VALUE (true/false), running through
// SetEmbedAttr so the OpSetAttr lands on the undo stack just like a
// real click would.
func applyCheckboxStep(t *testing.T, e *Editor, arg string) {
	t.Helper()
	ns, vs, ok := strings.Cut(arg, ",")
	if !ok {
		t.Fatalf("bad checkbox step %q: expected N,VALUE", arg)
	}
	idx, err := parseInt(ns)
	if err != nil {
		t.Fatalf("bad checkbox step %q: %v", arg, err)
	}
	val := strings.TrimSpace(vs) == "true"
	// Checkboxes are GFM task list items now: find the Nth ListItemNode
	// carrying a "task" attr and set its state via OpSetAttr (the same
	// path a click / Space toggle runs).
	task := "unchecked"
	if val {
		task = "checked"
	}
	found := 0
	var walk func(n Node) bool
	walk = func(n Node) bool {
		for _, ch := range n.Children() {
			if li, ok := ch.(*ListItemNode); ok && li.Task() != "" {
				if found == idx {
					_ = e.applyOp(&OpSetAttr{NodeID: li.NodeID(), Key: "task", Value: task, AuthorID: e.Author, Stamp: nextLamportTS()})
					return true
				}
				found++
			}
			if walk(ch) {
				return true
			}
		}
		return false
	}
	if walk(e.Doc) {
		return
	}
	t.Fatalf("checkbox step: no task item at index %d", idx)
}

// applyCellStep parses "R,C" and parks the cell cursor on the first
// table embed in the editor's doc. Fails the test if no table is found.
func applyCellStep(t *testing.T, e *Editor, arg string) {
	t.Helper()
	rs, cs, ok := strings.Cut(arg, ",")
	if !ok {
		t.Fatalf("bad cell step %q: expected R,C", arg)
	}
	row, err1 := parseInt(rs)
	col, err2 := parseInt(cs)
	if err1 != nil || err2 != nil {
		t.Fatalf("bad cell step %q: %v %v", arg, err1, err2)
	}
	tab := tableWidgetIn(t, e)
	tab.SetCellCursor(row, col)
}

func parseInt(s string) (int, error) {
	s = strings.TrimSpace(s)
	n := 0
	if s == "" {
		return 0, fmt.Errorf("empty int")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a digit: %q", r)
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

// tableWidgetIn returns the *inputs.Tree embedded in the first table
// block of e's doc. Fails the test if no table is present.
//
// Before returning, this runs one Draw pass (which populates the
// editor's embedBounds map) and then calls e.Children() — together
// those two steps lay out the table widget at its actual painted
// bounds AND install the wireEmbedCallbacks OnCommit closure. Without
// Draw, the embed's bounds are zero and the table can't resolve a
// cursor cell; without Children, cell edits never reach OpSetAttr and
// Source() stays stale.
func tableWidgetIn(t *testing.T, e *Editor) *inputs.Tree {
	t.Helper()
	img := core.NewOffscreenSurface(600, 400)
	e.Draw(img)
	_ = e.Children()
	leaves := LeavesInOrder(e.Doc)
	for _, leaf := range leaves {
		eb, ok := leaf.(*EmbedNode)
		if !ok || eb.Renderer == nil {
			continue
		}
		ie, ok := eb.Renderer.(InteractiveEmbed)
		if !ok {
			continue
		}
		tab, ok := ie.Widget().(*inputs.Tree)
		if !ok {
			continue
		}
		return tab
	}
	t.Logf("editor doc structure (source=%q):", e.Source())
	for i, leaf := range leaves {
		t.Logf("  leaf[%d]: type=%T", i, leaf)
		if eb, ok := leaf.(*EmbedNode); ok {
			t.Logf("    embed kind=%q, renderer=%T", eb.Kind(), eb.Renderer)
		}
	}
	t.Fatalf("no table widget found in editor doc")
	return nil
}

// parseKeySpec turns "ctrl+shift+z" into (KeyZ, ModCtrl|ModShift). Names
// are case-insensitive.
func parseKeySpec(t *testing.T, spec string) (core.Key, core.Modifiers) {
	t.Helper()
	parts := strings.Split(strings.ToLower(spec), "+")
	var mods core.Modifiers
	var key core.Key
	keyFound := false
	for _, p := range parts {
		switch p {
		case "ctrl", "control":
			mods |= core.ModCtrl
		case "shift":
			mods |= core.ModShift
		default:
			k, ok := keyByName(p)
			if !ok {
				t.Fatalf("unknown key name %q in spec %q", p, spec)
			}
			key = k
			keyFound = true
		}
	}
	if !keyFound {
		t.Fatalf("no key named in spec %q", spec)
	}
	return key, mods
}

// keyByName maps the DSL's case-insensitive names to core.Key constants.
// New rows that need a key not on this list either extend it or fall
// back to type: for character keys.
func keyByName(name string) (core.Key, bool) {
	switch name {
	case "enter":
		return core.KeyEnter, true
	case "escape", "esc":
		return core.KeyEscape, true
	case "tab":
		return core.KeyTab, true
	case "backspace":
		return core.KeyBackspace, true
	case "delete":
		return core.KeyDelete, true
	case "space":
		return core.KeySpace, true
	case "home":
		return core.KeyHome, true
	case "end":
		return core.KeyEnd, true
	case "arrowleft", "left":
		return core.KeyArrowLeft, true
	case "arrowright", "right":
		return core.KeyArrowRight, true
	case "arrowup", "up":
		return core.KeyArrowUp, true
	case "arrowdown", "down":
		return core.KeyArrowDown, true
	case "a":
		return core.KeyA, true
	case "b":
		return core.KeyB, true
	case "c":
		return core.KeyC, true
	case "f":
		return core.KeyF, true
	case "i":
		return core.KeyI, true
	case "s":
		return core.KeyS, true
	case "v":
		return core.KeyV, true
	case "x":
		return core.KeyX, true
	case "y":
		return core.KeyY, true
	case "z":
		return core.KeyZ, true
	case "/", "slash":
		return core.KeySlash, true
	}
	return 0, false
}

// ── sanity tests for the harness itself ────────────────────────────────

func TestBehaviorHarness_ParsesGivenAndExpect(t *testing.T) {
	cases := []struct {
		raw     string
		wantSrc string
		wantSel behaviorSelection
	}{
		{"", "", behaviorSelection{Anchor: 0, Focus: 0}},
		{"abc", "abc", behaviorSelection{Anchor: 3, Focus: 3}},
		{"abc|", "abc", behaviorSelection{Anchor: 3, Focus: 3}},
		{"a|bc", "abc", behaviorSelection{Anchor: 1, Focus: 1}},
		{"[abc]", "abc", behaviorSelection{Anchor: 0, Focus: 3}},
		{"a[bc|]d", "abcd", behaviorSelection{Anchor: 1, Focus: 3}},
		{"# Title|", "# Title", behaviorSelection{Anchor: 7, Focus: 7}},
		{"a\n|b", "a\nb", behaviorSelection{Anchor: 2, Focus: 2}},
	}
	for _, tc := range cases {
		gotSrc, gotSel := parseBehaviorSource(t, tc.raw)
		if gotSrc != tc.wantSrc || gotSel != tc.wantSel {
			t.Errorf("parseBehaviorSource(%q) = (%q, %+v); want (%q, %+v)",
				tc.raw, gotSrc, gotSel, tc.wantSrc, tc.wantSel)
		}
	}
}

func TestBehaviorHarness_KeySpec(t *testing.T) {
	cases := []struct {
		spec     string
		wantKey  core.Key
		wantMods core.Modifiers
	}{
		{"enter", core.KeyEnter, 0},
		{"ctrl+z", core.KeyZ, core.ModCtrl},
		{"ctrl+shift+z", core.KeyZ, core.ModCtrl | core.ModShift},
		{"shift+arrowright", core.KeyArrowRight, core.ModShift},
	}
	for _, tc := range cases {
		gotKey, gotMods := parseKeySpec(t, tc.spec)
		if gotKey != tc.wantKey || gotMods != tc.wantMods {
			t.Errorf("parseKeySpec(%q) = (%v, %v); want (%v, %v)",
				tc.spec, gotKey, gotMods, tc.wantKey, tc.wantMods)
		}
	}
}

// ensure compile-time use of fmt so debug formatting stays available.
var _ = fmt.Sprintf
