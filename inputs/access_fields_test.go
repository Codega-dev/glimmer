package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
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

func accessClipboard(t *testing.T, s string) {
	t.Helper()
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	if err := clipboard.SetClipboard(s); err != nil {
		t.Fatalf("SetClipboard: %v", err)
	}
}

func pasteEvent() *core.KeyEvent {
	return &core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl}
}

func TestAccessRead_TextInput(t *testing.T) {
	accessClipboard(t, "PASTED")
	ti := NewTextInput("ti")
	ti.SetText("hello")
	changed, submitted := 0, 0
	ti.SubscribeChanged(func(string) { changed++ })
	ti.SubscribeSubmitted(func() { submitted++ })
	readParent(t, ti)
	ti.OnTextInput('x')
	ti.OnKeyDown(pasteEvent())
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if ti.Text() != "hello" || changed != 0 || submitted != 0 {
		t.Fatalf("read: text=%q changed=%d submitted=%d", ti.Text(), changed, submitted)
	}
	// own access also blocks, without a parent
	ti2 := NewTextInput("ti2")
	ti2.SetText("hi")
	c2, s2 := 0, 0
	ti2.SubscribeChanged(func(string) { c2++ })
	ti2.SubscribeSubmitted(func() { s2++ })
	ti2.SetAccess(core.AccessRead)
	ti2.OnTextInput('z')
	ti2.OnKeyDown(pasteEvent())
	ti2.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if ti2.Text() != "hi" || c2 != 0 || s2 != 0 {
		t.Fatalf("own read: text=%q changed=%d submitted=%d", ti2.Text(), c2, s2)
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
	accessClipboard(t, "42")
	n := NewNumberInput("n")
	n.SetValue(5)
	changed := 0
	n.SubscribeChanged(func(float64) { changed++ })
	n.SetSpinnerStyle(NumberInputSpinner)
	readParent(t, n)
	n.Layout(render.Rect{W: 200, H: 40})
	n.input.OnTextInput('9')
	n.input.OnKeyDown(pasteEvent())
	n.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	n.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if n.upButton == nil {
		t.Fatal("spinner has no up button")
	}
	n.upButton.TriggerClick()
	if n.Value() != 5 || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", n.Value(), changed)
	}
	// own access
	n2 := NewNumberInput("n2")
	n2.SetValue(3)
	n2.SetSpinnerStyle(NumberInputSpinner)
	n2.SetAccess(core.AccessRead)
	n2.Layout(render.Rect{W: 200, H: 40})
	n2.input.OnTextInput('9')
	n2.input.OnKeyDown(pasteEvent())
	n2.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	n2.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if n2.upButton == nil {
		t.Fatal("own-access spinner has no up button")
	}
	n2.upButton.TriggerClick()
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
	accessClipboard(t, "PASTED")
	c := NewComboBox("cb", []string{"Alpha", "Beta", "Gamma"})
	c.SetComboVariant(ComboAutocomplete)
	c.SetSelected(1, true)
	changed := 0
	c.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	readParent(t, c)
	c.Layout(render.Rect{W: 220, H: 40})
	// trigger and chevron clicks must not open
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	c.trailingAdorn.Layout(render.Rect{X: 100, Y: 0, W: 2*comboChevronSize() + comboClearGap(), H: comboChevronSize()})
	chv := c.trailingAdorn.chevronRect()
	c.trailingAdorn.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: chv.X + chv.W/2, Y: chv.Y + chv.H/2}})
	if c.Expanded() {
		t.Fatal("read combo opened on click")
	}
	c.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if c.Expanded() || c.Value() != "Beta" {
		t.Fatalf("read Enter: expanded=%v value=%q", c.Expanded(), c.Value())
	}
	// clear click
	cr := c.trailingAdorn.clearRect()
	if cr.W == 0 {
		t.Fatal("ComboAutocomplete should reserve a clear slot")
	}
	cev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: cr.X + cr.W/2, Y: cr.Y + cr.H/2}}
	c.trailingAdorn.OnMouseDown(cev)
	if cev.Handled {
		t.Fatal("read combo handled a clear click")
	}
	if c.Value() != "Beta" || changed != 0 {
		t.Fatalf("read clear: value=%q changed=%d", c.Value(), changed)
	}
	// typing and pasting into the editable trigger must not change the value
	c.input.OnTextInput('x')
	c.input.OnKeyDown(pasteEvent())
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if c.Value() != "Beta" || changed != 0 {
		t.Fatalf("read typing/paste changed value to %q (changed=%d)", c.Value(), changed)
	}
	// own access
	c2 := NewComboBox("cb2", []string{"Alpha", "Beta"})
	c2.SetComboVariant(ComboAutocomplete)
	c2.SetSelected(1, true)
	c2Changed := 0
	c2.SubscribeChanged(func(ComboChangeEvent) { c2Changed++ })
	c2.SetAccess(core.AccessRead)
	c2.Layout(render.Rect{W: 220, H: 40})
	c2.trailingAdorn.Layout(render.Rect{X: 100, Y: 0, W: 2*comboChevronSize() + comboClearGap(), H: comboChevronSize()})
	c2.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if c2.Expanded() {
		t.Fatal("own read combo opened")
	}
	cr2 := c2.trailingAdorn.clearRect()
	if cr2.W == 0 {
		t.Fatal("own read combo has no clear slot")
	}
	c2.trailingAdorn.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: cr2.X + cr2.W/2, Y: cr2.Y + cr2.H/2}})
	c2.input.OnTextInput('x')
	c2.input.OnKeyDown(pasteEvent())
	c2.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	c2.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if c2.Expanded() || c2.Value() != "Beta" || c2Changed != 0 {
		t.Fatalf("own read: expanded=%v value=%q changed=%d", c2.Expanded(), c2.Value(), c2Changed)
	}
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
	accessClipboard(t, "pasted")
	c := NewChipInput("ci")
	c.SetValues([]string{"a"})
	changed := 0
	c.SubscribeChanged(func([]string) { changed++ })
	readParent(t, c)
	c.Layout(render.Rect{W: 200, H: 40})
	typeInto(c, "xy")
	c.entry.OnKeyDown(pasteEvent())
	pressChipKey(c, core.KeyEnter)
	pressChipKey(c, core.KeyBackspace)
	if len(c.chips) != 1 {
		t.Fatalf("read: chip widgets=%d, want 1", len(c.chips))
	}
	ch := c.chips[0]
	dr := ch.deleteRect()
	ch.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: dr.X + dr.W/2, Y: dr.Y + dr.H/2}})
	if len(c.Values()) != 1 || c.Values()[0] != "a" || changed != 0 {
		t.Fatalf("read: values=%v changed=%d", c.Values(), changed)
	}
	// own access
	c2 := NewChipInput("ci2")
	c2.SetValues([]string{"a"})
	c2.SetAccess(core.AccessRead)
	c2.Layout(render.Rect{W: 200, H: 40})
	typeInto(c2, "xy")
	c2.entry.OnKeyDown(pasteEvent())
	pressChipKey(c2, core.KeyEnter)
	if len(c2.chips) == 1 {
		ch2 := c2.chips[0]
		dr2 := ch2.deleteRect()
		ch2.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: dr2.X + dr2.W/2, Y: dr2.Y + dr2.H/2}})
	}
	if len(c2.Values()) != 1 || c2.Values()[0] != "a" {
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
	accessClipboard(t, "ff0000ff")
	f := NewColorField("cf")
	f.SetColor(theme.Active().Tokens.Primary)
	origColor := f.Color()
	origHex := f.input.Text()
	if origHex == "" {
		t.Fatal("precondition: no hex text")
	}
	changed := 0
	f.SubscribeChanged(func(color.RGBA) { changed++ })
	readParent(t, f)
	f.input.OnTextInput('f')
	f.input.OnKeyDown(pasteEvent())
	f.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	f.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if changed != 0 || f.Color() != origColor || f.input.Text() != origHex || f.DialogOpen() {
		t.Fatalf("read: changed=%d color=%v text=%q dialog=%v", changed, f.Color(), f.input.Text(), f.DialogOpen())
	}
	// own access
	f2 := NewColorField("cf2")
	f2.SetColor(theme.Active().Tokens.Primary)
	origColor2 := f2.Color()
	origHex2 := f2.input.Text()
	c2 := 0
	f2.SubscribeChanged(func(color.RGBA) { c2++ })
	f2.SetAccess(core.AccessRead)
	f2.input.OnTextInput('f')
	f2.input.OnKeyDown(pasteEvent())
	f2.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	f2.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if f2.DialogOpen() || c2 != 0 || f2.Color() != origColor2 || f2.input.Text() != origHex2 {
		t.Fatalf("own read: dialog=%v changed=%d color=%v text=%q", f2.DialogOpen(), c2, f2.Color(), f2.input.Text())
	}
}

func TestAccessRead_ColorFieldEditsAgain(t *testing.T) {
	applyDefaultTheme(t)
	accessClipboard(t, "ff0000ff")
	f := NewColorField("cf")
	changed := 0
	f.SubscribeChanged(func(color.RGBA) { changed++ })
	p := readParent(t, f)
	f.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if f.DialogOpen() {
		t.Fatal("read opened picker")
	}
	p.SetAccess(core.AccessWrite)
	f.input.SetSelection(0, len([]rune(f.input.Text())))
	f.input.OnKeyDown(pasteEvent())
	if f.input.Text() != "ff0000ff" || changed == 0 {
		t.Fatalf("after write paste: text=%q changed=%d", f.input.Text(), changed)
	}
	f.swatch.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if !f.DialogOpen() {
		t.Fatal("picker did not open after write restored")
	}
}

func TestAccessRead_SpaceField(t *testing.T) {
	withLight(t)
	accessClipboard(t, "99")
	f := NewSpaceField("sf")
	f.SetSpaceValue(theme.RawSpace(13))
	orig := f.SpaceValue()
	changed := 0
	f.SubscribeChanged(func(theme.SpaceValue) { changed++ })
	readParent(t, f)
	f.Layout(render.Rect{W: 300, H: 40})
	f.combo.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if f.combo.Expanded() {
		t.Fatal("read space combo opened")
	}
	f.num.input.OnTextInput('9')
	f.num.input.OnKeyDown(pasteEvent())
	f.num.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	f.num.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if f.SpaceValue() != orig || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.SpaceValue(), changed)
	}
	// own access
	f2 := NewSpaceField("sf2")
	f2.SetSpaceValue(theme.RawSpace(13))
	orig2 := f2.SpaceValue()
	c2 := 0
	f2.SubscribeChanged(func(theme.SpaceValue) { c2++ })
	f2.SetAccess(core.AccessRead)
	f2.Layout(render.Rect{W: 300, H: 40})
	f2.combo.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	f2.num.input.OnTextInput('9')
	f2.num.input.OnKeyDown(pasteEvent())
	f2.num.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	f2.num.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if f2.combo.Expanded() || f2.SpaceValue() != orig2 || c2 != 0 {
		t.Fatalf("own read: expanded=%v value=%v changed=%d", f2.combo.Expanded(), f2.SpaceValue(), c2)
	}
}

func TestAccessRead_SpaceFieldEditsAgain(t *testing.T) {
	withLight(t)
	f := NewSpaceField("sf")
	f.SetSpaceValue(theme.RawSpace(13))
	changed := 0
	f.SubscribeChanged(func(theme.SpaceValue) { changed++ })
	p := readParent(t, f)
	f.num.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if f.SpaceValue() != theme.RawSpace(13) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.SpaceValue(), changed)
	}
	p.SetAccess(core.AccessWrite)
	f.num.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if f.SpaceValue() != theme.RawSpace(14) || changed != 1 {
		t.Fatalf("after write: value=%v changed=%d", f.SpaceValue(), changed)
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

func TestAccessRead_LabelEditableEditsAgain(t *testing.T) {
	l := NewLabel("l", "hello")
	l.SetEditable(true)
	p := readParent(t, l)
	l.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if l.IsEditing() {
		t.Fatal("label entered editing under read access")
	}
	p.SetAccess(core.AccessWrite)
	l.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if !l.IsEditing() {
		t.Fatal("label did not enter editing after write restored")
	}
}

func TestAccessRead_EditableChipAndLink(t *testing.T) {
	ch := NewChip("ch", "hello")
	ch.SetEditable(true)
	readParent(t, ch)
	ch.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if ch.IsEditing() {
		t.Fatal("chip entered editing under read access")
	}
	ln := NewLink("ln", "hello")
	ln.SetEditable(true)
	readParent(t, ln)
	ln.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if ln.IsEditing() {
		t.Fatal("link entered editing under read access")
	}
}
