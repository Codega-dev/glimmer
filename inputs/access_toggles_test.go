package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func accessToggleKeys() []*core.KeyEvent {
	return []*core.KeyEvent{
		{Key: core.KeySpace},
		{Key: core.KeyEnter},
		{Key: core.KeyArrowLeft},
		{Key: core.KeyArrowRight},
		{Key: core.KeyArrowUp},
		{Key: core.KeyArrowDown},
	}
}

// sendToggleMatrix drives every interaction the read state must ignore:
// a click, a drag (down + move with button held + up), Space, Enter and
// the arrow keys. Handlers are passed as funcs (they are fields on the
// widget). pos is a point on the widget's first option.
func sendToggleMatrix(down func(*core.MouseEvent), up func(*core.MouseEvent), move func(*core.MouseMoveEvent), key func(*core.KeyEvent), pos render.Point) {
	if down != nil {
		down(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
	}
	if up != nil {
		up(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
	}
	held := render.Point{X: pos.X + 20, Y: pos.Y}
	if down != nil {
		down(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
	}
	if move != nil {
		move(&core.MouseMoveEvent{Pos: held, Buttons: core.MouseButtonMask(1 << core.MouseButtonLeft)})
	}
	if up != nil {
		up(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: held})
	}
	if key != nil {
		for _, ev := range accessToggleKeys() {
			key(ev)
		}
	}
}

func TestAccessRead_Checkbox(t *testing.T) {
	cb := NewCheckbox("cb", []string{"A", "B"})
	cb.SetChecked(true)
	changed := 0
	cb.SubscribeChanged(func([]int) { changed++ })
	p := readParent(t, cb)
	cb.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 60})
	sendToggleMatrix(cb.OnMouseDown, cb.OnMouseUp, cb.OnMouseMove, cb.OnKeyDown, render.Point{X: 10, Y: 10})
	if !cb.Checked() || changed != 0 {
		t.Fatalf("read: checked=%v changed=%d", cb.Checked(), changed)
	}
	p.SetAccess(core.AccessWrite)
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if cb.Checked() || changed != 1 {
		t.Fatalf("after write: checked=%v changed=%d", cb.Checked(), changed)
	}
}

func TestAccessRead_RadioButton(t *testing.T) {
	r := NewRadioButton("r", []string{"A", "B"})
	r.SetValue("A")
	changed := 0
	r.SubscribeChanged(func(RadioChangeEvent) { changed++ })
	p := readParent(t, r)
	r.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 60})
	// A click, drag and keys aimed at the second option must not move the
	// selection off the first.
	sendToggleMatrix(r.OnMouseDown, r.OnMouseUp, r.OnMouseMove, r.OnKeyDown, render.Point{X: 10, Y: 34})
	if r.Value() != "A" || changed != 0 {
		t.Fatalf("read: value=%q changed=%d", r.Value(), changed)
	}
	p.SetAccess(core.AccessWrite)
	r.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 34}})
	if r.Value() != "B" || changed != 1 {
		t.Fatalf("after write: value=%q changed=%d", r.Value(), changed)
	}
}

func TestAccessRead_Slider(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.SetValue(40)
	changed := 0
	s.SubscribeChanged(func(float64) { changed++ })
	p := readParent(t, s)
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 20})
	sendToggleMatrix(s.OnMouseDown, s.OnMouseUp, s.OnMouseMove, s.OnKeyDown, render.Point{X: 190, Y: 10})
	if s.Value() != 40 || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", s.Value(), changed)
	}
	p.SetAccess(core.AccessWrite)
	s.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 190, Y: 10}})
	if s.Value() == 40 || changed != 1 {
		t.Fatalf("after write: value=%v changed=%d", s.Value(), changed)
	}
}

func TestAccessRead_ButtonGroup(t *testing.T) {
	bg := NewSegmentedGroup("bg", "One", "Two")
	bg.Select(0)
	changed := 0
	bg.SubscribeChanged(func(int) { changed++ })
	p := readParent(t, bg)
	bg.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 40})
	second := bg.Button(1)
	if second == nil {
		t.Fatal("no second member")
	}
	bg.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 40})
	// Drive the member's real handlers: click and drag on its bounds,
	// then Space, Enter and the arrow keys. None may select it, and its
	// hover must not stick.
	rb := second.Bounds()
	pos := render.Point{X: rb.X + 5, Y: rb.Y + 5}
	sendToggleMatrix(second.OnMouseDown, second.OnMouseUp, second.OnMouseMove, second.OnKeyDown, pos)
	second.TriggerClick()
	second.OnHover(&core.HoverEvent{Entered: true})
	if second.IsHovered() {
		t.Fatal("member hovered at read")
	}
	if bg.Active() != 0 || changed != 0 {
		t.Fatalf("read: active=%d changed=%d", bg.Active(), changed)
	}
	p.SetAccess(core.AccessWrite)
	second.TriggerClick()
	if bg.Active() != 1 || changed != 1 {
		t.Fatalf("after write: active=%d changed=%d", bg.Active(), changed)
	}
}

func TestAccessRead_ComboBoxToggle(t *testing.T) {
	c := NewComboBox("cb", []string{"Alpha", "Beta", "Gamma"})
	c.SetSelected(1, true)
	changed := 0
	c.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	p := readParent(t, c)
	c.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	// Click and drag on the trigger, then the key matrix on both the
	// ComboBox and its embedded input.
	sendToggleMatrix(c.OnMouseDown, c.OnMouseUp, c.OnMouseMove, c.OnKeyDown, render.Point{X: 10, Y: 10})
	for _, ev := range accessToggleKeys() {
		c.input.OnKeyDown(ev)
	}
	if c.Expanded() || c.Value() != "Beta" || changed != 0 {
		t.Fatalf("read: expanded=%v value=%q changed=%d", c.Expanded(), c.Value(), changed)
	}
	p.SetAccess(core.AccessWrite)
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if !c.Expanded() {
		t.Fatal("did not open after write restored")
	}
}

func TestAccessRead_ComboBoxReadOnlySurvivesWrite(t *testing.T) {
	c := NewComboBox("cb", []string{"Alpha", "Beta"})
	c.SetReadOnly(true)
	p := readParent(t, c)
	c.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if c.Expanded() {
		t.Fatal("opened at read")
	}
	p.SetAccess(core.AccessWrite)
	if !c.ReadOnly() {
		t.Fatal("caller ReadOnly lost after return to write")
	}
	c.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if c.Expanded() {
		t.Fatal("caller ReadOnly no longer inert after write restored")
	}
}

func TestAccessRead_ComboBoxPaintNoChevron(t *testing.T) {
	applyDefaultTheme(t)
	prev := theme.Active()
	th := *prev
	th.Icons = material.Set
	theme.SetTheme(&th)
	defer theme.SetTheme(prev)
	c := NewComboBox("cb", []string{"Alpha", "Beta"})
	c.SetSelected(1, true)
	c.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	// Write: the chevron paints. Scan the right slot for any painted pixel
	// (the icon is a glyph, not a filled rect).
	writeSurf := canvas.NewCPUSurface(220, 40)
	c.Draw(writeSurf)
	b := c.trailingAdorn.chevronRect()
	found := false
	for y := b.Y; y < b.Y+b.H && !found; y++ {
		for x := b.X; x < b.X+b.W; x++ {
			if writeSurf.Image().RGBAAt(x, y).A != 0 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("write chevron missing")
	}
	// Read: no chevron, and the popup does not open.
	readParent(t, c)
	c.RepaintSelf()
	c.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	surf := canvas.NewCPUSurface(220, 40)
	c.Draw(surf)
	for y := b.Y; y < b.Y+b.H; y++ {
		for x := b.X; x < b.X+b.W; x++ {
			if surf.Image().RGBAAt(x, y).A != 0 {
				t.Fatal("chevron painted at read")
			}
		}
	}
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if c.Expanded() {
		t.Fatal("popup opened at read")
	}
}

func TestAccessRead_IconDropdown(t *testing.T) {
	d := NewIconDropdown("d")
	d.AddOption(IconDropdownOption{Icon: "home", Label: "Home"})
	d.AddOption(IconDropdownOption{Icon: "settings", Label: "Settings"})
	changed := 0
	d.SubscribeChanged(func(int) { changed++ })
	p := readParent(t, d)
	d.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
	// Click, drag and keys on the trigger Button itself; plus direct
	// attempts to open the menu. None may open a menu or change state.
	sendToggleMatrix(d.button.OnMouseDown, d.button.OnMouseUp, d.button.OnMouseMove, d.button.OnKeyDown, render.Point{X: 20, Y: 20})
	d.button.TriggerClick()
	d.openMenu()
	d.button.OnHover(&core.HoverEvent{Entered: true})
	if d.button.IsHovered() {
		t.Fatal("trigger hovered at read")
	}
	if d.menu != nil {
		t.Fatal("menu opened at read")
	}
	if d.Selected() != 0 || changed != 0 {
		t.Fatalf("read: selected=%d changed=%d", d.Selected(), changed)
	}
	p.SetAccess(core.AccessWrite)
	d.button.TriggerClick()
	if d.menu == nil {
		t.Fatal("menu did not open after write restored")
	}
}

func TestAccessRead_SliderPaintNoThumb(t *testing.T) {
	applyDefaultTheme(t)
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.SetValue(50)
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 20})
	// Write: the thumb paints at the centre.
	writeSurf := canvas.NewCPUSurface(200, 20)
	s.Draw(writeSurf)
	handle := theme.Active().Tokens.Primary
	cx, cy := 100, 10
	if writeSurf.Image().RGBAAt(cx, cy) != handle {
		t.Fatalf("write thumb missing at (%d,%d)", cx, cy)
	}
	// Read: no thumb, filled track still paints.
	readParent(t, s)
	s.RepaintSelf()
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 20})
	surf := canvas.NewCPUSurface(200, 20)
	s.Draw(surf)
	img := surf.Image()
	if img.RGBAAt(cx, cy) == handle {
		t.Fatal("thumb painted at read")
	}
	found := false
	for x := 0; x < 200; x++ {
		if img.RGBAAt(x, cy).A > 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("filled track missing at read")
	}
}
