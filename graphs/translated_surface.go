package graphs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// translatedSurface presents a layer whose pixels live in local (0,0)-rooted
// coordinates as a surface in screen coordinates offset by off. It lets the
// graph's existing screen-space drawing code rasterise into a widget-sized
// cache layer without rewriting every coordinate it computes from Bounds().
type translatedSurface struct {
	canvas.Surface
	off image.Point
}

// shiftedPath returns p with every coordinate moved by -off. It returns p
// unchanged when off is the origin or p is nil.
func shiftedPath(p *canvas.Path, off image.Point) *canvas.Path {
	if p == nil || off == (image.Point{}) {
		return p
	}
	dx, dy := -float32(off.X), -float32(off.Y)
	out := &canvas.Path{}
	p.Each(func(op canvas.Op, pts []float32) {
		switch op {
		case canvas.OpMove:
			out.MoveTo(pts[0]+dx, pts[1]+dy)
		case canvas.OpLine:
			out.LineTo(pts[0]+dx, pts[1]+dy)
		case canvas.OpQuad:
			out.QuadTo(pts[0]+dx, pts[1]+dy, pts[2]+dx, pts[3]+dy)
		case canvas.OpCube:
			out.CubeTo(pts[0]+dx, pts[1]+dy, pts[2]+dx, pts[3]+dy, pts[4]+dx, pts[5]+dy)
		case canvas.OpClose:
			out.Close()
		}
	})
	return out
}

func (t *translatedSurface) Bounds() image.Rectangle {
	b := t.Surface.Bounds()
	return image.Rect(b.Min.X+t.off.X, b.Min.Y+t.off.Y, b.Max.X+t.off.X, b.Max.Y+t.off.Y)
}

func (t *translatedSurface) SubSurface(r image.Rectangle) canvas.Surface {
	return &translatedSurface{Surface: t.Surface.SubSurface(r.Sub(t.off)), off: t.off}
}

func (t *translatedSurface) FillRect(r image.Rectangle, c color.Color) {
	t.Surface.FillRect(r.Sub(t.off), c)
}

func (t *translatedSurface) Clear() { t.Surface.Clear() }

func (t *translatedSurface) Fill(p *canvas.Path, c color.Color) {
	t.Surface.Fill(shiftedPath(p, t.off), c)
}

func (t *translatedSurface) Stroke(p *canvas.Path, width float64, c color.Color) {
	t.Surface.Stroke(shiftedPath(p, t.off), width, c)
}

func (t *translatedSurface) DrawImageRect(src image.Image, dst image.Rectangle) {
	t.Surface.DrawImageRect(src, dst.Sub(t.off))
}

func (t *translatedSurface) DrawImageRectTinted(src image.Image, dst image.Rectangle, tint color.Color) {
	t.Surface.DrawImageRectTinted(src, dst.Sub(t.off), tint)
}

func (t *translatedSurface) DrawSurface(src canvas.Surface, at image.Point) {
	t.Surface.DrawSurface(src, at.Sub(t.off))
}

func (t *translatedSurface) DrawSurfaceAlpha(src canvas.Surface, at image.Point, alpha float64) {
	t.Surface.DrawSurfaceAlpha(src, at.Sub(t.off), alpha)
}

func (t *translatedSurface) DrawSurfaceClipped(src canvas.Surface, at image.Point, clip *canvas.Path) {
	t.Surface.DrawSurfaceClipped(src, at.Sub(t.off), shiftedPath(clip, t.off))
}

func (t *translatedSurface) DrawSurfaceScaled(src canvas.Surface, dst image.Rectangle) {
	t.Surface.DrawSurfaceScaled(src, dst.Sub(t.off))
}

func (t *translatedSurface) DrawText(str string, face canvas.Face, dot image.Point, c color.Color) {
	t.Surface.DrawText(str, face, dot.Sub(t.off), c)
}

// OwnsLayer delegates the backend ownership check so a scratch layer pool can
// verify a layer taken from it belongs to this surface's backend.
func (t *translatedSurface) OwnsLayer(src canvas.Surface) bool {
	if owner, ok := t.Surface.(canvas.LayerOwner); ok {
		return owner.OwnsLayer(src)
	}
	return false
}

// FillRoundedRect forwards to the layer's fast rounded path when it has one.
func (t *translatedSurface) FillRoundedRect(r image.Rectangle, radius int, c color.Color) {
	r = r.Sub(t.off)
	if rs, ok := t.Surface.(canvas.RoundedRectSurface); ok {
		rs.FillRoundedRect(r, radius, c)
		return
	}
	canvas.DrawRoundedFilled(t.Surface, r, radius, c)
}

func (t *translatedSurface) FillRoundedRectCorners(r image.Rectangle, rTL, rTR, rBR, rBL int, c color.Color) {
	r = r.Sub(t.off)
	if rs, ok := t.Surface.(canvas.RoundedRectSurface); ok {
		rs.FillRoundedRectCorners(r, rTL, rTR, rBR, rBL, c)
		return
	}
	canvas.DrawRoundedFilledCornersAA(t.Surface, r, rTL, rTR, rBR, rBL, c)
}

func (t *translatedSurface) StrokeRoundedFrame(r image.Rectangle, radius, width int, c color.Color) {
	r = r.Sub(t.off)
	if rs, ok := t.Surface.(canvas.RoundedRectSurface); ok {
		rs.StrokeRoundedFrame(r, radius, width, c)
		return
	}
	canvas.DrawRoundedFrame(t.Surface, r, radius, width, c)
}
