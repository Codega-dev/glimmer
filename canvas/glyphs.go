package canvas

import (
	"bytes"
	"sync"

	"github.com/go-text/typesetting/font"
)

// MissingUIGlyphs returns, in first-seen order and without duplicates, the
// runes of text that neither the bundled UI face (BundledFont(FamilySans,
// false)) nor the fallback font beside it has a glyph for, skipping '\n', '\r'
// and '\t'. Characters that draw nothing (a zero-width space, a variation
// selector), spaces of any width and emoji the EmojiSource has are never missing.
// The face is parsed once; if parsing fails it returns nil and records the
// failure in missingUIFaceErr for the test to observe.
//
// **invariant:** a rune is reported exactly when drawing text with UI
// typography would paint the missing-glyph box: the runs are SplitFallback's,
// the ones every backend draws.
func MissingUIGlyphs(text string) []rune {
	face, err := uiGlyphFace()
	if err != nil || face == nil {
		return nil
	}
	runs := SplitFallback(face.Font, text)
	if runs == nil {
		runs = []TextRun{{Text: text}}
	}
	var out []rune
	seen := map[rune]bool{}
	for _, run := range runs {
		if run.Emoji {
			continue
		}
		f := face.Font
		if run.Fallback {
			f = fallbackFont()
		}
		for _, r := range run.Text {
			if r == '\n' || r == '\r' || r == '\t' || seen[r] || !lacks(f, r) {
				continue
			}
			seen[r] = true
			out = append(out, r)
		}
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
