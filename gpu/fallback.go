package gpu

import (
	"image"
	"image/color"
	"math"

	"github.com/go-text/typesetting/font"
	"github.com/hajimehoshi/ebiten/v2"
	text "github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/ricochet2200/glimmer/canvas"
)

// This file lays out and draws a line the face cannot draw alone: the runs
// canvas.SplitFallback gives to the fallback font go through a second ebiten
// face, and its emoji are pictures. The places are the ones the CPU and PDF backends compute.

// mixedLine is a line split between a face and the fallback font.
//
// **invariant:** a mixedLine is never changed after layout returns. Cached
// lines are shared between every Advance, caret computation and draw of the
// same string and face, so drawLine and faceCaretOffsets only read it: the
// runs, their cells and glyphs, the byteX map and the advance are all final.
type mixedLine struct {
	runs    []mixedRun
	byteX   map[int]float64 // the byte a cluster starts at → its pen position
	advance float64
}

// mixedRun is one run of a line in the face that draws it.
type mixedRun struct {
	text     string
	face     *text.GoTextFace
	fallback bool
	oblique  bool
	x        float64         // pen position of the run's start
	cells    []mixedCell     // set when clusters keep to the cells of a fixed-width face
	emoji    canvas.EmojiBox // where the picture goes when the run is an emoji
}

// mixedCell is one fallback cluster in its cell.
type mixedCell struct {
	glyphs  []text.Glyph
	origin  float64 // the cluster's pen in the run as ebiten laid it out
	x       float64 // where that pen goes in the line
	squeeze float64
}

// layout splits s between e and the fallback font, or returns nil when e draws
// all of it. The split is memoised per face (see linecache.go): a line that
// needs the fallback font is laid out once and shared, so every Advance, caret
// computation and frame of drawing it reuses the runs, cells and byteX map
// instead of rebuilding them.
//
// **Requires:** s is one line (canvas.SingleLine).
func (e *ebitenFace) layout(s string) *mixedLine {
	base, ok := e.f.Source.UnsafeInternal().(*font.Face)
	if !ok || base == nil {
		return nil
	}
	// The no-fallback path is left as it was: SplitFallback decides whether the
	// line needs the fallback font, and a line it draws alone returns before the
	// table is built or consulted, so the common path takes no lock and
	// allocates nothing.
	split := canvas.SplitFallback(base.Font, s)
	if split == nil {
		return nil
	}
	key := lineKey{face: e.f, weight: e.weight, italic: e.italic, oblique: e.oblique, text: s, emoji: canvas.EmojiGeneration()}
	if line, ok := lookupMixedLine(key); ok {
		return line
	}
	cut := canvas.FallbackCutFor(e.weight, e.italic)
	fb := cachedFace(faceKey{fallback: cut.File, sizePx: e.f.Size, weight: cut.Weight},
		func() *text.GoTextFaceSource { return cachedSource(cut.File, cut.Bytes()) })
	cell := canvas.CellOf(base.Font, func(s string) float64 { return text.Advance(s, e.f) })

	line := &mixedLine{byteX: map[int]float64{}}
	for _, r := range split {
		run := mixedRun{text: r.Text, face: e.f, oblique: e.oblique, x: line.advance}
		if r.Emoji {
			run.emoji = canvas.EmojiBoxFor(e.f.Size, cell)
			line.byteX[r.Start] = run.x
			line.advance += run.emoji.Advance
			line.runs = append(line.runs, run)
			continue
		}
		if r.Fallback {
			run.face, run.fallback, run.oblique = fb, true, cut.Oblique
		}
		if r.Fallback && cell > 0 {
			line.advance += run.fitCells(cell, r.Start, line.byteX)
		} else {
			for b, x := range glyphOrigins(r.Text, run.face) {
				line.byteX[r.Start+b] = run.x + x
			}
			line.advance += text.Advance(r.Text, run.face)
		}
		line.runs = append(line.runs, run)
	}
	storeMixedLine(key, line)
	return line
}

// fitCells gives every cluster of the run one cell and returns the run's
// advance. start is the run's place in the line, for byteX.
func (r *mixedRun) fitCells(cell float64, start int, byteX map[int]float64) float64 {
	glyphs := text.AppendGlyphs(nil, r.text, r.face, nil)
	end := text.Advance(r.text, r.face)
	pen := 0.0
	for i := 0; i < len(glyphs); {
		j := i + 1
		for j < len(glyphs) && glyphs[j].StartIndexInBytes == glyphs[i].StartIndexInBytes {
			j++
		}
		next := end
		if j < len(glyphs) {
			next = glyphs[j].OriginX
		}
		byteX[start+glyphs[i].StartIndexInBytes] = r.x + pen
		if adv := next - glyphs[i].OriginX; adv > 0 {
			squeeze, lead := canvas.FitCell(adv, cell)
			r.cells = append(r.cells, mixedCell{glyphs: glyphs[i:j], origin: glyphs[i].OriginX, x: r.x + pen + lead, squeeze: squeeze})
			pen += cell
		}
		i = j
	}
	return pen
}

// drawLine draws line with its baseline origin at dot. Each run starts on a
// whole pixel, as ebiten's glyph images need; the rounding does not add up,
// since every run is placed from the line's own pen.
//
// drawLine only reads line (see mixedLine's invariant): the layout it draws is
// shared and may come from the cache, so nothing here writes to its runs,
// cells, glyphs or byteX map.
func (s *EbitenSurface) drawLine(line *mixedLine, e *ebitenFace, dot image.Point, c color.Color) {
	// ebiten sets a line on the whole pixel above its face's ascent, while
	// DrawText places the rounded ascent. The fallback has another ascent, so
	// its runs are moved onto the baseline the face's own runs get.
	rowOf := func(f *text.GoTextFace) int { return int(math.Floor(faceAscent(f))) }
	baseline := dot.Y - faceAscentPx(e.f) + rowOf(e.f)
	scale := ebiten.ColorScale{}
	scale.ScaleWithColor(canvas.Premultiply(c))
	for _, r := range line.runs {
		if r.emoji.Side > 0 {
			s.drawEmoji(r, dot, c)
			continue
		}
		asc := rowOf(r.face)
		place := func(x int) ebiten.GeoM {
			if r.oblique {
				return obliqueGeoM(image.Pt(x, baseline), asc)
			}
			var m ebiten.GeoM
			m.Translate(float64(x), float64(baseline-asc))
			return m
		}
		if r.cells == nil {
			op := &text.DrawOptions{}
			op.GeoM = place(dot.X + int(math.Round(r.x)))
			op.ColorScale = scale
			if r.fallback && r.oblique {
				op.Filter = ebiten.FilterLinear // whole-pixel steps would show on the slant
			}
			text.Draw(s.dst, r.text, r.face, op)
			continue
		}
		for _, cell := range r.cells {
			for _, g := range cell.glyphs {
				if g.Image == nil {
					continue
				}
				op := &ebiten.DrawImageOptions{ColorScale: scale}
				if cell.squeeze != 1 || r.oblique {
					op.Filter = ebiten.FilterLinear
				}
				if cell.squeeze == 1 {
					op.GeoM.Translate(g.X, g.Y)
					op.GeoM.Concat(place(dot.X + int(math.Round(cell.x-cell.origin))))
				} else {
					op.GeoM.Scale(cell.squeeze, 1)
					op.GeoM.Translate(cell.squeeze*(g.X-cell.origin)+cell.x, g.Y)
					op.GeoM.Concat(place(dot.X))
				}
				s.dst.DrawImage(g.Image, op)
			}
		}
	}
}

// drawEmoji draws the picture of an emoji run in a line whose baseline origin is
// dot, upright and in its own colours, as opaque as c is.
func (s *EbitenSurface) drawEmoji(r mixedRun, dot image.Point, c color.Color) {
	pic := canvas.EmojiImage(r.text, r.emoji.Side)
	if pic == nil {
		return
	}
	_, _, _, a := c.RGBA()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(dot.X)+math.Round(r.x+r.emoji.Lead), float64(dot.Y-r.emoji.Rise))
	op.ColorScale.ScaleAlpha(float32(a>>8) / 255)
	s.dst.DrawImage(sourceTexture(pic), op)
}
