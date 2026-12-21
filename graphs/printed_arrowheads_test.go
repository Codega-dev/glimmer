package graphs

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// inkRecorder is a surface that keeps the vertices of every path filled or
// stroked on it, with the stroke's width, and passes the drawing on.
type inkRecorder struct {
	canvas.Surface
	log *[]inkPath
}

// inkPath is one recorded path: its vertices in drawing order, whether it was
// stroked, and the stroke's width.
type inkPath struct {
	pts    [][2]float64
	stroke bool
	width  float64
}

func newInkRecorder(w, h int) *inkRecorder {
	return &inkRecorder{Surface: canvas.NewCPUSurface(w, h), log: new([]inkPath)}
}

func (r *inkRecorder) record(p *canvas.Path, stroke bool, width float64) {
	var pts [][2]float64
	p.Each(func(op canvas.Op, v []float32) {
		if op == canvas.OpMove || op == canvas.OpLine {
			pts = append(pts, [2]float64{float64(v[0]), float64(v[1])})
		}
	})
	*r.log = append(*r.log, inkPath{pts: pts, stroke: stroke, width: width})
}

func (r *inkRecorder) Fill(p *canvas.Path, c color.Color) {
	r.record(p, false, 0)
	r.Surface.Fill(p, c)
}

func (r *inkRecorder) Stroke(p *canvas.Path, width float64, c color.Color) {
	r.record(p, true, width)
	r.Surface.Stroke(p, width, c)
}

func (r *inkRecorder) SubSurface(b image.Rectangle) canvas.Surface {
	return &inkRecorder{Surface: r.Surface.SubSurface(b), log: r.log}
}

// head is the size of one drawn arrowhead.
type head struct{ length, width float64 }

// headOf reads the head off a recorded path of three vertices: the tip first
// when filled, in the middle when an open arrow's two barbs are drawn round it.
func headOf(p inkPath) (head, bool) {
	if len(p.pts) < 3 || len(p.pts) > 4 {
		return head{}, false
	}
	tip, a, b := p.pts[0], p.pts[1], p.pts[2]
	if p.stroke { // an open arrow: barb, tip, barb
		a, tip = p.pts[0], p.pts[1]
	}
	mid := [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
	return head{
		length: math.Hypot(tip[0]-mid[0], tip[1]-mid[1]),
		width:  math.Hypot(a[0]-b[0], a[1]-b[1]),
	}, true
}

// printedFigure draws one edge between two boxes at UI scale scale, the graph
// at zoom, with every length of the figure at scale 1 multiplied by scale, and
// returns what it drew.
func printedFigure(t *testing.T, scale, zoom float64, marker EdgeMarker, line LineStyle) []inkPath {
	t.Helper()
	prev := render.UIScale()
	render.SetUIScale(scale)
	t.Cleanup(func() { render.SetUIScale(prev) })
	s := func(v int) int { return int(math.Round(float64(v) * scale)) }
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", s(20), s(40), s(60), s(30)))
	_ = g.AddNode(graphMakeNode("b", s(220), s(40), s(60), s(30)))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeStraight, Width: 1, Line: line, TargetMarker: marker})
	g.Zoom = zoom
	g.SetBounds(render.Rect{W: s(400), H: s(200)})
	g.Layout(g.Bounds())
	rec := newInkRecorder(s(400), s(200))
	g.drawEdges(rec)
	return *rec.log
}

// TestPrintedArrowheads: a graph drawn at the UI scale paper uses (3) and at
// the one dense screens use has the arrowheads, line widths and dashes of the
// graph at scale 1 enlarged by that scale, at zoom 1 and zoomed out. Package
// graphs once measured them in fixed pixels, so on paper a flowchart's heads
// were a third of their size beside its boxes, and its lines thin.
func TestPrintedArrowheads(t *testing.T) {
	const tol = 0.01 // the geometry is float: the sizes follow the scale to rounding of float32 vertices
	for _, tc := range []struct {
		name   string
		marker EdgeMarker
	}{{"filled triangle", MarkerFilledTriangle}, {"open arrow", MarkerOpenArrow}} {
		for _, zoom := range []float64{1, 0.6} {
			for _, scale := range []float64{1.25, 2, 3} {
				t.Run(fmt.Sprintf("%s at zoom %v, scale %v", tc.name, zoom, scale), func(t *testing.T) {
					one := headsOf(printedFigure(t, 1, zoom, tc.marker, LineSolid))
					big := headsOf(printedFigure(t, scale, zoom, tc.marker, LineSolid))
					if len(one) != 1 || len(big) != 1 {
						t.Fatalf("zoom %v scale %v: %d heads at scale 1 and %d at the scale", zoom, scale, len(one), len(big))
					}
					if d := math.Abs(big[0].length - scale*one[0].length); d > tol*scale {
						t.Errorf("zoom %v scale %v: head %.2f long, want %.2f (scale 1: %.2f)", zoom, scale, big[0].length, scale*one[0].length, one[0].length)
					}
					if d := math.Abs(big[0].width - scale*one[0].width); d > tol*scale {
						t.Errorf("zoom %v scale %v: head %.2f wide, want %.2f (scale 1: %.2f)", zoom, scale, big[0].width, scale*one[0].width, one[0].width)
					}
				})
			}
		}
	}

	t.Run("the line is as wide, and its dashes as long", func(t *testing.T) {
		for _, scale := range []float64{2, 3} {
			one := printedFigure(t, 1, 1, MarkerArrow, LineDashed)
			big := printedFigure(t, scale, 1, MarkerArrow, LineDashed)
			w1, d1 := widestStroke(one), longestStroke(one)
			wn, dn := widestStroke(big), longestStroke(big)
			if wn != scale*w1 {
				t.Errorf("scale %v: line %.2f wide, want %.2f", scale, wn, scale*w1)
			}
			if math.Abs(dn-scale*d1) > 0.05*scale {
				t.Errorf("scale %v: dash %.2f long, want %.2f", scale, dn, scale*d1)
			}
		}
	})
}

// headsOf lists the arrowheads among the recorded paths.
func headsOf(log []inkPath) []head {
	var out []head
	for _, p := range log {
		if h, ok := headOf(p); ok {
			out = append(out, h)
		}
	}
	return out
}

func widestStroke(log []inkPath) float64 {
	w := 0.0
	for _, p := range log {
		if p.stroke && len(p.pts) == 2 {
			w = math.Max(w, p.width)
		}
	}
	return w
}

func longestStroke(log []inkPath) float64 {
	l := 0.0
	for _, p := range log {
		if p.stroke && len(p.pts) == 2 {
			l = math.Max(l, math.Hypot(p.pts[1][0]-p.pts[0][0], p.pts[1][1]-p.pts[0][1]))
		}
	}
	return l
}

// TestPrintedArrowheadsPDF compares a head recorded on a PDF surface to one on
// a CPU surface at the same size, zoom and scale.
func TestPrintedArrowheadsPDF(t *testing.T) {
	const tol = 0.01
	for _, tc := range []struct {
		name   string
		marker EdgeMarker
	}{{"filled triangle", MarkerFilledTriangle}, {"open arrow", MarkerOpenArrow}} {
		for _, zoom := range []float64{1, 0.6} {
			t.Run(fmt.Sprintf("%s at zoom %v", tc.name, zoom), func(t *testing.T) {
				scale := 2.0
				prev := render.UIScale()
				render.SetUIScale(scale)
				defer render.SetUIScale(prev)
				sz := func(v int) int { return int(math.Round(float64(v) * scale)) }
				// CPU
				gc := NewGraph("g")
				_ = gc.AddNode(graphMakeNode("a", sz(20), sz(40), sz(60), sz(30)))
				_ = gc.AddNode(graphMakeNode("b", sz(220), sz(40), sz(60), sz(30)))
				_ = gc.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeStraight, Width: 1, Line: LineSolid, TargetMarker: tc.marker})
				gc.Zoom = zoom
				gc.SetBounds(render.Rect{W: sz(400), H: sz(200)})
				gc.Layout(gc.Bounds())
				recC := newInkRecorder(sz(400), sz(200))
				gc.drawEdges(recC)
				cpuHeads := headsOf(*recC.log)
				// PDF
				gp := NewGraph("g")
				_ = gp.AddNode(graphMakeNode("a", sz(20), sz(40), sz(60), sz(30)))
				_ = gp.AddNode(graphMakeNode("b", sz(220), sz(40), sz(60), sz(30)))
				_ = gp.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeStraight, Width: 1, Line: LineSolid, TargetMarker: tc.marker})
				gp.Zoom = zoom
				gp.SetBounds(render.Rect{W: sz(400), H: sz(200)})
				gp.Layout(gp.Bounds())
				doc := canvas.NewPDFDocument(sz(400), sz(200), 96)
				page := doc.AddPage()
				recP := &inkRecorder{Surface: page, log: new([]inkPath)}
				gp.drawEdges(recP)
				pdfHeads := headsOf(*recP.log)
				if len(cpuHeads) != 1 || len(pdfHeads) != 1 {
					t.Fatalf("head count cpu=%d pdf=%d", len(cpuHeads), len(pdfHeads))
				}
				if math.Abs(cpuHeads[0].length-pdfHeads[0].length) > tol*scale {
					t.Errorf("length %.2f vs %.2f", cpuHeads[0].length, pdfHeads[0].length)
				}
				if math.Abs(cpuHeads[0].width-pdfHeads[0].width) > tol*scale {
					t.Errorf("width %.2f vs %.2f", cpuHeads[0].width, pdfHeads[0].width)
				}
			})
		}
	}
}
