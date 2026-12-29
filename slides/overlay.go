package slides

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
)

// The shadow under a region, in canvas units.
const (
	regionShade   = 0.55
	regionShadowY = 8.0
	regionBlur    = 36.0
	shadowRings   = 12
)

// turn moves p's points clockwise by angle about (cx, cy).
func turn(p *canvas.Path, angle, cx, cy float64) *canvas.Path {
	if angle == 0 {
		return p
	}
	sin, cos := math.Sincos(angle)
	out := &canvas.Path{}
	var q [6]float32
	p.Each(func(op canvas.Op, pts []float32) {
		for i := 0; i+1 < len(pts); i += 2 {
			x, y := float64(pts[i])-cx, float64(pts[i+1])-cy
			q[i], q[i+1] = float32(cx+x*cos-y*sin), float32(cy+x*sin+y*cos)
		}
		switch op {
		case canvas.OpMove:
			out.MoveTo(q[0], q[1])
		case canvas.OpLine:
			out.LineTo(q[0], q[1])
		case canvas.OpQuad:
			out.QuadTo(q[0], q[1], q[2], q[3])
		case canvas.OpCube:
			out.CubeTo(q[0], q[1], q[2], q[3], q[4], q[5])
		case canvas.OpClose:
			out.Close()
		}
	})
	return out
}

// turnImage is src turned clockwise by angle about its centre, in a picture
// just large enough to hold it.
func turnImage(src *image.RGBA, angle float64) *image.RGBA {
	w, h := float64(src.Rect.Dx()), float64(src.Rect.Dy())
	sin, cos := math.Sincos(angle)
	ow := int(math.Ceil(math.Abs(w*cos)+math.Abs(h*sin))) + 2
	oh := int(math.Ceil(math.Abs(w*sin)+math.Abs(h*cos))) + 2
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	at := func(x, y, c int) float64 {
		if x < 0 || y < 0 || x >= src.Rect.Dx() || y >= src.Rect.Dy() {
			return 0
		}
		return float64(src.Pix[y*src.Stride+x*4+c])
	}
	for oy := range oh {
		for ox := range ow {
			dx, dy := float64(ox)+0.5-float64(ow)/2, float64(oy)+0.5-float64(oh)/2
			sx, sy := dx*cos+dy*sin+w/2-0.5, -dx*sin+dy*cos+h/2-0.5
			if sx < -1 || sy < -1 || sx > w || sy > h {
				continue
			}
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			i := out.PixOffset(ox, oy)
			for c := range 4 {
				v := (at(x0, y0, c)*(1-fx)+at(x0+1, y0, c)*fx)*(1-fy) + (at(x0, y0+1, c)*(1-fx)+at(x0+1, y0+1, c)*fx)*fy
				out.Pix[i+c] = uint8(math.Round(v))
			}
		}
	}
	return out
}

// centred is the rectangle of img's size about the middle of r.
func centred(img image.Image, r image.Rectangle) image.Rectangle {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	at := image.Pt((r.Min.X+r.Max.X-w)/2, (r.Min.Y+r.Max.Y-h)/2)
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(w, h))}
}

// callout draws a floating box, turned about its middle.
func (p painter) callout(c *callout, alpha float64) {
	r := p.rect(slidescript.Rect{X: c.x, Y: c.y, W: c.w, H: c.h})
	if r.Empty() {
		return
	}
	if c.angle != 0 {
		// No backend draws turned text, so the box is drawn upright off screen
		// and the picture of it is turned.
		if c.turned == nil || c.turnedAt != p.k {
			off := canvas.NewCPUSurface(r.Dx(), r.Dy())
			p.text(off, c.placed, image.Point{})
			c.turned, c.turnedAt = turnImage(off.Image(), c.angle), p.k
		}
		p.faded(centred(c.turned, r), alpha, func(s canvas.Surface, at image.Rectangle) { s.DrawImageRect(c.turned, at) })
		return
	}
	p.faded(r, alpha, func(s canvas.Surface, at image.Rectangle) { p.text(s, c.placed, at.Min) })
}

// faded runs paint on the slide, or through a layer of r's size when it is to
// be see-through.
func (p painter) faded(r image.Rectangle, alpha float64, paint func(s canvas.Surface, at image.Rectangle)) {
	if alpha >= 1 {
		paint(p.s, r)
		return
	}
	layer := p.s.NewLayer(r.Dx(), r.Dy())
	defer canvas.ReleaseLayer(layer)
	paint(layer, image.Rectangle{Max: r.Size()})
	p.s.DrawSurfaceAlpha(layer, r.Min, alpha)
}

// roundedBox is r's outline in pixels, a circle's when round.
func (p painter) roundedBox(r slidescript.Rect, round bool) (path *canvas.Path, cx, cy float64) {
	x0, y0 := p.x+r.X*p.k, p.y+r.Y*p.k
	x1, y1 := x0+r.W*p.k, y0+r.H*p.k
	path = &canvas.Path{}
	if round {
		ellipse(path, x0, y0, x1, y1)
	} else {
		path.RoundedRectF(x0, y0, x1, y1, p.look.style.Radius*p.k)
	}
	return path, (x0 + x1) / 2, (y0 + y1) / 2
}

// ellipse adds the ellipse inside a box.
func ellipse(p *canvas.Path, x0, y0, x1, y1 float64) {
	const c = 0.5522847498 // a quarter circle as one cubic
	cx, cy, rx, ry := (x0+x1)/2, (y0+y1)/2, (x1-x0)/2, (y1-y0)/2
	f := func(v float64) float32 { return float32(v) }
	p.MoveTo(f(x1), f(cy))
	p.CubeTo(f(x1), f(cy+c*ry), f(cx+c*rx), f(y1), f(cx), f(y1))
	p.CubeTo(f(cx-c*rx), f(y1), f(x0), f(cy+c*ry), f(x0), f(cy))
	p.CubeTo(f(x0), f(cy-c*ry), f(cx-c*rx), f(y0), f(cx), f(y0))
	p.CubeTo(f(cx+c*rx), f(y0), f(x1), f(cy-c*ry), f(x1), f(cy))
	p.Close()
}

// spotlight dims the slide outside its box.
func (p painter) spotlight(n slidescript.Spotlight) {
	r := p.overlayBox(n.X, n.Y, n.W, n.H)
	b := p.s.Bounds()
	dim := &canvas.Path{}
	// The outer edge runs the other way round than the hole, so the hole stays
	// clear when the two are filled as one path.
	dim.MoveTo(float32(b.Min.X), float32(b.Min.Y))
	dim.LineTo(float32(b.Min.X), float32(b.Max.Y))
	dim.LineTo(float32(b.Max.X), float32(b.Max.Y))
	dim.LineTo(float32(b.Max.X), float32(b.Min.Y))
	dim.Close()
	if r.W > 0 && r.H > 0 {
		hole, cx, cy := p.roundedBox(r, n.Shape == "circle")
		add(dim, turn(hole, angleOf(n.Rotate), cx, cy))
	}
	p.s.Fill(dim, render.WithOpacity(shadeInk(), p.look.style.SpotlightOpacity))
}

func add(dst, src *canvas.Path) {
	src.Each(func(op canvas.Op, q []float32) {
		switch op {
		case canvas.OpMove:
			dst.MoveTo(q[0], q[1])
		case canvas.OpLine:
			dst.LineTo(q[0], q[1])
		case canvas.OpQuad:
			dst.QuadTo(q[0], q[1], q[2], q[3])
		case canvas.OpCube:
			dst.CubeTo(q[0], q[1], q[2], q[3], q[4], q[5])
		case canvas.OpClose:
			dst.Close()
		}
	})
}

// region draws a cut of the background, enlarged about its middle and lifted
// off the slide by a shadow.
func (p painter) region(n slidescript.Region, alpha float64) {
	if slidescript.PercentFraction(n.W) == 0 || slidescript.PercentFraction(n.H) == 0 {
		return
	}
	r := p.overlayBox(n.X, n.Y, n.W, n.H)
	angle := angleOf(n.Rotate)
	outline, cx, cy := p.roundedBox(r, false)
	p.shadow(r, angle, alpha)
	if p.picture == nil {
		return
	}
	grow, err := strconv.ParseFloat(n.Grow, 64)
	if err != nil || grow <= 0 {
		grow = 1
	}
	box := p.rect(r)
	if box.Empty() {
		return
	}
	// The picture as it lies on the slide, enlarged about the region's middle.
	whole := p.pictureRect()
	mx, my := r.X+r.W/2, r.Y+r.H/2
	whole = slidescript.Rect{X: mx + (whole.X-mx)*grow, Y: my + (whole.Y-my)*grow, W: whole.W * grow, H: whole.H * grow}
	within := func(origin image.Point) image.Rectangle { return p.rect(whole).Sub(box.Min).Add(origin) }
	if angle != 0 {
		off := canvas.NewCPUSurface(box.Dx(), box.Dy())
		off.DrawImageRect(p.picture, within(image.Point{}))
		img := turnImage(off.Image(), angle)
		p.faded(centred(img, box), alpha, func(s canvas.Surface, at image.Rectangle) { s.DrawImageRect(img, at) })
		return
	}
	if alpha < 1 {
		p.faded(box, alpha, func(s canvas.Surface, at image.Rectangle) { s.DrawImageRect(p.picture, within(at.Min)) })
		return
	}
	layer := p.s.NewLayer(box.Dx(), box.Dy())
	defer canvas.ReleaseLayer(layer)
	layer.DrawImageRect(p.picture, within(image.Point{}))
	p.s.DrawSurfaceClipped(layer, box.Min, turn(outline, 0, cx, cy))
}

// shadow is the soft shade under r: rings of equal weight, each a little wider
// than the last, which add up to a blur.
func (p painter) shadow(r slidescript.Rect, angle, alpha float64) {
	c := render.WithOpacity(shadeInk(), alpha*regionShade/shadowRings)
	cx, cy := p.x+(r.X+r.W/2)*p.k, p.y+(r.Y+r.H/2)*p.k
	for i := range shadowRings {
		out := regionBlur / 2 * (2*float64(i)/(shadowRings-1) - 1)
		if r.W+2*out <= 0 || r.H+2*out <= 0 {
			continue
		}
		path := &canvas.Path{}
		x0, y0 := p.x+(r.X-out)*p.k, p.y+(r.Y-out+regionShadowY)*p.k
		path.RoundedRectF(x0, y0, x0+(r.W+2*out)*p.k, y0+(r.H+2*out)*p.k, (p.look.style.Radius+math.Max(0, out))*p.k)
		p.s.Fill(turn(path, angle, cx, cy), c)
	}
}

// shadeInk is the colour of shadows and of what a spotlight leaves dark, and of the
// stage around a presented slide: the theme's shadow, opaque.
func shadeInk() color.RGBA {
	c := theme.Active().Tokens.Shadow
	c.A = 0xff
	return c
}
