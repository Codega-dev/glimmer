package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Raw payload attr keys for the opaque "raw" embed. The embed carries
// source the editor has no model for (e.g. an HTML block in markdown, a
// foreign element in a future DOCX reader) verbatim from parse to
// serialize so an unsupported construct survives a save instead of
// shedding. Follows the state-in-attrs rule: Renderer is process-local,
// Attrs are the truth.
const (
	rawFormatAttr = "format"
	rawDataAttr   = "data"
)

// newRawEmbed builds an opaque leaf holding data verbatim. format names
// the payload ("html", …) for future renderers; data is emitted
// byte-for-byte by the serializer.
func newRawEmbed(format, data string) *EmbedNode {
	n := NewEmbedNode(&rawEmbedRenderer{data: data})
	n.SetAttr("kind", "raw")
	n.SetAttr(rawFormatAttr, format)
	n.SetAttr(rawDataAttr, data)
	return n
}

// rawEmbedRenderer paints an opaque leaf's verbatim payload as plain
// mono lines. The content stays visible (no hidden state) while the
// editor offers no editing inside it — the leaf is atomic, like every
// EmbedNode.
//
// **invariant:** data mirrors the owning EmbedNode's rawDataAttr; the
// editor re-syncs it at paint time (see EmbedNode.Paint), so undo/redo
// attr swaps can never desync the paint from the durable state.
type rawEmbedRenderer struct {
	data string
}

func (r *rawEmbedRenderer) Kind() string { return "raw" }

func (r *rawEmbedRenderer) Measure() render.Size {
	w := 0
	lines := strings.Split(r.data, "\n")
	for _, l := range lines {
		if lw := render.MeasureTextWidth(l); lw > w {
			w = lw
		}
	}
	h := len(lines) * render.BasicTextHeight
	if h == 0 {
		h = render.BasicTextHeight
	}
	return render.Size{W: w, H: h}
}

func (r *rawEmbedRenderer) Paint(layer canvas.Surface, origin render.Point) {
	col := theme.Active().Tokens.OnSurface
	y := origin.Y
	for _, l := range strings.Split(r.data, "\n") {
		render.DrawBasicText(layer, l, origin.X, y+render.BasicTextBaseline, col)
		y += render.BasicTextHeight
	}
}

// syncRawFromAttrs refreshes the paint payload from the node's durable
// attrs. Called at paint time so attr-level undo/redo stays visible
// without rebuilding the renderer.
func (r *rawEmbedRenderer) syncRawFromAttrs(n *EmbedNode) {
	if d, _ := n.Attr(rawDataAttr).(string); d != r.data {
		r.data = d
	}
}
