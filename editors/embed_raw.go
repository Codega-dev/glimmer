package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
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
// mono lines, or as a card each when it is nothing but frames. The content stays visible (no hidden state) while the
// editor offers no editing inside it — the leaf is atomic, like every
// EmbedNode.
//
// **invariant:** data mirrors the owning EmbedNode's rawDataAttr; the
// editor re-syncs it at paint time (see EmbedNode.Paint), so undo/redo
// attr swaps can never desync the paint from the durable state.
type rawEmbedRenderer struct {
	data string

	// maxW is the width its lines wrap at, 0 for none; see fitPictures.
	maxW    int
	onPaper bool

	// frames is the cards shown for data when it is nothing but frames.
	frames    cardStack
	framesFor string
}

func (r *rawEmbedRenderer) Kind() string { return "raw" }

// card is the cards shown for the payload, or nil when it shows as source.
func (r *rawEmbedRenderer) card() *cardStack {
	if r.framesFor != r.data {
		r.framesFor = r.data
		r.frames.show(frameCards(r.data))
	}
	if len(r.frames.cards) == 0 {
		return nil
	}
	r.frames.maxW = r.maxW
	return &r.frames
}

// Widget is the hit area of the cards, nil while there are none.
func (r *rawEmbedRenderer) Widget() core.Widget {
	if c := r.card(); c != nil {
		return c.widget()
	}
	return nil
}

// lines is the payload as it is drawn, no line wider than maxW.
func (r *rawEmbedRenderer) lines() []string {
	if r.maxW <= 0 {
		return strings.Split(r.data, "\n")
	}
	lines, _ := render.WrapRunes([]rune(r.data), r.maxW, render.MeasureTextWidth, nil)
	return lines
}

func (r *rawEmbedRenderer) Measure() render.Size {
	if c := r.card(); c != nil {
		return c.measure()
	}
	w := 0
	lines := r.lines()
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
	if c := r.card(); c != nil {
		c.paint(layer, origin)
		return
	}
	col := theme.Active().Tokens.OnSurface
	y := origin.Y
	for _, l := range r.lines() {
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
