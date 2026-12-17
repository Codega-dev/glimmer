package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ricochet2200/glimmer/mainwindow"
)

// TestShowcaseGoesIdle drives the showcase headless for 120 frames with no
// input: after the first draw the frame must be skipped (an idle window does
// no work), so at most 3 frames are painted (first draw plus settling).
func TestShowcaseGoesIdle(t *testing.T) {
	mw := mainwindow.NewMainWindow(buildRoot(t.TempDir()))
	const w, h = 900, 700
	screen := ebiten.NewImage(w, h)
	for frame := 0; frame < 120; frame++ {
		mw.UpdateRoot()
		mw.LayoutIfChanged(w, h)
		mw.DrawRootIfChanged(screen)
	}
	if st := mw.TakeFrameStats(); st.Drawn > 3 {
		t.Errorf("idle showcase painted %d of 120 frames, want <= 3 (%+v)", st.Drawn, st)
	}
}
