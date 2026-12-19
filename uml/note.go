package uml

import (
	"fmt"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// noteFoldMult is the folded corner's size, as a Space multiple.
const noteFoldMult = 3

// noteWidget is a UML note: a box with a folded top-right corner around its
// text. It is a paint-and-compose widget: the box is painted here, and each
// line of text is a child Label, because a Label draws a single line.
//
// **invariant:** the text keeps clear of the folded corner: every line is
// padded on the right by at least the fold's size.
type noteWidget struct {
	*core.BaseWidget
}

// newNoteWidget builds the box for n.
func newNoteWidget(n Note) *noteWidget {
	w := &noteWidget{BaseWidget: core.NewBaseWidget("uml_note_" + n.NodeID)}
	w.SetSelf(w)
	w.SetLayout(layout.NewVerticalLayout(0))
	tk := theme.Active().Tokens
	lines := strings.Split(strings.ReplaceAll(n.Text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		l := inputs.NewLabel(fmt.Sprintf("uml_note_%s_line%d", n.NodeID, i), line)
		l.SetPaddingLeft(float64(tk.Space(2)))
		l.SetPaddingRight(float64(tk.Space(2 + noteFoldMult)))
		if i == 0 {
			l.SetPaddingTop(float64(tk.Space(1)))
		}
		if i == len(lines)-1 {
			l.SetPaddingBottom(float64(tk.Space(1)))
		}
		w.AddChild(l)
	}
	return w
}

// Draw paints the folded-corner box under the text.
func (w *noteWidget) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := w.Bounds()
	x, y := float32(b.X), float32(b.Y)
	bw, bh := float32(b.W), float32(b.H)
	c := float32(math.Min(float64(tk.Space(noteFoldMult)), math.Min(float64(b.W), float64(b.H))/2))

	body := &canvas.Path{}
	body.MoveTo(x, y)
	body.LineTo(x+bw-c, y)
	body.LineTo(x+bw, y+c)
	body.LineTo(x+bw, y+bh)
	body.LineTo(x, y+bh)
	body.Close()
	s.Fill(body, tk.SurfaceHigh)
	s.Stroke(body, float64(uiPx(1)), tk.Outline)

	fold := &canvas.Path{}
	fold.MoveTo(x+bw-c, y)
	fold.LineTo(x+bw-c, y+c)
	fold.LineTo(x+bw, y+c)
	s.Stroke(fold, float64(uiPx(1)), tk.Outline)

	w.BaseWidget.Draw(s)
}
