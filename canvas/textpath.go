package canvas

import (
	"image"

	fot "github.com/go-text/typesetting/font/opentype"
)

// TextPath returns a run's glyph outlines as one path — the outline DrawText
// fills — with every contour closed, positioned by the same pen math
// drawString uses: pen advance and kerning from the shaper, SingleLine
// handling (a line break is drawn as one space), and the oblique shear about
// the baseline (advances untouched, so measure and path agree). dot is the
// baseline origin, exactly as Surface.DrawText takes it.
//
// Stroking the result (Surface.Stroke, round joins and caps) therefore hugs
// the drawn glyphs at any width: render.DrawTextHalo builds a text halo this
// way, drawn before its text to cut a crossing mark back around the glyphs.
//
// The face must be a CPU face: a *goTextFace directly, or a *DualFace, whose
// CPU half is used (metrics and outlines are backend-independent). Any other
// face yields nil — outlines are only readable where the glyphs are shaped —
// and an empty run likewise.
func TextPath(face Face, s string, dot image.Point) *Path {
	if df, ok := face.(*DualFace); ok {
		face = df.CPU
	}
	cf, ok := face.(*goTextFace)
	if !ok {
		return nil
	}
	s = SingleLine(s)
	if s == "" {
		return nil
	}
	p := &Path{}
	penX, penY := float64(dot.X), float64(dot.Y)
	// A contour is emitted MoveTo-first; the font's contours carry no close
	// segment, so the path closes each one itself (before the next MoveTo and
	// at the glyph's end) — a contour with nothing drawn stays open-and-empty.
	moved, drew := false, false
	flush := func() {
		if drew {
			p.Close()
		}
		moved, drew = false, false
	}
	cf.forEachGlyph(s, func(g glyphInstance) {
		if len(g.segs) > 0 {
			gx := penX + fixToF64(g.xOff)
			gy := penY - fixToF64(g.yOff)
			// Device point: translate by (gx, gy), then shear about the
			// baseline when the face is oblique — the same transform
			// drawString fills with, so a stroked halo sits on the slanted
			// ink, not the upright outline.
			pt := func(arg fot.SegmentPoint) (float32, float32) {
				x := gx + float64(arg.X)
				y := gy + float64(arg.Y)
				if g.face.oblique {
					x += ObliqueSkew * (float64(dot.Y) - y)
				}
				return float32(x), float32(y)
			}
			for _, sg := range g.segs {
				switch sg.Op {
				case fot.SegmentOpMoveTo:
					flush()
					x, y := pt(sg.Args[0])
					p.MoveTo(x, y)
					moved = true
				case fot.SegmentOpLineTo:
					if !moved {
						continue
					}
					x, y := pt(sg.Args[0])
					p.LineTo(x, y)
					drew = true
				case fot.SegmentOpQuadTo:
					if !moved {
						continue
					}
					cx, cy := pt(sg.Args[0])
					x, y := pt(sg.Args[1])
					p.QuadTo(cx, cy, x, y)
					drew = true
				case fot.SegmentOpCubeTo:
					if !moved {
						continue
					}
					c1x, c1y := pt(sg.Args[0])
					c2x, c2y := pt(sg.Args[1])
					x, y := pt(sg.Args[2])
					p.CubeTo(c1x, c1y, c2x, c2y, x, y)
					drew = true
				}
			}
			flush()
		}
		penX += fixToF64(g.xAdv)
		penY -= fixToF64(g.yAdv)
	})
	return p
}
