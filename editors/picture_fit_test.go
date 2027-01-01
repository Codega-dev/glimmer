package editors

import (
	"image"
	"image/color"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func testPicture(w, h int) image.Image {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.SetRGBA(x, y, color.RGBA{R: uint8(255 * x / w), G: uint8(255 * y / h), B: 160, A: 255})
		}
	}
	return m
}

var picturePages = MarkdownFlavor{OnLoadImage: func(url string) image.Image {
	if url == "small.png" {
		return sharedTestPicture(60, 40)
	}
	return sharedTestPicture(1000, 500)
}}

// sharedTestPicture builds each test picture once per test binary and
// returns the same image on every load.
var sharedTestPicture = sync.OnceValue(func() func(w, h int) image.Image {
	cache := map[[2]int]image.Image{}
	return func(w, h int) image.Image {
		key := [2]int{w, h}
		if img, ok := cache[key]; ok {
			return img
		}
		img := testPicture(w, h)
		cache[key] = img
		return img
	}
})()

// pictures is where the page's pictures are painted, in order.
func (p *person) pictures() []render.Rect {
	var out []render.Rect
	for _, l := range LeavesInOrder(p.e.Doc) {
		if eb, ok := l.(*EmbedNode); ok {
			out = append(out, p.e.embedBounds[eb.NodeID()])
		}
	}
	return out
}

func TestWidePictureFitsTheText(t *testing.T) {
	const src = "![](wide.png)\n\n- ![](wide.png)\n\n> ![](wide.png)\n\n" +
		"![](wide.png \"width=200\") and ![](small.png) and ![](wide.png \"width=5000\") ![](wide.png \"height=50\") ![](wide.png \"width=90 height=30\")"
	for _, scale := range []float64{1, 2} {
		was := render.UIScale()
		render.SetUIScale(scale)
		px := func(n int) int { return int(float64(n) * scale) }
		p := newPerson(t, NewEditorFromSource("e", src, picturePages), px(480), px(1500))
		widths := []int{480, 360, 480}
		if testing.Short() && scale == 2 {
			widths = widePictureScale2ShortWidths
		}
		for _, w := range widths {
			p.w = px(w)
			p.frame()
			p.frame() // the scrollbar's room is settled
			text := p.e.contentWidth()
			got := p.pictures()
			for i, r := range got {
				if right := p.e.themedStyle().Padding.Left + text; r.X+r.W > right {
					t.Errorf("scale %v, window %d: picture %d ends at %d, the text at %d", scale, w, i, r.X+r.W, right)
				}
			}
			if got[0].W != text || got[0].H != text/2 {
				t.Errorf("scale %v, window %d: the picture is %dx%d in a text %d wide", scale, w, got[0].W, got[0].H, text)
			}
			if got[1].W >= text || got[2].W >= text || got[1].W < text*3/4 || got[2].W < text*3/4 {
				t.Errorf("scale %v, window %d: in a list %d and a quote %d wide, in a text %d wide", scale, w, got[1].W, got[2].W, text)
			}
			for i, want := range map[int]render.Size{3: {W: 200, H: 100}, 4: {W: 60, H: 40}, 6: {W: 100, H: 50}, 7: {W: 90, H: 30}} {
				if got[i].W != px(want.W) || got[i].H != px(want.H) {
					t.Errorf("scale %v, window %d: picture %d is %dx%d, want %v at that scale", scale, w, i, got[i].W, got[i].H, want)
				}
			}
			if got[5].W != text {
				t.Errorf("scale %v, window %d: a picture that asks for 5000 is %d wide, want the text's %d", scale, w, got[5].W, text)
			}
		}
		render.SetUIScale(was)
	}
}

// What is clicked is what is seen: the picture to its edge, and the text below
// where the text is.
func TestClickOnAFittedPicture(t *testing.T) {
	p := newPerson(t, NewEditorFromSource("e", "![](wide.png)\n\nThe pier", picturePages), 400, 500)
	r := p.pictures()[0]
	p.click(render.Point{X: r.X + r.W - 3, Y: r.Y + r.H - 3}, 1)
	if p.e.selectedEmbedID == "" {
		t.Error("a click in the picture's corner does not select it")
	}
	p.click(p.place("\ufffc\nThe"), 1)
	if p.e.selectedEmbedID != "" {
		t.Error("the picture is still selected after a click in the text")
	}
	p.write("!")
	p.source("![](wide.png)\n\nThe! pier")
	p.press(1, core.KeyArrowUp)
	p.press(1, core.KeyArrowDown)
	if y := p.place("\ufffc\nThe! pier").Y; y < r.Y+r.H {
		t.Errorf("the text below is at %d, above the picture's end at %d", y, r.Y+r.H)
	}
}
