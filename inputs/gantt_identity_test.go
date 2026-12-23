package inputs

import (
	"crypto/sha256"
	"time"

	"encoding/hex"
	"github.com/ricochet2200/glimmer/clock"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ganttPixelHash digests a surface so a test can pin a whole-day chart's
// pixels without committing a PNG.
func ganttPixelHash(s *canvas.CPUSurface) string {
	sum := sha256.Sum256(s.Image().Pix)
	return hex.EncodeToString(sum[:])
}

// setGanttInklessTheme is the test theme with the text inks transparent: what
// is left is geometry (bands, rules, bars, lines), which a whole-day chart keeps
// exactly whatever options exist.
func setGanttInklessTheme(t *testing.T) {
	t.Helper()
	setGanttTestTheme(t)
	tk := theme.Active().Tokens
	tk.OnSurface, tk.OnSurfaceVariant, tk.OnPrimary = color.RGBA{}, color.RGBA{}, color.RGBA{}
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: tk})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestGanttWholeDayChartsKeepTheirGeometry pins what a chart with no time of
// day and none of the newer options paints, apart from its text, so the
// options can never change a chart that does not use them. The digests were
// taken from the code before the options existed.
func TestGanttWholeDayChartsKeepTheirGeometry(t *testing.T) {
	setGanttInklessTheme(t)
	scale := ganttTestScale()
	start, end := ganttDayAt(2024, 6, 3), ganttDayAt(2024, 6, 10)

	bars := canvas.NewCPUSurface(1200, 240)
	for i, kind := range []GanttBarKind{GanttBarTask, GanttBarMilestone, GanttBarSummary, GanttBarTask} {
		b := NewGanttBar("b", scale)
		b.Kind, b.Scheduled = kind, true
		b.Start, b.End = start, end
		b.Progress = 40
		b.Late = i == 0
		b.Blocked = i == 3
		b.Layout(render.Rect{X: 0, Y: i * 60, W: 1200, H: 40})
		b.Draw(bars)
	}
	if got, want := ganttPixelHash(bars), "1f1666ba51a006eb227a4556a3705e169e6dfe0d7819d39ca107860c00a3df6c"; got != want {
		t.Errorf("bars digest = %s, want %s", got, want)
	}

	tasks := ganttTestTasks()
	src := GanttFixture(tasks)
	tt := NewTree("hdr")
	tt.SetSource(src)
	tt.Layout(newGanttTestBounds())
	var rows []Row
	src.Page("", 0, 0, func(p Page, err error) { rows = p.Items })
	tt.SetupGantt(scale, rows, 2, 600)
	tt.Layout(newGanttTestBounds())
	full := canvas.NewCPUSurface(900, 400)
	tt.Draw(full)
	img := full.Image()
	// The header strip of the timeline column only: the grid beside it changed
	// when its cells began to show their text.
	hdr := canvas.NewCPUSurface(300, 40)
	for y := 0; y < 40; y++ {
		for x := 0; x < 300; x++ {
			hdr.Image().SetRGBA(x, y, img.RGBAAt(600+x, y))
		}
	}
	// The header text is drawn by go-text/typesetting, so the strip's pixels are
	// one exact digest per release (internal/typesetting). v0.3.0's is the one
	// recorded at the base commit.
	want := typesetting.Pick(map[string]string{
		"v0.3.0": "d5abd666176b5641d63beda9e34d947eacd9116c9c05777386bd2744956a4d69",
		"v0.3.5": "f1328fe7745e7f2543deb87b8c2e9f6d389be5b7696c17487e76761c39ad05a9",
	})
	if got := ganttPixelHash(hdr); got != want {
		t.Errorf("header strip digest = %s, want %s", got, want)
	}
}

// ganttSameUnderAnyClock runs draw under two clocks years apart and reports
// whether the two pictures agree: nothing that reads the clock can agree across
// them. (A clock that panics would take every goroutine other tests left behind
// with it.)
func ganttSameUnderAnyClock(draw func() string) bool {
	run := func(at time.Time) string {
		defer clock.Set(clock.Fixed(at))()
		return draw()
	}
	return run(time.Date(2019, 2, 3, 4, 5, 6, 0, time.UTC)) == run(time.Date(2037, 11, 12, 13, 14, 15, 0, time.UTC))
}
