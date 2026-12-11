package editors

import (
	"image/color"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// CodeHighlighter produces rune-indexed HighlightSpans for a chunk of source
// in one language. Markdown fenced code blocks look one up by their fence
// language (```go → "go") and store the result so the block paints colored.
type CodeHighlighter func(src string) []HighlightSpan

var (
	codeHLMu sync.RWMutex
	codeHL   = map[string]CodeHighlighter{}
)

// RegisterCodeHighlighter registers fn for a fenced-code language (matched
// case-insensitively). A later call for the same language replaces the prior
// one. The Go flavor's leaf package (editors/golang) registers
// "go"/"golang" from its init when imported; register others (json, sh, …)
// from a consumer at startup. A language without a highlighter renders as
// plain monospace — exactly today's behaviour.
func RegisterCodeHighlighter(lang string, fn CodeHighlighter) {
	codeHLMu.Lock()
	defer codeHLMu.Unlock()
	codeHL[strings.ToLower(strings.TrimSpace(lang))] = fn
}

// codeHighlighterFor returns the highlighter for a fence info string, or nil.
// The info is the fence's language word (goldmark's Language()); the first
// token wins so "go run" or "go,linenums" still resolves to "go".
func codeHighlighterFor(info string) CodeHighlighter {
	lang := strings.ToLower(strings.TrimSpace(info))
	if i := strings.IndexAny(lang, " \t,"); i >= 0 {
		lang = lang[:i]
	}
	if lang == "" {
		return nil
	}
	codeHLMu.RLock()
	defer codeHLMu.RUnlock()
	return codeHL[lang]
}

// highlightCodeBlocks walks root and, for every fenced code block whose
// language has a registered highlighter, stores rune-indexed spans on the
// block's leaf so CodeBlockNode.Paint colors it. Bare fences and unknown
// languages are left plain. Idempotent — safe to re-run after each edit.
func highlightCodeBlocks(root Node) {
	if root == nil {
		return
	}
	walkNodes(root, func(n Node) bool {
		cb, ok := n.(*CodeBlockNode)
		if !ok {
			return true
		}
		if kids := cb.Children(); len(kids) > 0 {
			if fn := codeHighlighterFor(cb.Info()); fn != nil {
				kids[0].SetAttr("spans", fn(cb.CodeText()))
			}
		}
		return false
	})
}

// drawCodeLine paints one line of a code block, coloring runs by their
// highlight kind (via SyntaxColor) and the rest in base. lineStart is the
// line's rune offset within the full code text, so the block-global spans map
// onto this line. The monospace analogue of paintHighlightedSlice — the code
// block renders through the Code role's face (attr).
func drawCodeLine(layer canvas.Surface, line string, lineStart int, spans []HighlightSpan, x, y int, base color.RGBA, attr render.TextAttr) {
	runes := []rune(line)
	offs := codeLineOffsets(line, attr)
	x0 := x
	cursor := 0
	// spans are sorted by Start, so a span that ended at or before g can never
	// matter again: si only moves forward and each span is visited O(1) times.
	si := 0
	for cursor < len(runes) {
		g := lineStart + cursor
		for si < len(spans) && spans[si].End <= g {
			si++
		}
		var hit *HighlightSpan
		if si < len(spans) && spans[si].Start <= g {
			hit = &spans[si]
		}
		to := len(runes)
		col := base
		if hit != nil {
			if e := hit.End - lineStart; e < to {
				to = e
			}
			if rgba, ok := SyntaxColor(hit.Kind); ok {
				col = color.RGBA{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}
			}
		} else {
			// Plain run: stop at the next span boundary inside this line.
			// Sorted: the first span from si that starts after g is the nearest.
			for i := si; i < len(spans); i++ {
				if s := spans[i].Start - lineStart; s > cursor {
					if s < to {
						to = s
					}
					break
				}
			}
		}
		if to <= cursor {
			to = cursor + 1 // safety: never stall on a degenerate span
		}
		slice := string(runes[cursor:to])
		x = x0 + offs[cursor]
		render.DrawRichStyledText(layer, slice, x, y, col, attr)
		cursor = to
	}
}

// liveHighlighter is an optional flavor capability: WireHighlight subscribes a
// re-highlight pass on the editor's change stream so edits to code blocks
// refresh their colors. NewEditor and SetFlavor call it when the flavor
// implements it (markdown does; the Go flavor uses its own RegisterValidators).
type liveHighlighter interface {
	WireHighlight(e *Editor)
}
