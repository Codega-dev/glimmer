package main

import (
	"image"
	"image/color"
	"testing"
)

func solid(w, h int, c color.Color) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestJudgeBlankFails(t *testing.T) {
	if err := Judge(solid(32, 32, color.Black), 8, 0.01); err == nil {
		t.Fatal("a blank picture should fail")
	}
}

func TestJudgeFlatFails(t *testing.T) {
	// One flat colour with a single stray pixel: still essentially flat.
	img := solid(32, 32, color.NRGBA{16, 16, 16, 255})
	img.Set(0, 0, color.White)
	if err := Judge(img, 8, 0.01); err == nil {
		t.Fatal("a one-flat-colour picture should fail")
	}
}

func TestJudgeDrawnPasses(t *testing.T) {
	img := solid(32, 32, color.NRGBA{20, 24, 32, 255})
	// A band of several colours across the top half, like a drawn UI.
	for y := 0; y < 16; y++ {
		for x := 0; x < 32; x++ {
			img.Set(x, y, color.NRGBA{uint8(x * 8), uint8(y * 16), 128, 255})
		}
	}
	if err := Judge(img, 8, 0.01); err != nil {
		t.Fatalf("a drawn picture should pass: %v", err)
	}
}

func TestJudgeEmptyFails(t *testing.T) {
	if err := Judge(image.NewNRGBA(image.Rect(0, 0, 0, 0)), 8, 0.01); err == nil {
		t.Fatal("an empty picture should fail")
	}
}
