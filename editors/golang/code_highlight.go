package golang

import (
	"github.com/ricochet2200/glimmer/editors"
)

// goCodeSpans adapts scanGo's byte-indexed spans to rune-indexed
// HighlightSpans over src, for fenced go/golang code blocks in markdown
// documents. The base editors package owns the highlighter registry;
// this leaf registers Go there from init so the base never imports
// go/scanner for it.
func goCodeSpans(src string) []editors.HighlightSpan {
	raw := scanGo(src)
	out := make([]editors.HighlightSpan, 0, len(raw))
	for _, s := range raw {
		out = append(out, editors.HighlightSpan{
			Start: editors.ByteToRune(src, s.byteStart),
			End:   editors.ByteToRune(src, s.byteEnd),
			Kind:  s.kind,
		})
	}
	return out
}
