package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// forSplitThemes runs fn under the Light and the Dark theme.
func forSplitThemes(t *testing.T, fn func(t *testing.T)) {
	for name, th := range map[string]*theme.Theme{"Light": themes.Light(), "Dark": themes.Dark()} {
		t.Run(name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(th)
			t.Cleanup(func() { theme.SetTheme(prev) })
			fn(t)
		})
	}
}

func splitPopupLayer(t *testing.T) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
}

func newSplit(variant string) *inputs.ButtonGroup {
	g := inputs.NewSplitButton("s", "Save", "Save and close", "Save as draft")
	g.SetSize(theme.ButtonSizeSmall)
	if variant != "" {
		_ = catalog.ApplyVariant(g, "ButtonGroup", variant)
		g.SetSize(theme.ButtonSizeSmall)
	}
	nat := g.Measure(render.Constraints{})
	g.Layout(render.Rect{X: 20, Y: 20, W: nat.W, H: nat.H})
	return g
}

func splitChevron(g *inputs.ButtonGroup) *inputs.Button {
	kids := g.Children()
	return kids[len(kids)-1].(*inputs.Button)
}

func TestSplitLookShape(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		g := newSplit("")
		label, chev := g.Button(0).Bounds(), splitChevron(g).Bounds()
		if chev.W != chev.H || chev.H != label.H {
			t.Errorf("chevron %dx%d, label height %d: want a square of the label's height", chev.W, chev.H, label.H)
		}
		if chev.X != label.Right() {
			t.Errorf("chevron at x=%d, want flush with the label's end %d", chev.X, label.Right())
		}
		plain := inputs.NewButton("p", "Save")
		plain.SetVariant(theme.ButtonFilled)
		plain.SetSize(theme.ButtonSizeSmall)
		ps, ls := plain.EffectiveStyle(), g.Button(0).EffectiveStyle()
		if ps == nil || ls == nil {
			t.Fatal("missing style")
		}
		if ls.Padding.Left != ps.Padding.Left {
			t.Errorf("label left padding %d, plain Small Filled %d", ls.Padding.Left, ps.Padding.Left)
		}
		if ls.Padding.Top != ls.Padding.Bottom {
			t.Errorf("label top %d != bottom %d padding", ls.Padding.Top, ls.Padding.Bottom)
		}
	})
}

func drawSplit(g *inputs.ButtonGroup, w, h int) *image.RGBA {
	surf := canvas.NewCPUSurface(w, h)
	surf.FillRect(image.Rect(0, 0, w, h), theme.Active().Tokens.Surface)
	g.Draw(surf)
	return surf.Image()
}

func TestSplitDivider(t *testing.T) {
	for _, variant := range []string{"Split", "SplitOutlined"} {
		t.Run(variant, func(t *testing.T) {
			forSplitThemes(t, func(t *testing.T) {
				g := newSplit(variant)
				img := drawSplit(g, 400, 100)
				label, chev := g.Button(0).Bounds(), splitChevron(g).Bounds()
				inset := theme.Active().Tokens.Space(2)
				rowTop, rowBot := label.Y+inset, label.Bottom()-inset-1
				for _, y := range []int{rowTop, rowBot} {
					ref := img.RGBAAt(label.X+6, y)
					var cols []int
					for x := label.X + 8; x < chev.Right()-8; x++ {
						if img.RGBAAt(x, y) != ref {
							cols = append(cols, x)
						}
					}
					if len(cols) != 1 || cols[0] != chev.X {
						t.Errorf("row %d: divider columns %v, want exactly [%d]", y, cols, chev.X)
					}
				}
				// Not painted above or below the inset.
				for _, y := range []int{rowTop - 1, rowBot + 1} {
					if img.RGBAAt(chev.X, y) != img.RGBAAt(label.X+6, y) {
						t.Errorf("divider paints outside its inset at y=%d", y)
					}
				}
			})
		})
	}
}

func TestSplitFilledAndOutlinedSameGeometry(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		a, b := newSplit("Split"), newSplit("SplitOutlined")
		if a.Button(0).Bounds() != b.Button(0).Bounds() || splitChevron(a).Bounds() != splitChevron(b).Bounds() {
			t.Errorf("segments differ: %v/%v vs %v/%v", a.Button(0).Bounds(), splitChevron(a).Bounds(),
				b.Button(0).Bounds(), splitChevron(b).Bounds())
		}
		if a.Bounds() != b.Bounds() {
			t.Errorf("group bounds differ: %v vs %v", a.Bounds(), b.Bounds())
		}
	})
}

func TestSplitMenuAnchoredUnderGroup(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		splitPopupLayer(t)
		g := newSplit("")
		splitChevron(g).TriggerClick()
		m := g.SplitMenuForTest()
		if m == nil || !m.IsOpen() {
			t.Fatal("chevron click should open the menu")
		}
		p, gb := m.PaperBounds(), g.Bounds()
		if p.X != gb.X {
			t.Errorf("paper x=%d, want the group's leading edge %d", p.X, gb.X)
		}
		if p.Y < gb.Bottom() {
			t.Errorf("paper top %d is not below the group's bottom %d", p.Y, gb.Bottom())
		}
	})
}

func TestSplitMenuRowsFromMembers(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		splitPopupLayer(t)
		g := inputs.NewSplitButton("s", "Save", "Save and close", "Save as draft")
		g.Button(1).SetStartIcon(theme.IconCheck)
		g.Button(2).SetStartIcon("draft")
		clicks := map[int]int{}
		for i := 0; i < 3; i++ {
			g.Button(i).SubscribeClicked(func() { clicks[i]++ })
		}
		var ev []inputs.ButtonActionEvent
		g.SubscribeActionPressed(func(e inputs.ButtonActionEvent) { ev = append(ev, e) })
		nat := g.Measure(render.Constraints{})
		g.Layout(render.Rect{X: 20, Y: 20, W: nat.W, H: nat.H})
		splitChevron(g).TriggerClick()
		m := g.SplitMenuForTest()
		if len(m.Items) != 2 {
			t.Fatalf("menu has %d rows, want 2", len(m.Items))
		}
		want := []struct{ label, icon string }{{"Save and close", theme.IconCheck}, {"Save as draft", "draft"}}
		for i, w := range want {
			if m.Items[i].Label != w.label || m.Items[i].IconName != w.icon {
				t.Errorf("row %d = %q/%q, want %q/%q", i, m.Items[i].Label, m.Items[i].IconName, w.label, w.icon)
			}
		}
		m.Items[1].OnClick()
		if clicks[2] != 1 || clicks[1] != 0 {
			t.Errorf("clicks = %v, want member 2 once", clicks)
		}
		if len(ev) != 1 || ev[0].Index != 2 {
			t.Errorf("ActionPressed = %+v, want one event with Index 2", ev)
		}
		g.Button(0).TriggerClick()
		if g.Button(0).Checked() || g.Active() >= 0 && g.Button(0).Checked() {
			t.Error("member 0 must never check")
		}
	})
}

func TestSplitSingleEntryIsPlainButton(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		g := inputs.NewSplitButton("s", "Save")
		nat := g.Measure(render.Constraints{})
		g.Layout(render.Rect{X: 20, Y: 20, W: nat.W, H: nat.H})
		if kids := g.Children(); len(kids) != 1 {
			t.Errorf("children = %d, want only the label (no chevron)", len(kids))
		}
		if g.IsOverflowing() || g.SplitMenuForTest() != nil {
			t.Error("a single-entry split has no menu")
		}
		if got := g.Button(0).Bounds().W; got != nat.W {
			t.Errorf("label width %d, want the whole group %d", got, nat.W)
		}
	})
}

func TestSplitKeyboardOpensMenu(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		splitPopupLayer(t)
		g := newSplit("")
		chev := splitChevron(g)
		dispatch.SetFocus(chev)
		chev.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
		m := g.SplitMenuForTest()
		if m == nil || !m.IsOpen() {
			t.Fatal("Enter on the focused chevron should open the menu")
		}
		m.HandleKey(&core.KeyEvent{Key: core.KeyEscape})
		if m.IsOpen() {
			t.Error("Escape should close the menu")
		}
		if got := dispatch.Focused(); got != core.Widget(chev) {
			t.Errorf("focus after Escape is %v, want the chevron", got)
		}
	})
}

func TestSplitVariantsRegistered(t *testing.T) {
	for name, v := range map[string]theme.ButtonVariant{"Split": theme.ButtonFilled, "SplitOutlined": theme.ButtonOutlined} {
		g := inputs.NewButtonGroup("g", theme.ButtonText)
		if err := catalog.ApplyVariant(g, "ButtonGroup", name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if g.Look != inputs.ButtonGroupSplit || g.Variant != v || g.Gap != 0 || g.Vertical {
			t.Errorf("%s: Look=%v Variant=%v Gap=%d Vertical=%v", name, g.Look, g.Variant, g.Gap, g.Vertical)
		}
	}
	if inputs.ButtonGroupSplit.String() != "Split" {
		t.Errorf("String = %q", inputs.ButtonGroupSplit.String())
	}
}

func TestOverflowRowsCarryIcons(t *testing.T) {
	forSplitThemes(t, func(t *testing.T) {
		splitPopupLayer(t)
		g := inputs.NewButtonGroup("g", theme.ButtonText)
		g.CollapseToMenu = true
		g.AddActionButton("a", "Alpha", nil)
		g.AddActionButton("b", "Beta", nil)
		c := g.AddActionButton("c", "Gamma", nil)
		c.SetStartIcon(theme.IconCheck)
		nat := g.Measure(render.Constraints{})
		g.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 2, H: nat.H})
		if !g.IsOverflowing() {
			t.Fatal("expected folded members")
		}
		kids := g.Children()
		kids[len(kids)-1].(*inputs.Button).TriggerClick()
		m := g.SplitMenuForTest()
		if m == nil {
			t.Fatal("no overflow menu")
		}
		found := false
		for _, it := range m.Items {
			if it.Label == "Gamma" {
				found = it.IconName == theme.IconCheck
			}
		}
		if !found {
			t.Errorf("Gamma's row lacks its icon: %+v", m.Items)
		}
	})
}

var _ = color.RGBA{}
