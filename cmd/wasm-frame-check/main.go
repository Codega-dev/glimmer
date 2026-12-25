// Command wasm-frame-check judges a screenshot of the TinyGo wasm showcase:
// it fails when the picture is blank (every pixel one colour) or flat (only
// a handful of colours). It is the frame-level proof for the weekly tinygo
// CI job: a build alone is no proof, because the shader fault the owner's
// Ebiten fork fixes compiled well and then panicked on the first frame.
//
// Usage:
//
//	wasm-frame-check -png screenshot.png
//
// The exit status is 0 when the picture looks drawn and non-zero otherwise.
// A minimum distinct-colour count and a minimum fraction of non-background
// pixels can be tuned with -min-colors and -min-varied; the defaults are
// deliberately lenient so a sparse UI still passes while a blank or one-flat
// colour canvas fails.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	pngPath := flag.String("png", "", "screenshot PNG to judge (required)")
	minColors := flag.Int("min-colors", 8, "minimum number of distinct colours the picture must contain")
	minVaried := flag.Float64("min-varied", 0.01, "minimum fraction of pixels that must differ from the most common colour")
	flag.Parse()
	if *pngPath == "" {
		fmt.Fprintln(os.Stderr, "wasm-frame-check: -png is required")
		flag.Usage()
		os.Exit(2)
	}
	f, err := os.Open(*pngPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wasm-frame-check: open %s: %v\n", *pngPath, err)
		os.Exit(1)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wasm-frame-check: decode %s: %v\n", *pngPath, err)
		os.Exit(1)
	}
	if err := Judge(img, *minColors, *minVaried); err != nil {
		fmt.Fprintf(os.Stderr, "wasm-frame-check: %s: %v\n", *pngPath, err)
		os.Exit(1)
	}
	bounds := img.Bounds()
	fmt.Printf("wasm-frame-check: %s looks drawn (%dx%d)\n", *pngPath, bounds.Dx(), bounds.Dy())
}

// Judge reports whether img looks like a drawn frame: it must contain at
// least minColors distinct colours and at least minVaried of its pixels must
// differ from the single most common colour. A blank picture (one colour)
// and a one-flat-colour picture fail on both counts.
func Judge(img image.Image, minColors int, minVaried float64) error {
	bounds := img.Bounds()
	total := 0
	counts := make(map[color.Color]int)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			total++
			counts[color.NRGBAModel.Convert(img.At(x, y))]++
		}
	}
	if total == 0 {
		return fmt.Errorf("picture is empty")
	}
	if len(counts) < minColors {
		return fmt.Errorf("picture has only %d distinct colours (want at least %d); the canvas is blank or one flat colour", len(counts), minColors)
	}
	top := 0
	for _, n := range counts {
		if n > top {
			top = n
		}
	}
	varied := float64(total-top) / float64(total)
	if varied < minVaried {
		return fmt.Errorf("picture is flat: only %.4f of pixels differ from the most common colour (want at least %.4f)", varied, minVaried)
	}
	return nil
}
