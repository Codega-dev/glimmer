package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func clickLabel(l *inputs.Label, btn core.MouseButton, x, y int) {
	ev := func() *core.MouseEvent {
		return &core.MouseEvent{Button: btn, Pos: render.Point{X: x, Y: y}}
	}
	l.OnMouseDown(ev())
	l.OnMouseUp(ev())
}

func labeledRunsLayout(l *inputs.Label, runs []inputs.LabelRun, wrapW int) []render.RunLine {
	sr := paragraphReferenceRuns(runs)
	if l.Wrap || l.Truncate == inputs.TruncateWrap {
		return render.LayoutStyledRuns(sr, wrapW)
	}
	return render.LayoutStyledRuns(sr, 0)
}

func pieceForRun(rl render.RunLine, run int) (render.RunPiece, bool) {
	for _, p := range rl.Pieces {
		if p.Run == run && p.Width > 0 {
			return p, true
		}
	}
	return render.RunPiece{}, false
}

func TestLabelLinkRunClick(t *testing.T) {
	installRunsLightTheme(t)

	runs := []inputs.LabelRun{
		{Text: "link", Link: "one-page"},
		{Text: " plain"},
	}
	l := inputs.NewLabel("l", "")
	l.Runs = runs
	l.Wrap = false
	sz := l.Measure(render.Constraints{MaxW: 300})
	l.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})

	lineH, _ := labelLineMetrics(t)
	rls := labeledRunsLayout(l, runs, 300)
	if len(rls) != 1 {
		t.Fatalf("premise: link runs laid out as %d lines, want 1", len(rls))
	}
	linkPiece, ok := pieceForRun(rls[0], 0)
	if !ok {
		t.Fatal("premise: no piece for the link run")
	}
	plainPiece, ok := pieceForRun(rls[0], 1)
	if !ok {
		t.Fatal("premise: no piece for the plain run")
	}
	linkX, linkY := linkPiece.X+linkPiece.Width/2, lineH/2
	plainX, plainY := plainPiece.X+plainPiece.Width/2, lineH/2

	var got []core.LinkTarget
	l.SubscribeLinkActivated(func(tg core.LinkTarget) { got = append(got, tg) })

	clickLabel(l, core.MouseButtonLeft, linkX, linkY)
	if len(got) != 1 {
		t.Fatalf("left click on link run published %d targets, want 1", len(got))
	}
	want := core.ClassifyLink("one-page")
	if got[0] != want {
		t.Errorf("published target = %+v, want %+v", got[0], want)
	}

	for _, tc := range []struct {
		name string
		run  func()
	}{
		{"plain text", func() { clickLabel(l, core.MouseButtonLeft, plainX, plainY) }},
		{"right click", func() { clickLabel(l, core.MouseButtonRight, linkX, linkY) }},
		{"middle click", func() { clickLabel(l, core.MouseButtonMiddle, linkX, linkY) }},
		{"press link release plain", func() {
			l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: linkX, Y: linkY}})
			l.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: plainX, Y: plainY}})
		}},
	} {
		got = nil
		tc.run()
		if len(got) != 0 {
			t.Errorf("%s published %d targets, want 0", tc.name, len(got))
		}
	}
}

func TestLabelLinkRunDragSelectsWithoutActivating(t *testing.T) {
	installRunsLightTheme(t)

	runs := []inputs.LabelRun{
		{Text: "link", Link: "one-page"},
		{Text: " trailing text"},
	}
	l := inputs.NewLabel("l", "")
	l.Runs = runs
	sz := l.Measure(render.Constraints{MaxW: 300})
	l.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})

	lineH, _ := labelLineMetrics(t)
	rls := labeledRunsLayout(l, runs, 300)
	linkPiece, ok := pieceForRun(rls[0], 0)
	if !ok {
		t.Fatal("premise: no piece for the link run")
	}
	x0, y := linkPiece.X+1, lineH/2
	x1 := 295

	var got []core.LinkTarget
	l.SubscribeLinkActivated(func(tg core.LinkTarget) { got = append(got, tg) })

	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x0, Y: y}})
	l.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: x1, Y: y},
		Buttons: core.MouseButtonMask(1 << core.MouseButtonLeft),
	})
	l.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x1, Y: y}})

	if l.SelectedText() == "" {
		t.Fatal("drag from link run selected nothing, want a non-empty selection")
	}
	if len(got) != 0 {
		t.Errorf("drag selecting from link run published %d targets, want 0", len(got))
	}
}

func TestLabelLinkRunsTabOrder(t *testing.T) {
	installRunsLightTheme(t)

	runs := []inputs.LabelRun{
		{Text: "first", Link: "first-page"},
		{Text: " and "},
		{Text: "second", Link: "second-page"},
	}
	l := inputs.NewLabel("l", "")
	l.Runs = runs
	l.Update()
	if !l.Focusable || l.SkipTabStop {
		t.Fatalf("link-run label Focusable=%v SkipTabStop=%v, want true/false", l.Focusable, l.SkipTabStop)
	}

	var got []core.LinkTarget
	l.SubscribeLinkActivated(func(tg core.LinkTarget) { got = append(got, tg) })
	press := func(key core.Key, mods core.Modifiers) bool {
		ev := &core.KeyEvent{Key: key, Modifiers: mods}
		l.OnKeyDown(ev)
		return ev.Handled
	}
	expectTarget := func(step, want string) {
		t.Helper()
		got = nil
		if !press(core.KeyEnter, 0) {
			t.Fatalf("%s: Enter was not marked handled", step)
		}
		if len(got) != 1 {
			t.Fatalf("%s: Enter published %d targets, want 1", step, len(got))
		}
		if wantTgt := core.ClassifyLink(want); got[0] != wantTgt {
			t.Errorf("%s: Enter target = %+v, want %+v", step, got[0], wantTgt)
		}
	}

	l.OnFocus(&core.FocusEvent{Gained: true})
	expectTarget("focus lands on first", "first-page")

	if !press(core.KeyTab, 0) {
		t.Fatal("Tab first -> second was not marked handled")
	}
	expectTarget("Tab moves to second", "second-page")

	if press(core.KeyTab, 0) {
		t.Error("Tab on the last link run was marked handled, want unhandled")
	}
	if !press(core.KeyTab, core.ModShift) {
		t.Fatal("Shift+Tab second -> first was not marked handled")
	}
	expectTarget("Shift+Tab returns to first", "first-page")

	if press(core.KeyTab, core.ModShift) {
		t.Error("Shift+Tab on the first link run was marked handled, want unhandled")
	}
	got = nil
	sp := &core.KeyEvent{Key: core.KeySpace}
	l.OnKeyDown(sp)
	if !sp.Handled {
		t.Error("Space was not marked handled")
	}
	if len(got) != 1 || got[0] != core.ClassifyLink("first-page") {
		t.Errorf("Space targets = %+v, want first-page", got)
	}

	l.OnFocus(&core.FocusEvent{Gained: false})
	got = nil
	if press(core.KeyEnter, 0) {
		t.Error("Enter after focus loss was marked handled, want unhandled")
	}
	if len(got) != 0 {
		t.Errorf("Enter after focus loss published %d targets, want 0", len(got))
	}
}

func TestLabelLinkRunBrokenAcrossLines(t *testing.T) {
	installRunsLightTheme(t)

	runs := []inputs.LabelRun{{Text: "alpha beta gamma delta", Link: "one-page"}}
	l := inputs.NewLabel("l", "")
	l.Runs = runs
	l.Wrap = true
	lineH, padH := labelLineMetrics(t)

	wrapW, measuredH := 0, 0
	for cand := 240; cand > 0; cand-- {
		h := l.Measure(render.Constraints{MaxW: cand}).H
		if h == 2*lineH+padH {
			wrapW, measuredH = cand, h
			break
		}
	}
	if wrapW == 0 {
		t.Fatal("premise: could not find a width giving exactly two lines")
	}
	l.Layout(render.Rect{X: 0, Y: 0, W: wrapW, H: measuredH})

	rls := labeledRunsLayout(l, runs, wrapW)
	if len(rls) != 2 {
		t.Fatalf("premise: reference layout has %d lines, want 2", len(rls))
	}
	pieces := make([]render.RunPiece, 2)
	for i, rl := range rls {
		p, ok := pieceForRun(rl, 0)
		if !ok {
			t.Fatalf("premise: line %d has no piece of the link run", i)
		}
		pieces[i] = p
	}

	// Before focus there is no outline on either line.
	b := l.Bounds()
	draw := func() *image.RGBA {
		surf := canvas.NewCPUSurface(b.W, b.H)
		surf.FillRect(image.Rect(0, 0, b.W, b.H), theme.Active().Tokens.Surface)
		l.Draw(surf)
		return surf.Image()
	}
	before := draw()
	primary := theme.Active().Tokens.Primary
	for i, p := range pieces {
		px := before.RGBAAt(p.X+p.Width/2, i*lineH)
		if distRGBA(px, primary) <= 2 {
			t.Errorf("line %d: unfocused render already has Primary at the outline probe: %v", i, px)
		}
	}

	l.OnFocus(&core.FocusEvent{Gained: true})
	after := draw()
	for i, p := range pieces {
		top := i * lineH
		probeTop := after.RGBAAt(p.X+p.Width/2, top)
		if distRGBA(probeTop, primary) > 2 {
			t.Errorf("line %d: outline top pixel = %v, want Primary %v", i, probeTop, primary)
		}
		probeBottom := after.RGBAAt(p.X+p.Width/2, top+lineH-1)
		if distRGBA(probeBottom, primary) > 2 {
			t.Errorf("line %d: outline bottom pixel = %v, want Primary %v", i, probeBottom, primary)
		}
	}

	// One link run across two lines is one Tab stop.
	tab := &core.KeyEvent{Key: core.KeyTab}
	l.OnKeyDown(tab)
	if tab.Handled {
		t.Error("Tab on a single link run broken across lines was handled, want unhandled")
	}

	var got []core.LinkTarget
	l.SubscribeLinkActivated(func(tg core.LinkTarget) { got = append(got, tg) })
	for i, p := range pieces {
		got = nil
		clickLabel(l, core.MouseButtonLeft, p.X+p.Width/2, i*lineH+lineH/2)
		if len(got) != 1 {
			t.Fatalf("line %d click published %d targets, want 1", i, len(got))
		}
		if want := core.ClassifyLink("one-page"); got[0] != want {
			t.Errorf("line %d click target = %+v, want %+v", i, got[0], want)
		}
	}
}

func TestLabelWithoutLinkRunsKeepsFocusSettings(t *testing.T) {
	t.Run("label without runs", func(t *testing.T) {
		l := inputs.NewLabel("l", "hello")
		origF, origS := l.Focusable, l.SkipTabStop
		l.Update()
		if l.Focusable != origF || l.SkipTabStop != origS {
			t.Errorf("Focusable/SkipTabStop = %v/%v, want %v/%v", l.Focusable, l.SkipTabStop, origF, origS)
		}
		if !l.Focusable || !l.SkipTabStop {
			t.Errorf("NewLabel settings = %v/%v, premise wanted true/true", l.Focusable, l.SkipTabStop)
		}
	})

	t.Run("label with runs but no link run", func(t *testing.T) {
		l := inputs.NewLabel("l", "hello")
		origF, origS := l.Focusable, l.SkipTabStop
		l.Runs = []inputs.LabelRun{
			{Text: "plain"},
			{Text: "", Link: "empty-text-not-a-stop"},
			{Text: "empty link", Link: ""},
		}
		l.Update()
		if l.Focusable != origF || l.SkipTabStop != origS {
			t.Errorf("Focusable/SkipTabStop = %v/%v, want %v/%v", l.Focusable, l.SkipTabStop, origF, origS)
		}
	})

	t.Run("label link runs added then removed", func(t *testing.T) {
		l := inputs.NewLabel("l", "hello")
		origF, origS := l.Focusable, l.SkipTabStop
		l.Runs = []inputs.LabelRun{{Text: "link", Link: "target"}}
		l.Update()
		if !l.Focusable || l.SkipTabStop {
			t.Fatalf("with link run: Focusable/SkipTabStop = %v/%v, want true/false", l.Focusable, l.SkipTabStop)
		}
		l.Runs = []inputs.LabelRun{{Text: "plain"}}
		l.Update()
		if l.Focusable != origF || l.SkipTabStop != origS {
			t.Errorf("after link run removed: Focusable/SkipTabStop = %v/%v, want %v/%v",
				l.Focusable, l.SkipTabStop, origF, origS)
		}
	})

	t.Run("non-selectable label restores values", func(t *testing.T) {
		l := inputs.NewLabel("l", "hello")
		l.SetSelectable(false)
		origF, origS := l.Focusable, l.SkipTabStop
		l.Runs = []inputs.LabelRun{{Text: "link", Link: "target"}}
		l.Update()
		if !l.Focusable || l.SkipTabStop {
			t.Fatalf("with link run: Focusable/SkipTabStop = %v/%v, want true/false", l.Focusable, l.SkipTabStop)
		}
		l.Runs = nil
		l.Update()
		if l.Focusable != origF || l.SkipTabStop != origS {
			t.Errorf("after link run removed: Focusable/SkipTabStop = %v/%v, want %v/%v",
				l.Focusable, l.SkipTabStop, origF, origS)
		}
	})

	t.Run("link keeps settings whatever its runs", func(t *testing.T) {
		lk := inputs.NewLink("lk", "text")
		if !lk.Focusable || lk.SkipTabStop {
			t.Fatalf("NewLink settings = %v/%v, premise wanted true/false", lk.Focusable, lk.SkipTabStop)
		}
		lk.Runs = []inputs.LabelRun{{Text: "link", Link: "target"}}
		lk.Update()
		if !lk.Focusable || lk.SkipTabStop {
			t.Errorf("with link run: Focusable/SkipTabStop = %v/%v, want true/false", lk.Focusable, lk.SkipTabStop)
		}
		lk.Runs = []inputs.LabelRun{{Text: "plain"}}
		lk.Update()
		if !lk.Focusable || lk.SkipTabStop {
			t.Errorf("after runs without links: Focusable/SkipTabStop = %v/%v, want true/false", lk.Focusable, lk.SkipTabStop)
		}
		lk.Runs = nil
		lk.Update()
		if !lk.Focusable || lk.SkipTabStop {
			t.Errorf("after clearing Runs: Focusable/SkipTabStop = %v/%v, want true/false", lk.Focusable, lk.SkipTabStop)
		}
	})
}
