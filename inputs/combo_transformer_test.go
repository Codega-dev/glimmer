package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// transformerHost is a parent widget that maps screen coords to a
// node-local space by subtracting a fixed origin and dividing by a
// scale factor — same shape as a graph node frame with arbitrary zoom
// and RenderScale. scaleNum/scaleDen express s = zoom/renderScale as
// a ratio so the test can drive s = 0.5 (rs=2) without floating-point
// surprises.
type transformerHost struct {
	*core.BaseWidget
	origin             render.Point
	scaleNum, scaleDen int
}

func (h *transformerHost) TransformCursor(p render.ScreenPoint) render.Point {
	// p_local = (p_screen - origin) / s
	return render.Point{
		X: (p.X - h.origin.X) * h.scaleDen / h.scaleNum,
		Y: (p.Y - h.origin.Y) * h.scaleDen / h.scaleNum,
	}
}
func (h *transformerHost) LocalToScreen(p render.Point) render.ScreenPoint {
	// p_screen = p_local * s + origin
	return render.ScreenPoint{
		X: p.X*h.scaleNum/h.scaleDen + h.origin.X,
		Y: p.Y*h.scaleNum/h.scaleDen + h.origin.Y,
	}
}

// TestComboBox_PopupHitTestMatchesScreenDraw is the regression guard for
// the bugs where a combo opened inside a graph node either painted its
// popup at the node-local rect on screen (visually offset) or, after
// fixing that, used local-pixel row sizes in screen-space drawing —
// making the row visually below the cursor capture every click when the
// host's RenderScale > 1.
//
// With the popup-widget refactor, the popup lives in the dispatcher's
// popup layer (no transformer ancestors) and receives clicks in its
// own local space, which equals screen space. So we synthesize the
// click at the visual row center and feed it straight to the popup —
// no host-side TransformCursor in the path, which is the whole point.
func TestComboBox_PopupHitTestMatchesScreenDraw(t *testing.T) {
	// Probe both s=1 (no supersampling) and s=0.5 (the garnish UML page's
	// graph node setup — Zoom=1, RenderScale=2). The s=0.5 case is the
	// one the user-visible "click selects the row below the cursor"
	// reports were rooted in.
	for _, tc := range []struct {
		name               string
		scaleNum, scaleDen int
		// Local cell bounds must equal the on-screen size divided by s
		// (the inner widget tree is laid out at native*rs at rs>1).
		localBounds render.Rect
	}{
		{"s=1", 1, 1, render.Rect{X: 50, Y: 60, W: 100, H: 28}},
		{"s=0.5_rs2", 1, 2, render.Rect{X: 100, Y: 120, W: 200, H: 56}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := &transformerHost{
				BaseWidget: core.NewBaseWidget("host"),
				origin:     render.Point{X: 200, Y: 300},
				scaleNum:   tc.scaleNum,
				scaleDen:   tc.scaleDen,
			}
			cb := NewComboBox("cb", []string{"a", "b", "c", "d", "e"})
			cb.SetParent(host)
			cb.SetBounds(tc.localBounds)
			cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: tc.localBounds.X + 5, Y: tc.localBounds.Y + 5}})
			if !cb.Expanded() {
				t.Fatal("dropdown should be open")
			}

			// Click each visual row center (in screen space) and confirm it
			// commits that option. The dropdown List lives on the popup layer
			// with no transformer ancestor, so its hit-test is in screen
			// space — the click must not be re-transformed by the host.
			for row := 0; row < 3; row++ {
				cb.Open() // reopen after the previous row's single-select commit closed it
				l := cb.content.list
				screenY := l.bodyTop() + row*l.RowHeightPx() + l.RowHeightPx()/2
				l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: l.Bounds().X + 10, Y: screenY}})
				if cb.Selected != row {
					t.Errorf("visual click on row %d (screen Y=%d) → Selected %d; expected %d", row, screenY, cb.Selected, row)
				}
			}
		})
	}
}
