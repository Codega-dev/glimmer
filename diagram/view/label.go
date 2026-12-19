package view

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// piece is one word of a label: a child Label, or a gap (label nil) the width
// of the space it stands for.
type piece struct {
	label  *inputs.Label
	w, h   int
	script scriptKind
	// x, y are the piece's position inside the label, set by arrange.
	x, y int
}

type scriptKind int

const (
	scriptNone scriptKind = iota
	scriptSuper
	scriptSub
)

// richLabel draws a diagram label: lines of runs with bold, italic,
// superscript, subscript and link runs, centred line by line. Each word is a
// child inputs.Label, so the text reports itself to page checks, follows the
// theme's text roles and needs no painting code of its own.
//
// Plain labels never wrap: a line is one row, however long, as Mermaid draws
// it. A markdown label wraps at wrapW, Mermaid's 200 px wrapping width taken
// at the theme's grid.
//
// **invariant:** every child is an inert, non-selectable Label, so a click or
// hover on the text reaches the node that owns it.
// **invariant:** the arrangement depends only on the text, the wrap width and
// the theme's text metrics; colour changes never move a word.
type richLabel struct {
	*core.BaseWidget
	lines [][]diagram.Run
	// wrapW is the width a markdown label wraps at; zero never wraps.
	wrapW int

	// rows is the arrangement for arrangedW: the pieces of each row, with
	// the row's width and the label's overall size.
	rows       [][]*piece
	rowW       []int
	arrangedW  int
	arranged   bool
	size       render.Size
	all        []*piece
	lastColour color.RGBA
	hasColour  bool
}

// wrapMult is Mermaid's wrappingWidth (200 px) as a Space multiple, so a
// retuned grid retunes the wrap with it.
const wrapMult = 50

// newRichLabel builds the label of t; bold and italic apply to every run,
// which is how a style's font-weight and font-style reach the text.
func newRichLabel(id string, t diagram.Text, bold, italic bool) *richLabel {
	wrapW := 0
	if t.Markdown {
		wrapW = theme.Active().Tokens.Space(wrapMult)
	}
	return newRichLines(id, t.Lines(), wrapW, bold, italic)
}

// newRichLines is newRichLabel for lines of runs already read, wrapped at wrapW
// (0 never wraps).
func newRichLines(id string, lines [][]diagram.Run, wrapW int, bold, italic bool) *richLabel {
	l := &richLabel{BaseWidget: core.NewBaseWidget(id), lines: lines, wrapW: wrapW}
	l.SetSelf(l)
	l.build(bold, italic)
	return l
}

// build creates a Label per word. Spaces become gaps so a wrapped line never
// starts or ends on blank space.
func (l *richLabel) build(bold, italic bool) {
	for li, line := range l.lines {
		for ri, run := range line {
			if run.Text == "" {
				continue
			}
			for wi, word := range splitWords(run.Text) {
				id := l.ID() + "." + itoa(li) + "." + itoa(ri) + "." + itoa(wi)
				if word == " " {
					l.all = append(l.all, &piece{})
					continue
				}
				l.all = append(l.all, l.newWord(id, word, run, bold, italic))
			}
		}
	}
}

// newWord builds the Label for one word of run.
func (l *richLabel) newWord(id, word string, run diagram.Run, bold, italic bool) *piece {
	lb := inputs.NewLabel(id, word)
	lb.SetSelectable(false)
	lb.Focusable = false
	lb.Inert = true
	role := theme.UITextStyleBody
	p := &piece{label: lb}
	switch {
	case run.Super:
		role, p.script = theme.UITextStyleLabel, scriptSuper
	case run.Sub:
		role, p.script = theme.UITextStyleLabel, scriptSub
	}
	attr := inputs.UITextAttr(role)
	if attr == nil {
		a := render.TextAttr{}
		attr = &a
	}
	if bold || run.Bold {
		attr.Bold = true
		attr.Weight = 700
	}
	if italic || run.Italic {
		attr.Italic = true
	}
	if run.Href != "" {
		attr.Underline = true
		lb.TextColor = theme.TokenColor(theme.ColorPrimary)
	}
	lb.TextAttr = attr
	l.AddChild(lb)
	return p
}

// splitWords breaks s into words and single-space separators, runs of blanks
// collapsing to one space as in HTML.
func splitWords(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	space := false
	for _, r := range s {
		if r == ' ' || r == '\t' {
			flush()
			if !space {
				out = append(out, " ")
			}
			space = true
			continue
		}
		space = false
		cur.WriteRune(r)
	}
	flush()
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// IsEmpty reports whether the label has no visible text.
func (l *richLabel) IsEmpty() bool {
	for _, p := range l.all {
		if p.label != nil {
			return false
		}
	}
	return true
}

// SetTextColor tints every non-link word; a link word keeps the link tone.
func (l *richLabel) SetTextColor(c color.RGBA) {
	if l.hasColour && l.lastColour == c {
		return
	}
	l.hasColour, l.lastColour = true, c
	for _, p := range l.all {
		if p.label != nil && p.label.TextAttr != nil && !p.label.TextAttr.Underline {
			p.label.TextColor = theme.LiteralColor(c)
		}
	}
	l.Repaint()
}

// measurePieces fills each piece's size from its Label and the space width.
func (l *richLabel) measurePieces() (bodyH, spaceW int) {
	bodyH, _ = theme.UITextMetrics(theme.UITextStyleBody)
	spaceW = render.MeasureUITextWidth(" ")
	for _, p := range l.all {
		if p.label == nil {
			p.w, p.h = spaceW, 0
			continue
		}
		sz := p.label.Measure(render.Constraints{})
		p.w, p.h = sz.W, sz.H
	}
	return bodyH, spaceW
}

// arrange lays the words into rows for a wrap width (zero: no wrap) and
// returns the label's natural size.
func (l *richLabel) arrange(wrapW int) render.Size {
	if l.arranged && l.arrangedW == wrapW {
		return l.size
	}
	bodyH, _ := l.measurePieces()
	raise, drop := bodyH/4, bodyH/4
	l.rows, l.rowW = nil, nil
	idx := 0
	for _, line := range l.lines {
		n := 0
		for _, run := range line {
			if run.Text != "" {
				n += len(splitWords(run.Text))
			}
		}
		pcs := l.all[idx : idx+n]
		idx += n
		for _, row := range wrapRow(pcs, wrapW) {
			w := 0
			for _, p := range row {
				w += p.w
			}
			l.rows = append(l.rows, row)
			l.rowW = append(l.rowW, w)
		}
		if n == 0 {
			l.rows = append(l.rows, nil) // an empty line still takes a row
			l.rowW = append(l.rowW, 0)
		}
	}
	width, y := 0, 0
	for i, row := range l.rows {
		top, bottom := 0, 0
		for _, p := range row {
			switch p.script {
			case scriptSuper:
				top = raise
			case scriptSub:
				bottom = drop
			}
		}
		x := 0
		for _, p := range row {
			p.x = x
			x += p.w
			switch p.script {
			case scriptSuper:
				p.y = y + top - raise
			case scriptSub:
				p.y = y + top + drop + bodyH - p.h
			default:
				p.y = y + top
			}
		}
		width = max(width, l.rowW[i])
		y += top + bodyH + bottom
	}
	l.size = render.Size{W: width, H: y}
	l.arranged, l.arrangedW = true, wrapW
	return l.size
}

// wrapRow splits one line's pieces into rows no wider than wrapW, breaking at
// gaps. A row never starts or ends with a gap. wrapW zero keeps one row.
func wrapRow(pcs []*piece, wrapW int) [][]*piece {
	if len(pcs) == 0 {
		return nil
	}
	var rows [][]*piece
	var cur []*piece
	w := 0
	var pending *piece // a gap waiting to see whether the next word fits
	for _, p := range pcs {
		if p.label == nil {
			if len(cur) > 0 {
				pending = p
			}
			continue
		}
		add := p.w
		if pending != nil {
			add += pending.w
		}
		if wrapW > 0 && len(cur) > 0 && w+add > wrapW {
			rows = append(rows, cur)
			cur, w, pending = nil, 0, nil
			add = p.w
		}
		if pending != nil {
			cur = append(cur, pending)
			w += pending.w
			pending = nil
		}
		cur = append(cur, p)
		w += p.w
	}
	if len(cur) > 0 {
		rows = append(rows, cur)
	}
	return rows
}

// Measure reports the label's natural size. A wrapping label is never
// asked wider than the room it is offered.
func (l *richLabel) Measure(c render.Constraints) render.Size {
	w := l.wrapW
	if w > 0 && c.MaxW > 0 && c.MaxW < w {
		w = c.MaxW
	}
	return l.arrange(w)
}

// Layout positions every word, centring each row in r.
func (l *richLabel) Layout(r render.Rect) {
	l.SetBounds(r)
	w := l.wrapW
	if w > 0 && r.W > 0 && r.W < w {
		w = r.W
	}
	sz := l.arrange(w)
	oy := r.Y + max(0, (r.H-sz.H)/2)
	for i, row := range l.rows {
		ox := r.X + max(0, (r.W-l.rowW[i])/2)
		for _, p := range row {
			if p.label == nil {
				continue
			}
			p.label.Layout(render.Rect{X: ox + p.x, Y: oy + p.y, W: p.w, H: p.h})
		}
	}
}

// Draw paints the words. Children may sit a pixel outside the label's box
// (a superscript's raise), so they are drawn unclipped.
func (l *richLabel) Draw(s canvas.Surface) {
	for _, ch := range l.Children() {
		ch.Draw(s)
	}
}
