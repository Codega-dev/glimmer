package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

func twoItems() []menus.MenuItem { return []menus.MenuItem{{Label: "Rename"}, {Label: "Delete"}} }

func openPopups() int { return len(popup.Widgets()) }

// pressers press and let go at a point, with the mouse and with a finger.
func (r *pickRig) pressers() map[string]func(x, y int) {
	return map[string]func(x, y int){
		"mouse": func(x, y int) { r.mouseAt(core.MouseButtonLeft, x, y) },
		"finger": func(x, y int) {
			r.in.Touch(1, x, y)
			r.frame()
			r.in.Lift(1)
			r.frame()
		},
	}
}

func (r *pickRig) mouseAt(b core.MouseButton, x, y int) {
	r.in.MoveTo(x, y)
	r.frame()
	r.in.SetButton(b, true)
	r.frame()
	r.in.SetButton(b, false)
	r.frame()
}

// A press on the control that opened a menu closes the menu, and the click that
// comes of the press does not open it again. The next one does.
func TestAPressOnTheOpenerClosesItsMenu(t *testing.T) {
	openers := map[string]func() core.Widget{
		"Button with a Menu": func() core.Widget {
			b := NewButton("b", "More")
			b.Menu = twoItems()
			return b
		},
		"Button whose host shows a Menu": func() core.Widget {
			b, m := NewButton("b", "More"), NewMenu("m", nil)
			b.SubscribeClicked(func() {
				m.SetItems(twoItems())
				m.ShowAnchored(b)
			})
			return b
		},
		"Button whose host makes a Menu each time": func() core.Widget {
			b := NewButton("b", "More")
			b.SubscribeClicked(func() { NewMenu("m", twoItems()).ShowAnchored(b) })
			return b
		},
		"IconDropdown": func() core.Widget {
			d := NewIconDropdown("d")
			d.AddOption(IconDropdownOption{Label: "Left"})
			d.AddOption(IconDropdownOption{Label: "Right"})
			return d
		},
		"MenuBar": func() core.Widget {
			mb := NewMenuBar("mb")
			mb.Add("File", NewMenu("file", twoItems()))
			return mb
		},
		"ComboBox": func() core.Widget { return NewComboBox("c", []string{"a", "b"}) },
	}
	for name, build := range openers {
		for _, by := range []string{"mouse", "finger"} {
			t.Run(name+" by "+by, func(t *testing.T) {
				applyDefaultTheme(t)
				box, w := NewContainer("box"), build()
				box.AddChild(w)
				r := newPickRig(t, box, 400, 400)
				press := r.pressers()[by]
				x, y := w.Bounds().X+12, w.Bounds().Y+w.Bounds().H/2
				for i, want := range []int{1, 0, 1, 0} {
					press(x, y)
					if got := openPopups(); got != want {
						t.Fatalf("after press %d: %d open, want %d", i+1, got, want)
					}
				}
			})
		}
	}
}

// Only the press that closed the menu is spent on that: when it came to no click,
// Enter on the button opens the menu.
func TestTheOpenerOpensAgainAfterAPressThatCameToNothing(t *testing.T) {
	applyDefaultTheme(t)
	box, b := NewContainer("box"), NewButton("b", "More")
	b.Menu = twoItems()
	box.AddChild(b)
	r := newPickRig(t, box, 400, 400)
	x, y := b.Bounds().X+12, b.Bounds().Y+12
	r.mouseAt(core.MouseButtonLeft, x, y)
	r.in.SetButton(core.MouseButtonLeft, true)
	r.frame()
	if openPopups() != 0 {
		t.Fatal("the press left the menu open")
	}
	r.in.MoveTo(390, 390)
	r.frame()
	r.in.SetButton(core.MouseButtonLeft, false)
	r.frame()
	if openPopups() != 0 {
		t.Fatal("a press that left the button opened the menu")
	}
	if dispatch.Focused() != core.Widget(b) {
		t.Fatal("the button is not focused")
	}
	r.press(core.KeyEnter)
	if openPopups() != 1 {
		t.Fatal("Enter did not open the menu")
	}
}

// A press that closes a menu still opens one for anything but its opener: the same
// Menu under another button or at another point, and another Menu that hangs from
// the same widget.
func TestAPressThatClosesAMenuOpensAnother(t *testing.T) {
	applyDefaultTheme(t)
	box := NewContainer("box")
	a, b, c := NewButton("a", "First"), NewButton("b", "Second"), NewButton("c", "Third")
	shared, other := NewMenu("shared", twoItems()), NewMenu("other", twoItems())
	a.SubscribeClicked(func() { shared.ShowAnchored(a) })
	b.SubscribeClicked(func() { shared.ShowAnchored(b) })
	c.SubscribeClicked(func() { other.ShowAnchored(b) })
	context := NewMenu("context", twoItems())
	box.OnContextMenu = func(ev *core.MouseEvent) { context.Show(ev.ScreenPos) }
	// Side by side, so that no menu covers the next button.
	for _, w := range []*Button{a, b, c} {
		box.AddChild(w)
	}
	r := newPickRig(t, box, 900, 400)
	for i, w := range []*Button{a, b, c} {
		w.SetBounds(render.Rect{X: 300 * i, Y: 0, W: 80, H: 32})
	}
	click := func(w core.Widget) {
		t.Helper()
		p := w.Bounds()
		r.disp.SimulateClick(box, core.MouseButtonLeft, render.ScreenPoint{X: p.X + 10, Y: p.Y + 10}, 0, time.Now())
	}
	if click(a); !shared.IsOpen() || shared.pop.anchor != core.Widget(a) {
		t.Fatal("no menu under the first button")
	}
	if click(b); !shared.IsOpen() || shared.pop.anchor != core.Widget(b) {
		t.Fatal("the menu did not go to the second button")
	}
	if click(c); shared.IsOpen() || !other.IsOpen() {
		t.Fatal("the other menu of the second button did not open")
	}
	for _, x := range []int{500, 450} {
		r.disp.SimulateClick(box, core.MouseButtonRight, render.ScreenPoint{X: x, Y: 300}, 0, time.Now())
		if !context.IsOpen() {
			t.Fatalf("no context menu at %d", x)
		}
		if got := context.pop.anchor.Bounds().X; got != x {
			t.Fatalf("context menu at %d, want %d", got, x)
		}
	}
}

// A submenu hangs from its row, not from a button: the press on a row closes the
// submenu that is open, and its click opens the one of that row, the same as before
// or another.
func TestAPressOnARowOpensItsSubmenu(t *testing.T) {
	for name, row := range map[string]int{"the row whose submenu is open": 0, "another row": 1} {
		t.Run(name, func(t *testing.T) {
			applyDefaultTheme(t)
			b := NewButton("b", "More")
			b.Menu = []menus.MenuItem{{Label: "Share", Items: twoItems()}, {Label: "Move", Items: twoItems()}}
			box := NewContainer("box")
			box.AddChild(b)
			r := newPickRig(t, box, 600, 400)
			r.mouseAt(core.MouseButtonLeft, b.Bounds().X+12, b.Bounds().Y+12)
			click := func(row int) {
				l := b.menu.content.list
				r.mouseAt(core.MouseButtonLeft, l.Bounds().X+20, l.bodyTop()+l.rowYOf(row)+l.rowHOf(row)/2)
			}
			click(0)
			if openPopups() != 2 {
				t.Fatalf("%d open after the first row, want the menu and its submenu", openPopups())
			}
			click(row)
			if openPopups() != 2 || b.menu.sub == nil || !b.menu.sub.IsOpen() || b.menu.subRow != row {
				t.Fatalf("%d open after a click on row %d, want the menu and that row's submenu", openPopups(), row)
			}
		})
	}
}

// A key is not the press: Enter on the opener opens the menu while the button that
// closed it is still down, or was let go where the program did not hear of it.
func TestAKeyOpensWhatThePressClosed(t *testing.T) {
	applyDefaultTheme(t)
	box, b := NewContainer("box"), NewButton("b", "More")
	b.Menu = twoItems()
	box.AddChild(b)
	r := newPickRig(t, box, 400, 400)
	r.mouseAt(core.MouseButtonLeft, b.Bounds().X+12, b.Bounds().Y+12)
	r.in.SetButton(core.MouseButtonLeft, true)
	r.frame()
	if openPopups() != 0 {
		t.Fatal("the press left the menu open")
	}
	r.press(core.KeyEnter)
	if openPopups() != 1 {
		t.Fatal("Enter did not open the menu")
	}
}

// The same holds for what hangs from a control and is no Menu: a second press on
// the control closes it.
func TestAPressOnTheOpenerClosesItsPanel(t *testing.T) {
	// Each returns the root and the middle of the control, which is where it is once
	// the root was laid out.
	openers := map[string]func(t *testing.T) (core.Widget, func() render.Rect){
		"Add filter": func(t *testing.T) (core.Widget, func() render.Rect) {
			tt, bar := barTree(t)
			return tt, func() render.Rect { return bar.addBtn.Bounds() }
		},
		"a filter's chip": func(t *testing.T) (core.Widget, func() render.Rect) {
			tt, bar := barTree(t)
			tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "o"})
			return tt, func() render.Rect {
				b := bar.chips[1].Bounds()
				b.W /= 2 // the far end deletes the filter
				return b
			}
		},
		"Edit of the selected rows": func(t *testing.T) (core.Widget, func() render.Rect) {
			f := newBulkFixture(t, "a", "b")
			f.moves["a"] = []ComboOption{{Value: "b", Label: "b"}}
			f.selectAll()
			return f.tt, func() render.Rect { return f.tt.trailingEditBtn.Bounds() }
		},
		"Board settings": func(t *testing.T) (core.Widget, func() render.Rect) {
			kb := settingsBoard()
			return kb, func() render.Rect { return kb.settingsBtn.Bounds() }
		},
		"a column's menu": func(t *testing.T) (core.Widget, func() render.Rect) {
			tt, _ := barTree(t)
			tt.ShowSort = true
			return tt, func() render.Rect { return tt.columnMenuRect(1) }
		},
		"a column's funnel": func(t *testing.T) (core.Widget, func() render.Rect) {
			tt, _ := barTree(t)
			tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "o"})
			return tt, func() render.Rect { return tt.columnFilterRect(1) }
		},
	}
	for name, build := range openers {
		t.Run(name, func(t *testing.T) {
			applyDefaultTheme(t)
			root, where := build(t)
			r := newPickRig(t, root, 900, 600)
			for i, want := range []int{1, 0, 1, 0} {
				at := where()
				if at.IsEmpty() {
					t.Fatal("the control is not shown")
				}
				r.mouseAt(core.MouseButtonLeft, at.X+at.W/2, at.Y+at.H/2)
				if got := openPopups(); got != want {
					t.Fatalf("after press %d: %d open, want %d", i+1, got, want)
				}
			}
		})
	}
}

// The menu of one column does not stand in the way of the next one's.
func TestAPressOnAnotherColumnOpensItsMenu(t *testing.T) {
	applyDefaultTheme(t)
	tt, _ := barTree(t)
	tt.ShowSort = true
	r := newPickRig(t, tt, 900, 600)
	for _, col := range []int{1, 0, 1} {
		at := tt.columnMenuRect(col)
		r.mouseAt(core.MouseButtonLeft, at.X+at.W/2, at.Y+at.H/2)
		if openPopups() != 1 || tt.colMenu.pop.anchor.Bounds().X != at.X {
			t.Fatalf("no menu under column %d", col)
		}
	}
}
