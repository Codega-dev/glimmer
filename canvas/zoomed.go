package canvas

import (
	"image"
	"image/color"
	"math"
)

// Zoomed returns s as a surface on which everything is drawn k times its size:
// a point (x, y) of the result is the pixel at + k·(x, y) of s. What is laid
// out once in units of its own (a slide, a page preview, a thumbnail) can then
// be shown at any size with the same line breaks, and stays sharp: text and
// paths are drawn from their outlines, never from scaled pixels. A document
// that takes links (an Annotator) gets text it can select.
//
// Text is measured where it is laid out, at the size it asks for; only the
// drawing is zoomed. A filled rectangle or a stroke that would vanish keeps
// one pixel. k must be positive.
func Zoomed(s Surface, k float64, at image.Point) Surface {
	z := &zoomed{dst: s, k: k, x: float64(at.X), y: float64(at.Y)}
	if a, ok := s.(Annotator); ok {
		return &zoomedAnnotator{zoomed: z, notes: a}
	}
	return z
}

// zoomed is the surface Zoomed returns.
//
// **invariant:** dst is never a *zoomed's own layer wrapper: a layer made here is
// wrapped with the same k at the origin, and drawing it back unwraps it.
type zoomed struct {
	dst     Surface
	k, x, y float64
}

// zoomedAnnotator carries links and places over when the target takes them.
type zoomedAnnotator struct {
	*zoomed
	notes Annotator
}

var (
	_ LayerOwner = (*zoomed)(nil)
	_ Annotator  = (*zoomedAnnotator)(nil)
)

func (z *zoomed) point(p image.Point) image.Point {
	return image.Pt(int(math.Round(z.x+z.k*float64(p.X))), int(math.Round(z.y+z.k*float64(p.Y))))
}

func (z *zoomed) rect(r image.Rectangle) image.Rectangle {
	if r.Empty() {
		return image.Rectangle{}
	}
	out := image.Rectangle{Min: z.point(r.Min), Max: z.point(r.Max)}
	out.Max.X, out.Max.Y = max(out.Max.X, out.Min.X+1), max(out.Max.Y, out.Min.Y+1)
	return out
}

func (z *zoomed) path(p *Path) *Path {
	if p == nil {
		return nil
	}
	out := &Path{}
	var q [6]float32
	p.Each(func(op Op, pts []float32) {
		for i, v := range pts {
			if i%2 == 0 {
				q[i] = float32(z.x + z.k*float64(v))
			} else {
				q[i] = float32(z.y + z.k*float64(v))
			}
		}
		switch op {
		case OpMove:
			out.MoveTo(q[0], q[1])
		case OpLine:
			out.LineTo(q[0], q[1])
		case OpQuad:
			out.QuadTo(q[0], q[1], q[2], q[3])
		case OpCube:
			out.CubeTo(q[0], q[1], q[2], q[3], q[4], q[5])
		case OpClose:
			out.Close()
		}
	})
	return out
}

// Bounds is the part of the plane dst shows, in the units drawn in.
func (z *zoomed) Bounds() image.Rectangle {
	b := z.dst.Bounds()
	return image.Rect(
		int(math.Floor((float64(b.Min.X)-z.x)/z.k)), int(math.Floor((float64(b.Min.Y)-z.y)/z.k)),
		int(math.Ceil((float64(b.Max.X)-z.x)/z.k)), int(math.Ceil((float64(b.Max.Y)-z.y)/z.k)))
}

func (z *zoomed) SubSurface(r image.Rectangle) Surface {
	sub := *z
	sub.dst = z.dst.SubSurface(z.rect(r))
	return &sub
}

func (z *zoomedAnnotator) SubSurface(r image.Rectangle) Surface {
	sub := z.zoomed.SubSurface(r).(*zoomed)
	if a, ok := sub.dst.(Annotator); ok {
		return &zoomedAnnotator{zoomed: sub, notes: a}
	}
	return sub
}

func (z *zoomed) FillRect(r image.Rectangle, c color.Color) {
	if !r.Empty() {
		z.dst.FillRect(z.rect(r), c)
	}
}

func (z *zoomed) Clear()                      { z.dst.Clear() }
func (z *zoomed) Fill(p *Path, c color.Color) { z.dst.Fill(z.path(p), c) }

func (z *zoomed) Stroke(p *Path, width float64, c color.Color) {
	z.dst.Stroke(z.path(p), max(width*z.k, min(width, 1)), c)
}

func (z *zoomed) DrawImageRect(src image.Image, dst image.Rectangle) {
	z.dst.DrawImageRect(src, z.rect(dst))
}

func (z *zoomed) DrawImageRectTinted(src image.Image, dst image.Rectangle, tint color.Color) {
	z.dst.DrawImageRectTinted(src, z.rect(dst), tint)
}

func (z *zoomed) NewLayer(w, h int) Surface {
	size := func(v int) int { return max(1, int(math.Ceil(z.k*float64(v)))) }
	return &zoomed{dst: z.dst.NewLayer(size(w), size(h)), k: z.k}
}

// layer is the surface behind a layer NewLayer made, and how much larger than
// z's scale its content is. Any other surface is itself, at size 1.
func (z *zoomed) layer(src Surface) (Surface, float64) {
	switch l := src.(type) {
	case *zoomed:
		return l.dst, z.k / l.k
	case *zoomedAnnotator:
		return l.dst, z.k / l.k
	}
	return src, z.k
}

func (z *zoomed) DrawSurface(src Surface, at image.Point) { z.DrawSurfaceAlpha(src, at, 1) }

func (z *zoomed) DrawSurfaceAlpha(src Surface, at image.Point, alpha float64) {
	l, k := z.layer(src)
	if k != 1 {
		b := src.Bounds()
		z.DrawSurfaceScaled(src, image.Rect(at.X, at.Y, at.X+b.Dx(), at.Y+b.Dy()))
		return
	}
	z.dst.DrawSurfaceAlpha(l, z.point(at), alpha)
}

func (z *zoomed) DrawSurfaceClipped(src Surface, at image.Point, clip *Path) {
	l, _ := z.layer(src)
	z.dst.DrawSurfaceClipped(l, z.point(at), z.path(clip))
}

func (z *zoomed) DrawSurfaceScaled(src Surface, dst image.Rectangle) {
	l, _ := z.layer(src)
	z.dst.DrawSurfaceScaled(l, z.rect(dst))
}

func (z *zoomed) OwnsLayer(src Surface) bool {
	l, _ := z.layer(src)
	owner, ok := z.dst.(LayerOwner)
	return ok && l != src && owner.OwnsLayer(l)
}

func (z *zoomed) Release() { ReleaseLayer(z.dst) }

// zoomedFace measures at the size asked for; shown is the face of the final
// size, for a target that keeps text as text.
type zoomedFace struct {
	Face
	shown Face
}

func (z *zoomed) NewFace(fam Family, sizePx float64, weight int, italic bool) Face {
	return &zoomedFace{Face: cpuFaceFor(fam, sizePx, weight, italic), shown: z.dst.NewFace(fam, sizePx*z.k, weight, italic)}
}

// DrawText fills the outlines the text was measured with, scaled. A face of
// the final size would not do: its advances are rounded for that size, and the
// words of a line would drift from where they were laid out.
func (z *zoomed) DrawText(str string, face Face, dot image.Point, c color.Color) {
	if f, ok := face.(*zoomedFace); ok {
		face = f.Face
	}
	if p := TextPath(face, str, dot); p != nil {
		z.dst.Fill(z.path(p), c)
	}
}

// DrawText keeps text as text in a document, so it can be selected and found.
// Each word starts where it was laid out.
func (z *zoomedAnnotator) DrawText(str string, face Face, dot image.Point, c color.Color) {
	f, ok := face.(*zoomedFace)
	if !ok {
		z.zoomed.DrawText(str, face, dot, c)
		return
	}
	str = SingleLine(str)
	at := f.CaretOffsets(str)
	runes := []rune(str)
	for start, i := 0, 1; i <= len(runes); i++ {
		if i == len(runes) || (runes[i-1] == ' ' && runes[i] != ' ') {
			z.dst.DrawText(string(runes[start:i]), f.shown, z.point(dot.Add(image.Pt(at[start], 0))), c)
			start = i
		}
	}
}

func (z *zoomedAnnotator) LinkURL(r image.Rectangle, url string) { z.notes.LinkURL(z.rect(r), url) }
func (z *zoomedAnnotator) LinkDest(r image.Rectangle, name string) {
	z.notes.LinkDest(z.rect(r), name)
}
func (z *zoomedAnnotator) Dest(name string, p image.Point) { z.notes.Dest(name, z.point(p)) }
func (z *zoomedAnnotator) Bookmark(level int, title string, p image.Point) {
	z.notes.Bookmark(level, title, z.point(p))
}
