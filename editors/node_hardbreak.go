package editors

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// HardBreakNode is an inline leaf that ends a visual line. Its rune in the
// paragraph stream is '\n', so plain-text copy and word boundaries see a
// newline without a lookup, and it is distinct from text (the in-memory
// break must not be a bare '\n' inside a text run).
//
// **invariant:** in a ParagraphNode a HardBreakNode is immediately preceded
// and followed by a TextRunNode (possibly empty); a Position that has passed
// through normalizePosition (step 6) never names a HardBreakNode.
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

// isHardBreakNode reports whether the node is a HardBreakNode.
func isHardBreakNode(n Node) bool {
	_, ok := n.(*HardBreakNode)
	return ok
}

// EnsureHardBreakRuns inserts empty TextRunNodes wherever a HardBreakNode
// child has no TextRunNode directly before or after it (break as first child,
// as last child, two breaks in a row, a break next to an inline EmbedNode).
// It changes the tree directly, with no ops (it is for parsers building a
// fresh tree), and leaves a paragraph that needs nothing untouched (same
// children, same order).
func EnsureHardBreakRuns(para *ParagraphNode) {
	origChildren := para.Children()
	// Track positions that need an inserted empty TextRunNode.
	// We build a set of indices (in the original children) where a TextRunNode
	// should be inserted BEFORE the child at that index.
	insertBefore := map[int]bool{}

	for i, ch := range origChildren {
		if _, ok := ch.(*HardBreakNode); ok {
			// Break as first child: insert TextRunNode before it.
			if i == 0 {
				insertBefore[0] = true
				// Also handle: if next child is also a HardBreakNode, insert between them.
				if i+1 < len(origChildren) {
					if _, ok := origChildren[i+1].(*HardBreakNode); ok {
						insertBefore[i+1] = true
					}
				}
				continue
			}
			// Two breaks in a row: insert TextRunNode between them.
			if i+1 < len(origChildren) {
				if _, ok := origChildren[i+1].(*HardBreakNode); ok {
					insertBefore[i+1] = true
				}
			}
			// Break next to an inline EmbedNode: insert TextRunNode before the break.
			if i > 0 {
				prev := origChildren[i-1]
				if _, isEmbed := prev.(*EmbedNode); isEmbed {
					insertBefore[i] = true
				}
			}
		}
	}

	// Build the new child list, inserting TextRunNodes where needed.
	var kids []Node
	for i, ch := range origChildren {
		if insertBefore[i] {
			kids = append(kids, NewTextRunNode(""))
		}
		kids = append(kids, ch)
	}
	para.SetChildren(kids)
}
