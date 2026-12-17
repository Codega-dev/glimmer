package editors

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// HardBreakNode is an inline leaf that ends a visual line. Its rune in the
// paragraph stream is '\n', so plain-text copy and word boundaries see a
// newline without a lookup, and it is distinct from text (the in-memory
// break must not be a bare '\n' inside a text run). Its attrs may carry
// suggestion stamps only; mark attrs are ignored by every reader.
//
// **invariant:** in a ParagraphNode a HardBreakNode is immediately preceded
// and followed by a TextRunNode (possibly empty).
//
// **invariant:** a Position that has passed through normalizePosition never
// names a HardBreakNode.
type HardBreakNode struct {
	BaseNode
}

// NewHardBreakNode builds a hard-break leaf that ends a visual line.
func NewHardBreakNode() *HardBreakNode {
	return &HardBreakNode{BaseNode: newBaseNode(false, true)}
}

func (n *HardBreakNode) Type() string   { return "hard_break" }
func (n *HardBreakNode) Text() string   { return "\n" }
func (n *HardBreakNode) RuneCount() int { return 1 }

func (n *HardBreakNode) SetText(string) {}

// Measure returns zero size; a hard break has no width or height.
func (n *HardBreakNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	return render.Size{}
}

// Paint a no-op; the break paints nothing.
func (n *HardBreakNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {}

// Clone produces a deep copy that preserves the NodeID.
func (n *HardBreakNode) Clone() Node {
	return &HardBreakNode{BaseNode: n.cloneBase()}
}

// CloneFresh produces a deep copy with a fresh NodeID.
func (n *HardBreakNode) CloneFresh() Node {
	return &HardBreakNode{BaseNode: n.cloneBaseFresh()}
}

// EnsureHardBreakRuns inserts empty TextRunNodes wherever a HardBreakNode
// child has no TextRunNode directly before or after it (break as first child,
// as last child, two breaks in a row, a break next to an inline EmbedNode).
// It changes the tree directly, with no ops (it is for parsers building a
// fresh tree), and leaves a paragraph that needs nothing untouched (same
// children, same order).
func EnsureHardBreakRuns(para *ParagraphNode) {
	orig := para.Children()
	out := make([]Node, 0, len(orig))
	changed := false
	for i, ch := range orig {
		if !isHardBreak(ch) {
			out = append(out, ch)
			continue
		}
		// A break must have a text run on both sides; check the output
		// last child so two adjacent breaks share one inserted empty run.
		if len(out) == 0 || !isTextRun(out[len(out)-1]) {
			out = append(out, NewTextRunNode(""))
			changed = true
		}
		out = append(out, ch)
		if i+1 >= len(orig) || !isTextRun(orig[i+1]) {
			out = append(out, NewTextRunNode(""))
			changed = true
		}
	}
	if changed {
		para.SetChildren(out)
	}
}

func isTextRun(n Node) bool {
	_, ok := n.(*TextRunNode)
	return ok
}
