package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func readParent(t *testing.T, w core.Widget) *Container {
	t.Helper()
	p := NewContainer("access-parent")
	p.AddChild(w)
	p.SetAccess(core.AccessRead)
	return p
}

func TestAccessRead_TextInput(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("hello")
	changed, submitted := 0, 0
	ti.SubscribeChanged(func(string) { changed++ })
	ti.SubscribeSubmitted(func() { submitted++ })
	readParent(t, ti)
	ti.OnTextInput('x')
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if ti.Text() != "hello" || changed != 0 || submitted != 0 {
		t.Fatalf("read: text=%q changed=%d submitted=%d", ti.Text(), changed, submitted)
	}
	// own access also blocks, without a parent
	ti2 := NewTextInput("ti2")
	ti2.SetText("hi")
	c2 := 0
	ti2.SubscribeChanged(func(string) { c2++ })
	ti2.SetAccess(core.AccessRead)
	ti2.OnTextInput('z')
	if ti2.Text() != "hi" || c2 != 0 {
		t.Fatalf("own read: text=%q changed=%d", ti2.Text(), c2)
	}
}

func TestAccessRead_TextInputEditsAgainAfterWrite(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("a")
	p := readParent(t, ti)
	ti.OnTextInput('b')
	if ti.Text() != "a" {
		t.Fatalf("read blocked edit: %q", ti.Text())
	}
	p.SetAccess(core.AccessWrite)
	ti.SetSelection(len([]rune(ti.Text())), len([]rune(ti.Text())))
	ti.OnTextInput('b')
	if ti.Text() != "ab" {
		t.Fatalf("after write: %q", ti.Text())
	}
}

func TestAccessRead_NumberInput(t *testing.T) {
	n := NewNumberInput("n")
	n.SetValue(5)
	changed := 0
	n.SubscribeChanged(func(float64) { changed++ })
	n.SetSpinnerStyle(NumberInputSpinner)
	readParent(t, n)
	n.Layout(render.Rect{W: 200, H: 40})
	n.input.OnTextInput('9')
	n.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if n.upButton != nil {
		n.upButton.TriggerClick()
	}
	if n.Value() != 5 || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", n.Value(), changed)
	}
	// own access
	n2 := NewNumberInput("n2")
	n2.SetValue(3)
	n2.SetAccess(core.AccessRead)
	n2.input.OnTextInput('9')
	if n2.Value() != 3 {
		t.Fatalf("own read value=%v", n2.Value())
	}
}

func TestAccessRead_NumberInputEditsAgain(t *testing.T) {
	n := NewNumberInput("n")
	n.SetValue(5)
	p := readParent(t, n)
	n.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if n.Value() != 5 {
		t.Fatalf("read arrow changed value to %v", n.Value())
	}
	p.SetAccess(core.AccessWrite)
	n.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if n.Value() != 6 {
		t.Fatalf("after write value=%v want 6", n.Value())
	}
}

func TestAccessRead_ComboBox(t *testing.T) {
	c := NewComboBox("cb", []string{"Alpha", "Beta", "Gamma"})
	c.SetComboVariant(ComboAutocomplete)
	c.SetSelected(1, true)
	changed := 0
	c.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	p := readParent(t, c)
	c.Layout(render.Rect{W: 220, H: 40})
	// chevron / trigger click must not open
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if c.Expanded() {
		t.Fatal("read combo opened on click")
	}
	c.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if c.Expanded() || c.Value() != "Beta" {
		t.Fatalf("read Enter: expanded=%v value=%q", c.Expanded(), c.Value())
	}
	// clear click
	c.trailingAdorn.Layout(render.Rect{X: 100, Y: 0, W: 2*comboChevronSize + comboClearGap(), H: comboChevronSize})
	cr := c.trailingAdorn.clearRect()
	if cr.W != 0 {
		c.trailingAdorn.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: cr.X + cr.W/2, Y: cr.Y + cr.H/2}})
	}
	if c.Value() != "Beta" || changed != 0 {
		t.Fatalf("read clear: value=%q changed=%d", c.Value(), changed)
	}
	// typing into editable trigger must not change committed value
	c.input.OnTextInput('x')
	if c.Value() != "Beta" {
		t.Fatalf("read typing changed value to %q", c.Value())
	}
	// own access
	c2 := NewComboBox("cb2", []string{"A", "B"})
	c2.SetAccess(core.AccessRead)
	c2.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if c2.Expanded() {
		t.Fatal("own read combo opened")
	}
	_ = p
}

func TestAccessRead_ComboBoxClosesOpenPopup(t *testing.T) {
	c := NewComboBox("cb", []string{"Alpha", "Beta"})
	p := NewContainer("parent")
	p.AddChild(c)
	c.Open()
	if !c.Expanded() {
		t.Fatal("precondition: popup not open")
	}
	p.SetAccess(core.AccessRead)
	c.Layout(render.Rect{W: 220, H: 40})
	if c.Expanded() {
		t.Fatal("popup still open after parent became read")
	}
}

func TestAccessRead_ComboBoxEditsAgain(t *testing.T) {
	c := NewComboBox("cb", []string{"Alpha", "Beta"})
	p := readParent(t, c)
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if c.Expanded() {
		t.Fatal("read combo opened")
	}
	p.SetAccess(core.AccessWrite)
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if !c.Expanded() {
		t.Fatal("combo did not open after write restored")
	}
}

func TestAccessRead_ChipInput(t *testing.T) {
	c := NewChipInput("ci")
	c.SetValues([]string{"a"})
	changed := 0
	c.SubscribeChanged(func([]string) { changed++ })
	readParent(t, c)
	c.Layout(render.Rect{W: 200, H: 40})
	typeInto(c, "xy")
	pressChipKey(c, core.KeyEnter)
	pressChipKey(c, core.KeyBackspace)
	if len(c.Values()) != 1 || c.Values()[0] != "a" || changed != 0 {
		t.Fatalf("read: values=%v changed=%d", c.Values(), changed)
	}
	// own access
	c2 := NewChipInput("ci2")
	c2.SetValues([]string{"a"})
	c2.SetAccess(core.AccessRead)
	typeInto(c2, "xy")
	pressChipKey(c2, core.KeyEnter)
	if len(c2.Values()) != 1 {
		t.Fatalf("own read values=%v", c2.Values())
	}
}

func TestAccessRead_ChipInputEditsAgain(t *testing.T) {
	c := NewChipInput("ci")
	p := readParent(t, c)
	typeInto(c, "xy")
	pressChipKey(c, core.KeyEnter)
	if len(c.Values()) != 0 {
		t.Fatalf("read committed %v", c.Values())
	}
	p.SetAccess(core.AccessWrite)
	// entry may have been hidden while read; re-layout and type again
	c.Layout(render.Rect{W: 200, H: 40})
	typeInto(c, "xy")
	pressChipKey(c, core.KeyEnter)
	if len(c.Values()) != 1 || c.Values()[0] != "xy" {
		t.Fatalf("after write values=%v", c.Values())
	}
}

func TestAccessRead_ColorField(t *testing.T) {
	applyDefaultTheme(t)
	f := NewColorField("cf")
	f.SetColor(theme.Active().Tokens.Primary)
	changed := 0
	f.SubscribeChanged(func(color.RGBA) { changed++ })
	readParent(t, f)
	f.input.OnTextInput('f')
	f.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	f.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if changed != 0 {
		t.Fatalf("read changed %d times", changed)
	}
	if f.input.Text() == "" {
		t.Fatal("precondition: no hex text")
	}
	// own access
	f2 := NewColorField("cf2")
	f2.SetAccess(core.AccessRead)
	f2.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if f2.DialogOpen() {
		t.Fatal("own read opened picker")
	}
}

func TestAccessRead_ColorFieldEditsAgain(t *testing.T) {
	applyDefaultTheme(t)
	f := NewColorField("cf")
	p := readParent(t, f)
	f.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if f.DialogOpen() {
		t.Fatal("read opened picker")
	}
	p.SetAccess(core.AccessWrite)
	f.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if !f.DialogOpen() {
		t.Fatal("picker did not open after write restored")
	}
}

func TestAccessRead_SpaceField(t *testing.T) {
	withLight(t)
	f := NewSpaceField("sf")
	f.SetSpaceValue(theme.UnitsSpace(3))
	changed := 0
	f.SubscribeChanged(func(theme.SpaceValue) { changed++ })
	readParent(t, f)
	f.Layout(render.Rect{W: 300, H: 40})
	f.combo.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if f.combo.Expanded() {
		t.Fatal("read space combo opened")
	}
	f.num.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if f.SpaceValue() != theme.UnitsSpace(3) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.SpaceValue(), changed)
	}
}

func TestAccessRead_LabelEditable(t *testing.T) {
	l := NewLabel("l", "hello")
	l.SetEditable(true)
	readParent(t, l)
	l.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if l.IsEditing() {
		t.Fatal("label entered editing under read access")
	}
}

func TestAccessRead_LabelEditableOwnAccess(t *testing.T) {
	l := NewLabel("l", "hello")
	l.SetEditable(true)
	l.SetAccess(core.AccessRead)
	l.BeginEdit()
	if l.IsEditing() {
		t.Fatal("label entered editing with own read access")
	}
}
