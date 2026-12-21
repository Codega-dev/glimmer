package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestTextInputMac_CmdArrows(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("ab\ncd")
	ti.SetSelection(4, 4)

	pressKey(ti, core.KeyArrowLeft, core.ModMeta)
	if ti.caretPos != 3 {
		t.Fatalf("Cmd+Left: caret = %d, want 3", ti.caretPos)
	}
	pressKey(ti, core.KeyArrowRight, core.ModMeta)
	if ti.caretPos != 5 {
		t.Fatalf("Cmd+Right: caret = %d, want 5", ti.caretPos)
	}
	pressKey(ti, core.KeyArrowUp, core.ModMeta)
	if ti.caretPos != 0 {
		t.Fatalf("Cmd+Up: caret = %d, want 0", ti.caretPos)
	}
	pressKey(ti, core.KeyArrowDown, core.ModMeta)
	if ti.caretPos != 5 {
		t.Fatalf("Cmd+Down: caret = %d, want 5", ti.caretPos)
	}

	ti.SetSelection(4, 4)
	pressKey(ti, core.KeyArrowLeft, core.ModMeta|core.ModShift)
	if got := ti.SelectedText(); got != "c" {
		t.Fatalf("Shift+Cmd+Left: selection = %q, want %q", got, "c")
	}
}

func TestTextInputMac_OptionKeys(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	ti := NewTextInput("ti")
	ti.SetText("alpha beta")
	ti.SetSelection(10, 10)

	pressKey(ti, core.KeyArrowLeft, core.ModAlt)
	if ti.caretPos != 6 {
		t.Fatalf("Option+Left: caret = %d, want 6", ti.caretPos)
	}

	ti.SetSelection(10, 10)
	pressKey(ti, core.KeyBackspace, core.ModAlt)
	if got := ti.Text(); got != "alpha " {
		t.Fatalf("Option+Backspace: text = %q, want %q", got, "alpha ")
	}
}

func TestTextInputMac_CtrlTextKeys(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("ab\ncd")
	ti.SetSelection(4, 4)

	pressKey(ti, core.KeyA, core.ModCtrl)
	if ti.caretPos != 3 {
		t.Fatalf("Ctrl+A: caret = %d, want 3", ti.caretPos)
	}
	pressKey(ti, core.KeyE, core.ModCtrl)
	if ti.caretPos != 5 {
		t.Fatalf("Ctrl+E: caret = %d, want 5", ti.caretPos)
	}

	ti.SetSelection(4, 4)
	pressKey(ti, core.KeyB, core.ModCtrl)
	if ti.caretPos != 3 {
		t.Fatalf("Ctrl+B: caret = %d, want 3", ti.caretPos)
	}
	pressKey(ti, core.KeyF, core.ModCtrl)
	if ti.caretPos != 4 {
		t.Fatalf("Ctrl+F: caret = %d, want 4", ti.caretPos)
	}

	ti.SetSelection(4, 4)
	pressKey(ti, core.KeyP, core.ModCtrl)
	if ti.caretPos != 1 {
		t.Fatalf("Ctrl+P: caret = %d, want 1", ti.caretPos)
	}
	pressKey(ti, core.KeyN, core.ModCtrl)
	if ti.caretPos != 4 {
		t.Fatalf("Ctrl+N: caret = %d, want 4", ti.caretPos)
	}

	ti.SetText("ab\ncd")
	ti.SetSelection(4, 4)
	pressKey(ti, core.KeyD, core.ModCtrl)
	if got := ti.Text(); got != "ab\nc" {
		t.Fatalf("Ctrl+D: text = %q, want %q", got, "ab\nc")
	}
	pressKey(ti, core.KeyH, core.ModCtrl)
	if got := ti.Text(); got != "ab\n" {
		t.Fatalf("Ctrl+H: text = %q, want %q", got, "ab\n")
	}

	ti.SetText("ab\ncd")
	ti.SetSelection(3, 3)
	pressKey(ti, core.KeyK, core.ModCtrl)
	if got := ti.Text(); got != "ab\n" {
		t.Fatalf("Ctrl+K at offset 3: text = %q, want %q", got, "ab\n")
	}

	ti.SetText("ab\ncd")
	ti.SetSelection(2, 2)
	pressKey(ti, core.KeyK, core.ModCtrl)
	if got := ti.Text(); got != "abcd" {
		t.Fatalf("Ctrl+K at offset 2: text = %q, want %q", got, "abcd")
	}

	ti.SetText("ab\ncd")
	ti.SetSelection(5, 5)
	pressKey(ti, core.KeyK, core.ModCtrl)
	if got := ti.Text(); got != "ab\ncd" {
		t.Fatalf("Ctrl+K at end: text = %q, want %q", got, "ab\ncd")
	}

	ti.Multiline = false
	ti.SetText("abcd")
	ti.SetSelection(2, 2)
	pressKey(ti, core.KeyP, core.ModCtrl)
	pressKey(ti, core.KeyN, core.ModCtrl)
	if ti.caretPos != 2 {
		t.Fatalf("single-line Ctrl+P/N: caret = %d, want 2", ti.caretPos)
	}

	ro := NewTextInput("ro")
	ro.ReadOnly = true
	ro.Multiline = true
	ro.SetText("ab\ncd")
	ro.SetSelection(4, 4)
	pressKey(ro, core.KeyA, core.ModCtrl)
	if ro.caretPos != 3 {
		t.Fatalf("read-only Ctrl+A: caret = %d, want 3", ro.caretPos)
	}
	pressKey(ro, core.KeyK, core.ModCtrl)
	pressKey(ro, core.KeyD, core.ModCtrl)
	pressKey(ro, core.KeyBackspace, core.ModMeta)
	if got := ro.Text(); got != "ab\ncd" {
		t.Fatalf("read-only deletions changed text to %q", got)
	}
}

func TestTextInputMac_ParagraphBounds(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("ab\ncd")

	if got := ti.paragraphStart(4); got != 3 {
		t.Errorf("paragraphStart(4) = %d, want 3", got)
	}
	if got := ti.paragraphEnd(3); got != 5 {
		t.Errorf("paragraphEnd(3) = %d, want 5", got)
	}
	if got := ti.paragraphStart(1); got != 0 {
		t.Errorf("paragraphStart(1) = %d, want 0", got)
	}
	if got := ti.paragraphEnd(0); got != 2 {
		t.Errorf("paragraphEnd(0) = %d, want 2", got)
	}
}

func TestTextInputMac_OffMacUnchanged(t *testing.T) {
	pinPlatform(t, core.PlatformOther)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("abc")
	ti.SetSelection(2, 2)

	pressKey(ti, core.KeyArrowLeft, core.ModMeta)
	if ti.caretPos != 1 {
		t.Fatalf("off-Mac Cmd+Left: caret = %d, want 1", ti.caretPos)
	}

	// Off a Mac Ctrl+A is the platform primary select-all binding.
	pressKey(ti, core.KeyA, core.ModCtrl)
	if got := ti.SelectedText(); got != "abc" {
		t.Fatalf("off-Mac Ctrl+A: selection = %q, want %q", got, "abc")
	}

	ti.SetText("ab\ncd")
	ti.SetSelection(4, 4)
	pressKey(ti, core.KeyE, core.ModCtrl)
	pressKey(ti, core.KeyK, core.ModCtrl)
	if ti.caretPos != 4 || ti.Text() != "ab\ncd" {
		t.Fatalf("off-Mac Mac-only Ctrl keys changed state: caret = %d, text = %q",
			ti.caretPos, ti.Text())
	}
}
