package gpu

import (
	"fmt"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestEbitenAdvanceMatchesCPU pins the line glimmer's layout relies on: the
// width the pure-Go CPU face measures is the width Ebiten's text/v2 draws, for
// plain text of every script the theme measures (Latin, a composed accent, CJK,
// an emoji), at every size, weight and slant. glimmer measures with the CPU
// face and paints with Ebiten's, so a disagreement is a layout bug that shows
// only on the GPU path. docs/kb/ebiten-upgrade.md records the result on each
// Ebiten version it compares.
func TestEbitenAdvanceMatchesCPU(t *testing.T) {
	lines := []string{
		"Hamburgefonstiv", "Café crème", "日本語のテキスト", "🎉", "ORB-142  High",
		"The quick brown fox jumps over the lazy dog 0123456789",
	}
	for _, fam := range []canvas.Family{canvas.FamilySans, canvas.FamilySerif, canvas.FamilyMono} {
		for _, size := range []float64{11, 12, 14, 14.5, 16, 33} {
			for _, weight := range []int{400, 600, 700} {
				for _, italic := range []bool{false, true} {
					g, c := NewEbitenFace(fam, size, weight, italic), canvas.CPUFace(fam, size, weight, italic)
					at := fmt.Sprintf("%s %v/%d italic=%v", fam.TypefaceName(), size, weight, italic)
					for _, s := range lines {
						if a, b := g.Advance(s), c.Advance(s); a != b {
							t.Errorf("%s %q: Ebiten text/v2 %d wide, CPU face %d", at, s, a, b)
						}
						if a, b := g.CaretOffsets(s), c.CaretOffsets(s); !slices.Equal(a, b) {
							t.Errorf("%s %q: Ebiten carets %v, CPU %v", at, s, a, b)
						}
					}
				}
			}
		}
	}
}
