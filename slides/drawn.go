package slides

import (
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
)

// AllSteps shows every callout of a slide, whatever step reveals it.
const AllSteps = math.MaxInt

// Drawn is a slide laid out on its canvas, to be painted at any size.
//
// **invariant:** the layout never changes; a slide whose text, pictures or look
// changed is laid out anew.
type Drawn struct {
	slide      slidescript.Slide
	look       *look
	background theme.ColorValue
	picture    image.Image // nil for a colour, no background, or one not loaded
	fit        float64
	clipped    bool
	flow       []placed
	callouts   []callout
}

// placed is a piece of text on the canvas: at is its top left corner in canvas
// units and fit how much smaller than laid out it is drawn.
type placed struct {
	text *editors.Drawing
	x, y float64
	fit  float64
}

// callout is a placed box floating over the slide.
type callout struct {
	placed
	w, h  float64
	angle float64 // radians, clockwise
	step  int

	turned   image.Image // the box turned by angle, drawn at turnedAt
	turnedAt float64
}

// Layout lays out one slide. fl reads the slide's markdown and loads its
// pictures and its background (OnLoadImage), which may answer nil for a picture
// that is still loading: lay the slide out again when it has come. The slide is in
// the active theme's SlideStyles and on GroundPaper; a Show has the other ground.
func Layout(s slidescript.Slide, fl editors.MarkdownFlavor) *Drawn {
	return layoutOn(s, fl, GroundPaper)
}

func layoutOn(s slidescript.Slide, fl editors.MarkdownFlavor, g Ground) *Drawn {
	fl.FrontMatter = false
	body, note := looksFor(g)
	d := &Drawn{slide: s, look: body}
	if bg := strings.TrimSpace(s.Config.Background); bg != "" {
		if slidescript.IsColor(bg) {
			d.background, _ = diagram.ParseColor(bg)
		} else if fl.OnLoadImage != nil {
			d.picture = fl.OnLoadImage(bg)
		}
	}
	body.with(func() { d.layoutFlow(body, fl) })
	note.with(func() { d.layoutCallouts(note, fl) })
	return d
}

// Fit is how much smaller than written the slide's text is drawn, 1 when it
// fits as it is.
func (d *Drawn) Fit() float64 { return d.fit }

// Clipped reports that the text does not fit even at half its size, so the end
// of it is cut off: the slide holds too much.
func (d *Drawn) Clipped() bool { return d.clipped }

// ── Text ────────────────────────────────────────────────────────────────────

var alignments = map[string]editors.TextAlign{"center": editors.AlignCenter, "right": editors.AlignEnd}

// layoutFlow finds the largest size at which the lead and the columns fit
// between the insets, and places them.
func (d *Drawn) layoutFlow(l *look, fl editors.MarkdownFlavor) {
	texts := flowSource(d.slide)
	docs := make([]editors.Node, len(texts.columns)+1)
	if texts.lead != "" {
		docs[0] = fl.Parse(texts.lead)
	}
	for i, c := range texts.columns {
		docs[i+1] = fl.Parse(c)
	}
	try := func(fit float64) (parts []placed, height float64, ok bool) {
		parts, height = d.flowAt(l, fl, docs, fit)
		return parts, height, height <= CanvasH-2*l.style.Padding*fit
	}
	place := func(fit float64, parts []placed, height float64) {
		d.fit, d.flow = fit, parts
		room := CanvasH - 2*l.style.Padding*fit - height
		shift := 0.0
		switch d.slide.Config.Valign {
		case "middle", "center":
			shift = room / 2
		case "bottom":
			shift = room
		}
		for i := range d.flow {
			d.flow[i].y += l.style.Padding*fit + shift
		}
	}
	parts, height, ok := try(1)
	if ok {
		place(1, parts, height)
		return
	}
	low, high := minFit, 1.0
	if parts, height, ok = try(low); !ok {
		d.clipped = true
		place(low, parts, height)
		return
	}
	for range fitSteps {
		mid := (low + high) / 2
		if p, h, ok := try(mid); ok {
			low, parts, height = mid, p, h
		} else {
			high = mid
		}
	}
	place(low, parts, height)
}

// flowText is the markdown of a slide's flow.
type flowText struct {
	lead    string
	columns []string
}

// flowSource is the lead and each column as one piece of markdown: a column's
// heading is an ordinary heading of the level its marker line gives it.
func flowSource(s slidescript.Slide) flowText {
	out := flowText{lead: strings.TrimSpace(s.Lead)}
	for _, c := range s.Columns {
		text := c.Body
		if c.Heading != "" {
			level := c.Level
			if level < 1 || level > 6 {
				level = slidescript.DefaultColumnLevel
			}
			text = strings.Repeat("#", level) + " " + c.Heading + "\n\n" + text
		}
		out.columns = append(out.columns, text)
	}
	return out
}

// flowAt lays the flow out for text drawn fit times its size: the room is that
// much wider in layout pixels, while pictures keep their size on the slide.
func (d *Drawn) flowAt(l *look, fl editors.MarkdownFlavor, docs []editors.Node, fit float64) (parts []placed, height float64) {
	per := layoutUnits / fit // layout pixels to a canvas unit
	draw := func(doc editors.Node, x, y, w float64) placed {
		return placed{x: x, y: y, fit: fit, text: editors.NewDrawing(doc, fl, int(math.Round(w*per)), editors.DrawingOptions{
			Align: alignments[d.slide.Config.Align], PictureScale: per / l.scale,
			MaxPictureHeight: int(math.Round(l.style.PictureMaxHeight * per)),
			Captions:         true, FullWidth: true, Quote: &l.quote,
		})}
	}
	tall := func(p placed) float64 { return float64(p.text.Size().H+p.text.Below()) / per }
	x, w := l.style.Padding*fit, CanvasW-2*l.style.Padding*fit
	if docs[0] != nil {
		p := draw(docs[0], x, 0, w)
		parts = append(parts, p)
		height = tall(p) + l.style.LeadGap*fit
	}
	if n := float64(len(docs) - 1); n > 0 {
		gap := l.style.ColumnGap * fit
		cw := math.Max(1, (w-gap*(n-1))/n)
		row := 0.0
		for i, doc := range docs[1:] {
			p := draw(doc, x+float64(i)*(cw+gap), height, cw)
			parts = append(parts, p)
			row = math.Max(row, tall(p))
		}
		height += row
	}
	return parts, height
}

// ── Callouts ────────────────────────────────────────────────────────────────

// length reads a position or width: a percentage of whole, or canvas units
// with or without px. ok is false for anything else.
func length(v string, whole float64) (float64, bool) {
	v = strings.TrimSpace(v)
	per := 1.0
	if n, ok := strings.CutSuffix(v, "%"); ok {
		v, per = n, whole/100
	} else {
		v = strings.TrimSuffix(v, "px")
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, false
	}
	return n * per, true
}

// angleOf reads a rotation in degrees, with or without its unit, as radians; it
// also takes rad, grad and turn.
func angleOf(v string) float64 {
	v = strings.TrimSpace(v)
	for _, unit := range []struct {
		name string
		turn float64
	}{{"deg", 360}, {"grad", 400}, {"rad", 2 * math.Pi}, {"turn", 1}, {"", 360}} {
		n, ok := strings.CutSuffix(v, unit.name)
		if !ok {
			continue
		}
		if a, err := strconv.ParseFloat(strings.TrimSpace(n), 64); err == nil && !math.IsInf(a, 0) && !math.IsNaN(a) {
			return math.Mod(a/unit.turn, 1) * 2 * math.Pi
		}
		return 0
	}
	return 0
}

// layoutCallouts places the floating boxes. One without a width is as wide as
// its text, up to the slide's edge.
func (d *Drawn) layoutCallouts(l *look, fl editors.MarkdownFlavor) {
	for _, n := range d.slide.Nodes {
		c := callout{step: n.Step, angle: angleOf(n.Rotate)}
		c.fit = 1
		c.x, _ = length(n.X, CanvasW)
		c.y, _ = length(n.Y, CanvasH)
		width, fixed := length(n.Width, CanvasW)
		if !fixed || width <= 0 {
			fixed, width = false, math.Max(1, CanvasW-c.x)
		}
		doc := fl.Parse(n.Body)
		draw := func(w int) *editors.Drawing {
			return editors.NewDrawing(doc, fl, w, editors.DrawingOptions{
				Align: alignments[n.Align], PictureScale: layoutUnits / l.scale, Quote: &l.quote})
		}
		w := int(math.Round(width * layoutUnits))
		c.text = draw(w)
		if !fixed {
			w = min(w, max(1, c.text.Size().W))
			c.text = draw(w)
		}
		c.w, c.h = float64(w)/layoutUnits, float64(c.text.Size().H)/layoutUnits
		d.callouts = append(d.callouts, c)
	}
}

// ── Painting ────────────────────────────────────────────────────────────────

// PaintOptions says which moment of a slide is painted.
type PaintOptions struct {
	// Step is the last reveal step shown; AllSteps shows every callout.
	Step int
	// Reveal is how far the callouts of Step have come in, 0 to 1; zero is
	// all the way in.
	Reveal float64
	// Regions is how far the magnified regions have come in, as Reveal.
	Regions float64
}

// Paint draws the slide in box, which should be 16:9: the slide is scaled to
// its width and cut off at its edges.
func (d *Drawn) Paint(s canvas.Surface, box render.Rect, o PaintOptions) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	s = s.SubSurface(image.Rect(box.X, box.Y, box.Right(), box.Bottom()))
	p := painter{Drawn: d, s: s, x: float64(box.X), y: float64(box.Y), k: float64(box.W) / CanvasW}
	tokens := d.look.theme.Tokens
	s.FillRect(image.Rect(box.X, box.Y, box.Right(), box.Bottom()), tokens.Surface)
	if c := d.background.Resolve(tokens); c.A > 0 {
		s.FillRect(image.Rect(box.X, box.Y, box.Right(), box.Bottom()), c)
	}
	if d.picture != nil {
		s.DrawImageRect(d.picture, p.rect(d.pictureRect()))
	}
	for _, t := range d.flow {
		p.text(s, t, p.point(t.x, t.y))
	}
	for _, r := range d.slide.Regions {
		p.region(r, opacity(o.Regions))
	}
	for _, r := range d.slide.Spotlights {
		p.spotlight(r)
	}
	for i := range d.callouts {
		c := &d.callouts[i]
		switch {
		case c.step > o.Step:
		case c.step > 0 && c.step == o.Step:
			p.callout(c, opacity(o.Reveal))
		default:
			p.callout(c, 1)
		}
	}
}

func opacity(v float64) float64 {
	if v <= 0 || v > 1 {
		return 1
	}
	return v
}

// painter paints one slide at k pixels to a canvas unit.
type painter struct {
	*Drawn
	s       canvas.Surface
	x, y, k float64
}

func (p painter) point(x, y float64) image.Point {
	return image.Pt(int(math.Round(p.x+x*p.k)), int(math.Round(p.y+y*p.k)))
}

func (p painter) rect(r slidescript.Rect) image.Rectangle {
	return image.Rectangle{Min: p.point(r.X, r.Y), Max: p.point(r.X+r.W, r.Y+r.H)}
}

// text draws t with its corner at `at`, a pixel of s.
func (p painter) text(s canvas.Surface, t placed, at image.Point) {
	z := canvas.Zoomed(s, p.k*t.fit/layoutUnits, at)
	t.text.Paint(z, render.Point{})
}

// pictureRect is where the background picture lies on the canvas: covering the
// slide, centred, and zoomed by the crop.
func (d *Drawn) pictureRect() slidescript.Rect {
	b := d.picture.Bounds()
	iw, ih := float64(max(1, b.Dx())), float64(max(1, b.Dy()))
	k := math.Max(CanvasW/iw, CanvasH/ih)
	r := slidescript.Rect{X: (CanvasW - iw*k) / 2, Y: (CanvasH - ih*k) / 2, W: iw * k, H: ih * k}
	if d.slide.Crop == nil {
		return r
	}
	scale, dx, dy := d.slide.Crop.Transform()
	return slidescript.Rect{X: r.X*scale + dx*CanvasW, Y: r.Y*scale + dy*CanvasH, W: r.W * scale, H: r.H * scale}
}

// overlayBox reads the box of a region or a spotlight in canvas units. Both
// point at something in the picture, so a crop moves them with it.
func (d *Drawn) overlayBox(x, y, w, h string) slidescript.Rect {
	if d.slide.Crop != nil && d.picture != nil {
		r := d.slide.Crop.Map(slidescript.Rect{X: slidescript.PercentFraction(x), Y: slidescript.PercentFraction(y),
			W: slidescript.PercentFraction(w), H: slidescript.PercentFraction(h)})
		return slidescript.Rect{X: r.X * CanvasW, Y: r.Y * CanvasH, W: r.W * CanvasW, H: r.H * CanvasH}
	}
	var r slidescript.Rect
	r.X, _ = length(x, CanvasW)
	r.Y, _ = length(y, CanvasH)
	r.W, _ = length(w, CanvasW)
	r.H, _ = length(h, CanvasH)
	return r
}
