//go:build js

package emoji

import (
	"fmt"
	"image"
	"math"
	"syscall/js"

	"github.com/ricochet2200/glimmer/canvas"
)

// System returns the browser's own emoji.
func System() canvas.EmojiSource { return system }

var system = &browserSource{}

// browserSource draws emoji on a canvas element of its own and reads them back.
//
// **invariant:** ctx is asked for once, by the first emoji; tried stays true
// when the page has no canvas to give, and nothing is then drawn.
type browserSource struct {
	tried bool
	ctx   js.Value // the element's 2D context, undefined when there is none
}

// fontStack names the systems' emoji fonts before the family every browser maps
// to one, so that a sign other fonts have too is drawn as an emoji.
const fontStack = `"Apple Color Emoji","Segoe UI Emoji","Noto Color Emoji",emoji,sans-serif`

// probeSide is the size an emoji is drawn at to see whether there is one.
const probeSide = 24

// colourStep is the difference in a channel that counts as another colour. Some
// browsers change what a page reads back by a step or two, against tracking.
const colourStep = 64

func (s *browserSource) context() js.Value {
	if s.tried {
		return s.ctx
	}
	s.tried = true
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return s.ctx
	}
	el := doc.Call("createElement", "canvas")
	el.Set("width", canvas.EmojiPictureSize)
	el.Set("height", canvas.EmojiPictureSize)
	if ctx := el.Call("getContext", "2d", map[string]any{"willReadFrequently": true}); ctx.Truthy() {
		s.ctx = ctx
	}
	return s.ctx
}

// HasEmoji draws cluster in red and in blue. A picture is the same both times;
// a letter, or the box of a character the browser has no font for, is not.
func (s *browserSource) HasEmoji(cluster string) bool {
	ctx := s.context()
	if !ctx.Truthy() {
		return false
	}
	red := s.draw(ctx, cluster, probeSide, "#f00")
	blue := s.draw(ctx, cluster, probeSide, "#00f")
	seen := false
	for i := 0; i < len(red.Pix); i += 4 {
		if red.Pix[i+3] < 0x80 {
			continue
		}
		seen = true
		if apart(red.Pix[i], blue.Pix[i]) || apart(red.Pix[i+2], blue.Pix[i+2]) {
			return false
		}
	}
	return seen
}

func apart(a, b uint8) bool { return max(a, b)-min(a, b) > colourStep }

// EmojiPicture draws cluster as large as the picture allows.
func (s *browserSource) EmojiPicture(cluster string) image.Image {
	ctx := s.context()
	if !ctx.Truthy() {
		return nil
	}
	return s.draw(ctx, cluster, canvas.EmojiPictureSize, "#000")
}

// draw fits cluster into a square of side pixels and returns its pixels.
func (s *browserSource) draw(ctx js.Value, cluster string, side int, ink string) *image.NRGBA {
	const em = 100 // the size it is measured at
	ctx.Set("font", fmt.Sprintf("%dpx %s", em, fontStack))
	m := ctx.Call("measureText", cluster)
	left, right := m.Get("actualBoundingBoxLeft").Float(), m.Get("actualBoundingBoxRight").Float()
	up, down := m.Get("actualBoundingBoxAscent").Float(), m.Get("actualBoundingBoxDescent").Float()

	out := image.NewNRGBA(image.Rect(0, 0, side, side))
	extent := max(left+right, up+down)
	if !(extent > 0) {
		return out
	}
	// A small sign in a small box keeps its size beside the others.
	scale := float64(side) / max(extent, em)
	ctx.Set("font", fmt.Sprintf("%.2fpx %s", em*scale, fontStack))
	ctx.Set("fillStyle", ink)
	ctx.Call("clearRect", 0, 0, side, side)
	x := (float64(side)-(left+right)*scale)/2 + left*scale
	y := (float64(side)-(up+down)*scale)/2 + up*scale
	ctx.Call("fillText", cluster, math.Round(x), math.Round(y))
	js.CopyBytesToGo(out.Pix, ctx.Call("getImageData", 0, 0, side, side).Get("data"))
	return out
}
