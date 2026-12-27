package shots

import (
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

// BlankByDesign lists the base pictures that draw nothing on purpose,
// relative to the widgets root. A flat base picture not in this list is a
// bug (the widget was created wrong), and Check reports it.
//
//   - display/spacer/default.assets/base.png: a Spacer draws no chrome —
//     it is layout whitespace.
//   - display/backdrop/invisible.assets/base.png: the Invisible Backdrop
//     paints fully transparent by design, even when open.
var BlankByDesign = []string{
	"display/spacer/default.assets/base.png",
	"display/backdrop/invisible.assets/base.png",
}

// IsBlankByDesign reports whether rel (relative to the widgets root) is
// one of the base pictures that draws nothing on purpose.
func IsBlankByDesign(rel string) bool {
	for _, p := range BlankByDesign {
		if p == rel {
			return true
		}
	}
	return false
}

// isFlat reports whether img is one flat colour.
func isFlat(img image.Image) bool {
	first := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c != first {
				return false
			}
		}
	}
	return true
}

// checkBlankBases reads every committed base.png under outDir and returns
// a "blank" Problem for each that is one flat colour and not in
// BlankByDesign. It only reads files, so Check can call it without
// rendering.
func checkBlankBases(outDir string) []Problem {
	var problems []Problem
	_ = filepath.WalkDir(outDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || d.Name() != "base.png" {
			return nil
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if !strings.Contains(rel, ".assets/") || IsBlankByDesign(rel) {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			return nil
		}
		if isFlat(img) {
			problems = append(problems, Problem{Path: rel, Kind: "blank", Detail: "base picture is one flat colour"})
		}
		return nil
	})
	return problems
}
