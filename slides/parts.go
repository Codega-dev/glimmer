package slides

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/slidescript"
)

// Overlay is where a callout, region or spotlight lies on a slide.
type Overlay struct {
	Kind  slidescript.Kind
	Index int              // among its kind, in source order
	Box   slidescript.Rect // before turning, in canvas units
	Angle float64          // clockwise about the middle of Box, in radians
}

// TextPart is where a stretch of a slide's text lies.
type TextPart struct {
	Region slidescript.TextRegion // the lead or a column's text
	Index  int                    // the column
	Box    slidescript.Rect       // in canvas units, as wide as the text's room
}

// PicturePart is a picture in a slide's text.
type PicturePart struct {
	Index int              // among the slide's pictures (slidescript.ImageRef)
	Box   slidescript.Rect // in canvas units
}

// Overlays are the slide's callouts, regions and spotlights, in the order they
// are painted.
func (d *Drawn) Overlays() []Overlay {
	var out []Overlay
	for i, r := range d.slide.Regions {
		out = append(out, Overlay{slidescript.KindRegion, i, d.overlayBox(r.X, r.Y, r.W, r.H), angleOf(r.Rotate)})
	}
	for i, r := range d.slide.Spotlights {
		out = append(out, Overlay{slidescript.KindSpotlight, i, d.overlayBox(r.X, r.Y, r.W, r.H), angleOf(r.Rotate)})
	}
	for i, c := range d.callouts {
		out = append(out, Overlay{slidescript.KindNode, i, slidescript.Rect{X: c.x, Y: c.y, W: c.w, H: c.h}, c.angle})
	}
	return out
}

// Written is what an overlay's x, y, width and height say when it lies at box:
// fractions of the slide or, for one that points at something in a cropped
// picture, of the picture.
func (d *Drawn) Written(kind slidescript.Kind, box slidescript.Rect) slidescript.Rect {
	r := slidescript.Rect{X: box.X / CanvasW, Y: box.Y / CanvasH, W: box.W / CanvasW, H: box.H / CanvasH}
	if kind != slidescript.KindNode && d.slide.Crop != nil && d.picture != nil {
		return d.slide.Crop.Unmap(r)
	}
	return r
}

// HasPicture reports that a picture, loaded by now, lies behind the slide.
func (d *Drawn) HasPicture() bool { return d.picture != nil }

// Texts are the stretches of text on the slide but for those in callouts.
func (d *Drawn) Texts() []TextPart {
	column := 0
	if d.slide.Lead != "" && strings.TrimSpace(d.slide.Lead) != "" {
		column = -1
	}
	out := make([]TextPart, 0, len(d.flow))
	n := max(1, len(d.slide.Columns))
	room := CanvasW - 2*d.look.style.Padding*d.fit
	for _, t := range d.flow {
		p := TextPart{Region: slidescript.ColumnBodyText, Index: column, Box: d.textBox(t)}
		p.Box.W = (room - d.look.style.ColumnGap*d.fit*float64(n-1)) / float64(n)
		if column < 0 {
			p = TextPart{Region: slidescript.LeadText, Box: p.Box}
			p.Box.W = room
		}
		out = append(out, p)
		column++
	}
	return out
}

func (d *Drawn) textBox(t placed) slidescript.Rect {
	per := t.fit / layoutUnits
	s := t.text.Size()
	return slidescript.Rect{X: t.x, Y: t.y, W: float64(s.W) * per, H: float64(s.H) * per}
}

// Pictures are the pictures in the slide's text, callouts included. layout is
// where the slide's source has them: it names each one, because the drawing
// knows only addresses.
func (d *Drawn) Pictures(layout *slidescript.SlideLayout) []PicturePart {
	if layout == nil {
		return nil
	}
	flow, notes := map[string][]int{}, map[string][]int{}
	for _, img := range layout.Images {
		into := flow
		for _, e := range layout.Elements {
			if img.Span.Start >= e.Span.Start && img.Span.End <= e.Span.End {
				into = notes
			}
		}
		into[img.Path] = append(into[img.Path], img.Index)
	}
	var out []PicturePart
	take := func(from map[string][]int, t placed) {
		per := t.fit / layoutUnits
		for _, p := range t.text.Pictures() {
			if ids := from[p.Src]; len(ids) > 0 {
				from[p.Src] = ids[1:]
				out = append(out, PicturePart{ids[0], slidescript.Rect{X: t.x + float64(p.Rect.X)*per, Y: t.y + float64(p.Rect.Y)*per,
					W: float64(p.Rect.W) * per, H: float64(p.Rect.H) * per}})
			}
		}
	}
	for _, t := range d.flow {
		take(flow, t)
	}
	for _, c := range d.callouts {
		take(notes, c.placed)
	}
	return out
}

// Within reports whether the point (x, y) is inside the overlay as it is
// turned, or no further than margin from it.
func (o Overlay) Within(x, y, margin float64) bool {
	x, y = o.Upright(x, y)
	return x >= o.Box.X-margin && y >= o.Box.Y-margin && x < o.Box.X+o.Box.W+margin && y < o.Box.Y+o.Box.H+margin
}

// Upright is where a point on the turned overlay is before the turn, and Turned
// the other way round.
func (o Overlay) Upright(x, y float64) (float64, float64) { return o.rotate(x, y, -o.Angle) }

// Turned is where a point of the upright box is on the slide.
func (o Overlay) Turned(x, y float64) (float64, float64) { return o.rotate(x, y, o.Angle) }

func (o Overlay) rotate(x, y, angle float64) (float64, float64) {
	cx, cy := o.Box.X+o.Box.W/2, o.Box.Y+o.Box.H/2
	sin, cos := math.Sincos(angle)
	x, y = x-cx, y-cy
	return cx + x*cos - y*sin, cy + x*sin + y*cos
}
