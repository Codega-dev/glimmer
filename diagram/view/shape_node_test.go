package view

import (
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func tokens() theme.Tokens { return theme.Active().Tokens }

// textColour draws n and reports the colour its label was tinted with.
func textColour(n *shapeNode) color.RGBA {
	b := n.Bounds()
	paint(n.Draw, b.X+b.W+4, b.Y+b.H+4)
	return n.label.lastColour
}

// TestShapeNode_ContrastOnCustomFill: a node with a fill and no colour draws
// its text in the readable one of the theme's two text tones, in both themes.
func TestShapeNode_ContrastOnCustomFill(t *testing.T) {
	fills := []string{"#000000", "#1b3a5c", "#7a1f1f", "#e05a47", "#808080", "#ffcc00", "#ffe9a8", "#ffffff", "rgba(0,0,0,0.1)", "rgba(255,255,255,0.1)"}
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		t.Run(name, func(t *testing.T) {
			useTheme(t, th)
			tk := tokens()
			for _, f := range fills {
				n := laid(diagram.ShapeRect, "Text", "fill:"+f)
				got := textColour(n)
				seen := overPage(n.style.Fill.Resolve(tk), tk)
				// Never worse than either theme tone, and readable: the
				// text minimum, or all that black or white can give.
				for _, tone := range []color.RGBA{tk.OnSurface, tk.Surface} {
					if render.ContrastRatio(seen, got) < render.ContrastRatio(seen, tone) {
						t.Errorf("fill %s: chose %v, but %v reads better", f, got, tone)
					}
				}
				if c := render.ContrastRatio(seen, got); c < render.TextContrastMin {
					t.Errorf("fill %s: contrast %.2f, below %.1f", f, c, render.TextContrastMin)
				}
			}
			// The ends: a near-black fill gets light text, a near-white one dark.
			dark := textColour(laid(diagram.ShapeRect, "T", "fill:#101010"))
			light := textColour(laid(diagram.ShapeRect, "T", "fill:#f5f5f5"))
			if render.Luma(dark) < 0.5 || render.Luma(light) > 0.5 {
				t.Errorf("black fill text luma %.2f, white fill text luma %.2f", render.Luma(dark), render.Luma(light))
			}
		})
	}
}

// TestShapeNode_ExplicitColorWins: an explicit colour draws as written, even
// where contrast would pick the other tone.
func TestShapeNode_ExplicitColorWins(t *testing.T) {
	n := laid(diagram.ShapeRect, "Text", "fill:#101010,color:#101012")
	if got, want := textColour(n), (color.RGBA{R: 0x10, G: 0x10, B: 0x12, A: 0xff}); got != want {
		t.Errorf("text %v, want the explicit %v", got, want)
	}
	n = laid(diagram.ShapeRect, "Text", "color:red")
	if got := textColour(n); got != (color.RGBA{R: 0xff, A: 0xff}) {
		t.Errorf("text %v, want red", got)
	}
}

// TestShapeNode_ThemeVersusExplicit: unstyled parts take the theme's tokens and
// follow a theme switch with no rebuild; explicit colours are the same in both.
func TestShapeNode_ThemeVersusExplicit(t *testing.T) {
	plain := laid(diagram.ShapeRect, "Text", "")
	styled := laid(diagram.ShapeRect, "Text", "fill:#336699,stroke:#ff8800")
	// A point inside, clear of the label and the outline.
	inside := func(n *shapeNode) (int, int) { b := n.Bounds(); return b.X + 3, b.Y + b.H/2 }
	edge := func(n *shapeNode) (int, int) { b := n.Bounds(); return b.X + b.W/2, b.Y }

	snap := func() (fill, stroke, styledFill, styledStroke color.RGBA) {
		pa := paint(plain.Draw, 200, 100)
		pb := paint(styled.Draw, 200, 100)
		x, y := inside(plain)
		fx, fy := edge(plain)
		sx, sy := inside(styled)
		ex, ey := edge(styled)
		return pixel(pa, x, y), pixel(pa, fx, fy), pixel(pb, sx, sy), pixel(pb, ex, ey)
	}
	lf, ls, lsf, lss := snap()
	if lf != tokens().SurfaceHigh {
		t.Errorf("light: unstyled fill %v, want the SurfaceHigh token %v", lf, tokens().SurfaceHigh)
	}
	if lsf != (color.RGBA{R: 0x33, G: 0x66, B: 0x99, A: 0xff}) {
		t.Errorf("styled fill %v, want the raw #336699", lsf)
	}
	if lss.R < 0xe0 || lss.G < 0x60 || lss.B > 0x40 {
		t.Errorf("styled stroke pixel %v, want the raw orange", lss)
	}

	useTheme(t, themes.Dark())
	df, ds, dsf, dss := snap()
	if df != tokens().SurfaceHigh || df == lf {
		t.Errorf("dark: unstyled fill %v, want the dark SurfaceHigh %v (light was %v)", df, tokens().SurfaceHigh, lf)
	}
	if ds == ls {
		t.Errorf("unstyled outline did not change with the theme: %v", ds)
	}
	if dsf != lsf || dss != lss {
		t.Errorf("explicit colours changed with the theme: fill %v -> %v, stroke %v -> %v", lsf, dsf, lss, dss)
	}
	if got := textColour(plain); got != tokens().OnSurface {
		t.Errorf("dark: unstyled text %v, want OnSurface %v", got, tokens().OnSurface)
	}
}

// TestShapeNode_StyleProperties: stroke width, dash, weight and slant reach the look.
func TestShapeNode_StyleProperties(t *testing.T) {
	st := diagram.ParseStyle("stroke-width:3px,stroke-dasharray:6 4,font-weight:700,font-style:italic")
	lk := resolveLook(st, tokens())
	if lk.strokeW != 3 || len(lk.dash) != 2 || !lk.bold || !lk.italic {
		t.Errorf("look %+v", lk)
	}
	n := laid(diagram.ShapeRect, "word", "font-weight:bold,font-style:italic")
	a := find(n.label, "word").label.TextAttr
	if !a.Bold || !a.Italic {
		t.Errorf("node font-weight/style did not reach its text: %+v", a)
	}
	// A thicker stroke makes room: the node grows so the border is not cut.
	thin, thick := laid(diagram.ShapeRect, "x", ""), laid(diagram.ShapeRect, "x", "stroke-width:6px")
	if thick.Bounds().W <= thin.Bounds().W {
		t.Errorf("a 6px stroke left the width at %d", thick.Bounds().W)
	}
}

// TestNodeStyle_ResolutionOrder: the default class, then the node's classes in
// order, then the node's own style.
func TestNodeStyle_ResolutionOrder(t *testing.T) {
	d := &diagram.Doc{Classes: map[string]*diagram.ClassDef{
		"default": {Name: "default", Style: diagram.ParseStyle("fill:#111111,stroke:#222222,color:#333333")},
		"a":       {Name: "a", Style: diagram.ParseStyle("fill:#aaaaaa,stroke:#bbbbbb")},
		"b":       {Name: "b", Style: diagram.ParseStyle("fill:#cccccc")},
	}}
	n := &diagram.Node{Classes: []string{"a", "b", "missing"}, Style: diagram.ParseStyle("stroke:#dddddd")}
	st := nodeStyle(d, n)
	hex := func(v *theme.ColorValue) color.RGBA { return v.Literal }
	if hex(st.Fill) != (color.RGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 255}) ||
		hex(st.Stroke) != (color.RGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}) ||
		hex(st.Color) != (color.RGBA{R: 0x33, G: 0x33, B: 0x33, A: 255}) {
		t.Errorf("resolved %+v %+v %+v", hex(st.Fill), hex(st.Stroke), hex(st.Color))
	}
	if d.Classes["default"].Style.Fill.Literal.R != 0x11 {
		t.Errorf("resolution changed a class")
	}
}

// ---- links ----

type recordHost struct{ followed []string }

func (h *recordHost) FollowLink(href string) { h.followed = append(h.followed, href) }

func linkedNode(shape diagram.Shape, link *diagram.NodeLink, h Host) *shapeNode {
	n := &diagram.Node{ID: "k", Label: diagram.Text{Raw: "Click"}, Shape: shape, Link: link}
	s := newShapeNode("k", n, n.Style, h, nodeOpts{})
	sz := s.Measure(render.Constraints{})
	s.Layout(render.Rect{W: sz.W, H: sz.H})
	return s
}

// TestLink_NormalisesAnchor: ".#frag" and "#frag" both follow "#frag"; other
// hrefs pass through trimmed; none and callback-only follow nothing.
func TestLink_NormalisesAnchor(t *testing.T) {
	for in, want := range map[string]string{
		".#intro": "#intro", "#intro": "#intro", "  .#intro ": "#intro",
		"https://example.com/a#b": "https://example.com/a#b", "page.md": "page.md", ".": ".",
	} {
		if got := normaliseHref(in); got != want {
			t.Errorf("normaliseHref(%q) = %q, want %q", in, got, want)
		}
	}
	for _, l := range []*diagram.NodeLink{nil, {}, {Callback: "fn"}, {Href: "  "}} {
		h := &recordHost{}
		n := linkedNode(diagram.ShapeRect, l, h)
		n.OnClick(&core.MouseEvent{Pos: render.Point{X: 5, Y: 5}})
		if len(h.followed) != 0 || n.linked() {
			t.Errorf("link %+v followed %v", l, h.followed)
		}
	}
}

// TestLink_ClickFollows: a click inside the outline calls FollowLink once with
// the normalised href and is handled; a click in the empty corner of a diamond,
// or on a node with no host, does nothing.
func TestLink_ClickFollows(t *testing.T) {
	h := &recordHost{}
	n := linkedNode(diagram.ShapeDiamond, &diagram.NodeLink{Href: ".#sec", Target: "_self"}, h)
	b := n.Bounds()
	ev := &core.MouseEvent{Pos: render.Point{X: b.W / 2, Y: b.H / 2}}
	n.OnClick(ev)
	if len(h.followed) != 1 || h.followed[0] != "#sec" || !ev.Handled {
		t.Fatalf("followed %v handled=%v", h.followed, ev.Handled)
	}
	miss := &core.MouseEvent{Pos: render.Point{X: 2, Y: 2}}
	n.OnClick(miss)
	if len(h.followed) != 1 || miss.Handled {
		t.Errorf("a click in the diamond's corner followed %v", h.followed)
	}
	// No host: safe.
	linkedNode(diagram.ShapeRect, &diagram.NodeLink{Href: "#x"}, nil).OnClick(&core.MouseEvent{Pos: render.Point{X: 5, Y: 5}})
}

// TestLink_ClickThroughGraph: the whole path a reader takes: a Figure graph,
// the dispatcher, a click on the node's text reaches the host.
func TestLink_ClickThroughGraph(t *testing.T) {
	h := &recordHost{}
	node := linkedNode(diagram.ShapeRound, &diagram.NodeLink{Href: ".#target"}, h)
	g := graphs.NewGraph("g")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		t.Fatal(err)
	}
	if err := g.AddNode(&graphs.GraphNode{NodeID: "k", Widget: node, X: 20, Y: 20}); err != nil {
		t.Fatal(err)
	}
	sz := g.Measure(render.Constraints{MaxW: 600})
	g.Layout(render.Rect{W: sz.W, H: sz.H})

	// Aim at the label word, which is an inert child: the click must reach the node.
	word := find(node.label, "Click").label.Bounds()
	pt := g.WorldToScreen(render.Point{X: 20 + word.X + word.W/2, Y: 20 + word.Y + word.H/2})
	d := dispatch.NewDispatcher()
	d.SimulateClick(g, core.MouseButtonLeft, render.ScreenPoint(pt), 0, time.Now())
	if len(h.followed) != 1 || h.followed[0] != "#target" {
		t.Fatalf("followed %v at %v (graph %+v)", h.followed, pt, g.Bounds())
	}
	// And off the node: nothing.
	d.SimulateClick(g, core.MouseButtonLeft, render.ScreenPoint{X: sz.W - 2, Y: sz.H - 2}, 0, time.Now())
	if len(h.followed) != 1 {
		t.Errorf("a click beside the node followed %v", h.followed)
	}
}

// TestLink_CursorAndHover: a linked node asks for the pointer cursor over its
// outline and the default off it, and shows a hover tone; an unlinked node
// never does.
func TestLink_CursorAndHover(t *testing.T) {
	var shape core.CursorShape
	core.CursorSetter = func(s core.CursorShape) { shape = s }
	t.Cleanup(func() { core.CursorSetter = nil })

	n := linkedNode(diagram.ShapeDiamond, &diagram.NodeLink{Href: "#x"}, &recordHost{})
	b := n.Bounds()
	mid := render.Point{X: b.W / 2, Y: b.H / 2}
	rest := paint(n.Draw, b.W+2, b.H+2)

	n.OnHover(&core.HoverEvent{Entered: true, Pos: mid})
	if shape != core.CursorShapePointer || !n.hovered {
		t.Errorf("over the outline: cursor %v hovered %v", shape, n.hovered)
	}
	hot := paint(n.Draw, b.W+2, b.H+2)
	if pixel(hot, 6, b.H/2) == pixel(rest, 6, b.H/2) {
		t.Errorf("the hover tone did not change the fill")
	}
	n.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 1, Y: 1}}) // the diamond's empty corner
	if shape != core.CursorShapeDefault || n.hovered {
		t.Errorf("off the outline: cursor %v hovered %v", shape, n.hovered)
	}
	n.OnHover(&core.HoverEvent{Entered: true, Pos: mid})
	n.OnHover(&core.HoverEvent{Entered: false})
	if shape != core.CursorShapeDefault || n.hovered {
		t.Errorf("after leaving: cursor %v hovered %v", shape, n.hovered)
	}

	shape = core.CursorShapeText
	plain := linkedNode(diagram.ShapeRect, nil, nil)
	plain.OnHover(&core.HoverEvent{Entered: true, Pos: render.Point{X: 5, Y: 5}})
	if shape != core.CursorShapeText || plain.hovered {
		t.Errorf("an unlinked node touched the cursor (%v) or hovered", shape)
	}
}

// TestLink_Tooltip: a node's tooltip text becomes a tooltip on the node, with
// or without a link.
func TestLink_Tooltip(t *testing.T) {
	for _, link := range []*diagram.NodeLink{nil, {Href: "#x"}} {
		n := &diagram.Node{ID: "k", Label: diagram.Text{Raw: "A"}, Tooltip: "More about A", Link: link}
		s := newShapeNode("k", n, n.Style, nil, nodeOpts{})
		var tip *inputs.ToolTip
		for _, ch := range s.Children() {
			if tt, ok := ch.(*inputs.ToolTip); ok {
				tip = tt
			}
		}
		if tip == nil || tip.Text != "More about A" {
			t.Fatalf("link %+v: tooltip %+v", link, tip)
		}
	}
	n := &diagram.Node{ID: "k", Label: diagram.Text{Raw: "A"}}
	for _, ch := range newShapeNode("k", n, n.Style, nil, nodeOpts{}).Children() {
		if _, ok := ch.(*inputs.ToolTip); ok {
			t.Errorf("a node with no tooltip has one")
		}
	}
}

// TestShapeNode_InGraph: nodes of every shape sit in a Figure graph, measure,
// lay out and draw with ink, and the graph asks each for its outline.
func TestShapeNode_InGraph(t *testing.T) {
	g := graphs.NewGraph("g")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		t.Fatal(err)
	}
	prev := ""
	for i, sh := range knownShapes() {
		n := specNode(string(sh), string(sh), sh, "")
		if err := g.AddNode(&graphs.GraphNode{NodeID: string(sh), Widget: n, X: (i % 6) * 150, Y: (i / 6) * 90}); err != nil {
			t.Fatal(err)
		}
		if prev != "" {
			_ = g.AddEdge(&graphs.GraphEdge{FromID: prev, ToID: string(sh), Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow})
		}
		prev = string(sh)
	}
	sz := g.Measure(render.Constraints{MaxW: 1000})
	g.Layout(render.Rect{W: sz.W, H: sz.H})
	img := paint(g.Draw, sz.W, sz.H)
	ink := 0
	bg := img.RGBAAt(0, 0)
	for y := 0; y < sz.H; y++ {
		for x := 0; x < sz.W; x++ {
			if img.RGBAAt(x, y) != bg {
				ink++
			}
		}
	}
	if ink < 2000 {
		t.Errorf("only %d inked pixels", ink)
	}
}
