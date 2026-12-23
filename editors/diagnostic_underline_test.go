package editors

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// setWarningMarker paints the theme's Warning tone with a magenta nothing
// else in a plain editor uses, so diagnostic pixels can be found by colour
// in a rendered frame. Restores the theme on cleanup.
func setWarningMarker(t *testing.T) color.RGBA {
	t.Helper()
	prev := theme.Active()
	th := *prev
	marker := color.RGBA{R: 255, G: 0, B: 255, A: 255}
	th.Tokens.Warning = marker
	th.Editor.DiagWarning = color.RGBA{} // fall back to the token
	theme.SetTheme(&th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	return marker
}

// countMarkerPixels counts pixels painted in the marker colour.
func countMarkerPixels(img *image.RGBA, w, h int, marker color.RGBA) (n, minX, maxX, minY int) {
	minX, maxX, minY = -1, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(x, y) != marker {
				continue
			}
			n++
			if minX < 0 || x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if minY < 0 || y < minY {
				minY = y
			}
		}
	}
	return n, minX, maxX, minY
}

func TestDiagnosticUnderline_BelowGlyphs(t *testing.T) {
	marker := setWarningMarker(t)
	// Markdown renders with the proportional UI face, where the historical
	// MeasureTextWidth / BasicTextHeight arithmetic disagrees with the
	// painted glyph positions.
	e := NewEditorFromSource("e", "warning under the glyphs", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	const a, b = 3, 10
	e.Diagnostics = []Diagnostic{{
		Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: a},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: b},
		},
		Severity: SeverityWarning,
	}}
	e.Repaint()

	surf := canvas.NewCPUSurface(400, 100)
	e.Draw(surf)
	img := surf.Image()
	n, minX, maxX, minY := countMarkerPixels(img, 400, 100, marker)
	if n == 0 {
		t.Fatal("no warning-colored underline pixels painted")
	}

	// Expected geometry from the same sources ParagraphNode.Paint and
	// paintSelection read: the block's RuneOffsets for x, the line's
	// glyph-band top plus scaled baseline for y.
	block := e.Doc.Children()[0]
	blo := e.layoutCache[block.NodeID()]
	if len(blo.Wraps) != 1 {
		t.Fatalf("expected one wrap line, got %d", len(blo.Wraps))
	}
	line := blo.Wraps[0]
	m := metricsFor(e.Flavor)
	scale := e.blockRenderScale(block)
	heights, unspaced := e.paragraphLineGeometry(block, scale, blo.Wraps)
	bulletW := e.blockBulletPrefixWidth(block, scale)
	offs := blo.RuneOffsets
	wantX0 := blo.Origin.X + bulletW + offs[a] - offs[line.RuneStart]
	wantX1 := blo.Origin.X + bulletW + offs[b] - offs[line.RuneStart]
	baseline := blo.Origin.Y + lineTextTop(heights, unspaced, 0) + m.baseline(scale)

	// The underline sits at or below the text baseline of its line...
	if minY < baseline {
		t.Errorf("underline top y=%d is above the line baseline y=%d", minY, baseline)
	}
	// ...and its ends match the painted positions of the range's first
	// and last characters within 1px.
	if dx := minX - wantX0; dx < -1 || dx > 1 {
		t.Errorf("underline left end x=%d, want %d (±1px)", minX, wantX0)
	}
	if dx := (maxX + 1) - wantX1; dx < -1 || dx > 1 {
		t.Errorf("underline right end x=%d, want %d (±1px)", maxX+1, wantX1)
	}
}

func TestDiagnosticUnderline_FollowsWraps(t *testing.T) {
	marker := setWarningMarker(t)
	// A proportional paragraph narrow enough to soft-wrap, with a range
	// reaching from the first line onto the second: one segment must be
	// painted under each line the range covers.
	e := NewEditorFromSource("e",
		"a range that spans two wrapped lines of proportional text",
		MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 200})
	leaf := LeavesInOrder(e.Doc)[0]
	block := e.Doc.Children()[0]
	blo := e.layoutCache[block.NodeID()]
	if len(blo.Wraps) < 2 {
		t.Fatalf("expected the paragraph to soft-wrap, got %d line(s)", len(blo.Wraps))
	}
	// Start on the first line, end a few runes into the second.
	a := 2
	b := blo.Wraps[1].RuneStart + 5
	if b > leaf.RuneCount() {
		t.Fatalf("second line starts past the leaf end (%d > %d)", blo.Wraps[1].RuneStart, leaf.RuneCount())
	}
	e.Diagnostics = []Diagnostic{{
		Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: a},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: b},
		},
		Severity: SeverityWarning,
	}}
	e.Repaint()

	surf := canvas.NewCPUSurface(240, 200)
	e.Draw(surf)
	img := surf.Image()

	m := metricsFor(e.Flavor)
	scale := e.blockRenderScale(block)
	heights, unspaced := e.paragraphLineGeometry(block, scale, blo.Wraps)

	// Each wrapped line the range covers must carry its own underline row
	// directly below that line's baseline, and no line outside the range
	// may carry one.
	for i, line := range blo.Wraps {
		wantY := blo.Origin.Y + lineTextTop(heights, unspaced, i) + m.baseline(scale) + 1
		inRange := false
		if a < line.RuneEnd && b > line.RuneStart {
			inRange = true
		}
		found := false
		for y := wantY - 1; y <= wantY+2 && y < 200; y++ {
			for x := 0; x < 240; x++ {
				if img.RGBAAt(x, y) == marker {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if inRange && !found {
			t.Errorf("no underline segment painted under wrap line %d (y=%d)", i, wantY)
		}
		if !inRange && found {
			t.Errorf("underline segment painted under wrap line %d outside the range", i)
		}
	}
	// The two covered lines sit on distinct rows: the mark follows the
	// wraps instead of collapsing onto the first line.
	y0 := blo.Origin.Y + lineTextTop(heights, unspaced, 0) + m.baseline(scale) + 1
	y1 := blo.Origin.Y + lineTextTop(heights, unspaced, 1) + m.baseline(scale) + 1
	if y1 <= y0 {
		t.Fatalf("wrap lines do not stack vertically (y0=%d y1=%d)", y0, y1)
	}
}

func TestDiagnostics_HiddenWhenReadOnly(t *testing.T) {
	marker := setWarningMarker(t)
	// A guttered flavor so the gutter marker dot is in play too: read-only
	// must hide the underline AND the dot.
	e := NewEditorFromSource("e", "read only lint marks", lineGutterFlavor())
	defer e.Close()
	e.SetEditable(false)
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	e.Diagnostics = []Diagnostic{{
		Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: 6},
		},
		Severity: SeverityWarning,
		Message:  "trailing whitespace",
	}}
	e.Repaint()

	surf := canvas.NewCPUSurface(400, 100)
	e.Draw(surf)
	if n, _, _, _ := countMarkerPixels(surf.Image(), 400, 100, marker); n != 0 {
		t.Errorf("read-only editor painted %d diagnostic pixels (underline or gutter marker), want 0", n)
	}

	// Parking the cursor over the diagnostic must not open a popup either.
	mid := e.pointForPosition(Position{NodeID: leaf.NodeID(), Offset: 3})
	e.noteHoverCursor(mid)
	for i := 0; i < hoverIdleThreshold+1; i++ {
		e.maybeFireHover()
	}
	if e.hoverState != nil {
		t.Error("read-only editor opened a diagnostic hover popup")
	}

	// After SetEditable(true) the underline is painted — and the popup
	// the read-only run refused now opens, proving the checks above were
	// not passing on a dead hover path.
	e.SetEditable(true)
	e.Repaint()
	surf2 := canvas.NewCPUSurface(400, 100)
	e.Draw(surf2)
	if n, _, _, _ := countMarkerPixels(surf2.Image(), 400, 100, marker); n == 0 {
		t.Error("editable editor painted no diagnostic underline")
	}
	for i := 0; i < hoverIdleThreshold+1; i++ {
		e.maybeFireHover()
	}
	if e.hoverState == nil {
		t.Error("editable editor opened no diagnostic hover popup")
	}
}
