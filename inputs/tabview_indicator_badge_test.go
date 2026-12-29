package inputs

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// indicatorMagenta is a literal colour no other TabView paint uses, so a
// scan for exact matches finds only the active-tab indicator.
var indicatorMagenta = color.RGBA{R: 255, G: 0, B: 255, A: 255}

func scrollableTabView(t *testing.T) *TabView {
	t.Helper()
	tv := NewTabView("tv")
	labels := []string{
		"Overview", "Details", "Settings", "Permissions",
		"History", "Audit Log", "Integrations", "Webhooks",
	}
	for _, lbl := range labels {
		tv.AddTab(lbl, core.NewBaseWidget("c"+lbl))
	}
	tv.IndicatorColor = theme.LiteralColor(indicatorMagenta)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
	if tv.stripMaxScroll <= 0 {
		t.Fatalf("strip should overflow at 320px (maxScroll=%d)", tv.stripMaxScroll)
	}
	// Scroll the active (first) tab almost fully out: only a sliver of
	// it remains, left of the first chevron's slot.
	tv.scrollX = tv.HeaderButton(0).Bounds().W - 8
	tv.Layout(tv.Bounds())
	if got := tv.HeaderButton(0).Bounds().Right(); got > scrollArrowSlot() {
		t.Fatalf("first tab right edge = %d, want scrolled behind the chevron slot (%d)", got, scrollArrowSlot())
	}
	return tv
}

// TestTabViewIndicatorStaysInsideStripWhenActiveTabScrolledOut pins that
// the active-tab indicator never paints outside the strip's visible tab
// area — the span the tab buttons scroll in, excluding the scroll buttons
// and the add slot. An active tab partly scrolled out shows only the
// matching part of its indicator; one fully scrolled out shows none.
func TestTabViewIndicatorStaysInsideStripWhenActiveTabScrolledOut(t *testing.T) {
	for _, emphasis := range []TabEmphasis{TabSecondary, TabPrimary} {
		t.Run(fmt.Sprintf("%v", emphasis), func(t *testing.T) {
			tv := scrollableTabView(t)
			tv.Emphasis = emphasis
			s := canvas.NewCPUSurface(320, 200)
			tv.Draw(s)
			b := tv.Bounds()
			left, right := b.X, b.Right()
			if tv.scrollArrowFirstActive() {
				left += scrollArrowSlot()
			}
			if tv.scrollArrowSecondActive() {
				right -= scrollArrowSlot()
			}
			if tv.stripEndReserve() > 0 {
				right -= tv.stripEndReserve()
			}
			img := s.Image()
			for y := 0; y < 200; y++ {
				for x := 0; x < 320; x++ {
					if img.RGBAAt(x, y) != indicatorMagenta {
						continue
					}
					if x < left || x >= right {
						t.Fatalf("indicator pixel at (%d,%d) outside visible strip [%d,%d)", x, y, left, right)
					}
				}
			}
		})
	}

	t.Run("vertical", func(t *testing.T) {
		tv := NewTabView("tv")
		tv.Vertical = true
		for i := 0; i < 12; i++ {
			tv.AddTab("Step", core.NewBaseWidget("c"))
		}
		tv.IndicatorColor = theme.LiteralColor(indicatorMagenta)
		tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 250})
		if tv.stripMaxScrollY <= 0 {
			t.Fatalf("rail should overflow (maxScrollY=%d)", tv.stripMaxScrollY)
		}
		tv.scrollY = tv.HeaderButton(0).Bounds().H - 8
		tv.Layout(tv.Bounds())
		s := canvas.NewCPUSurface(400, 250)
		tv.Draw(s)
		// Mirror the clip drawVertical applies to the rail.
		top, bottom, _ := tv.scrollArrowSlots()
		clipTop, clipBottom := tv.railViewport()
		if tv.scrollArrowFirstActive() {
			clipTop = top.Y + top.H
		}
		if tv.scrollArrowSecondActive() {
			clipBottom = bottom.Y
		}
		img := s.Image()
		for y := 0; y < 250; y++ {
			for x := 0; x < 400; x++ {
				if img.RGBAAt(x, y) != indicatorMagenta {
					continue
				}
				if y < clipTop || y >= clipBottom {
					t.Fatalf("vertical indicator pixel at (%d,%d) outside visible rail [%d,%d)", x, y, clipTop, clipBottom)
				}
			}
		}
	})
}

// TestTabViewBadgeGapIsGapUnitTight pins the gap from the label text's
// right edge to the badge's left edge at Space(theme.GapUnitTight) for
// both count badges and dot badges.
func TestTabViewBadgeGapIsGapUnitTight(t *testing.T) {
	tok := theme.Active().Tokens
	for _, tc := range []struct {
		name string
		set  func(tv *TabView)
	}{
		{"count", func(tv *TabView) { tv.SetTabBadgeCount(0, 5) }},
		{"dot", func(tv *TabView) { tv.SetTabBadge(0, NewBadge("dot")) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tv := NewTabView("tv")
			tv.AddTab("Inbox", core.NewBaseWidget("a"))
			tv.AddTab("Sent", core.NewBaseWidget("b"))
			tc.set(tv)
			tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})
			tv.Draw(canvas.NewCPUSurface(1000, 200))
			btn := tv.HeaderButton(0)
			textEnd := btn.Bounds().Right() - tabLabelPadRight(btn)
			bb := tv.TabBadge(0).Bounds()
			if got, want := bb.X-textEnd, tok.Space(theme.GapUnitTight); got != want {
				t.Errorf("%s badge left gap = %d, want Space(GapUnitTight) = %d", tc.name, got, want)
			}
		})
	}
}

// TestTabViewBadgeGapFollowsSpacingBase pins the badge lead gap at
// SpacingBase 4 (4px) and 5 (5px): one GapUnitTight unit, not a half
// unit. This lives here, in the TabView test surface, so the pin does
// not depend on the off-grid spacing test's expectations.
func TestTabViewBadgeGapFollowsSpacingBase(t *testing.T) {
	for _, base := range []int{4, 5} {
		t.Run(fmt.Sprintf("base%d", base), func(t *testing.T) {
			spacingRolesTheme(t, base)
			tv := NewTabView("tv")
			tv.AddTab("Inbox", core.NewBaseWidget("a"))
			tv.AddTab("Sent", core.NewBaseWidget("b"))
			tv.SetTabBadgeCount(0, 5)
			tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})
			tv.Draw(canvas.NewCPUSurface(1000, 200))
			btn := tv.HeaderButton(0)
			textEnd := btn.Bounds().Right() - tabLabelPadRight(btn)
			bb := tv.TabBadge(0).Bounds()
			if got, want := bb.X-textEnd, base; got != want {
				t.Errorf("badge lead gap at SpacingBase %d = %d, want %d", base, got, want)
			}
		})
	}
}

// The bar under a tab that shows a count reaches to the end of the tab, where the next
// one begins, not to the end of the label only.
func TestTabViewIndicatorSpansTheBadge(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("Open", core.NewBaseWidget("a"))
	tv.AddTab("Closed", core.NewBaseWidget("b"))
	tv.IndicatorColor = theme.LiteralColor(indicatorMagenta)
	tv.SetTabBadgeCount(0, 128)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	s := canvas.NewCPUSurface(400, 200)
	tv.Draw(s)
	left, right := 400, 0
	for x := range 400 {
		for y := range tv.StripHeight + 4 {
			if s.Image().RGBAAt(x, y) == indicatorMagenta {
				left, right = min(left, x), max(right, x+1)
			}
		}
	}
	if from, to := tv.HeaderButton(0).Bounds().X, tv.HeaderButton(1).Bounds().X; left != from || right != to {
		t.Errorf("the bar is at [%d,%d), the tab at [%d,%d)", left, right, from, to)
	}
}

// The × of a tab that the end of the strip cuts off stays within the strip: it does not
// land on the "+" beside it.
func TestTabViewCloseStaysInsideStrip(t *testing.T) {
	tv := NewTabView("tv")
	tv.Closable, tv.ShowAddButton = true, true
	tv.SubscribeAddTab(func() {})
	tv.AddTab("A first conversation", core.NewBaseWidget("a"))
	tv.AddTab("A second conversation", core.NewBaseWidget("b"))
	tv.Select(1)
	tv.Layout(render.Rect{W: 1000, H: 200})
	closes := tv.closeButtons[1]
	closes.Fill = theme.LiteralColor(indicatorMagenta)
	// The strip, panned back to its start, ends before the ×, which falls in the slot
	// of the "+".
	tv.Layout(render.Rect{W: closes.Bounds().Right(), H: 200})
	tv.ScrollBy(-1000, 0)
	s := canvas.NewCPUSurface(tv.Bounds().W, 200)
	tv.Draw(s)
	if tv.stripMaxScroll <= 0 {
		t.Fatal("the strip should overflow")
	}
	for y := range tv.StripHeight {
		for x := tv.addButtonRect().X; x < tv.Bounds().W; x++ {
			if s.Image().RGBAAt(x, y) == indicatorMagenta {
				t.Fatalf("the × paints at %d,%d, on the +", x, y)
			}
		}
	}
}
