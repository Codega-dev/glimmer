package datetime

// The pick-one-of-N regression suite for the Segmented migration: the
// AnalogClock AM/PM toggle and every DigitalClock /
// MultiSectionDigitalClock column are vertical or horizontal Segmented
// ButtonGroups. These tests pin the group's Look, the silent SetActive
// re-sync, the no-clear re-click, and the centred reveal — the exact
// behaviours the ButtonFill painter got wrong.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/timefmt"
)

func useLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func segmentedGroupOf(t *testing.T, c core.Widget) *inputs.ButtonGroup {
	t.Helper()
	for _, ch := range c.Children() {
		if g, ok := ch.(*inputs.ButtonGroup); ok {
			return g
		}
	}
	t.Fatalf("%v holds no *inputs.ButtonGroup child", c.ID())
	return nil
}

func layoutAtMeasure(t *testing.T, c core.Widget) render.Size {
	t.Helper()
	sz := c.Measure(render.Constraints{})
	c.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	c.Draw(surf)
	return sz
}

func gestureDispatcher(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	return d, si
}

func clickAt(t *testing.T, root core.Widget, w, h, x, y int) []string {
	t.Helper()
	d, si := gestureDispatcher(t)
	return testutil.RunGesture(t, root, w, h, testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: x, Y: y},
		{Kind: testutil.GesturePress, X: x, Y: y, Button: core.MouseButtonLeft},
		{Kind: testutil.GestureRelease, X: x, Y: y, Button: core.MouseButtonLeft},
	}}, nil, d, si)
}

func TestAnalogClockAMPMIsSegmentedGroup(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens
	loc := timefmt.ActiveLocale()

	c := NewAnalogClock("ac")
	g := segmentedGroupOf(t, c)
	if g.Look != inputs.ButtonGroupSegmented {
		t.Errorf("ampm Look = %v; want Segmented", g.Look)
	}
	if g.Len() != 2 {
		t.Fatalf("ampm members = %d; want 2", g.Len())
	}
	if got := g.Button(0).Text; got != loc.AMText {
		t.Errorf("member 0 = %q; want locale AM %q", got, loc.AMText)
	}
	if got := g.Button(1).Text; got != loc.PMText {
		t.Errorf("member 1 = %q; want locale PM %q", got, loc.PMText)
	}

	sz := layoutAtMeasure(t, c)
	if want := tok.Space(8); g.Bounds().H != want {
		t.Errorf("ampm height = %d; want a Small Button (Space(8) = %d)", g.Bounds().H, want)
	}
	if want := tok.ClockFaceSize + tok.Space(1.5); g.Bounds().Y != want {
		t.Errorf("ampm Y = %d; want ClockFaceSize + Space(1.5) = %d", g.Bounds().Y, want)
	}
	wantH := tok.ClockFaceSize + 2*tok.Space(1.5) + tok.Space(8)
	if sz.H != wantH {
		t.Errorf("clock height = %d; want 256 + 6 + 32 + 6 = %d", sz.H, wantH)
	}

	c.AMPM = false
	sz = layoutAtMeasure(t, c)
	if sz.H != tok.ClockFaceSize {
		t.Errorf("AMPM=false height = %d; want ClockFaceSize = %d", sz.H, tok.ClockFaceSize)
	}
	if g.Base().IsVisible() {
		t.Error("AMPM=false: toggle group should be invisible")
	}
}

func TestAnalogClockAMPMClickTogglesMeridiem(t *testing.T) {
	useLightTheme(t)
	c := NewAnalogClock("ac")
	c.SetValue(time.Date(2026, 1, 1, 9, 15, 0, 0, time.UTC))
	sz := layoutAtMeasure(t, c)
	g := segmentedGroupOf(t, c)

	published := 0
	c.SubscribeChanged(func(time.Time) { published++ })

	pm := g.EntryBounds(1)
	if pm.IsEmpty() {
		t.Fatal("PM segment has no layout slot")
	}
	for _, p := range clickAt(t, c, sz.W, sz.H, pm.X+pm.W/2, pm.Y+pm.H/2) {
		t.Error(p)
	}
	if h, m, _ := c.Value().Clock(); h != 21 || m != 15 {
		t.Errorf("after PM click value = %v; want 21:15", c.Value())
	}
	if published != 1 {
		t.Errorf("PM click published %d times; want 1", published)
	}
	if g.Active() != 1 {
		t.Errorf("PM segment Active() = %d; want 1", g.Active())
	}

	// Clicking the face (the 3 o'clock tick) still moves the hand and does
	// not change the meridiem: 21:15 -> 15:15, still PM.
	tok := theme.Active().Tokens
	face := tok.ClockFaceSize
	tickR := float64(face/2) - 4 - 22
	fx := face/2 + int(tickR)
	fy := face / 2
	for _, p := range clickAt(t, c, sz.W, sz.H, fx, fy) {
		t.Error(p)
	}
	if h, m, _ := c.Value().Clock(); h != 15 || m != 15 {
		t.Errorf("after face click value = %v; want 15:15 (hand moved, meridiem kept)", c.Value())
	}
	if published != 2 {
		t.Errorf("face click published %d total; want 2", published)
	}
	if g.Active() != 1 {
		t.Errorf("after face click Active() = %d; want 1 (still PM)", g.Active())
	}
}

func TestAnalogClockAMPMFollowsValue(t *testing.T) {
	useLightTheme(t)
	c := NewAnalogClock("ac")
	layoutAtMeasure(t, c)
	g := segmentedGroupOf(t, c)

	published := 0
	c.SubscribeChanged(func(time.Time) { published++ })

	c.SetValue(time.Date(2026, 1, 1, 14, 0, 0, 0, time.UTC))
	if g.Active() != 1 {
		t.Errorf("SetValue(14:00) Active() = %d; want 1", g.Active())
	}
	if published != 0 {
		t.Errorf("SetValue published %d times; want 0 (silent SetActive)", published)
	}

	// Hours-view step wraps mod 12: 14:00 + 1h -> 03:00, crossing into AM.
	c.tryStep(1)
	if h, _, _ := c.Value().Clock(); h != 3 {
		t.Fatalf("tryStep(1) hour = %d; want 3", h)
	}
	if g.Active() != 0 {
		t.Errorf("after tryStep Active() = %d; want 0", g.Active())
	}
	if published != 1 {
		t.Errorf("tryStep published %d times; want 1", published)
	}

	c.SetValue(time.Time{})
	if g.Active() != -1 {
		t.Errorf("unset value Active() = %d; want -1", g.Active())
	}
	if published != 1 {
		t.Errorf("unsetting published %d times; want still 1", published)
	}
}

func TestDigitalColumnsAreSegmentedGroups(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens

	c := NewMultiSectionDigitalClock("ms")
	c.AMPM = true
	c.WithSeconds = true
	c.Rebuild()
	layoutAtMeasure(t, c)

	groups := map[string]*inputs.ButtonGroup{
		"hours": c.hours, "minutes": c.minutes, "seconds": c.seconds, "meridian": c.meridian,
	}
	for name, g := range groups {
		if g.Look != inputs.ButtonGroupSegmented {
			t.Errorf("%s Look = %v; want Segmented", name, g.Look)
		}
		if !g.Vertical {
			t.Errorf("%s should be vertical", name)
		}
	}
	if c.meridian.Len() != 2 {
		t.Errorf("meridian members = %d; want 2", c.meridian.Len())
	}
	for name, g := range groups {
		for i := 0; i < g.Len(); i++ {
			if h := g.EntryBounds(i).H; h != tok.Space(10) {
				t.Errorf("%s member %d height = %d; want a Medium Button (Space(10) = %d)",
					name, i, h, tok.Space(10))
			}
		}
	}
}

func TestDigitalColumnReclickKeepsSelection(t *testing.T) {
	useLightTheme(t)
	c := NewMultiSectionDigitalClock("ms")
	c.SetValue(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	sz := layoutAtMeasure(t, c)

	idx := c.hours.Active()
	if idx < 0 {
		t.Fatal("no hour selected after SetValue(09:00)")
	}
	before := c.Value()
	published := 0
	c.SubscribeChanged(func(time.Time) { published++ })

	seg := c.hours.EntryBounds(idx)
	if seg.IsEmpty() {
		t.Fatalf("hour %d has no layout slot", idx)
	}
	for _, p := range clickAt(t, c, sz.W, sz.H, seg.X+seg.W/2, seg.Y+seg.H/2) {
		t.Error(p)
	}
	if c.hours.Active() != idx {
		t.Errorf("re-click cleared the hour: Active() = %d; want %d", c.hours.Active(), idx)
	}
	if !c.Value().Equal(before) {
		t.Errorf("re-click changed the value to %v; want %v", c.Value(), before)
	}
	if published != 0 {
		t.Errorf("re-click published %d times; want 0 (the ButtonFill column used to clear its highlight)", published)
	}
}

func TestDigitalClockRevealCentresSelectedRow(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens

	c := NewDigitalClock("dc")
	c.SetValue(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
	sz := layoutAtMeasure(t, c)

	rowH := c.list.EntryBounds(0).H
	if rowH <= 0 {
		t.Fatalf("selected row has no height: %+v", c.list.EntryBounds(0))
	}
	sel := c.list.EntryBounds(c.list.Active())
	sb := c.scroller.Bounds()
	midRow, midView := sel.Y+sel.H/2, sb.Y+sb.H/2
	if d := midRow - midView; d < -rowH || d > rowH {
		t.Errorf("selected member centre %+v not within one row (%d) of the scroller centre %+v", sel, rowH, sb)
	}
	if _, oy := c.scroller.ScrollOffset(); oy <= 0 {
		t.Errorf("scroller offset = %d; want > 0 (opened scrolled to 09:30)", oy)
	}

	// First and last rows pin to the ends.
	c.SetValue(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	if _, oy := c.scroller.ScrollOffset(); oy != 0 {
		t.Errorf("first row offset = %d; want 0", oy)
	}
	c.SetValue(time.Date(2026, 1, 1, 23, 30, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	_, oy := c.scroller.ScrollOffset()
	if want := c.list.Bounds().H - c.scroller.Bounds().H; oy != want {
		t.Errorf("last row offset = %d; want %d (content height − viewport height)", oy, want)
	}
	_ = tok
}

func TestDigitalClockSetValueIsSilent(t *testing.T) {
	useLightTheme(t)
	dc := NewDigitalClock("dc")
	dcPublished := 0
	dc.SubscribeChanged(func(time.Time) { dcPublished++ })
	dc.SetValue(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
	if dcPublished != 0 {
		t.Errorf("DigitalClock SetValue published %d times; want 0", dcPublished)
	}

	ms := NewMultiSectionDigitalClock("ms")
	msPublished := 0
	ms.SubscribeChanged(func(time.Time) { msPublished++ })
	ms.SetValue(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
	if msPublished != 0 {
		t.Errorf("MultiSectionDigitalClock SetValue published %d times; want 0", msPublished)
	}
}

func TestClocksDrawNoButtonFillPainter(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if len(f) >= len("_test.go") && f[len(f)-len("_test.go"):] == "_test.go" {
			continue
		}
		src, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", f, err)
		}
		ast.Inspect(src, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			switch id.Name {
			case "SelectableIndicatorButtonFill", "amRect", "pmRect":
				t.Errorf("%s references %s (the retired painter / pill geometry)", f, id.Name)
			}
			return true
		})
		// No *inputs.SelectableList field may remain on the clock widgets
		// themselves (duration.go keeps its own — out of scope).
		for _, decl := range src.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || (ts.Name.Name != "DigitalClock" && ts.Name.Name != "MultiSectionDigitalClock") {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				for _, field := range st.Fields.List {
					star, ok := field.Type.(*ast.StarExpr)
					if !ok {
						continue
					}
					sel, ok := star.X.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					if sel.Sel.Name == "SelectableList" {
						t.Errorf("%s: %s holds a *SelectableList field", f, ts.Name.Name)
					}
				}
			}
		}
	}
}
