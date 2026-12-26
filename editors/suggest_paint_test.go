package editors_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func lum(c color.Color) int {
	r, g, b, _ := c.RGBA()
	return int((299*r + 587*g + 114*b) / 1000 >> 8)
}

// Suggestions show without colour: in grey, an insertion has a line under it
// and a deletion one through it, in both themes.
func TestSuggestions_ShowByShape(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	for _, th := range []*theme.Theme{themes.Light(), themes.Dark()} {
		theme.SetTheme(th)
		// rows counts the dark dots of each row of the painted line.
		rows := func(edit func(e *editors.Editor, leaf string)) []int {
			e := editors.NewEditorFromSource("e", "iiiiiiii", editors.MarkdownFlavor{})
			defer e.Close()
			e.SetVariant(theme.EditorPage)
			e.Suggesting = true
			edit(e, editors.LeavesInOrder(e.Doc)[0].NodeID())
			e.Layout(render.Rect{W: 300, H: 80})
			s := canvas.NewCPUSurface(300, 80)
			e.Draw(s)
			img := s.Image()
			ink, paper := lum(th.Tokens.OnSurface), lum(img.At(280, 60))
			out := make([]int, 80)
			for y := range out {
				for x := range 120 {
					if d := lum(img.At(x, y)); (d-paper)*(ink-paper) > (ink-paper)*(ink-paper)/2 {
						out[y]++
					}
				}
			}
			return out
		}
		longest := func(rows []int) int {
			best := 0
			for y := range rows {
				if rows[y] > rows[best] {
					best = y
				}
			}
			return best
		}
		plain := rows(func(*editors.Editor, string) {})
		ins := rows(func(e *editors.Editor, leaf string) {
			e.InsertText(editors.Position{NodeID: leaf, Offset: 4}, "iiiiiiii")
		})
		del := rows(func(e *editors.Editor, leaf string) {
			e.DeleteRange(editors.Range{Anchor: editors.Position{NodeID: leaf}, Focus: editors.Position{NodeID: leaf, Offset: 8}})
		})
		p, i, d := longest(plain), longest(ins), longest(del)
		if ins[i] <= plain[p]+4 || del[d] <= plain[p]+4 || i <= d {
			t.Errorf("text has at most %d dots in a row; the insertion %d at row %d, the deletion %d at row %d", plain[p], ins[i], i, del[d], d)
		}
	}
}
