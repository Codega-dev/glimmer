package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestNewTree_StartsAtOverflowDefault(t *testing.T) {
	for name, tt := range map[string]*Tree{
		"NewTree":  NewTree("t"),
		"NewTable": NewTable("t"),
		"NewList":  NewList("t"),
	} {
		if tt.OverflowY != OverflowDefault {
			t.Errorf("%s: OverflowY = %v, want OverflowDefault", name, tt.OverflowY)
		}
		if tt.OverflowX != OverflowDefault {
			t.Errorf("%s: OverflowX = %v, want OverflowDefault", name, tt.OverflowX)
		}
	}
}

func TestTree_DefaultOverflowY_ScrollsWhenHeightBounded(t *testing.T) {
	cases := map[string]func(*Tree){
		"stretch weight": func(tt *Tree) { tt.SetStretch(0, 1) },
		"fixed height":   func(tt *Tree) { tt.SetFixedSize(0, 200) },
		"max height":     func(tt *Tree) { tt.SetMaxSize(0, 200) },
	}
	for name, bound := range cases {
		t.Run(name, func(t *testing.T) {
			tt := bigTree(50)
			bound(tt)
			if got := tt.EffectiveOverflowY(); got != OverflowAuto {
				t.Fatalf("EffectiveOverflowY = %v, want OverflowAuto", got)
			}
			if !tt.ScrollsY() {
				t.Error("ScrollsY = false, want true")
			}
			if got := tt.Measure(render.Constraints{MaxW: 400, MaxH: 200}); got.H > 200 {
				t.Errorf("Measure.H = %d, want <= 200", got.H)
			}
			tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
			if !tt.CanScroll(render.Point{X: 100, Y: 100}, 0, 1) {
				t.Error("CanScroll down = false, want true")
			}
			ev := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3}
			tt.OnWheel(ev)
			if !ev.Handled {
				t.Error("wheel was not consumed")
			}
			if _, y := tt.ScrollOffset(); y <= 0 {
				t.Errorf("ScrollOffset y = %d, want > 0", y)
			}
		})
	}
}

func TestTree_DefaultOverflowY_ContentSizedStaysVisible(t *testing.T) {
	tt := bigTree(50)
	if got := tt.EffectiveOverflowY(); got != OverflowVisible {
		t.Fatalf("EffectiveOverflowY = %v, want OverflowVisible", got)
	}
	if tt.ScrollsY() {
		t.Error("ScrollsY = true, want false")
	}
	visible := bigTree(50)
	visible.OverflowY = OverflowVisible
	for _, c := range []render.Constraints{
		{MaxW: 400, MaxH: 0},
		{MaxW: 400, MaxH: 200},
	} {
		if got, want := tt.Measure(c), visible.Measure(c); got != want {
			t.Errorf("Measure(%v) = %v, want %v (explicit Visible)", c, got, want)
		}
	}
}

func TestTree_ExplicitOverflowYWins(t *testing.T) {
	for _, want := range []Overflow{OverflowVisible, OverflowHidden, OverflowAuto, OverflowScroll} {
		tt := bigTree(50)
		tt.SetStretch(0, 1)
		tt.OverflowY = want
		if got := tt.EffectiveOverflowY(); got != want {
			t.Errorf("OverflowY %v: EffectiveOverflowY = %v, want unchanged", want, got)
		}
	}
}

func TestDropdownList_KeepsItsOwnScroll(t *testing.T) {
	d := newDropdownList("dd")
	if d.list.ScrollsY() {
		t.Error("dropdown list ScrollsY = true, want false")
	}
	if d.list.ScrollsX() {
		t.Error("dropdown list ScrollsX = true, want false")
	}
	d.list.ScrollY = 40
	d.list.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	if d.list.ScrollY != 40 {
		t.Errorf("ScrollY = %d after Layout, want the dropdown's 40", d.list.ScrollY)
	}
}
