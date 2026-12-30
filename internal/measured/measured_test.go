package measured_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/internal/measured"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// asker asks a memo the same question again and again and counts the times it had to
// measure.
type asker struct {
	memo   measured.Memo[core.SizeHints]
	hints  core.SizeHints
	mode   int
	times  int
	size   render.Size
	during func()
}

func (a *asker) ask(maxW, maxH int) measured.Answer {
	return a.memo.Measure(render.Constraints{MaxW: maxW, MaxH: maxH}, a.hints, a.mode, func() measured.Answer {
		a.times++
		if a.during != nil {
			a.during()
		}
		return measured.Answer{Size: a.size, Min: render.Size{W: a.times}}
	})
}

// Everything a size may depend on makes a memo forget, one change at a time, and
// moving a widget, or writing the value it already has, does not.
func TestMemo_ForgetsOnWhateverMayAlterASize(t *testing.T) {
	scale := render.UIScale()
	defer render.SetUIScale(scale)
	defer theme.SetTheme(theme.Active())

	w := core.NewBaseWidget("w")
	parent := core.NewBaseWidget("parent")
	parent.AddChild(w)
	w.SetBounds(render.Rect{W: 10, H: 10})
	a := &asker{size: render.Size{W: 5, H: 5}}
	for _, c := range []struct {
		name    string
		change  func()
		forgets bool
	}{
		{"nothing", func() {}, false},
		{"Repaint", w.Repaint, true},
		{"RepaintSelf", w.RepaintSelf, true},
		{"MarkFrameDirty", core.MarkFrameDirty, true},
		{"ForgetMeasures", core.ForgetMeasures, true},
		{"a move", func() { w.SetBounds(render.Rect{X: 3, Y: -40, W: 10, H: 10}) }, false},
		{"a resize", func() { w.SetBounds(render.Rect{X: 3, Y: -40, W: 10, H: 11}) }, true},
		{"SetVisible", func() { w.SetVisible(false) }, true},
		{"ProbeVisible", func() { w.ProbeVisible(true) }, true},
		{"ProbeVisible to the same", func() { w.ProbeVisible(true) }, false},
		{"SetMinSize", func() { w.SetMinSize(1, 2) }, true},
		{"SetMinSize to the same", func() { w.SetMinSize(1, 2) }, false},
		{"SetMaxSize", func() { w.SetMaxSize(8, 9) }, true},
		{"SetPreferredSize", func() { w.SetPreferredSize(3, 3) }, true},
		{"SetFixedSize", func() { w.SetFixedSize(4, 4) }, true},
		{"SetFixedSize to the same", func() { w.SetFixedSize(4, 4) }, false},
		{"SetStretch", func() { w.SetStretch(1, 0) }, true},
		{"SetGridSpan", func() { w.SetGridSpan(2) }, true},
		{"SetStackAlignH", func() { w.SetStackAlignH(core.StackAlignEnd) }, true},
		{"SetStackAlignV", func() { w.SetStackAlignV(core.StackAlignEnd) }, true},
		{"AddChild", func() { w.AddChild(core.NewBaseWidget("c")) }, true},
		{"SetTheme with the same theme", func() { theme.SetTheme(theme.Active()) }, true},
		{"the scale", func() { render.SetUIScale(scale * 2) }, true},
		{"its own hints", func() { a.hints.StretchH++ }, true},
		{"its own mode", func() { a.mode++ }, true},
	} {
		a.ask(100, 100)
		before := a.times
		c.change()
		a.ask(100, 100)
		if got := a.times > before; got != c.forgets {
			t.Errorf("%s: measured again = %v, want %v", c.name, got, c.forgets)
		}
	}

	a.ask(100, 100)
	before := a.times
	theme.With(&theme.Theme{}, scale, func() { a.ask(100, 100) })
	if a.times == before {
		t.Error("theme.With: the answer of the other theme was given")
	}
	before = a.times
	a.ask(100, 100)
	if a.times == before {
		t.Error("after theme.With: the answer of the borrowed theme was given")
	}
}

// An answer serves its own constraints, and a shorter limit the size still fits in.
func TestMemo_AnswersOnlyWhatItKnows(t *testing.T) {
	for _, c := range []struct {
		name         string
		first, again render.Constraints
		known        bool
	}{
		{"the same", render.Constraints{MaxW: 100, MaxH: 400}, render.Constraints{MaxW: 100, MaxH: 400}, true},
		{"the same, unlimited", render.Constraints{MaxW: 100}, render.Constraints{MaxW: 100}, true},
		{"shorter, and it fits", render.Constraints{MaxW: 100, MaxH: 400}, render.Constraints{MaxW: 100, MaxH: 30}, true},
		{"too short", render.Constraints{MaxW: 100, MaxH: 400}, render.Constraints{MaxW: 100, MaxH: 29}, false},
		{"taller", render.Constraints{MaxW: 100, MaxH: 200}, render.Constraints{MaxW: 100, MaxH: 300}, false},
		{"a limit after none", render.Constraints{MaxW: 100}, render.Constraints{MaxW: 100, MaxH: 400}, false},
		{"no limit after one", render.Constraints{MaxW: 100, MaxH: 400}, render.Constraints{MaxW: 100}, false},
		{"narrower", render.Constraints{MaxW: 100, MaxH: 400}, render.Constraints{MaxW: 99, MaxH: 400}, false},
		{"shorter, any width", render.Constraints{MaxH: 400}, render.Constraints{MaxH: 300}, false},
	} {
		a := &asker{size: render.Size{W: 50, H: 30}}
		first := a.ask(c.first.MaxW, c.first.MaxH)
		got := a.ask(c.again.MaxW, c.again.MaxH)
		if known := a.times == 1; known != c.known {
			t.Errorf("%s: known = %v, want %v", c.name, known, c.known)
		} else if known && got != first {
			t.Errorf("%s: %+v, want the first answer %+v", c.name, got, first)
		}
	}
}

// More constraints than it holds push out the oldest, and none is answered wrongly.
func TestMemo_HoldsTheLastFew(t *testing.T) {
	a := &asker{size: render.Size{W: 1, H: 1}}
	for w := 1; w <= measured.Held+1; w++ {
		a.ask(w, 0)
	}
	before := a.times
	for w := 2; w <= measured.Held+1; w++ {
		if got := a.ask(w, 0).Min.W; got != w {
			t.Errorf("width %d got the answer of width %d", w, got)
		}
	}
	if a.times != before {
		t.Errorf("%d of the last %d were forgotten", a.times-before, measured.Held)
	}
	a.ask(1, 0)
	if a.times != before+1 {
		t.Error("the oldest was still held")
	}
}

// A change made while measuring may have come too late for the answer, so the answer
// is not kept.
func TestMemo_KeepsNothingThatChangedOnTheWay(t *testing.T) {
	w := core.NewBaseWidget("w")
	a := &asker{size: render.Size{W: 1, H: 1}, during: w.Repaint}
	a.ask(10, 10)
	a.ask(10, 10)
	if a.times != 2 {
		t.Errorf("measured %d times, want 2", a.times)
	}
}
