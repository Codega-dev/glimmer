package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// MenuBar renders top-level menu titles in a horizontal strip; clicking a
// title pops up the corresponding Menu beneath it (on the popup layer).
//
// **invariant:** every Menu in entries has its parent set to this MenuBar so
// event bubbling reaches the bar's dispatcher.
type MenuBar struct {
	*core.BaseWidget
	entries  []menuBarEntry
	rowH     int
	titlePad int

	// reg is the action registry forwarded to every owned menu, so menu-bar
	// entries can name actions. Stored so menus added later get it too.
	reg *action.Registry

	surfaceStyle    *render.Style
	surfaceStyleKey color.RGBA
}

type menuBarEntry struct {
	title string
	menu  *Menu
	// at is the point under the title that the menu hangs from. It is the same
	// widget each time, so that the menu knows a second press on the title.
	at *core.BaseWidget
}

func newMenuBarEntry(title string, menu *Menu) menuBarEntry {
	e := menuBarEntry{title: title, menu: menu}
	if menu != nil {
		e.at = core.NewBaseWidget(menu.ID() + "_anchor")
	}
	return e
}

func NewMenuBar(id string) *MenuBar {
	mb := &MenuBar{
		BaseWidget: core.NewBaseWidget(id),
		rowH:       28,
		titlePad:   12,
	}
	mb.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		idx := mb.titleAt(ev.Pos)
		if idx < 0 {
			return
		}
		x := mb.Bounds().X
		for i := 0; i < idx; i++ {
			x += mb.titleWidth(mb.entries[i].title)
		}
		e := mb.entries[idx]
		e.at.SetBounds(render.Rect{X: x, Y: mb.Bounds().Bottom()})
		e.menu.openWith(e.at, nil)
	}
	return mb
}

// Add registers a top-level menu title and its popup.
func (mb *MenuBar) Add(title string, menu *Menu) {
	if menu != nil {
		menu.SetParent(mb)
		menu.SetActions(mb.reg)
	}
	mb.entries = append(mb.entries, newMenuBarEntry(title, menu))
	mb.Repaint()
}

// Insert registers a top-level menu title and its popup at bar position idx,
// shifting the entries after it along. idx is clamped to the end.
func (mb *MenuBar) Insert(idx int, title string, menu *Menu) {
	if menu != nil {
		menu.SetParent(mb)
		menu.SetActions(mb.reg)
	}
	if idx < 0 || idx > len(mb.entries) {
		idx = len(mb.entries)
	}
	mb.entries = append(mb.entries, menuBarEntry{})
	copy(mb.entries[idx+1:], mb.entries[idx:])
	mb.entries[idx] = newMenuBarEntry(title, menu)
	mb.Repaint()
}

// Remove drops the bar entry at idx. No-op when idx is out of range.
func (mb *MenuBar) Remove(idx int) {
	if idx < 0 || idx >= len(mb.entries) {
		return
	}
	if m := mb.entries[idx].menu; m != nil {
		m.SetParent(nil)
	}
	mb.entries = append(mb.entries[:idx], mb.entries[idx+1:]...)
	mb.Repaint()
}

// SetActions installs the action registry forwarded to every menu the bar
// owns — entries already added and ones added later — so bar menus can
// name actions. Nil restores literal rows.
func (mb *MenuBar) SetActions(reg *action.Registry) {
	mb.reg = reg
	for _, e := range mb.entries {
		if e.menu != nil {
			e.menu.SetActions(reg)
		}
	}
}

// AddChild implements Widget so the standard goread/host AddChild path
// works for MenuBar. w must be a *Menu — its MenuBarTitle becomes the strip
// label. Anything else is ignored, the same answer [ButtonGroup] gives a
// non-Button: a bar entry IS a menu, and a child the bar can neither lay out
// nor draw would be a child that silently vanished.
func (mb *MenuBar) AddChild(w core.Widget) { mb.InsertChild(w, len(mb.entries)) }

// InsertChild registers a *Menu child at bar position index; anything else is
// ignored, as with AddChild. The override matters even for an append: entries
// live in the bar's own slice, so BaseWidget's promoted InsertChild would file
// the menu where Children() never looks.
func (mb *MenuBar) InsertChild(w core.Widget, index int) {
	m, ok := w.(*Menu)
	if !ok || m == nil {
		return
	}
	mb.Insert(index, m.MenuBarTitle, m)
}

// RemoveChild drops the bar entry holding w. Without this override the promoted
// BaseWidget.RemoveChild would search a list the bar never fills, leaving the
// menu in the strip permanently.
func (mb *MenuBar) RemoveChild(w core.Widget) {
	for i, e := range mb.entries {
		if e.menu == w {
			mb.Remove(i)
			return
		}
	}
}

// HonorsChildIndex reports true: bar entries are an ordered strip addressed by
// position. Satisfies [core.ChildHost].
func (mb *MenuBar) HonorsChildIndex() bool { return true }

func (mb *MenuBar) Children() []core.Widget {
	out := make([]core.Widget, 0, len(mb.entries))
	for _, e := range mb.entries {
		if e.menu != nil {
			out = append(out, e.menu)
		}
	}
	return out
}

func (mb *MenuBar) titleWidth(title string) int {
	return render.MeasureUITextWidth(title) + mb.titlePad*2
}

func (mb *MenuBar) titleAt(p render.Point) int {
	if p.Y < mb.Bounds().Y || p.Y > mb.Bounds().Bottom() {
		return -1
	}
	x := mb.Bounds().X
	for i, e := range mb.entries {
		w := mb.titleWidth(e.title)
		if p.X >= x && p.X < x+w {
			return i
		}
		x += w
	}
	return -1
}

func (mb *MenuBar) Measure(c render.Constraints) render.Size {
	w := 0
	for _, e := range mb.entries {
		w += mb.titleWidth(e.title)
	}
	return mb.ClampToHints(render.Size{W: w, H: mb.rowH}, c)
}

// surfaceChrome is the bar's paper — the shared menu surface, rebuilt only when
// its colour moves so ResolveStyle's pointer-keyed cache keeps holding. MenuBar
// carries no style field of its own: it is not a catalog widget, so there is
// nothing to expose it to. A caller that needs to restyle one still can, via
// SetStyle, which ResolveStyle merges.
func (mb *MenuBar) surfaceChrome() *render.Style {
	base := MenuSurfaceChrome(theme.Active().Tokens)
	if mb.surfaceStyle == nil || mb.surfaceStyleKey != *base.BackgroundColor {
		mb.surfaceStyleKey = *base.BackgroundColor
		mb.surfaceStyle = base
	}
	return mb.surfaceStyle
}

func (mb *MenuBar) Draw(s canvas.Surface) {
	st := mb.ResolveStyle(mb.surfaceChrome())
	render.DrawBackgroundBorder(s, st, mb.Bounds())
	textCol := mb.titleColor(st)
	for i, e := range mb.entries {
		r := mb.titleRect(i)
		render.DrawUIText(s, e.title, r.X, r.Y+(r.H-render.UITextHeight)/2+render.UITextBaseline, textCol)
	}
}

// titleColor is the colour menu titles paint in: the bar style's TextColor,
// else OnSurface.
func (mb *MenuBar) titleColor(st *render.Style) color.RGBA {
	if st.TextColor != nil {
		return *st.TextColor
	}
	return theme.Active().Tokens.OnSurface
}

// titleRect is the rect entry i's title text paints in: inside its strip slot
// (titleWidth wide) past the slot's leading pad, one row tall. Draw centres
// the title in its height. Shared by Draw and PaintedText.
func (mb *MenuBar) titleRect(i int) render.Rect {
	b := mb.Bounds()
	x := b.X
	for j := 0; j < i; j++ {
		x += mb.titleWidth(mb.entries[j].title)
	}
	return render.Rect{X: x + mb.titlePad, Y: b.Y, W: mb.titleWidth(mb.entries[i].title) - 2*mb.titlePad, H: mb.rowH}
}
