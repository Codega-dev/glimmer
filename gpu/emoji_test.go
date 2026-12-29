package gpu

import (
	"image"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

type blankEmojis struct{}

func (blankEmojis) HasEmoji(string) bool { return true }
func (blankEmojis) EmojiPicture(string) image.Image {
	return image.NewRGBA(image.Rect(0, 0, 8, 8))
}

// TestEmojiMeasuresAsOnTheCPU: a line with emoji is as wide, and has its carets
// in the same places, on both backends, and a line laid out before the source
// was set is laid out again.
func TestEmojiMeasuresAsOnTheCPU(t *testing.T) {
	canvas.SetEmojiSource(nil)
	t.Cleanup(func() { canvas.SetEmojiSource(nil) })
	const mixed = "Δ 😀 κ"
	f := NewEbitenFace(canvas.FamilySans, 20, 400, false)
	before := f.Advance(mixed)
	canvas.SetEmojiSource(blankEmojis{})
	if f.Advance(mixed) == before {
		t.Error("the line keeps the layout it had without emoji")
	}
	for _, fam := range []canvas.Family{canvas.FamilySans, canvas.FamilySerif, canvas.FamilyMono} {
		for _, size := range []float64{11, 14.5, 33} {
			for _, italic := range []bool{false, true} {
				g, c := NewEbitenFace(fam, size, 600, italic), canvas.CPUFace(fam, size, 600, italic)
				for _, s := range []string{"😀", "a 👨\u200d👩\u200d👧 b", mixed, "🇳🇴🇳🇴", "1\ufe0f\u20e3 one ⚠\ufe0f", "👍🏿Δx"} {
					if a, b := g.Advance(s), c.Advance(s); a != b {
						t.Errorf("%s %v %+q: GPU %d wide, CPU %d", fam.TypefaceName(), size, s, a, b)
					}
					if a, b := g.CaretOffsets(s), c.CaretOffsets(s); !slices.Equal(a, b) {
						t.Errorf("%s %v %+q: GPU carets %v, CPU %v", fam.TypefaceName(), size, s, a, b)
					}
				}
			}
		}
	}
	line := f.(*ebitenFace).layout("a 😀")
	if line == nil || len(line.runs) != 2 || line.runs[1].emoji != canvas.EmojiBoxFor(20, 0) {
		t.Errorf("layout = %+v, want a run and an emoji", line)
	}
}
