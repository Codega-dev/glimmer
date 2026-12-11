package canvas

import (
	"bytes"
	"sync"

	"github.com/go-text/typesetting/font"
)

// MissingUIGlyphs returns, in first-seen order and without duplicates, the
// runes of text that the bundled UI face (BundledFont(FamilySans, false)) has
// no glyph for (face.NominalGlyph(r) reports none), skipping '\n', '\r' and
// '\t'. The face is parsed once; if parsing fails it returns nil and records
// the failure in missingUIFaceErr for the test to observe.
//
// **invariant:** a rune is reported exactly when drawing text with UI
// typography would paint the missing-glyph box, because glimmer never falls
// back to another font within a run (singleFontmap).
func MissingUIGlyphs(text string) []rune {
	face, err := uiGlyphFace()
	if err != nil || face == nil {
		return nil
	}
	var out []rune
	seen := map[rune]bool{}
	for _, r := range text {
		if r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		if seen[r] {
			continue
		}
		if _, ok := face.NominalGlyph(r); ok {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

var (
	missingUIOnce    sync.Once
	missingUIFace    *font.Face
	missingUIFaceErr error
)

// uiGlyphFace parses the bundled UI face once and returns it, recording any
// parse failure in missingUIFaceErr.
func uiGlyphFace() (*font.Face, error) {
	missingUIOnce.Do(func() {
		_, ttf := BundledFont(FamilySans, false)
		f, err := font.ParseTTF(bytes.NewReader(ttf))
		if err != nil {
			missingUIFaceErr = err
			return
		}
		missingUIFace = f
	})
	if missingUIFaceErr != nil {
		return nil, missingUIFaceErr
	}
	return missingUIFace, nil
}
