package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Diagram fence embeds draw a fenced code block as a diagram instead of a code
// block. Either info string works: "mermaid" for pasted Mermaid source, and
// "graph", the native name for the same syntax:
//
//	```mermaid
//	flowchart TD
//	    A[Start] --> B{Ready?}
//	    B -->|yes| C[Go]
//	```
//
// The body is the durable state (attrs "kind"/"info"/"body"), so a document
// round-trips byte for byte, in a process with no builder registered too: the
// embed only ever reads it. The body is parsed by diagram/mermaid and drawn by
// diagram/view, which owns what each kind looks like (docs/kb/diagrams).
//
// A diagram of a kind the view has no drawing for shows its source, as a code
// block is shown, under a muted line that says so. A drawn diagram that has
// lines the reader could not take draws the rest and counts them in a muted
// line under it (diagram/view).
func init() {
	RegisterFenceEmbed("graph", buildDiagramFenceEmbed)
	RegisterFenceEmbed("mermaid", buildDiagramFenceEmbed)
}

// unsupportedGapMult is the space between the note and the source of a diagram
// the view cannot draw, in grid units.
const unsupportedGapMult = 2

// diagramEmbed is the FenceEmbed for graph and mermaid fences.
//
// **invariant:** body is the fence body the embed was built with and never
// changes; exactly one of widget and code is non-nil, widget for a kind the
// view draws and code, the same body as an ordinary code block, for the rest;
// Widget returns widget on every call, so the dispatcher's identity checks hold.
type diagramEmbed struct {
	body   string
	doc    *diagram.Doc
	widget core.Widget
	code   *CodeBlockNode
	note   string
}

// buildDiagramFenceEmbed is the FenceEmbedBuilder of both info strings.
//
// **Requires:** host may be nil.
// **Ensures:** never fails and never returns nil: a body that is not a diagram
// is an unsupported one, shown as source.
func buildDiagramFenceEmbed(_, body string, host FenceEmbedHost) FenceEmbed {
	d := mermaid.Parse(body)
	e := &diagramEmbed{body: body, doc: d}
	if view.Draws(d.Kind) {
		var h view.Host
		if host != nil {
			h = host
		}
		e.widget = view.Build(d, h)
		return e
	}
	e.code = NewCodeBlockNode(body, "")
	e.note = unsupportedNote(body)
	return e
}

// unsupportedNote is the line above the source of a diagram that is not drawn.
func unsupportedNote(body string) string {
	kw, ok := mermaid.Header(body)
	if !ok || strings.TrimSpace(kw) == "" {
		return "This diagram isn't drawn yet. The source is kept as written."
	}
	return kw + " diagrams aren't drawn yet. The source is kept as written."
}

func (e *diagramEmbed) Kind() string { return "diagram" }
func (e *diagramEmbed) Body() string { return e.body }

// Widget is the diagram's widget, or nil for a kind the view does not draw,
// which keeps a Word export of it to the source alone.
func (e *diagramEmbed) Widget() core.Widget { return e.widget }

// laysOut marks the embed's widget as one the editor must Layout at its place,
// not only hand bounds: a diagram sets its zoom and its frames in Layout.
func (e *diagramEmbed) laysOut() bool { return e.widget != nil }

// Measure is the size at the width the editor last reported, or at no width
// before the first layout.
func (e *diagramEmbed) Measure() render.Size { return e.measureAt(0) }

// measureAt is the embed's size at content width maxW (zero for natural): a
// drawn diagram's whole height at the width it fits, never the old 200-480
// clamp; an unsupported one's note over its source.
func (e *diagramEmbed) measureAt(maxW int) render.Size {
	if e.widget != nil {
		sz := e.widget.Measure(render.Constraints{MaxW: maxW})
		sz.H = max(sz.H, theme.Active().Tokens.Space(12))
		return sz
	}
	lineH, gap := e.noteMetrics()
	code := e.code.Measure(render.Constraints{MaxW: maxW}, nil)
	return render.Size{W: max(code.W, render.MeasureTextWidth(e.note)), H: lineH + gap + code.H}
}

// noteMetrics is the height of the note line and the gap under it.
func (e *diagramEmbed) noteMetrics() (lineH, gap int) {
	return render.MainLineHeightAtScale(1.0), theme.Active().Tokens.Space(unsupportedGapMult)
}

// Paint draws an unsupported diagram's note and source; a drawn diagram paints
// itself, because the editor exposes its widget through Editor.Children.
func (e *diagramEmbed) Paint(layer canvas.Surface, origin render.Point) {
	if e.code == nil {
		return
	}
	lineH, gap := e.noteMetrics()
	tk := theme.Active().Tokens
	render.DrawBasicText(layer, e.note, origin.X, origin.Y+render.MainBaselineAtScale(1.0), tk.OnSurfaceVariant)
	e.code.Paint(layer, render.Point{X: origin.X, Y: origin.Y + lineH + gap}, nil)
}
