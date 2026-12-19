package view

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Sizes of an architecture diagram, as Space multiples. Mermaid's icon is 80 px
// beside a text of 16; the text here is 12, and the tile in the same proportion.
const (
	archTileMult    = 16
	archTileMinMult = 6  // the least a tile is, for a small iconSize
	archTileMaxMult = 80 // and the most
	archTitleGap    = 1
	archJunction    = 4 // the room of a junction, the pitch of two lines; its dot takes half
	archDash        = 1.5
)

const (
	// archGlyph is the part of a tile its icon takes.
	archGlyph = 0.625
	// archWrap is the width of a title in tiles, as in Mermaid.
	archWrap = 1.5
	// archStroke is the hairline round a tile, at UI scale 1.
	archStroke = 1.0
)

// archIcons are the pictures Mermaid draws itself, by the names of the bundled
// icons that show the same things.
var archIcons = map[string]string{
	"cloud":    "cloud",
	"database": "database",
	"disk":     "storage",
	"internet": "public",
	"server":   "dns",
	"unknown":  theme.IconHelp,
}

// archBlank is the built-in icon that is a tile with nothing on it.
const archBlank = "blank"

// archNode draws a service: a tile with its picture or its text, and its title
// under it.
//
// **invariant:** the tile is at the top, in the middle of the node's width, and an
// edge meets the tile at the sides and on top, and the node under the title;
// Measure, Draw, Outline and ports read the one size tile holds.
type archNode struct {
	*core.BaseWidget
	tile  render.Size
	icon  string // a bundled icon
	text  *richLabel
	title *richLabel
	// known is a service with a picture or a text of its own; dashed one with
	// neither.
	known, dashed bool
}

// newArchNode is the service n on a tile of the size given.
func newArchNode(id string, n *diagram.Node, tile render.Size, wrapW int) *archNode {
	w := &archNode{BaseWidget: core.NewBaseWidget(id), tile: tile}
	w.SetSelf(w)
	a := n.Arch
	if a == nil {
		a = &diagram.ArchData{}
	}
	say := func(s string) {
		pad := theme.Active().Tokens.Space(1)
		w.text = archFitted(id+".text", s, tile.W-2*pad, tile.H-2*pad)
		w.AddChild(w.text)
	}
	switch name := archIcons[a.Icon]; {
	case a.IconText != "":
		w.known = true
		say(diagram.Text{Raw: a.IconText}.Plain())
	case name != "":
		w.known, w.icon = true, name
	case a.Icon == archBlank:
		w.known = true
	case a.Icon != "":
		// A name of an icon pack: the pack is not here, its name is.
		say(a.Icon[strings.LastIndex(a.Icon, ":")+1:])
	default:
		w.dashed = true
	}
	if lines := (diagram.Text{Raw: n.Label.Raw, Markdown: n.Label.Markdown}).Lines(); n.Label.Raw != "" {
		w.title = newRichLines(id+".title", archBroken(lines, wrapW), wrapW, false, false)
		w.title.Inert = true
		w.AddChild(w.title)
	}
	return w
}

// archBroken cuts every word wider than w into parts that are not.
func archBroken(lines [][]diagram.Run, w int) [][]diagram.Run {
	out := make([][]diagram.Run, len(lines))
	for i, line := range lines {
		for _, run := range line {
			for _, word := range splitWords(run.Text) {
				for _, part := range archCut(word, w) {
					r := run
					r.Text = part
					out[i] = append(out[i], r)
				}
			}
		}
	}
	return out
}

// archCut cuts word into parts at most w wide: after a dash, an underscore or a
// dot when there is one, else where it has to.
func archCut(word string, w int) (parts []string) {
	rest := []rune(word)
	for len(rest) > 1 && render.MeasureUITextWidth(string(rest)) > w {
		n := 1
		for n < len(rest) && render.MeasureUITextWidth(string(rest[:n+1])) <= w {
			n++
		}
		for k := n; k > 1; k-- {
			if strings.ContainsRune("-_./:", rest[k-1]) {
				n = k
				break
			}
		}
		parts, rest = append(parts, string(rest[:n])), rest[n:]
	}
	return append(parts, string(rest))
}

// archFitted is a label of s in a box of w x h: wrapped, and with an ellipsis for
// what does not fit.
func archFitted(id, s string, w, h int) *richLabel {
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	most := max(h/max(lineH, 1), 1)
	var rows []string
	for _, line := range strings.Split(s, "\n") {
		row := ""
		for _, word := range strings.Fields(line) {
			for i, part := range archCut(word, w) {
				joined := row + part
				if i == 0 && row != "" {
					joined = row + " " + part
				}
				if row != "" && render.MeasureUITextWidth(joined) > w {
					rows, row = append(rows, row), part
				} else {
					row = joined
				}
			}
		}
		rows = append(rows, row)
	}
	if len(rows) > most {
		last := []rune(rows[most-1])
		for len(last) > 0 && render.MeasureUITextWidth(string(last)+"…") > w {
			last = last[:len(last)-1]
		}
		rows = append(rows[:most-1:most-1], strings.TrimSpace(string(last))+"…")
	}
	lines := make([][]diagram.Run, len(rows))
	for i, r := range rows {
		if r != "" {
			lines[i] = []diagram.Run{{Text: r}}
		}
	}
	l := newRichLines(id, lines, 0, false, false)
	l.Inert = true
	return l
}

// look is the colours of a tile: the theme's informational tone for a picture
// Mermaid knows or a text, as an element of a C4 diagram has, the quiet tone of
// the page for one it does not, nothing but the outline for a service with
// neither.
func (w *archNode) look(tk theme.Tokens) (fill, stroke, ink color.RGBA) {
	switch {
	case w.known:
		return tk.InfoContainer, tk.Info, tk.OnInfoContainer
	case w.dashed:
		return color.RGBA{}, tk.Outline, tk.OnSurfaceVariant
	}
	return tk.SurfaceHigh, tk.OutlineVariant, tk.OnSurfaceVariant
}

// Measure is the tile and the title under it.
func (w *archNode) Measure(c render.Constraints) render.Size {
	out := w.tile
	if w.title != nil {
		sz := w.title.Measure(render.Constraints{})
		out.W = max(out.W, sz.W+sz.W%2)
		out.H += theme.Active().Tokens.Space(archTitleGap) + sz.H
	}
	return w.ClampToHints(out, c)
}

// tileIn is the tile of a node at r.
func (w *archNode) tileIn(r render.Rect) render.Rect {
	return render.Rect{X: r.X + (r.W-w.tile.W)/2, Y: r.Y, W: w.tile.W, H: w.tile.H}
}

func (w *archNode) Layout(r render.Rect) {
	w.SetBounds(r)
	t := w.tileIn(r)
	if w.text != nil {
		sz := w.text.Measure(render.Constraints{})
		w.text.Layout(render.Rect{X: t.X + (t.W-sz.W)/2, Y: t.Y + (t.H-sz.H)/2, W: sz.W, H: sz.H})
	}
	if w.title != nil {
		sz := w.title.Measure(render.Constraints{})
		w.title.Layout(render.Rect{X: r.X + (r.W-sz.W)/2, Y: t.Bottom() + theme.Active().Tokens.Space(archTitleGap), W: sz.W, H: sz.H})
	}
}

// Outline is the tile and, under it, the title over the whole width of the node.
func (w *archNode) Outline(b render.Rect) [][2]float64 {
	t := w.tileIn(b)
	l, r, y := float64(t.X), float64(t.Right()), float64(t.Bottom())
	if w.title == nil {
		return [][2]float64{{l, float64(t.Y)}, {r, float64(t.Y)}, {r, y}, {l, y}}
	}
	return [][2]float64{{l, float64(t.Y)}, {r, float64(t.Y)}, {r, y}, {float64(b.Right()), y}, {float64(b.Right()), float64(b.Bottom())},
		{float64(b.X), float64(b.Bottom())}, {float64(b.X), y}, {l, y}}
}

// ports is where an edge may meet each side: along the tile, its corners left out,
// on the lower side under the title.
func (w *archNode) ports(wide, _ int, sep routeSep) (out [4][]routeSpan) {
	in := func(start, n int) []routeSpan {
		c := min(sep.corner, n/2)
		return []routeSpan{{start + c, start + n - c}}
	}
	out[sideLeft], out[sideRight] = in(0, w.tile.H), in(0, w.tile.H)
	out[sideTop] = in((wide-w.tile.W)/2, w.tile.W)
	out[sideBottom] = out[sideTop]
	return out
}

func (w *archNode) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	fill, stroke, ink := w.look(tk)
	t := w.tileIn(w.Bounds())
	hair := ui(archStroke)
	body := shift(roundedRect(float64(t.W)-hair, float64(t.H)-hair, float64(tk.Space(2))), hair/2)
	path := pathOf(body, float64(t.X), float64(t.Y), true)
	if fill.A > 0 {
		s.Fill(path, fill)
	}
	if w.dashed {
		d := float64(tk.Space(archDash))
		path = canvas.DashPath(path, []float64{d, d / 2}, 0)
	}
	s.Stroke(path, hair, stroke)
	if w.icon != "" {
		n := int(math.Round(float64(min(t.W, t.H)) * archGlyph))
		if img := theme.Active().ResolveIcon(w.icon, n); img != nil {
			at := render.Rect{X: t.X + (t.W-n)/2, Y: t.Y + (t.H-n)/2, W: n, H: n}
			s.DrawImageRectTinted(img, image.Rect(at.X, at.Y, at.Right(), at.Bottom()), ink)
		}
	}
	if w.text != nil {
		w.text.SetTextColor(ink)
		w.text.Draw(s)
	}
	if w.title != nil {
		w.title.SetTextColor(tk.OnSurface)
		w.title.Draw(s)
	}
}

// archPoint is a junction: a dot where lines meet, in their colour. A side that
// several lines use makes it a bar long enough for them to end beside each other.
//
// **invariant:** a side with one line has it on the middle, so two lines on
// opposite sides are one line through the dot.
type archPoint struct {
	*core.BaseWidget
	size render.Size
	dot  int
}

// newArchPoint is a junction whose lines need a stretch across long on its top or
// foot and one down long on its left or right.
func newArchPoint(id string, across, down int) *archPoint {
	u := theme.Active().Tokens.Space(archJunction)
	w := &archPoint{BaseWidget: core.NewBaseWidget(id), dot: u / 2, size: render.Size{W: u + across, H: u + down}}
	w.SetSelf(w)
	return w
}

// mid is the place for a line nearest the middle of each side: where the lines of
// the page run through the junction.
func (w *archPoint) mid(sep routeSep) [2]int {
	half := theme.Active().Tokens.Space(archJunction) / 2
	at := func(n int) int { return half + floorTo(n/2-half, sep.step) }
	return [2]int{at(w.size.W), at(w.size.H)}
}

func (w *archPoint) Measure(render.Constraints) render.Size { return w.size }
func (w *archPoint) Layout(r render.Rect)                   { w.SetBounds(r) }

// dotIn is what a junction at r draws.
func (w *archPoint) dotIn(r render.Rect) poly {
	in := float64(theme.Active().Tokens.Space(archJunction)-w.dot) / 2
	return shift(roundedRect(float64(r.W)-2*in, float64(r.H)-2*in, float64(w.dot)/2), in)
}

// Outline is the dot, so a line ends on it.
func (w *archPoint) Outline(b render.Rect) [][2]float64 {
	var out [][2]float64
	for _, v := range w.dotIn(b) {
		out = append(out, [2]float64{v[0] + float64(b.X), v[1] + float64(b.Y)})
	}
	return out
}

func (w *archPoint) ports(wide, high int, _ routeSep) (out [4][]routeSpan) {
	half := theme.Active().Tokens.Space(archJunction) / 2
	out[sideLeft] = []routeSpan{{half, high - half}}
	out[sideTop] = []routeSpan{{half, wide - half}}
	out[sideRight], out[sideBottom] = out[sideLeft], out[sideTop]
	return out
}

func (w *archPoint) Draw(s canvas.Surface) {
	b := w.Bounds()
	s.Fill(pathOf(w.dotIn(b), float64(b.X), float64(b.Y), true), theme.Active().Tokens.OnSurfaceVariant)
}

// archHeading is the title of a group, its icon before it. A group with nothing in
// it is drawn by its heading alone, which then draws the frame as well.
//
// **invariant:** a part the group does not have takes no room.
type archHeading struct {
	*core.BaseWidget
	icon  string
	title *richLabel
	// frame is the padding between the heading and the frame it draws, 0 for a
	// group the graph draws the frame of.
	frame int
}

func newArchHeading(id string, gr *diagram.Group, frame int) *archHeading {
	w := &archHeading{BaseWidget: core.NewBaseWidget(id), frame: frame}
	w.SetSelf(w)
	if gr.Arch != nil && gr.Arch.Icon != "" && gr.Arch.Icon != archBlank {
		if w.icon = archIcons[gr.Arch.Icon]; w.icon == "" {
			w.icon = theme.IconMissing
		}
	}
	if gr.Label.Raw != "" {
		wrapW := theme.Active().Tokens.Space(wrapMult)
		w.title = newRichLines(id+".title", archBroken(gr.Label.Lines(), wrapW), wrapW, true, false)
		w.title.Inert = true
		w.AddChild(w.title)
	}
	return w
}

// parts is the side of the icon, 0 without one, the gap after it and the size of
// the title.
func (w *archHeading) parts() (icon, gap int, title render.Size) {
	tk := theme.Active().Tokens
	if w.title != nil {
		title = w.title.Measure(render.Constraints{})
	}
	if w.icon != "" {
		if icon = tk.Space(theme.IconUnitMd); w.title != nil {
			gap = tk.Space(theme.GapUnitTight)
		}
	}
	return icon, gap, title
}

func (w *archHeading) Measure(render.Constraints) render.Size {
	icon, gap, title := w.parts()
	out := render.Size{W: icon + gap + title.W, H: max(icon, title.H)}
	if w.frame > 0 {
		least := theme.Active().Tokens.Space(archTileMult)
		out = render.Size{W: max(out.W+2*w.frame, least), H: max(out.H+2*w.frame, least)}
	}
	return render.Size{W: out.W + out.W%2, H: out.H + out.H%2}
}

func (w *archHeading) Layout(r render.Rect) {
	w.SetBounds(r)
	if w.title == nil {
		return
	}
	icon, gap, title := w.parts()
	in := grown(r, -w.frame)
	w.title.Layout(render.Rect{X: in.X + icon + gap, Y: in.Y + max(icon-title.H, 0)/2, W: title.W, H: title.H})
}

func (w *archHeading) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := w.Bounds()
	if w.frame > 0 {
		hair := ui(archStroke)
		p := pathOf(shift(roundedRect(float64(b.W)-hair, float64(b.H)-hair, ui(theme.RadiusMd)), hair/2), float64(b.X), float64(b.Y), true)
		s.Fill(p, render.WithAlpha(tk.Surface, 0xc0))
		d := float64(tk.Space(archDash))
		s.Stroke(canvas.DashPath(p, []float64{d, d / 2}, 0), hair, tk.Outline)
	}
	in := grown(b, -w.frame)
	if icon, _, title := w.parts(); icon > 0 {
		if img := theme.Active().ResolveIcon(w.icon, icon); img != nil {
			at := render.Rect{X: in.X, Y: in.Y + max(title.H-icon, 0)/2, W: icon, H: icon}
			s.DrawImageRectTinted(img, image.Rect(at.X, at.Y, at.Right(), at.Bottom()), tk.OnSurfaceVariant)
		}
	}
	if w.title != nil {
		w.title.SetTextColor(tk.OnSurface)
		w.title.Draw(s)
	}
}
