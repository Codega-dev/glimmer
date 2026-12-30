package fileexplorershots

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// blendOver composites fg source-over bg, the way canvas.FillRect layers the
// scrim over whatever the explorer painted beneath it.
func blendOver(bg, fg color.RGBA) color.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst.SetRGBA(0, 0, bg)
	draw.Draw(dst, dst.Bounds(), image.NewUniform(canvas.Premultiply(fg)), image.Point{}, draw.Over)
	return dst.RGBAAt(0, 0)
}

// scrimTone is the rename dialog's modal wash before compositing.
func scrimTone() color.RGBA {
	return render.WithOpacity(theme.Active().Tokens.Scrim, render.ScrimOpacity)
}

// renderFrameOnly lays the shot widget out at the harness inset rect and
// draws it without its overlay: it shows the explorer frame the shot keeps
// inside the canvas, while the scrim and menu states have dedicated tests.
func renderFrameOnly(s Shot, bg color.RGBA) *image.RGBA {
	surf := canvas.NewCPUSurface(s.W, s.H)
	surf.FillRect(image.Rect(0, 0, s.W, s.H), bg)
	w := s.Make()
	w.Layout(render.Rect{X: shotInset, Y: shotInset, W: s.W - 2*shotInset, H: s.H - 2*shotInset})
	w.Draw(surf)
	return surf.Image()
}

// TestFileExplorerShotsStayInTheCanvas requires the rename, context-menu and
// scrolled shots to keep the explorer frame inside the canvas, and the
// context-menu and scrolled shots — whose menu and rows render through the
// overlay — to keep those inside too.
func TestFileExplorerShotsStayInTheCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim

	for _, s := range All() {
		switch s.Name {
		case "fileexplorer-rename", "fileexplorer-context-menu", "fileexplorer-scrolled":
		default:
			continue
		}
		img := renderFrameOnly(s, bg)
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s: frame touches canvas edge(s) %q, want the explorer inside the canvas", s.Name, got)
		}
	}
	// The context menu and the scrolled rows paint through the overlay, so
	// they are checked on the full render: neither may touch the canvas edge.
	for _, s := range All() {
		switch s.Name {
		case "fileexplorer-context-menu", "fileexplorer-scrolled":
		default:
			continue
		}
		img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make})
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s: touches canvas edge(s) %q, want the subject fully inside", s.Name, got)
		}
	}
}

// openRenameAtFullBleed rebuilds the rename shot with the explorer filling
// the whole canvas, the way a live host sizes it: its screen then equals the
// canvas, so the modal scrim must cover every pixel.
func openRenameAtFullBleed(t *testing.T, w, h int) core.Widget {
	t.Helper()
	fe := files.NewFileExplorer("fe")
	fe.ReadDir = readDir(projectDirs)
	fe.IconFor = materialIconFor
	fe.OnRename = func(files.FileEntry, string) error { return nil }
	fe.SetRoot("/project")
	fe.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	selectByPath(fe, "/project/README.md")
	fe.OnKeyDown(&core.KeyEvent{Key: core.KeyF2})
	return fe
}

// TestRenameScrimCoversTheCanvas requires the rename dialog's scrim to span
// the canvas: the bottom-right pixel must read as the scrim wash, not the
// page fill left behind by the old 280-row layout.
func TestRenameScrimCoversTheCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	page := theme.Active().Tokens.SurfaceDim
	scrim := scrimTone()

	// The shot's own render: the scrim starts at the origin and reaches the
	// bottom of the widget area (past the old 280-row limit). Beneath the
	// scrim sits the explorer frame, so the want is the wash over the
	// frame-only pixel at the same point.
	var shot Shot
	for _, s := range All() {
		if s.Name == "fileexplorer-rename" {
			shot = s
		}
	}
	img := scenes.Render(scenes.Scene{Name: shot.Name, W: shot.W, H: shot.H, Make: shot.Make})
	frame := renderFrameOnly(shot, page)
	for _, p := range [][2]int{{2, 2}, {200, shot.H - 17}} {
		want := blendOver(frame.RGBAAt(p[0], p[1]), scrim)
		if got := img.RGBAAt(p[0], p[1]); got != want {
			t.Errorf("rename shot: pixel (%d,%d) = %v, want scrim-over-frame %v", p[0], p[1], got, want)
		}
	}

	// Full-bleed host: the scrim must cover the canvas corner itself.
	// Beneath the corner sits the full-bleed explorer frame, so the want is
	// the wash over the frame pixel read back before the overlay paints.
	surf := canvas.NewCPUSurface(shotW, shotH)
	surf.FillRect(image.Rect(0, 0, shotW, shotH), page)
	fe := openRenameAtFullBleed(t, shotW, shotH)
	fe.Draw(surf)
	want := blendOver(surf.Image().RGBAAt(shotW-3, shotH-3), scrim)
	if ov, ok := fe.(interface{ DrawOverlay(canvas.Surface) }); ok {
		ov.DrawOverlay(surf)
	}
	if got := surf.Image().RGBAAt(shotW-3, shotH-3); got != want {
		t.Errorf("full-bleed rename: pixel (%d,%d) = %v, want scrim-over-frame %v", shotW-3, shotH-3, got, want)
	}
}
