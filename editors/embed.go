package editors

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// embedReplacementChar is the rune EmbedNode reports via Text(). U+FFFC
// (OBJECT REPLACEMENT CHARACTER) keeps the editor's rune-offset math
// working unchanged when an embed sits inside a paragraph: every embed
// occupies exactly one rune slot in the paragraph's concatenated rune
// stream.
const embedReplacementChar = "￼"

// EmbedRenderer is the per-kind interpretation of an EmbedNode: how to
// draw it, how big it is. Flavors construct renderers from a serialized
// embed's attrs via Flavor.EmbedRenderer.
//
// **invariant:** Measure and Paint must not panic when called with an
// embed that has no resolved payload (e.g. a markdown image whose URL
// failed to load) — return a sensible zero-or-fallback size and a no-op
// or placeholder paint.
type EmbedRenderer interface {
	// Kind tags the embed for flavor-level serialization (e.g. "image"
	// for markdown ![]() or "Button" for a glimmer-doc widget embed).
	Kind() string
	// Measure returns the embed's intrinsic pixel size.
	Measure() render.Size
	// Paint draws the embed at origin onto layer.
	Paint(layer canvas.Surface, origin render.Point)
}

// InteractiveEmbed is the optional extension implemented by renderers that
// own a child core.Widget which should receive mouse / focus / keys.
// Static embeds (image, divider, badge) do not implement this; the editor
// in Phase 1 ignores it. Phase 2 wires the returned widget into the
// dispatcher at the embed's layout-cached bounds.
//
// **invariant:** Widget() returns the same *core.Widget on every call for
// a given EmbedNode's lifetime — the editor uses identity to track
// focus / hit-test caches.
type InteractiveEmbed interface {
	Widget() core.Widget
}

// EmbedNode is an atomic leaf node holding a flavor-supplied renderer.
// Within a paragraph it occupies one rune slot (RuneCount=1) and reports
// U+FFFC for Text() so the existing offset math is undisturbed.
//
// **invariant:** all durable state lives in Attrs() (e.g. "url", "alt",
// "kind", widget props); Renderer is a process-local reconstruction the
// flavor builds from attrs via Flavor.EmbedRenderer. Anything stored on
// Renderer alone will not survive serialization or replay to other
// peers.
type EmbedNode struct {
	BaseNode
	// Renderer paints / measures the embed. Process-local; not part of
	// the doc's serialized state. May be nil if reconstruction failed
	// (e.g. unknown kind); Measure / Paint must remain safe in that case.
	Renderer EmbedRenderer

	// wiredBy, wired and wiredID name the editor, renderer and NodeID whose
	// host callbacks Editor.wireEmbedCallbacks installed, so an editor wires
	// each renderer once instead of on every layout pass. Process-local, like
	// Renderer; a clone starts unwired because its callbacks must carry its
	// own NodeID.
	wiredBy *Editor
	wired   EmbedRenderer
	wiredID string
}

// NewEmbedNode constructs an embed leaf with the given renderer. Renderer
// may be nil; the node still occupies one rune slot but paints as a
// fallback placeholder.
func NewEmbedNode(r EmbedRenderer) *EmbedNode {
	n := &EmbedNode{BaseNode: newBaseNode(false, true)}
	n.text = embedReplacementChar
	n.Renderer = r
	return n
}

func (n *EmbedNode) Type() string   { return "embed" }
func (n *EmbedNode) Text() string   { return embedReplacementChar }
func (n *EmbedNode) RuneCount() int { return 1 }

// SetText is a no-op on embeds. The single OBJECT REPLACEMENT CHARACTER
// is invariant. Edits to text inside an embed-bearing paragraph go to
// surrounding TextRunNodes, not to the embed.
func (n *EmbedNode) SetText(string) {}

// Kind returns the embed's kind string, prefering the "kind" attr (per
// the state-in-attrs rule) and falling back to the renderer's Kind() when
// no attr is set. The attr takes priority so a host that reuses a
// renderer type for multiple sentinel kinds (e.g. badgeEmbed for both
// "badge" and "counter") doesn't lose serialization identity.
func (n *EmbedNode) Kind() string {
	if k, ok := n.Attr("kind").(string); ok && k != "" {
		return k
	}
	if n.Renderer == nil {
		return ""
	}
	return n.Renderer.Kind()
}

func (n *EmbedNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	if n.Renderer != nil {
		return n.Renderer.Measure()
	}
	// Fallback: one glyph slot tall and wide so layout doesn't collapse.
	return render.Size{W: render.BasicGlyphAdvance, H: render.BasicTextHeight}
}

func (n *EmbedNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	if n.Renderer != nil {
		// Durable state lives in Attrs(); sync it into the renderer at paint
		// time so the static render reflects the doc even when Editor.Children
		// (which also wires interaction) hasn't run.
		if cbr, ok := n.Renderer.(*CheckboxEmbedRenderer); ok {
			checked, _ := n.Attr("checked").(bool)
			cbr.syncChecked(checked)
		}
		if rr, ok := n.Renderer.(*rawEmbedRenderer); ok {
			rr.syncRawFromAttrs(n)
		}
		n.Renderer.Paint(layer, origin)
		return
	}
	// Placeholder: a thin outlined box so the missing renderer is visible
	// without crashing.
	sz := n.Measure(render.Constraints{}, ctx)
	col := theme.Active().Tokens.OutlineVariant
	fillRect(layer, float64(origin.X), float64(origin.Y), float64(sz.W), 1, col)
	fillRect(layer, float64(origin.X), float64(origin.Y+sz.H-1), float64(sz.W), 1, col)
	fillRect(layer, float64(origin.X), float64(origin.Y), 1, float64(sz.H), col)
	fillRect(layer, float64(origin.X+sz.W-1), float64(origin.Y), 1, float64(sz.H), col)
}

// Clone preserves the NodeID and copies the Renderer reference (same
// process-local pointer; the renderer is not re-instantiated). For
// cross-process replay use Flavor.NodeFactory + Flavor.EmbedRenderer to
// rebuild the renderer from the serialized attrs.
func (n *EmbedNode) Clone() Node {
	out := &EmbedNode{BaseNode: n.cloneBase(), Renderer: n.Renderer}
	return out
}

func (n *EmbedNode) CloneFresh() Node {
	out := &EmbedNode{BaseNode: n.cloneBaseFresh(), Renderer: n.Renderer}
	return out
}

// ContainerChrome describes a block-level decoration that wraps a
// ContainerNode's children — admonition box, blockquote bar, callout
// border, etc. The chrome paints its border / background; the container
// itself recurses into children offset by Inset().
//
// **invariant:** Kind() returns a stable, non-empty string for the
// lifetime of the chrome instance; Paint must not mutate the node tree.
type ContainerChrome interface {
	// Kind tags the chrome for flavor-level serialization (e.g.
	// "blockquote", "admonition").
	Kind() string
	// Inset returns the padding the chrome reserves inside its bounds.
	// Child content lays out into bounds.Inset(Inset()).
	Inset() render.Box
	// Paint draws the chrome (border / background) covering bounds.
	Paint(layer canvas.Surface, bounds render.Rect)
}

// ContainerNode is a block node whose children are themselves blocks
// (paragraphs, containers) plus a chrome that decorates the outside.
// Use for blockquotes, admonitions, callouts. Plain paragraphs use
// ParagraphNode; do not nest text leaves directly under a ContainerNode.
//
// **invariant:** Chrome.Kind() is the canonical name flavors serialize
// to; durable chrome state, if any, lives in Attrs() (not on Chrome).
type ContainerNode struct {
	BaseNode
	// Chrome paints the surrounding decoration. May be nil; in that case
	// the container is structurally a transparent wrapper.
	Chrome ContainerChrome
}

func NewContainerNode(c ContainerChrome) *ContainerNode {
	n := &ContainerNode{BaseNode: newBaseNode(true, false)}
	n.Chrome = c
	return n
}

func (n *ContainerNode) Type() string { return "container" }

// ChromeKind returns the chrome's Kind, or "" when no chrome is bound.
func (n *ContainerNode) ChromeKind() string {
	if n.Chrome == nil {
		return ""
	}
	return n.Chrome.Kind()
}

func (n *ContainerNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	inset := render.Box{}
	if n.Chrome != nil {
		inset = n.Chrome.Inset()
	}
	childMaxW := c.MaxW - inset.Left - inset.Right
	if childMaxW < 1 {
		childMaxW = 1
	}
	childCtx := ctx
	if ctx != nil && ctx.MaxW != 0 {
		c2 := *ctx
		c2.MaxW = childMaxW
		childCtx = &c2
	}
	width := 0
	height := 0
	for i, ch := range n.kids {
		sz := ch.Measure(render.Constraints{MaxW: childMaxW}, childCtx)
		if sz.W > width {
			width = sz.W
		}
		height += printGap(n.kids, i, ctx) + sz.H
	}
	return render.Size{
		W: width + inset.Left + inset.Right,
		H: height + inset.Top + inset.Bottom,
	}
}

func (n *ContainerNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	sz := n.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
	bounds := render.Rect{X: origin.X, Y: origin.Y, W: sz.W, H: sz.H}
	if n.Chrome != nil {
		n.Chrome.Paint(layer, bounds)
	}
	inset := render.Box{}
	if n.Chrome != nil {
		inset = n.Chrome.Inset()
	}
	childCtx := ctx
	childMaxW := ctx.MaxW - inset.Left - inset.Right
	if ctx != nil && childMaxW > 0 {
		c2 := *ctx
		c2.MaxW = childMaxW
		childCtx = &c2
	}
	y := origin.Y + inset.Top
	for i, ch := range n.kids {
		y += printGap(n.kids, i, ctx)
		csz := ch.Measure(render.Constraints{MaxW: childMaxW}, childCtx)
		ch.Paint(layer, render.Point{X: origin.X + inset.Left, Y: y}, childCtx)
		y += csz.H
	}
}

func (n *ContainerNode) Clone() Node {
	out := &ContainerNode{BaseNode: n.cloneBase(), Chrome: n.Chrome}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *ContainerNode) CloneFresh() Node {
	out := &ContainerNode{BaseNode: n.cloneBaseFresh(), Chrome: n.Chrome}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}
