// Command headless-render draws a small glimmer widget tree to a PNG using only
// the pure-Go CPU backend — no ebiten, no cgo, no window. It builds and runs
// with `CGO_ENABLED=0 GOOS=linux`, which is the whole point: it is the proof
// that glimmer widgets render off-GPU (headless Linux, CI, PNG export).
//
//	CGO_ENABLED=0 GOOS=linux go build ./cmd/headless-render
//	go run ./cmd/headless-render -o out.png
package main

import (
	"flag"
	"image"
	"log"
	"os"

	"image/png"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func main() {
	out := flag.String("o", "headless.png", "output PNG path")
	flag.Parse()

	theme.SetTheme(themes.Dark())
	tok := theme.Active().Tokens

	const W, H = 460, 220
	s := canvas.NewCPUSurface(W, H)
	s.FillRect(image.Rect(0, 0, W, H), tok.SurfaceDim)

	// A heading label (bold), a filled button, and an outlined button — three
	// real widgets, measured, positioned, and drawn onto the CPU surface.
	heading := inputs.NewLabel("h", "Rendered with CGO_ENABLED=0")
	place(heading, 28, 28, 300)

	primary := inputs.NewButton("b1", "Filled Button")
	place(primary, 28, 84, 200)

	secondary := inputs.NewButton("b2", "Another Action")
	secondary.SetVariant(theme.ButtonOutlined)
	place(secondary, 28, 148, 200)

	for _, w := range []interface{ Draw(canvas.Surface) }{heading, primary, secondary} {
		w.Draw(s)
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, s.Image()); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s (%dx%d) — no cgo, no ebiten", *out, W, H)
}

type widget interface {
	Measure(render.Constraints) render.Size
	SetBounds(render.Rect)
}

// place measures w within maxW and pins it at (x, y).
func place(w widget, x, y, maxW int) {
	sz := w.Measure(render.Constraints{MaxW: maxW, MaxH: 48})
	w.SetBounds(render.Rect{X: x, Y: y, W: sz.W, H: sz.H})
}
