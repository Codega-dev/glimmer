package slidetext

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/slidescript"
)

// Flavor is SlideScript source: one paragraph for each line, in the monospace
// face with line numbers, soft wrapped as its lines are mostly prose.
//
// **invariant:** it has no state; the colours and diagnostics come from the
// document alone.
type Flavor struct{ editors.PlainTextFlavor }

// Name is "slides", which FlavorKindFromFlavor maps to FlavorKindSlides.
func (Flavor) Name() string { return "slides" }

// Mode is monospace.
func (Flavor) Mode() editors.FlavorMode { return editors.ModeMonospace }

// SoftWrap is on.
func (Flavor) SoftWrap() bool { return true }

// HasGutter is on, for the line numbers.
func (Flavor) HasGutter() bool { return true }

// GutterText is the line's number.
func (Flavor) GutterText(line int) string { return strconv.Itoa(line + 1) }

// Parse is one paragraph for each line, coloured.
func (f Flavor) Parse(src string) editors.Node {
	doc := f.PlainTextFlavor.Parse(src)
	f.color(doc)
	return doc
}

// WireHighlight colours the document again after every edit, as a line can
// change what the ones after it are.
func (f Flavor) WireHighlight(e *editors.Editor) {
	e.SubscribeChanged(func(string) {
		if _, ok := e.Flavor.(Flavor); ok {
			f.color(e.Doc)
		}
	})
}

// Validate is what slidescript.Check finds. A source that is not a deck is an
// error; the rest are warnings, as the deck still shows.
func (f Flavor) Validate(ctx context.Context, root editors.Node) []editors.Diagnostic {
	src := f.Serialize(root)
	if ctx.Err() != nil || strings.TrimSpace(src) == "" {
		return nil
	}
	lines := linesOf(root)
	var out []editors.Diagnostic
	for _, p := range slidescript.Check(src) {
		l := lineAt(lines, p.Span.Start)
		if l == nil {
			continue
		}
		d := editors.Diagnostic{Severity: editors.SeverityWarning, Message: p.Message, Source: "slides"}
		if p.Blocks {
			d.Severity = editors.SeverityError
		}
		d.Range = editors.Range{
			Anchor: editors.Position{NodeID: l.leaf.NodeID(), Offset: l.rune(p.Span.Start)},
			Focus:  editors.Position{NodeID: l.leaf.NodeID(), Offset: l.rune(p.Span.End)},
		}
		out = append(out, d)
	}
	return out
}

// colors are the syntax colours of the parts of a deck.
var colors = map[slidescript.MarkKind]string{
	slidescript.MarkSeparator: "punctuation",
	slidescript.MarkKey:       "typename",
	slidescript.MarkValue:     "string",
	slidescript.MarkComment:   "comment",
	slidescript.MarkHeading:   "keyword",
	slidescript.MarkColumn:    "function",
	slidescript.MarkFence:     "function",
}

// color writes each line's highlight spans, clearing those that are gone.
func (f Flavor) color(root editors.Node) {
	marks := slidescript.Marks(f.Serialize(root))
	for _, l := range linesOf(root) {
		var spans []editors.HighlightSpan
		for len(marks) > 0 && marks[0].Span.Start < l.start+len(l.text) {
			m := marks[0]
			marks = marks[1:]
			spans = append(spans, editors.HighlightSpan{Start: l.rune(m.Span.Start), End: l.rune(m.Span.End), Kind: colors[m.Kind]})
		}
		l.leaf.SetAttr("spans", spans)
	}
}

// docLine is one leaf of the document and where its text is in the source.
type docLine struct {
	leaf  editors.Node
	text  string
	start int
}

// rune is the rune offset in the line of a byte offset in the source.
func (l docLine) rune(off int) int {
	return utf8.RuneCountInString(l.text[:max(0, min(off-l.start, len(l.text)))])
}

func linesOf(root editors.Node) []docLine {
	if root == nil {
		return nil
	}
	var out []docLine
	at := 0
	for _, block := range root.Children() {
		for _, leaf := range editors.LeavesInOrder(block) {
			text := leaf.Text()
			out = append(out, docLine{leaf: leaf, text: text, start: at})
			at += len(text)
		}
		at++ // the line end between two blocks
	}
	return out
}

func lineAt(lines []docLine, off int) *docLine {
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i].start <= off {
			return &lines[i]
		}
	}
	return nil
}
