package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func pinPlatform(t *testing.T, p core.Platform) {
	t.Helper()
	t.Cleanup(core.SetPlatformForTest(p))
}

func TestInputsPrimary_TextInputMacChords(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	ti := NewTextInput("ti")
	ti.SetFocused(true)
	typeRune(ti, 'a')
	typeRune(ti, 'b')
	typeRune(ti, 'c')

	pressKey(ti, core.KeyZ, core.ModMeta)
	if ti.Text() != "" {
		t.Fatalf("Cmd+Z: text = %q, want empty", ti.Text())
	}
	pressKey(ti, core.KeyZ, core.ModMeta|core.ModShift)
	if ti.Text() != "abc" {
		t.Fatalf("Cmd+Shift+Z: text = %q, want %q", ti.Text(), "abc")
	}
	pressKey(ti, core.KeyA, core.ModMeta)
	if sel := ti.SelectedText(); sel != "abc" {
		t.Fatalf("Cmd+A: selection = %q, want %q", sel, "abc")
	}
	pressKey(ti, core.KeyX, core.ModMeta)
	if ti.Text() != "" {
		t.Fatalf("Cmd+X: text = %q, want empty", ti.Text())
	}
	if got, _ := stub.Get(); got != "abc" {
		t.Fatalf("Cmd+X: clipboard = %q, want %q", got, "abc")
	}
	pressKey(ti, core.KeyV, core.ModMeta)
	if ti.Text() != "abc" {
		t.Fatalf("Cmd+V: text = %q, want %q", ti.Text(), "abc")
	}
	pressKey(ti, core.KeyA, core.ModCtrl)
	if ti.hasSelection() {
		t.Fatalf("Ctrl+A on a Mac selected %q, want no selection", ti.SelectedText())
	}
}

func TestInputsPrimary_TextInputOtherChords(t *testing.T) {
	pinPlatform(t, core.PlatformOther)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	ti := NewTextInput("ti")
	ti.SetFocused(true)
	typeRune(ti, 'a')
	typeRune(ti, 'b')
	typeRune(ti, 'c')

	pressKey(ti, core.KeyZ, core.ModCtrl)
	if ti.Text() != "" {
		t.Fatalf("Ctrl+Z: text = %q, want empty", ti.Text())
	}
	pressKey(ti, core.KeyZ, core.ModCtrl|core.ModShift)
	if ti.Text() != "abc" {
		t.Fatalf("Ctrl+Shift+Z: text = %q, want %q", ti.Text(), "abc")
	}
	pressKey(ti, core.KeyA, core.ModCtrl)
	if sel := ti.SelectedText(); sel != "abc" {
		t.Fatalf("Ctrl+A: selection = %q, want %q", sel, "abc")
	}
	pressKey(ti, core.KeyX, core.ModCtrl)
	if ti.Text() != "" {
		t.Fatalf("Ctrl+X: text = %q, want empty", ti.Text())
	}
	if got, _ := stub.Get(); got != "abc" {
		t.Fatalf("Ctrl+X: clipboard = %q, want %q", got, "abc")
	}
	pressKey(ti, core.KeyV, core.ModCtrl)
	if ti.Text() != "abc" {
		t.Fatalf("Ctrl+V: text = %q, want %q", ti.Text(), "abc")
	}

	ti.SetText("hello world")
	ti.caretPos = 11
	ti.selAnchor = 11
	pressKey(ti, core.KeyArrowLeft, core.ModCtrl)
	if ti.caretPos != 6 {
		t.Errorf("Ctrl+Left: caret = %d, want 6", ti.caretPos)
	}
}

func TestInputsPrimary_TextInputReadOnlyCopy(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	ti := NewTextInput("ti")
	ti.SetReadOnly(true)
	ti.SetText("secret")

	pressKey(ti, core.KeyA, core.ModMeta)
	if sel := ti.SelectedText(); sel != "secret" {
		t.Fatalf("Cmd+A in ReadOnly: selection = %q, want %q", sel, "secret")
	}
	pressKey(ti, core.KeyC, core.ModMeta)
	if got, _ := stub.Get(); got != "secret" {
		t.Errorf("Cmd+C in ReadOnly: clipboard = %q, want %q", got, "secret")
	}
}

func TestInputsPrimary_MultilineSubmit(t *testing.T) {
	pinPlatform(t, core.PlatformMac)

	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("hi")
	submitted := 0
	ti.SubscribeSubmitted(func() { submitted++ })

	ev := pressKey(ti, core.KeyEnter, core.ModMeta)
	if submitted != 1 {
		t.Errorf("Cmd+Enter: submitted %d times, want 1", submitted)
	}
	if ti.Text() != "hi" {
		t.Errorf("Cmd+Enter inserted into text: %q, want %q", ti.Text(), "hi")
	}
	if !ev.Handled {
		t.Error("Cmd+Enter was not handled")
	}
}

func TestInputsPrimary_LabelEditChords(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	l := NewLabel("l", "hello")
	l.SetEditable(true)
	l.BeginEdit()

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModMeta})
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyX, Modifiers: core.ModMeta})
	if got := string(l.editBuf); got != "" {
		t.Fatalf("Cmd+X: buffer = %q, want empty", got)
	}
	if got, _ := stub.Get(); got != "hello" {
		t.Fatalf("Cmd+X: clipboard = %q, want %q", got, "hello")
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModMeta})
	if got := string(l.editBuf); got != "hello" {
		t.Errorf("Cmd+V: buffer = %q, want %q", got, "hello")
	}
}

func TestInputsPrimary_LabelSelectCmdA(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	l := NewLabel("l", "Hello")
	layoutLabel(l, 200, 24)

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModMeta})
	a, b := l.selectionRange()
	if a != 0 || b != 5 {
		t.Fatalf("Cmd+A: selection = [%d,%d), want [0,5)", a, b)
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModMeta})
	if got, _ := stub.Get(); got != "Hello" {
		t.Errorf("Cmd+C: clipboard = %q, want %q", got, "Hello")
	}
}

func TestInputsPrimary_GridCopyPaste(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	tt := gridEditTree([][2]string{{"a", "1"}, {"b", "2"}})
	tt.SetCellCursor(0, 0)
	tt.handleKey(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModMeta})
	if got, _ := stub.Get(); got != "a" {
		t.Fatalf("Cmd+C: clipboard = %q, want %q", got, "a")
	}
	tt.SetCellCursor(1, 1)
	tt.handleKey(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModMeta})
	if got := cellTextFor(tt.visible[1], 1); got != "a" {
		t.Errorf("Cmd+V into (1,1): cell = %q, want %q", got, "a")
	}
}

func TestInputsPrimary_TreeCopy(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	stub := clipboard.NewStubClipboard()
	installClipboard(t, stub)

	row := &TreeNode{Label: "alpha", Texts: []string{"", "1"}}
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnFixed, Width: 120},
		{Title: "Age", Sizing: ColumnFixed, Width: 120},
	})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{row}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	tt.Select(row)

	ev := &core.KeyEvent{Key: core.KeyC, Modifiers: core.ModMeta}
	tt.handleKey(ev)
	if got, _ := stub.Get(); got != "alpha\t1" {
		t.Errorf("Cmd+C: clipboard = %q, want %q", got, "alpha\t1")
	}
	if !ev.Handled {
		t.Error("Cmd+C was not handled")
	}
}

func TestInputsPrimary_SliderAndColorWheelUndo(t *testing.T) {
	pinPlatform(t, core.PlatformMac)

	s := NewSlider("sl")
	s.Min = 0
	s.Max = 10
	s.Step = 1
	s.SetValue(0)
	s.focused = true
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if s.Value() != 1 {
		t.Fatalf("slider setup: value = %v, want 1", s.Value())
	}
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta})
	if s.Value() != 0 {
		t.Errorf("slider Cmd+Z: value = %v, want 0", s.Value())
	}
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta | core.ModShift})
	if s.Value() != 1 {
		t.Errorf("slider Cmd+Shift+Z: value = %v, want 1", s.Value())
	}

	c := laidOutWheel(t)
	c.SetColor(color.RGBA{R: 0x00, G: 0x80, B: 0x80, A: 0xff})
	before := c.Color()
	p := ringPointAt(c, 120)
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})
	c.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})
	after := c.Color()
	if after == before {
		t.Fatalf("color wheel setup: drag did not change %v", before)
	}
	c.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta})
	if got := c.Color(); got != before {
		t.Errorf("wheel Cmd+Z: color = %v, want %v", got, before)
	}
	c.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta | core.ModShift})
	if got := c.Color(); got != after {
		t.Errorf("wheel Cmd+Shift+Z: color = %v, want %v", got, after)
	}
}
