package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

func TestTabViewHiddenTabTakesNoSpaceInStrip(t *testing.T) {
	cases := []struct {
		name     string
		closable bool
		badge    bool
	}{
		{"Standard", false, false},
		{"ClosableHiddenTab", true, false},
		{"CountBadgeHiddenTab", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tv := NewTabView("tv_" + tc.name)
			tv.Closable = tc.closable
			for _, label := range []string{"A", "B", "C", "D"} {
				tv.AddTab(label, core.NewBaseWidget("page_"+label))
			}
			if tc.badge {
				tv.SetTabBadgeCount(1, 5)
			}
			r := render.Rect{W: 1200, H: 200}
			tv.Layout(r)
			var before [4]render.Rect
			for i := range before {
				before[i] = tv.HeaderButton(i).Bounds()
			}
			tv.SetTabHidden(1, true)
			tv.Layout(r)
			c := tv.HeaderButton(2).Bounds()
			d := tv.HeaderButton(3).Bounds()
			if c.X != before[1].X {
				t.Errorf("C left edge = %d, want B's former left edge %d", c.X, before[1].X)
			}
			if d.X != c.Right() {
				t.Errorf("D left edge = %d, want C right edge %d (no gap)", d.X, c.Right())
			}
			tv.SetTabHidden(1, false)
			tv.Layout(r)
			for i := range before {
				if got := tv.HeaderButton(i).Bounds(); got != before[i] {
					t.Errorf("tab %d after showing B: bounds %+v, want %+v", i, got, before[i])
				}
			}
		})
	}
}

func TestTabViewHiddenTabNotInNaturalWidth(t *testing.T) {
	labels := []string{
		"Alpha panel with a long label",
		"Beta panel with a long label",
		"Gamma panel with a long label",
		"Delta panel with a long label",
	}
	withHidden := NewTabView("with_hidden")
	for _, l := range labels {
		withHidden.AddTab(l, core.NewBaseWidget("page_"+l))
	}
	without := NewTabView("without_hidden")
	for _, l := range []string{labels[0], labels[2], labels[3]} {
		without.AddTab(l, core.NewBaseWidget("page_"+l))
	}
	withHidden.SetTabHidden(1, true)
	c := render.Constraints{MaxW: 4000, MaxH: 400}
	wWith := withHidden.Measure(c).W
	wWithout := without.Measure(c).W
	if wWith != wWithout {
		t.Errorf("Measure width with hidden tab = %d, want %d (same view without the tab)", wWith, wWithout)
	}

	full := NewTabView("fit_strip")
	for _, l := range labels {
		full.AddTab(l, core.NewBaseWidget("page_"+l))
	}
	fullNatural := full.stripNaturalWidth(0)
	full.SetTabHidden(1, true)
	visibleNatural := full.stripNaturalWidth(0)
	if visibleNatural >= fullNatural {
		t.Fatalf("hiding B did not shrink natural width: %d -> %d", fullNatural, visibleNatural)
	}
	r := render.Rect{W: visibleNatural, H: 200}
	full.Layout(r)
	if full.StripOverflows() {
		t.Errorf("StripOverflows() = true for a %d px strip that fits visible tabs", visibleNatural)
	}
	if full.ScrollsX() {
		t.Errorf("ScrollsX() = true for a %d px strip that fits visible tabs", visibleNatural)
	}
	full.SetTabHidden(1, false)
	full.Layout(r)
	if !full.StripOverflows() || !full.ScrollsX() {
		t.Errorf("showing the hidden tab should overflow the %d px strip (StripOverflows=%v ScrollsX=%v)",
			visibleNatural, full.StripOverflows(), full.ScrollsX())
	}
}

func TestTabViewFullWidthSkipsHiddenTab(t *testing.T) {
	tv := NewTabView("full")
	for _, l := range []string{"A", "B", "C", "D"} {
		tv.AddTab(l, core.NewBaseWidget("page_"+l))
	}
	tv.SetVariant(TabVariantFullWidth)
	tv.SetTabHidden(1, true)
	const stripW = 300
	tv.Layout(render.Rect{W: stripW, H: 200})
	sum := 0
	for _, i := range []int{0, 2, 3} {
		b := tv.HeaderButton(i).Bounds()
		if b.W != stripW/3 {
			t.Errorf("visible tab %d width = %d, want %d", i, b.W, stripW/3)
		}
		sum += b.W
	}
	if sum != stripW {
		t.Errorf("visible tabs sum to %d, want strip width %d", sum, stripW)
	}
}

func TestTabViewHiddenTabNotHit(t *testing.T) {
	tv := NewTabView("hit")
	for _, l := range []string{"AAAA", "BBBB", "CCCC", "DDDD"} {
		tv.AddTab(l, core.NewBaseWidget("page_"+l))
	}
	r := render.Rect{W: 800, H: 200}
	tv.Layout(r)
	oldB := tv.HeaderButton(1).Bounds()
	pt := render.Point{X: oldB.X + oldB.W/2, Y: oldB.Y + oldB.H/2}
	tv.SetTabHidden(1, true)
	tv.Layout(r)
	expected := -1
	for i := 0; i < tv.RailLen(); i++ {
		if i == 1 || tv.TabHidden(i) {
			continue
		}
		if btn := tv.HeaderButton(i); btn != nil && btn.Bounds().ContainsPoint(pt) {
			expected = i
			break
		}
	}
	if expected < 0 {
		t.Fatalf("no visible tab occupies hidden tab's former point %+v", pt)
	}
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.SimulateClick(tv, core.MouseButtonLeft, render.ScreenPoint(pt), core.Modifiers(0), time.Now())
	if tv.Active() == 1 {
		t.Fatal("press at hidden tab's former position selected hidden tab 1")
	}
	if tv.Active() != expected {
		t.Errorf("press at hidden tab's former position selected %d, want tab %d drawn there", tv.Active(), expected)
	}
}
