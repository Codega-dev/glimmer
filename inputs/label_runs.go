package inputs

import (
	"image"
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// LabelRun is one styled run of text inside a Label. A non-empty Runs slice
// replaces Text for drawing, measuring, selection and PaintedText.
type LabelRun struct {
	Text      string
	Strong    bool
	Italic    bool
	Underline bool
	Color     theme.ColorValue
	Link      string
}

// runsText concatenates the run texts.
func (l *Label) runsText() string {
	var b strings.Builder
	for _, r := range l.Runs {
		b.WriteString(r.Text)
	}
	return b.String()
}

func (l *Label) runRuneOffsets() []int {
	offs := make([]int, len(l.Runs)+1)
	for i, r := range l.Runs {
		offs[i+1] = offs[i] + len([]rune(r.Text))
	}
	return offs
}

func (l *Label) runAttr(i int) render.TextAttr {
	base := l.effectiveAttr()
	if base == nil {
		a := theme.UIText(theme.UITextStyleBody)
		base = &a
	}
	a := *base
	r := l.Runs[i]
	if r.Strong {
		a.Weight = 700
	}
	a.Italic = r.Italic
	a.Underline = r.Underline
	return a
}

func (l *Label) runColor(i int) color.RGBA {
	r := l.Runs[i]
	if r.Color.IsZero() {
		if r.Link != "" {
			return linkColor()
		}
		return l.ResolvedTextColor()
	}
	return r.Color.Resolve(theme.Active().Tokens)
}

// runLayoutMaxW reports the width the runs layout breaks lines at: availW
// when the label asks for wrapping (Wrap or TruncateWrap), otherwise 0 so
// the runs break only at '\n'. Truncation modes other than wrapping never
// narrow the layout.
func (l *Label) runLayoutMaxW(availW int) int {
	if !l.Wrap && l.Truncate != TruncateWrap {
		return 0
	}
	return availW
}

// runsLayout lays the runs out at availW, or unbounded (maxW 0, breaking
// only at '\n') when the label does not ask to wrap.
func (l *Label) runsLayout(availW int) []render.RunLine {
	l.syncLinkRuns()
	return render.LayoutStyledRuns(l.runsStyledRuns(), l.runLayoutMaxW(availW))
}

func (l *Label) runsStyledRuns() []render.StyledRun {
	out := make([]render.StyledRun, len(l.Runs))
	for i, r := range l.Runs {
		out[i] = render.StyledRun{
			Text:  r.Text,
			Attr:  l.runAttr(i),
			Color: l.runColor(i),
			Link:  r.Link,
		}
	}
	return out
}

func (l *Label) runLineX(lineW, innerW int, st *render.Style) int {
	if l.Align == TextAlignLeft || innerW <= 0 {
		return st.Padding.Left
	}
	switch l.Align {
	case TextAlignCenter:
		return st.Padding.Left + (innerW-lineW)/2
	case TextAlignRight:
		return l.Bounds().W - st.Padding.Right - lineW
	}
	return st.Padding.Left
}

func (l *Label) caretFromAbsPointRuns(absX, absY int) int {
	st := l.themedStyle()
	lineH, _ := l.wrapLineHeight()
	if lineH <= 0 {
		return 0
	}
	innerW := l.wrapInnerW(st)
	rls := l.runsLayout(innerW)
	if len(rls) == 0 {
		return 0
	}
	i := (absY - l.Bounds().Y - st.Padding.Top) / lineH
	if i < 0 {
		i = 0
	}
	if i >= len(rls) {
		i = len(rls) - 1
	}
	rl := rls[i]
	xLine := l.runLineX(rl.Width, innerW, st)
	relX := absX - l.Bounds().X - xLine
	if relX < 0 {
		relX = 0
	}
	offsets := l.runRuneOffsets()
	// find piece
	pieceIdx := -1
	for pi := range rl.Pieces {
		p := &rl.Pieces[pi]
		if relX < p.X+p.Width {
			pieceIdx = pi
			break
		}
	}
	if pieceIdx < 0 && len(rl.Pieces) > 0 {
		pieceIdx = len(rl.Pieces) - 1
	}
	if pieceIdx < 0 {
		return rl.Start
	}
	p := rl.Pieces[pieceIdx]
	part := string([]rune(l.Runs[p.Run].Text)[p.RuneStart:p.RuneEnd])
	attr := l.runAttr(p.Run)
	localX := relX - p.X
	if localX < 0 {
		localX = 0
	}
	col := render.RichTextColumnAt(part, localX, render.EnsureAttrDefaults(attr))
	g := offsets[p.Run] + p.RuneStart + col
	if g < rl.Start {
		g = rl.Start
	}
	if g > rl.End {
		g = rl.End
	}
	return g
}

func (l *Label) drawWrappedRuns(layer canvas.Surface, st *render.Style) {
	natural, _, _ := l.lineMetrics()
	lineH, lead := l.wrapLineHeight()
	innerW := l.wrapInnerW(st)
	rls := l.runsLayout(innerW)

	ascent := render.UITextBaseline
	if natural > render.UITextHeight {
		ascent = natural * render.UITextBaseline / render.UITextHeight
	}
	selA, selB := 0, 0
	if l.Selectable && !l.editing {
		selA, selB = l.selectionRange()
	}
	offsets := l.runRuneOffsets()
	for i, rl := range rls {
		xLine := l.runLineX(rl.Width, innerW, st)
		lineTop := st.Padding.Top + i*lineH
		if selA < selB {
			for _, p := range rl.Pieces {
				g0 := offsets[p.Run] + p.RuneStart
				g1 := g0 + (p.RuneEnd - p.RuneStart)
				lo := selA
				if lo < g0 {
					lo = g0
				}
				hi := selB
				if hi > g1 {
					hi = g1
				}
				if lo >= hi {
					continue
				}
				part := string([]rune(l.Runs[p.Run].Text)[p.RuneStart:p.RuneEnd])
				attr := l.runAttr(p.Run)
				ea := render.EnsureAttrDefaults(attr)
				localLo := lo - g0
				localHi := hi - g0
				runes := []rune(part)
				x0 := xLine + p.X + render.MeasureRichText(string(runes[:localLo]), ea)
				x1 := xLine + p.X + render.MeasureRichText(string(runes[:localHi]), ea)
				if x1 > x0 {
					layer.FillRect(image.Rect(x0, lineTop, x1, lineTop+lineH), selectionColor())
				}
			}
		}
		y := lineTop + lead + ascent
		for _, p := range rl.Pieces {
			part := string([]rune(l.Runs[p.Run].Text)[p.RuneStart:p.RuneEnd])
			attr := l.runAttr(p.Run)
			col := l.runColor(p.Run)
			render.DrawRichStyledText(layer, part, xLine+p.X, y, col, render.EnsureAttrDefaults(attr))
		}
		if l.linkHasFocus && dispatch.FocusVisible() && l.focusedLinkRun >= 0 && l.focusedLinkRun < len(l.Runs) &&
			runIsLinkRun(l.Runs[l.focusedLinkRun]) {
			outline := theme.Active().Tokens.Primary
			for _, p := range rl.Pieces {
				if p.Run != l.focusedLinkRun || p.Width <= 0 {
					continue
				}
				drawOutline(layer, render.Rect{
					X: xLine + p.X,
					Y: lineTop,
					W: p.Width,
					H: lineH,
				}, outline)
			}
		}
	}
}
