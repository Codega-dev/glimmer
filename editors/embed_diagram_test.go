package editors

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Diagram fence embeds reuse the generic fence machinery (registration,
// content-width fill, CommitBody wiring, undo rebuild), so these tests pin
// what the diagram kind adds: both info strings parse, the body is drawn by
// diagram/view, the body is never rewritten, the height follows the width
// with no cap, a kind that is not drawn shows its source, and a Word export
// can still snapshot it.

// diagramTheme installs a theme with opaque ink and surfaces, so a test can
// see what was drawn; editors cannot import themes (it imports editors).
func diagramTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	th := &theme.Theme{}
	black, grey, white := color.RGBA{A: 255}, color.RGBA{R: 120, G: 120, B: 120, A: 255}, color.RGBA{R: 250, G: 250, B: 250, A: 255}
	th.Tokens.OnSurface, th.Tokens.OnSurfaceVariant, th.Tokens.Outline = black, grey, grey
	th.Tokens.Surface, th.Tokens.SurfaceDim, th.Tokens.SurfaceHigh = white, white, white
	th.Tokens.Primary = color.RGBA{B: 200, A: 255}
	th.Editor.CodeBackground, th.Editor.CodeBorder = white, grey
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

const flowSrc = "flowchart TD\n    A[Start] --> B{Ready?}\n    B -->|yes| C[Go]\n    B -->|no| D[Wait]\n"

func TestDiagramEmbed_BothInfosParseToEmbed(t *testing.T) {
	for _, info := range []string{"graph", "mermaid"} {
		src := "```" + info + "\n" + flowSrc + "```"
		doc := MarkdownFlavor{}.Parse(src)
		blocks := doc.Children()
		if len(blocks) != 1 || len(blocks[0].Children()) != 1 {
			t.Fatalf("%s: blocks %d", info, len(blocks))
		}
		eb, ok := blocks[0].Children()[0].(*EmbedNode)
		if !ok {
			t.Fatalf("%s: should parse to an EmbedNode, got %T", info, blocks[0].Children()[0])
		}
		fer, ok := eb.Renderer.(*fenceEmbedRenderer)
		if !ok {
			t.Fatalf("%s: renderer %T", info, eb.Renderer)
		}
		fer.ensure()
		de, ok := fer.fe.(*diagramEmbed)
		if !ok || de.Widget() == nil {
			t.Fatalf("%s: wrapped renderer %T", info, fer.fe)
		}
		if got := (MarkdownFlavor{}).Serialize(doc); got != src {
			t.Errorf("%s: round-trip: got %q, want %q", info, got, src)
		}
	}
}

// The embed never writes the body: whatever the source looks like, odd or
// partly unreadable, serialising the document gives it back byte for byte.
func TestDiagramEmbed_BodyRoundTrip(t *testing.T) {
	bodies := []string{
		flowSrc,
		"flowchart LR\r\n  a --> b\r\n",
		"%%{init: {'theme': 'dark'}}%%\n flowchart TD\n  a[\"x &amp; y\"] --> b   \n  a --> b %% not mermaid\n  b ??? c\n\n\n",
		"stateDiagram-v2\n  [*] --> Still\n",
		"just words\n",
		"",
	}
	for _, body := range bodies {
		src := "before\n\n```mermaid\n" + strings.TrimSuffix(body, "\n") + "\n```\n\nafter"
		doc := MarkdownFlavor{}.Parse(src)
		e := NewEditor("rt", MarkdownFlavor{})
		e.Doc = doc
		e.Layout(render.Rect{W: 500, H: 400})
		e.Draw(core.NewOffscreenSurface(500, 400))
		_ = e.Children()
		if got := (MarkdownFlavor{}).Serialize(doc); got != src {
			t.Errorf("body %q: round-trip got %q", body, got)
		}
		e.Close()
	}
}

// A state diagram is drawn through the same path as a flowchart: the fence
// gives a widget, never writes the body, and the picture has ink in it.
func TestDiagramEmbed_StateDrawn(t *testing.T) {
	diagramTheme(t)
	body := "stateDiagram-v2\n  [*] --> Still\n  Still --> Moving : push\n  Moving --> Still : stop\n  state Moving {\n    [*] --> Slow\n  }\n  note right of Still : at rest"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: a state diagram must draw as a widget with no note: widget %v note %q", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		sz := e.measureAt(600)
		if sz.W <= 0 || sz.H <= 0 || sz.W > 600 {
			t.Fatalf("%s: measured %+v at 600", info, sz)
		}
		w.Layout(render.Rect{W: sz.W, H: sz.H})
		surf := canvas.NewCPUSurface(sz.W, sz.H)
		w.Draw(surf)
		if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
			t.Errorf("%s: the state diagram painted nothing", info)
		}
	}
	// Through an editor: the document still serialises byte for byte.
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("state", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 500})
	ed.Draw(core.NewOffscreenSurface(600, 500))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
}

// An entity relationship diagram is drawn too: a widget, no note, the body
// unchanged, ink on the canvas, and through an editor the document serialises
// byte for byte.
func TestDiagramEmbed_ERDrawn(t *testing.T) {
	diagramTheme(t)
	body := "erDiagram\n  CUSTOMER ||--o{ ORDER : places\n  CUSTOMER {\n    string name PK\n    string email UK \"unique\"\n  }\n  ORDER {\n    int number\n  }"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: an ER diagram must draw as a widget with no note: widget %v note %q", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		sz := e.measureAt(600)
		if sz.W <= 0 || sz.H <= 0 || sz.W > 600 {
			t.Fatalf("%s: measured %+v at 600", info, sz)
		}
		w.Layout(render.Rect{W: sz.W, H: sz.H})
		surf := canvas.NewCPUSurface(sz.W, sz.H)
		w.Draw(surf)
		if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
			t.Errorf("%s: the ER diagram painted nothing", info)
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("er", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 500})
	ed.Draw(core.NewOffscreenSurface(600, 500))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
}

// A sequence diagram is drawn: a widget, no note, the body unchanged, ink on the
// canvas under both fence names, and through an editor the document serialises
// byte for byte. A diagram wider than the page scales to it.
func TestDiagramEmbed_SequenceDrawn(t *testing.T) {
	diagramTheme(t)
	body := "sequenceDiagram\n  participant A as Alice\n  participant B as Bob\n  A->>+B: Hello\n  Note over B: thinking\n  B-->>-A: Hi\n  loop daily\n    A->>A: stretch\n  end"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: a sequence diagram must draw as a widget with no note: widget %v note %q", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		natural := e.measureAt(2000)
		for _, maxW := range []int{600, natural.W / 2} {
			sz := e.measureAt(maxW)
			if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
				t.Fatalf("%s: measured %+v at %d", info, sz, maxW)
			}
			w.Layout(render.Rect{W: sz.W, H: sz.H})
			surf := canvas.NewCPUSurface(sz.W, sz.H)
			w.Draw(surf)
			if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
				t.Errorf("%s: the sequence diagram painted nothing at %d", info, maxW)
			}
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("seq", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 500})
	ed.Draw(core.NewOffscreenSurface(600, 500))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
}

// A pie chart, an XY chart and a sankey diagram are drawn as widgets under both
// fence names: the body is never rewritten, the figure takes the width it is
// given (at most its natural width), paints on the CPU surface, and through an
// editor the document serialises byte for byte.
func TestDiagramEmbed_ChartsDrawn(t *testing.T) {
	diagramTheme(t)
	bodies := map[string]string{
		"pie":     "pie showData title Pets\n  \"Dogs\" : 386\n  \"Cats\" : 85\n  \"Rats\" : 15",
		"xychart": "xychart\n  title \"Sales\"\n  x-axis [jan, feb, mar]\n  y-axis \"Revenue\" 0 --> 100\n  bar [30, 60, 90]\n  line [20, 50, 70]",
		"xyhoriz": "xychart horizontal\n  x-axis [a, b]\n  bar [1, 2]",
		"sankey":  "sankey\nSalary,Budget,50\nBudget,Rent,30\nBudget,Food,20",
	}
	for name, body := range bodies {
		for _, info := range []string{"mermaid", "graph"} {
			e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
			w := e.Widget()
			if w == nil || e.note != "" || e.code != nil {
				t.Fatalf("%s/%s: a chart must draw as a widget with no note: widget %v note %q", name, info, w, e.note)
			}
			if e.Body() != body {
				t.Errorf("%s/%s: Body %q", name, info, e.Body())
			}
			for _, maxW := range []int{2000, 500, 240} {
				sz := e.measureAt(maxW)
				if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
					t.Fatalf("%s/%s: measured %+v at %d", name, info, sz, maxW)
				}
				if maxW == 2000 && sz.W > 700 {
					t.Errorf("%s/%s: %d wide at 2000, want no more than the chart's natural width", name, info, sz.W)
				}
				w.Layout(render.Rect{W: sz.W, H: sz.H})
				surf := canvas.NewCPUSurface(sz.W, sz.H)
				w.Draw(surf)
				if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
					t.Errorf("%s/%s: painted nothing at %d", name, info, maxW)
				}
			}
		}
		src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
		doc := MarkdownFlavor{}.Parse(src)
		ed := NewEditor("chart", MarkdownFlavor{})
		ed.Doc = doc
		ed.Layout(render.Rect{W: 600, H: 600})
		ed.Draw(core.NewOffscreenSurface(600, 600))
		_ = ed.Children()
		if got := (MarkdownFlavor{}).Serialize(doc); got != src {
			t.Errorf("%s: round-trip got %q", name, got)
		}
		ed.Close()
	}
	// The Word export's recipe (800 wide, CPU surface) gives a picture.
	e := buildDiagramFenceEmbed("mermaid", bodies["pie"], nil).(*diagramEmbed)
	w := e.Widget()
	sz := w.Measure(render.Constraints{MaxW: 800})
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	w.Draw(surf)
	if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
		t.Error("the snapshot of a pie is blank")
	}
}

// A mindmap is drawn as a widget under both fence names: no note, the body
// never rewritten, the figure takes at most the width it is given and paints on
// the CPU surface, in a document the fence serialises byte for byte, and the
// Word export's recipe (800 wide, CPU surface) gives a picture.
func TestDiagramEmbed_MindmapDrawn(t *testing.T) {
	diagramTheme(t)
	body := "mindmap\n  root((Garden))\n    Plants\n      Vegetables\n      ::icon(fa fa-leaf)\n    Tools\n      Spade[Spade]\n    Seasons\n    :::warm\n      Spring"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: a mindmap must draw as a widget with no note: widget %v note %q", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		for _, maxW := range []int{2000, 500, 240} {
			sz := e.measureAt(maxW)
			if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
				t.Fatalf("%s: measured %+v at %d", info, sz, maxW)
			}
			w.Layout(render.Rect{W: sz.W, H: sz.H})
			surf := canvas.NewCPUSurface(sz.W, sz.H)
			w.Draw(surf)
			if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
				t.Errorf("%s: painted nothing at %d", info, maxW)
			}
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("mindmap", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 600})
	ed.Draw(core.NewOffscreenSurface(600, 600))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
	e := buildDiagramFenceEmbed("mermaid", body, nil).(*diagramEmbed)
	w := e.Widget()
	sz := w.Measure(render.Constraints{MaxW: 800})
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	w.Draw(surf)
	if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
		t.Error("the snapshot of a mindmap is blank")
	}
	if !view.Draws(diagram.KindMindmap) {
		t.Error("view does not draw a mindmap")
	}
}

// A block diagram is drawn as a widget under both fence names: no note, the body
// never rewritten, the figure takes at most the width it is given and paints on
// the CPU surface, in a document the fence serialises byte for byte, and the Word
// export's recipe (800 wide, CPU surface) gives a picture.
func TestDiagramEmbed_BlockDrawn(t *testing.T) {
	diagramTheme(t)
	body := "block-beta\n  columns 3\n  A[\"Front\"]:2 B(\"Back\")\n  space C<[\"to\"]>(right) D\n  block:g[\"Group\"]\n    E F\n  end\n  A -- \"calls\" --> D"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: a block diagram must draw as a widget with no note: widget %v note %q", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		for _, maxW := range []int{2000, 500, 240} {
			sz := e.measureAt(maxW)
			if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
				t.Fatalf("%s: measured %+v at %d", info, sz, maxW)
			}
			w.Layout(render.Rect{W: sz.W, H: sz.H})
			surf := canvas.NewCPUSurface(sz.W, sz.H)
			w.Draw(surf)
			if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
				t.Errorf("%s: painted nothing at %d", info, maxW)
			}
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("block", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 600})
	ed.Draw(core.NewOffscreenSurface(600, 600))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
	e := buildDiagramFenceEmbed("mermaid", body, nil).(*diagramEmbed)
	w := e.Widget()
	sz := w.Measure(render.Constraints{MaxW: 800})
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	w.Draw(surf)
	if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
		t.Error("the snapshot of a block diagram is blank")
	}
	if !view.Draws(diagram.KindBlock) {
		t.Error("view does not draw a block diagram")
	}
}

func TestDiagramEmbed_Unsupported(t *testing.T) {
	diagramTheme(t)
	body := "journey\n  title A day\n  section Morning\n    Wake up: 3: Me"
	e := buildDiagramFenceEmbed("mermaid", body, nil).(*diagramEmbed)
	if e.Widget() != nil {
		t.Fatalf("an undrawn kind must have no widget, so a Word export keeps the source alone")
	}
	if !strings.Contains(e.note, "journey diagrams aren't drawn yet") || !strings.Contains(e.note, "kept as written") {
		t.Errorf("note %q", e.note)
	}
	if e.code == nil || e.code.CodeText() != body {
		t.Errorf("source not kept: %+v", e.code)
	}
	if e.Body() != body {
		t.Errorf("Body %q", e.Body())
	}
	sz := e.Measure()
	if sz.W <= 0 || sz.H <= e.code.Measure(render.Constraints{}, nil).H {
		t.Errorf("Measure %+v must hold the note over the source", sz)
	}
	surf := canvas.NewCPUSurface(sz.W+20, sz.H+20)
	e.Paint(surf, render.Point{X: 10, Y: 10})
	if !inkIn(surf.Image(), image.Rect(10, 10, 10+sz.W, 10+sz.H/3)) {
		t.Errorf("the note was not painted")
	}
	// Text that is no diagram at all, and nothing at all, are shown the same way.
	for _, b := range []string{"just words", ""} {
		u := buildDiagramFenceEmbed("graph", b, nil).(*diagramEmbed)
		if u.Widget() != nil || !strings.Contains(u.note, "isn't drawn yet") {
			t.Errorf("body %q: widget %v note %q", b, u.Widget(), u.note)
		}
	}
}

// A Gantt chart is drawn as a widget under both fence names: the body is never
// rewritten, the figure takes the width it is given and grows with its rows,
// paints on the CPU surface, a click on a linked task reaches the host, and
// through an editor the document serialises byte for byte.
func TestDiagramEmbed_GanttDrawn(t *testing.T) {
	diagramTheme(t)
	body := "gantt\n    title Plan\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    section One\n    A :a, 2026-05-04, 3d\n    B :done, after a, 2d\n    click a href \"https://example.invalid/a\"\n"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: a Gantt chart must draw as a widget with no note: widget %v note %q", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		var heights []int
		for _, maxW := range []int{900, 500, 240} {
			sz := e.measureAt(maxW)
			if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
				t.Fatalf("%s: measured %+v at %d", info, sz, maxW)
			}
			heights = append(heights, sz.H)
			w.Layout(render.Rect{W: sz.W, H: sz.H})
			surf := canvas.NewCPUSurface(sz.W, sz.H)
			w.Draw(surf)
			if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
				t.Errorf("%s: painted nothing at %d", info, maxW)
			}
		}
		if heights[2] < heights[0] {
			t.Errorf("%s: heights %v: a narrow chart is not shorter than a wide one", info, heights)
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("gantt", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 700, H: 600})
	ed.Draw(core.NewOffscreenSurface(700, 600))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
	// The Word export's recipe (800 wide, CPU surface) gives a picture.
	w := buildDiagramFenceEmbed("mermaid", body, nil).(*diagramEmbed).Widget()
	sz := w.Measure(render.Constraints{MaxW: 800})
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	w.Draw(surf)
	if sz.W > 800 || !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
		t.Errorf("the export snapshot is %+v", sz)
	}
}

// undrawnBodies is a body for every kind the Mermaid codec reads that the view
// has no drawing for yet; see TestDiagramEmbed_ReadButUndrawnKindsShowSource.
// It is empty: every kind the codec reads is drawn.
var undrawnBodies = map[diagram.Kind]string{}

// A kind the codec reads but the view does not draw is shown as source, with
// the note, exactly as a kind with no reader is: the embed asks the view whether
// it draws the kind, not the codec whether it reads it. A kind that gets a
// drawing leaves this test; a kind that gets a reader needs a body above.
func TestDiagramEmbed_ReadButUndrawnKindsShowSource(t *testing.T) {
	diagramTheme(t)
	c, ok := diagram.Lookup("mermaid")
	if !ok {
		t.Fatal("no mermaid codec")
	}
	for _, k := range c.Capabilities().Kinds {
		if view.Draws(k) {
			continue
		}
		body, ok := undrawnBodies[k]
		if !ok {
			t.Errorf("kind %s has a reader and no drawing: add a body to undrawnBodies", k)
			continue
		}
		if got := c.Parse(body).Kind; got != k {
			t.Fatalf("%s body reads as %s", k, got)
		}
		kw, _ := mermaid.Header(body)
		e := buildDiagramFenceEmbed("mermaid", body, nil).(*diagramEmbed)
		if e.Widget() != nil || e.code == nil || e.code.CodeText() != body {
			t.Errorf("%s: widget %v code %v; want the source, no widget", k, e.Widget(), e.code)
		}
		if !strings.Contains(e.note, kw+" diagrams aren't drawn yet") || !strings.Contains(e.note, "kept as written") {
			t.Errorf("%s: note %q", k, e.note)
		}
		// In an editor the fence shows the source and serialises to the same text.
		src := "```mermaid\n" + strings.TrimSuffix(body, "\n") + "\n```"
		doc := MarkdownFlavor{}.Parse(src)
		ed := NewEditor("undrawn", MarkdownFlavor{})
		ed.Doc = doc
		ed.Layout(render.Rect{W: 600, H: 400})
		ed.Draw(core.NewOffscreenSurface(600, 400))
		if got := (MarkdownFlavor{}).Serialize(doc); got != src {
			t.Errorf("%s: round-trip got %q", k, got)
		}
		ed.Close()
	}
}

// inkIn reports whether any pixel of r differs from the one at its corner.
func inkIn(img *image.RGBA, r image.Rectangle) bool {
	bg := img.RGBAAt(r.Min.X, r.Min.Y)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}

// The height follows the diagram and the width the editor gives it: a tall
// diagram is not cut to 480, and a wide one is fitted to the width, never
// scaled up.
func TestDiagramEmbed_MeasureFollowsWidth(t *testing.T) {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	prev := "n0"
	for i := 1; i < 16; i++ {
		id := "n" + string(rune('a'+i))
		b.WriteString("  " + prev + " --> " + id + "\n")
		prev = id
	}
	e := buildDiagramFenceEmbed("mermaid", b.String(), nil).(*diagramEmbed)
	if h := e.measureAt(600).H; h <= 480 {
		t.Errorf("a 16-step chain is %d high at 600, want more than the old cap of 480", h)
	}
	wide := buildDiagramFenceEmbed("mermaid", "flowchart LR\n  a --> b --> c --> d --> e --> f --> g --> h --> i\n", nil).(*diagramEmbed)
	natural, narrow := wide.measureAt(5000), wide.measureAt(300)
	if narrow.W > 300 || narrow.W >= natural.W {
		t.Errorf("at 300 wide: %+v, natural %+v", narrow, natural)
	}
	if natural.W >= 5000 {
		t.Errorf("scaled up to the offered width: %+v", natural)
	}
	// Through the wrapper, with the editor's width.
	fer := &fenceEmbedRenderer{fe: e, host: &fenceHost{}}
	fer.maxW = 600
	if sz := fer.Measure(); sz.W != 600 || sz.H != e.measureAt(600).H {
		t.Errorf("wrapper %+v, embed %+v", sz, e.measureAt(600))
	}
}

func TestDiagramEmbed_BodyAttrSwapRebuilds(t *testing.T) {
	e, embed := editorWithFenceEmbed(t, false, "graph", "A --> B", buildDiagramFenceEmbed)
	defer e.Close()
	_ = e.Children()
	fer := embed.Renderer.(*fenceEmbedRenderer)
	before := fer.fe.(*diagramEmbed)
	if err := e.SetEmbedAttr(embed.NodeID(), fenceBodyAttr, "flowchart TD\nA --> B\nB --> C"); err != nil {
		t.Fatalf("SetEmbedAttr: %v", err)
	}
	after := fer.fe.(*diagramEmbed)
	if after == before || after.Body() != "flowchart TD\nA --> B\nB --> C" || after.Widget() == nil {
		t.Fatalf("a body swap must rebuild the embed: %p %p %q", before, after, after.Body())
	}
	if got := (MarkdownFlavor{}).Serialize(e.Doc); !strings.Contains(got, "```graph") {
		t.Errorf("serialize after swap: %q", got)
	}
}

func TestDiagramEmbed_ExposedInChildren(t *testing.T) {
	diagramTheme(t)
	for _, editable := range []bool{false, true} {
		e, embed := editorWithFenceEmbed(t, editable, "mermaid", flowSrc, buildDiagramFenceEmbed)
		fer := embed.Renderer.(*fenceEmbedRenderer)
		want := fer.fe.(*diagramEmbed).Widget()
		found := false
		for _, w := range e.Children() {
			if w == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("editable=%v: Children() must expose the diagram widget", editable)
		}
		if b := want.Bounds(); b.W <= 80 || b.H <= 40 {
			t.Errorf("editable=%v: widget bounds %+v", editable, b)
		}
		// Laid out, not only sized: it draws something.
		surf := canvas.NewCPUSurface(600, 400)
		e.Draw(surf)
		for _, w := range e.Children() {
			w.Draw(surf)
		}
		if !inkIn(surf.Image(), image.Rect(want.Bounds().X, want.Bounds().Y, want.Bounds().Right(), want.Bounds().Bottom())) {
			t.Errorf("editable=%v: the diagram drew nothing in %+v", editable, want.Bounds())
		}
		e.Close()
	}
}

// A click on a linked node in the editor reaches the editor's link path.
func TestDiagramEmbed_LinkClickReachesEditor(t *testing.T) {
	diagramTheme(t)
	src := "```mermaid\nflowchart TD\n  A[Alpha] --> B[Beta]\n  click A \"https://example.com/a\" _blank\n```\n"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	e.Layout(render.Rect{W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))
	var got core.LinkTarget
	n := 0
	e.SubscribeLinkActivated(func(tg core.LinkTarget) { got = tg; n++ })
	kids := e.Children()
	node := widgetEndingIn(kids[len(kids)-1], ".A")
	if node == nil {
		t.Fatalf("no node widget under the figure")
	}
	// A node widget is laid out in its frame's own space; aim at the frame.
	b := node.Parent().Bounds()
	dispatch.NewDispatcher().SimulateClick(e, core.MouseButtonLeft, render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, time.Now())
	if n != 1 || got.Href != "https://example.com/a" {
		t.Errorf("link activations %d, last %+v", n, got)
	}
}

// widgetEndingIn finds the first descendant of w, w included, whose ID ends in suffix.
func widgetEndingIn(w core.Widget, suffix string) core.Widget {
	if strings.HasSuffix(w.ID(), suffix) {
		return w
	}
	for _, c := range w.Children() {
		if f := widgetEndingIn(c, suffix); f != nil {
			return f
		}
	}
	return nil
}

// A Word export snapshots a fence by laying the embed's widget out at 800 and
// drawing it on the CPU surface (garnish's docxFenceSnapshot); that recipe
// still yields a picture of the diagram, and none for an undrawn kind.
func TestDiagramEmbed_DocxSnapshotRecipe(t *testing.T) {
	diagramTheme(t)
	e := buildDiagramFenceEmbed("mermaid", flowSrc, nil).(*diagramEmbed)
	var ie InteractiveEmbed = e
	w := ie.Widget()
	if w == nil {
		t.Fatal("no widget to snapshot")
	}
	sz := w.Measure(render.Constraints{MaxW: 800})
	if sz.W <= 0 || sz.H <= 0 || sz.W > 800 {
		t.Fatalf("measured %+v at 800", sz)
	}
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	w.Draw(surf)
	if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
		t.Error("the snapshot of a diagram is blank")
	}
	if buildDiagramFenceEmbed("mermaid", "journey\n  title A day", nil).(*diagramEmbed).Widget() != nil {
		t.Error("an undrawn kind must give the snapshot nothing, so the export keeps its source")
	}
}

func TestDiagramEmbed_DegenerateBodiesStaySafe(t *testing.T) {
	for _, body := range []string{"", "graph TD\n", "just some prose\nno arrows here\n", "A --> \n--> B\n", "flowchart\n  subgraph s\n  end\n"} {
		e := buildDiagramFenceEmbed("graph", body, nil).(*diagramEmbed)
		sz := e.measureAt(400)
		if sz.W < 0 || sz.H <= 0 {
			t.Errorf("body %q: Measure %+v", body, sz)
		}
		e.Paint(core.NewOffscreenSurface(200, 100), render.Point{})
		if w := e.Widget(); w != nil {
			w.Layout(render.Rect{W: max(sz.W, 1), H: sz.H})
			w.Draw(canvas.NewCPUSurface(max(sz.W, 1), sz.H))
		}
	}
}

// TestDiagramEmbed_DrawsArchitecture is the fence of an architecture diagram: drawn as
// a widget with no note, fitted to the room it is given, painted on the CPU
// surface a Word export uses, and written back as it was.
func TestDiagramEmbed_DrawsArchitecture(t *testing.T) {
	diagramTheme(t)
	body := "architecture-beta\n  group api(cloud)[API]\n  service db(database)[Database] in api\n  service web(server)[Server] in api\n  junction j\n  db:L <-[reads]- R:web\n  web{group}:B -- T:j"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: widget %v note %q: an architecture diagram must draw", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		for _, maxW := range []int{800, 120} {
			sz := e.measureAt(maxW)
			if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
				t.Fatalf("%s: measured %+v at %d", info, sz, maxW)
			}
			w.Layout(render.Rect{W: sz.W, H: sz.H})
			surf := canvas.NewCPUSurface(sz.W, sz.H)
			w.Draw(surf)
			if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
				t.Errorf("%s: painted nothing at %d", info, maxW)
			}
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("architecture", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 600})
	ed.Draw(core.NewOffscreenSurface(600, 600))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
}

// TestDiagramEmbed_DrawsC4 is the fence of a C4 diagram: drawn as a widget with
// no note, fitted to the room it is given, painted on the CPU surface a Word
// export uses, and written back as it was.
func TestDiagramEmbed_DrawsC4(t *testing.T) {
	diagramTheme(t)
	body := "C4Container\n  title Shop\n  Person(u, \"Customer\")\n  Boundary(b, \"Shop\") {\n    Container(web, \"Web\", \"Go\", \"Shows the shop\")\n    ContainerDb(db, \"Store\", \"SQL\")\n  }\n  Rel(u, web, \"Uses\", \"HTTPS\")\n  Rel(web, db, \"Reads\")"
	for _, info := range []string{"mermaid", "graph"} {
		e := buildDiagramFenceEmbed(info, body, nil).(*diagramEmbed)
		w := e.Widget()
		if w == nil || e.note != "" || e.code != nil {
			t.Fatalf("%s: widget %v note %q: C4 must draw", info, w, e.note)
		}
		if e.Body() != body {
			t.Errorf("%s: Body %q", info, e.Body())
		}
		for _, maxW := range []int{800, 300} {
			sz := e.measureAt(maxW)
			if sz.W <= 0 || sz.H <= 0 || sz.W > maxW {
				t.Fatalf("%s: measured %+v at %d", info, sz, maxW)
			}
			w.Layout(render.Rect{W: sz.W, H: sz.H})
			surf := canvas.NewCPUSurface(sz.W, sz.H)
			w.Draw(surf)
			if !inkIn(surf.Image(), image.Rect(0, 0, sz.W, sz.H)) {
				t.Errorf("%s: painted nothing at %d", info, maxW)
			}
		}
	}
	src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
	doc := MarkdownFlavor{}.Parse(src)
	ed := NewEditor("c4", MarkdownFlavor{})
	ed.Doc = doc
	ed.Layout(render.Rect{W: 600, H: 600})
	ed.Draw(core.NewOffscreenSurface(600, 600))
	_ = ed.Children()
	if got := (MarkdownFlavor{}).Serialize(doc); got != src {
		t.Errorf("round-trip got %q", got)
	}
	ed.Close()
}
