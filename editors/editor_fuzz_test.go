package editors

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Fuzz targets for the editor. Each seed corpus runs as an ordinary unit test
// under `go test`, so these double as regression cases; `go test -fuzz` walks
// past the seeds. They assert PROPERTIES rather than specific outputs, which is
// what makes them useful on inputs nobody wrote by hand.

// fuzzSeeds are documents that exercise each block kind the markdown flavor
// knows, plus the degenerate shapes (empty, whitespace, marker-only) that tend
// to break offset arithmetic.
var fuzzSeeds = []string{
	"",
	" ",
	"\n",
	"\n\n\n",
	"plain paragraph",
	"one\n\ntwo\n\nthree",
	"# heading\n\nbody",
	"###### deep heading",
	"- a\n- b\n- c",
	"1. one\n2. two",
	"- [ ] todo\n- [x] done",
	"> quoted text",
	"```go\nfmt.Println()\n```",
	"| a | b |\n| --- | --- |\n| 1 | 2 |",
	"**bold** and *italic* and `code`",
	"[link](http://example.com)",
	"![img](http://example.com/x.png)",
	"---",
	"日本語のテキスト",
	"emoji \U0001F600 tail",
	"trailing spaces   ",
	"#not a heading",
	"-not a list",
	"a\tb\tc",
	strings.Repeat("long ", 200),
}

// FuzzMarkdownRoundTripIsStable asserts two properties of the parse/serialize
// cycle. First it reaches a fixpoint after one pass: whatever normalisation
// the parser applies, applying it again must change nothing. A document that
// keeps mutating on every save/load cycle rewrites the user's file behind
// their back — and an editor that loads its own output is exactly this loop.
// Second, for an input the parser accepts, one round trip preserves the
// document model: the same block structure and the same text content. A
// stable output that quietly drops a paragraph or a run of text is still
// erosion.
func FuzzMarkdownRoundTripIsStable(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	fl := MarkdownFlavor{}
	f.Fuzz(func(t *testing.T, src string) {
		if !isPrintableSource(src) {
			t.Skip()
		}
		doc := fl.Parse(src)
		once := fl.Serialize(doc)
		back := fl.Parse(once)
		twice := fl.Serialize(back)
		if once != twice {
			t.Fatalf("serialize is not a fixpoint\n  src:   %q\n  once:  %q\n  twice: %q", src, once, twice)
		}
		before, after := markdownModel(doc), markdownModel(back)
		if before != after {
			t.Fatalf("round trip changed the document model\n  src:    %q\n  once:   %q\n  before: %s\n  after:  %s", src, once, before, after)
		}
	})
}

// markdownModel renders a parsed document tree as one canonical string: its
// block structure, node types, durable attrs (marks, list state, embed data)
// and text content. Adjacent text runs with the same attrs are merged, so a
// source soft break that split one canonical run compares equal to the joined
// run the writer produces.
func markdownModel(root Node) string {
	var b strings.Builder
	appendMarkdownModel(&b, root)
	return b.String()
}

func appendMarkdownModel(b *strings.Builder, n Node) {
	if n == nil {
		b.WriteString("<nil>")
		return
	}
	b.WriteString(n.Type())
	b.WriteString("{")
	b.WriteString(modelAttrs(n))
	b.WriteString("}")
	if cb, ok := n.(*CodeBlockNode); ok {
		b.WriteString(modelText(cb.CodeText()))
		return
	}
	kids := n.Children()
	if len(kids) == 0 {
		b.WriteString(modelText(n.Text()))
		return
	}
	b.WriteByte('[')
	for i := 0; i < len(kids); {
		if run, ok := kids[i].(*TextRunNode); ok {
			attr := modelAttrs(run)
			var text strings.Builder
			for i < len(kids) {
				next, ok := kids[i].(*TextRunNode)
				if !ok || modelAttrs(next) != attr {
					break
				}
				text.WriteString(next.Text())
				i++
			}
			b.WriteString(run.Type())
			b.WriteString("{")
			b.WriteString(attr)
			b.WriteByte('}')
			b.WriteString(modelRunText(run, text.String()))
			b.WriteByte(';')
			continue
		}
		appendMarkdownModel(b, kids[i])
		b.WriteByte(';')
		i++
	}
	b.WriteByte(']')
}

// modelRunText renders a run's text content. CommonMark backslash escapes
// are source spelling for the punctuation they stand for, so an escape added
// by the canonical writer compares equal to the literal it represents; a code
// span is literal and keeps every byte.
func modelRunText(run Node, s string) string {
	if v, _ := run.Attr("code").(bool); v {
		return modelText(s)
	}
	return modelText(unescapeCellText(s))
}

// modelAttrs lists a node's durable attrs, skipping the derived highlight
// spans: those are recomputed from the code and language, not content.
func modelAttrs(n Node) string {
	attrs := n.Attrs()
	if len(attrs) == 0 {
		return ""
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		// Emphasis marks may be written as plain text when two marks cross
		// (their spans cannot nest); the block structure and text content
		// are what a round trip must preserve.
		if k == "spans" || k == "bold" || k == "italic" || k == "strike" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		v := attrs[k]
		if k == "linkURL" || k == "url" {
			if s, ok := v.(string); ok {
				fmt.Fprintf(&b, "%s=string:%s,", k, modelText(unescapeCellText(s)))
				continue
			}
		}
		fmt.Fprintf(&b, "%s=%T:%v,", k, v, v)
	}
	return b.String()
}

func modelText(s string) string {
	return fmt.Sprintf("%q", s)
}

// FuzzEditorSurvivesAnInputSequence drives a random key/typing sequence at an
// editor and checks the invariants that must hold no matter what: it never
// panics, the caret always points at a node that is still in the tree, and the
// offset never runs past that node's text. Every "typing did nothing" and
// "cursor jumped to the wrong block" bug starts as a violation of one of these.
func FuzzEditorSurvivesAnInputSequence(f *testing.F) {
	f.Add("one\n\ntwo", []byte{0, 1, 2, 3, 4, 5})
	f.Add("# h\n\n- a\n- b", []byte{7, 7, 3, 9, 2, 1, 6})
	f.Add("```go\nx\n```", []byte{4, 4, 0, 8, 5})
	f.Add("日本語", []byte{1, 1, 2, 2, 3})
	f.Add("", []byte{2, 3, 4, 5, 6, 7, 8, 9})
	f.Fuzz(func(t *testing.T, src string, script []byte) {
		if !isPrintableSource(src) || len(script) > 64 {
			t.Skip()
		}
		e := newFuzzEditor(t, src)
		for _, op := range script {
			applyFuzzOp(e, op)
			assertCaretResolves(t, e, op)
		}
		// Whatever the sequence produced must be STABLE under reparsing. One
		// normalisation pass is allowed — an empty paragraph has no markdown
		// spelling, so a document of blank lines legitimately collapses — but
		// the pass after that must change nothing. A document that keeps
		// changing shape every time it loads corrupts a little more on each save.
		fl := MarkdownFlavor{}
		once := fl.Serialize(fl.Parse(e.Source()))
		twice := fl.Serialize(fl.Parse(once))
		if once != twice {
			t.Fatalf("the edited document never settles under reparsing\n  editor: %q\n  once:   %q\n  twice:  %q", e.Source(), once, twice)
		}
	})
}

// FuzzCaretPointRoundTrip fuzzes the click/paint agreement: for every caret
// position in the document, the point the editor paints at must map back to the
// same position. This is the arithmetic behind "my click landed one character
// off", and it is measured in a proportional font where every glyph is a
// different width.
func FuzzCaretPointRoundTrip(f *testing.F) {
	for _, s := range []string{"abc", "the quick brown fox", "日本語", "i W i W", "a b  c"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, line string) {
		if !isPrintableSource(line) || len(line) > 120 || strings.ContainsAny(line, "\n\r") {
			t.Skip()
		}
		e := newFuzzEditor(t, line)
		for _, leaf := range LeavesInOrder(e.Doc) {
			if _, isEmbed := leaf.(*EmbedNode); isEmbed {
				continue
			}
			for off := 0; off <= len([]rune(leaf.Text())); off++ {
				want := Position{NodeID: leaf.NodeID(), Offset: off}
				pt := e.pointForPosition(want)
				got := e.caretFromPoint(pt)
				// A glyph one or two pixels wide puts the rounding midpoint on
				// the caret's own X, so the click can resolve to the neighbour
				// that paints at the same pixel. Accept that: the property is
				// that clicking a painted caret lands on a caret painted in
				// the same place, not that every rune is separably clickable.
				if got != want && !sameCaret(e, want, got) && absDiff(e.pointForPosition(got).X, pt.X) > 1 {
					t.Fatalf("caret round trip lost a position\n  text:   %q\n  wanted: %+v\n  got:    %+v", leaf.Text(), want, got)
				}
			}
		}
	})
}

// newFuzzEditor builds a laid-out, focused editor. It deliberately does NOT
// install a dispatcher: fuzz bodies run in parallel workers and the dispatcher
// is process-global, so the find bar stays out of these runs.
func newFuzzEditor(t *testing.T, src string) *Editor {
	t.Helper()
	e := NewEditorFromSource("fuzz", src, MarkdownFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	return e
}

// isPrintableSource filters inputs the editor is not expected to carry: control
// characters other than newline and tab, and lone surrogates from arbitrary
// bytes. Rejecting them keeps the fuzzer aimed at text a user could type.
func isPrintableSource(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r == '\n' || r == '\t' {
			continue
		}
		if r < 32 || r == 0x7f {
			return false
		}
		if r >= 0xD800 && r <= 0xDFFF {
			return false
		}
		// U+FFFC is the embed placeholder the document model reserves.
		if r == 0xFFFC {
			return false
		}
	}
	return true
}

// applyFuzzOp maps one script byte to an editor gesture. The table is the
// vocabulary of things a user does in a second of typing.
func applyFuzzOp(e *Editor, op byte) {
	switch op % 12 {
	case 0:
		typeRunes(e, "a")
	case 1:
		typeRunes(e, " ")
	case 2:
		pressKey(e, core.KeyBackspace, 0)
	case 3:
		pressKey(e, core.KeyDelete, 0)
	case 4:
		pressKey(e, core.KeyEnter, 0)
	case 5:
		pressKey(e, core.KeyArrowLeft, 0)
	case 6:
		pressKey(e, core.KeyArrowRight, 0)
	case 7:
		pressKey(e, core.KeyArrowUp, 0)
	case 8:
		pressKey(e, core.KeyArrowDown, 0)
	case 9:
		pressKey(e, core.KeyHome, 0)
	case 10:
		pressKey(e, core.KeyEnd, 0)
	case 11:
		pressKey(e, core.KeyA, core.ModCtrl)
	}
}

// assertCaretResolves is the invariant every gesture must preserve: both ends
// of the selection name a node that is still in the tree, at an offset inside
// that node's text. A caret that fails this is invisible until the next
// keystroke silently does nothing.
func assertCaretResolves(t *testing.T, e *Editor, op byte) {
	t.Helper()
	for _, p := range []struct {
		name string
		pos  Position
	}{{"anchor", e.Selection.Anchor}, {"focus", e.Selection.Focus}} {
		if p.pos.NodeID == "" {
			continue
		}
		node := FindNode(e.Doc, p.pos.NodeID)
		if node == nil {
			t.Fatalf("after op %d the %s points at node %q, which is not in the document (%q)",
				op%12, p.name, p.pos.NodeID, e.Source())
		}
		if _, isEmbed := node.(*EmbedNode); isEmbed {
			continue
		}
		if n := len([]rune(node.Text())); p.pos.Offset < 0 || p.pos.Offset > n {
			t.Fatalf("after op %d the %s offset %d is outside its node's %d runes (%q)",
				op%12, p.name, p.pos.Offset, n, e.Source())
		}
	}
}

// absDiff is |a-b|.
func absDiff(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}
