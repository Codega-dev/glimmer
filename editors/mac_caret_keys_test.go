package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

const (
	macWrapSrc   = "the quick brown fox jumps over the lazy dog again and again and then some"
	macWrapWidth = 360
)

func macPress(e *Editor, key core.Key, mods core.Modifiers) {
	e.OnKeyDown(&core.KeyEvent{Key: key, Modifiers: mods})
}

// macWrappedEditor lays out src narrow enough to soft-wrap and returns the
// editor, the first block's first leaf, and the block's wrap lines.
func macWrappedEditor(t *testing.T, src string, width int) (*Editor, Node, []render.WrapLine) {
	t.Helper()
	e := NewEditorFromSource("e", src, PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: width, H: 400})
	e.focused = true
	block := e.Doc.Children()[0]
	leaf := LeavesInOrder(block)[0]
	wraps := e.layoutCache[block.NodeID()].Wraps
	return e, leaf, wraps
}

func macSetCaret(e *Editor, leaf Node, off int) Position {
	p := Position{NodeID: leaf.NodeID(), Offset: off}
	e.Selection = Range{Anchor: p, Focus: p}
	return p
}

func TestMacCaret_CmdLeftRightVisualLine(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	e, leaf, wraps := macWrappedEditor(t, macWrapSrc, macWrapWidth)
	if len(wraps) != 3 {
		t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
	}
	second := wraps[1]
	caret := (second.RuneStart + second.RuneEnd) / 2

	macSetCaret(e, leaf, caret)
	macPress(e, core.KeyHome, 0)
	home := e.Selection.Focus

	macSetCaret(e, leaf, caret)
	macPress(e, core.KeyEnd, 0)
	end := e.Selection.Focus

	macSetCaret(e, leaf, caret)
	macPress(e, core.KeyArrowLeft, core.ModMeta)
	if e.Selection.Focus != home {
		t.Errorf("Cmd+Left = %+v, want Home at %+v", e.Selection.Focus, home)
	}
	if e.Selection.Focus.Offset != second.RuneStart {
		t.Errorf("Cmd+Left offset = %d, want wrap line start %d", e.Selection.Focus.Offset, second.RuneStart)
	}
	if !e.Selection.IsCollapsed() {
		t.Error("Cmd+Left left a non-collapsed selection")
	}

	macSetCaret(e, leaf, caret)
	macPress(e, core.KeyArrowRight, core.ModMeta)
	if e.Selection.Focus != end {
		t.Errorf("Cmd+Right = %+v, want End at %+v", e.Selection.Focus, end)
	}
	if e.Selection.Focus.Offset != second.RuneEnd {
		t.Errorf("Cmd+Right offset = %d, want wrap line end %d", e.Selection.Focus.Offset, second.RuneEnd)
	}

	macSetCaret(e, leaf, caret)
	macPress(e, core.KeyArrowLeft, core.ModMeta|core.ModShift)
	if e.Selection.Anchor.Offset != caret {
		t.Errorf("Shift+Cmd+Left anchor = %d, want original caret %d", e.Selection.Anchor.Offset, caret)
	}
	if e.Selection.Focus.Offset != second.RuneStart {
		t.Errorf("Shift+Cmd+Left focus = %d, want wrap line start %d", e.Selection.Focus.Offset, second.RuneStart)
	}
}

func TestMacCaret_CmdUpDownDocument(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	e := NewEditorFromSource("e", "one\ntwo\nthree", PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	e.focused = true

	leaf := LeavesInOrder(e.Doc)[1]
	start := Position{NodeID: leaf.NodeID(), Offset: 1}
	set := func() { e.Selection = Range{Anchor: start, Focus: start} }
	first := FirstPosition(e.Doc)
	last := LastPosition(e.Doc)

	set()
	macPress(e, core.KeyArrowUp, core.ModMeta)
	if e.Selection.Focus != first || !e.Selection.IsCollapsed() {
		t.Errorf("Cmd+Up = %+v, want collapsed at %+v", e.Selection, first)
	}

	set()
	macPress(e, core.KeyArrowDown, core.ModMeta)
	if e.Selection.Focus != last || !e.Selection.IsCollapsed() {
		t.Errorf("Cmd+Down = %+v, want collapsed at %+v", e.Selection, last)
	}

	set()
	macPress(e, core.KeyArrowUp, core.ModMeta|core.ModShift)
	if e.Selection.Anchor != start {
		t.Errorf("Shift+Cmd+Up anchor = %+v, want %+v", e.Selection.Anchor, start)
	}
	if e.Selection.Focus != first {
		t.Errorf("Shift+Cmd+Up focus = %+v, want %+v", e.Selection.Focus, first)
	}

	set()
	macPress(e, core.KeyArrowDown, core.ModMeta|core.ModShift)
	if e.Selection.Anchor != start {
		t.Errorf("Shift+Cmd+Down anchor = %+v, want %+v", e.Selection.Anchor, start)
	}
	if e.Selection.Focus != last {
		t.Errorf("Shift+Cmd+Down focus = %+v, want %+v", e.Selection.Focus, last)
	}
}

func TestMacCaret_OptionWords(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	const src = "alpha beta"
	e := NewEditorFromSource("e", src, PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	e.focused = true

	leaf := LeavesInOrder(e.Doc)[0]
	caret := macSetCaret(e, leaf, len(src))
	macPress(e, core.KeyArrowLeft, core.ModAlt)
	if e.Selection.Focus.Offset != 6 {
		t.Fatalf("Option+Left offset = %d, want 6", e.Selection.Focus.Offset)
	}

	macSetCaret(e, leaf, len(src))
	macPress(e, core.KeyArrowLeft, core.ModAlt|core.ModShift)
	if e.Selection.Anchor != caret {
		t.Errorf("Shift+Option+Left anchor = %+v, want %+v", e.Selection.Anchor, caret)
	}
	if e.Selection.Focus.Offset != 6 {
		t.Errorf("Shift+Option+Left focus = %d, want 6", e.Selection.Focus.Offset)
	}
	gotStart := e.Selection.Start(e.Doc)
	gotEnd := e.Selection.End(e.Doc)
	if gotStart.Offset < 0 || gotEnd.Offset > len(src) || src[gotStart.Offset:gotEnd.Offset] != "beta" {
		t.Errorf("Shift+Option+Left selected %q, want %q", src[gotStart.Offset:gotEnd.Offset], "beta")
	}
}

func TestMacCaret_OptionAndCmdBackspace(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))

	t.Run("option backspace undoes", func(t *testing.T) {
		e := NewEditorFromSource("e", "alpha beta", PlainTextFlavor{})
		t.Cleanup(func() { e.Close() })
		e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
		e.focused = true
		leaf := LeavesInOrder(e.Doc)[0]
		macSetCaret(e, leaf, 10)
		macPress(e, core.KeyBackspace, core.ModAlt)
		if got := e.Source(); got != "alpha " {
			t.Fatalf("after Option+Backspace Source = %q, want %q", got, "alpha ")
		}
		if !e.Undo() {
			t.Fatal("Undo returned false")
		}
		if got := e.Source(); got != "alpha beta" {
			t.Fatalf("after Undo Source = %q, want %q", got, "alpha beta")
		}
	})

	t.Run("cmd backspace to visual line start", func(t *testing.T) {
		e, leaf, wraps := macWrappedEditor(t, macWrapSrc, macWrapWidth)
		if len(wraps) != 3 {
			t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
		}
		second := wraps[1]
		caret := (second.RuneStart + second.RuneEnd) / 2
		macSetCaret(e, leaf, caret)
		macPress(e, core.KeyBackspace, core.ModMeta)
		want := macWrapSrc[:second.RuneStart] + macWrapSrc[caret:]
		if got := e.Source(); got != want {
			t.Errorf("after Cmd+Backspace Source = %q, want %q", got, want)
		}
		if e.Selection.Focus.Offset != second.RuneStart {
			t.Errorf("after Cmd+Backspace caret = %d, want %d", e.Selection.Focus.Offset, second.RuneStart)
		}
	})
}

func TestMacCtrl_TextKeys(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))

	t.Run("ctrl A E paragraph boundaries", func(t *testing.T) {
		e, leaf, wraps := macWrappedEditor(t, macWrapSrc, macWrapWidth)
		if len(wraps) != 3 {
			t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
		}
		second := wraps[1]
		caret := (second.RuneStart + second.RuneEnd) / 2
		macSetCaret(e, leaf, caret)
		macPress(e, core.KeyA, core.ModCtrl)
		if e.Selection.Focus.Offset != 0 {
			t.Errorf("Ctrl+A offset = %d, want paragraph start 0", e.Selection.Focus.Offset)
		}

		macSetCaret(e, leaf, caret)
		macPress(e, core.KeyE, core.ModCtrl)
		if e.Selection.Focus.Offset != leaf.RuneCount() {
			t.Errorf("Ctrl+E offset = %d, want paragraph end %d", e.Selection.Focus.Offset, leaf.RuneCount())
		}
	})

	t.Run("ctrl B F one rune", func(t *testing.T) {
		e, leaf, wraps := macWrappedEditor(t, macWrapSrc, macWrapWidth)
		if len(wraps) != 3 {
			t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
		}
		second := wraps[1]
		off := (second.RuneStart + second.RuneEnd) / 2
		macSetCaret(e, leaf, off)
		macPress(e, core.KeyB, core.ModCtrl)
		if e.Selection.Focus.Offset != off-1 {
			t.Fatalf("Ctrl+B offset = %d, want %d", e.Selection.Focus.Offset, off-1)
		}
		macPress(e, core.KeyF, core.ModCtrl)
		if e.Selection.Focus.Offset != off {
			t.Fatalf("Ctrl+F offset = %d, want %d", e.Selection.Focus.Offset, off)
		}
	})

	t.Run("ctrl P N match up down", func(t *testing.T) {
		src := "above\n" + macWrapSrc + "\nbelow"
		e := NewEditorFromSource("e", src, PlainTextFlavor{})
		t.Cleanup(func() { e.Close() })
		e.Layout(render.Rect{X: 0, Y: 0, W: macWrapWidth, H: 400})
		e.focused = true
		block := e.Doc.Children()[1]
		leaf := LeavesInOrder(block)[0]
		wraps := e.layoutCache[block.NodeID()].Wraps
		if len(wraps) != 3 {
			t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
		}
		second := wraps[1]
		off := (second.RuneStart + second.RuneEnd) / 2

		macSetCaret(e, leaf, off)
		macPress(e, core.KeyArrowUp, 0)
		wantUp := e.Selection.Focus
		if wantUp.Offset == off {
			t.Fatal("Up did not move the caret; cannot compare Ctrl+P")
		}
		macSetCaret(e, leaf, off)
		macPress(e, core.KeyP, core.ModCtrl)
		if e.Selection.Focus != wantUp {
			t.Errorf("Ctrl+P = %+v, want Up result %+v", e.Selection.Focus, wantUp)
		}

		macSetCaret(e, leaf, off)
		macPress(e, core.KeyArrowDown, 0)
		wantDown := e.Selection.Focus
		if wantDown.Offset == off {
			t.Fatal("Down did not move the caret; cannot compare Ctrl+N")
		}
		macSetCaret(e, leaf, off)
		macPress(e, core.KeyN, core.ModCtrl)
		if e.Selection.Focus != wantDown {
			t.Errorf("Ctrl+N = %+v, want Down result %+v", e.Selection.Focus, wantDown)
		}
	})

	t.Run("ctrl D H delete around caret", func(t *testing.T) {
		e, leaf, wraps := macWrappedEditor(t, macWrapSrc, macWrapWidth)
		if len(wraps) != 3 {
			t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
		}
		off := wraps[1].RuneStart + 1
		macSetCaret(e, leaf, off)
		macPress(e, core.KeyD, core.ModCtrl)
		wantD := macWrapSrc[:off] + macWrapSrc[off+1:]
		if got := e.Source(); got != wantD {
			t.Errorf("after Ctrl+D Source = %q, want %q", got, wantD)
		}
		if e.Selection.Focus.Offset != off {
			t.Errorf("after Ctrl+D caret = %d, want %d", e.Selection.Focus.Offset, off)
		}

		e2, leaf2, wraps2 := macWrappedEditor(t, macWrapSrc, macWrapWidth)
		off2 := wraps2[1].RuneStart + 2
		macSetCaret(e2, leaf2, off2)
		macPress(e2, core.KeyH, core.ModCtrl)
		wantH := macWrapSrc[:off2-1] + macWrapSrc[off2:]
		if got := e2.Source(); got != wantH {
			t.Errorf("after Ctrl+H Source = %q, want %q", got, wantH)
		}
		if e2.Selection.Focus.Offset != off2-1 {
			t.Errorf("after Ctrl+H caret = %d, want %d", e2.Selection.Focus.Offset, off2-1)
		}
	})

	t.Run("ctrl K paragraph end and join", func(t *testing.T) {
		const next = "next paragraph"
		src := macWrapSrc + "\n" + next

		e, leaf, wraps := macWrappedEditor(t, src, macWrapWidth)
		if len(wraps) != 3 {
			t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
		}
		second := wraps[1]
		off := (second.RuneStart + second.RuneEnd) / 2
		macSetCaret(e, leaf, off)
		macPress(e, core.KeyK, core.ModCtrl)
		want := macWrapSrc[:off] + "\n" + next
		if got := e.Source(); got != want {
			t.Errorf("after Ctrl+K Source = %q, want %q", got, want)
		}

		e2, leaf2, _ := macWrappedEditor(t, src, macWrapWidth)
		macSetCaret(e2, leaf2, leaf2.RuneCount())
		macPress(e2, core.KeyK, core.ModCtrl)
		wantJoined := macWrapSrc + next
		if got := e2.Source(); got != wantJoined {
			t.Errorf("Ctrl+K at paragraph end Source = %q, want %q", got, wantJoined)
		}

		last := LastPosition(e2.Doc)
		e2.Selection = Range{Anchor: last, Focus: last}
		before := e2.Source()
		macPress(e2, core.KeyK, core.ModCtrl)
		if got := e2.Source(); got != before {
			t.Errorf("Ctrl+K at document end changed Source to %q", got)
		}
		if e2.Selection.Focus != last {
			t.Errorf("Ctrl+K at document end moved caret to %+v, want %+v", e2.Selection.Focus, last)
		}
	})
}

func TestMacKeys_OffMacUnchanged(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformOther))
	const src = macWrapSrc + "\nnext paragraph"
	cases := []struct {
		name string
		key  core.Key
		mods core.Modifiers
	}{
		{"Cmd+Left", core.KeyArrowLeft, core.ModMeta},
		{"Cmd+Right", core.KeyArrowRight, core.ModMeta},
		{"Cmd+Up", core.KeyArrowUp, core.ModMeta},
		{"Cmd+Down", core.KeyArrowDown, core.ModMeta},
		{"Shift+Cmd+Left", core.KeyArrowLeft, core.ModMeta | core.ModShift},
		{"Shift+Cmd+Right", core.KeyArrowRight, core.ModMeta | core.ModShift},
		{"Shift+Cmd+Up", core.KeyArrowUp, core.ModMeta | core.ModShift},
		{"Shift+Cmd+Down", core.KeyArrowDown, core.ModMeta | core.ModShift},
		{"Option+Left", core.KeyArrowLeft, core.ModAlt},
		{"Option+Right", core.KeyArrowRight, core.ModAlt},
		{"Shift+Option+Left", core.KeyArrowLeft, core.ModAlt | core.ModShift},
		{"Shift+Option+Right", core.KeyArrowRight, core.ModAlt | core.ModShift},
		{"Option+Backspace", core.KeyBackspace, core.ModAlt},
		{"Cmd+Backspace", core.KeyBackspace, core.ModMeta},
		{"Ctrl+D", core.KeyD, core.ModCtrl},
		{"Ctrl+H", core.KeyH, core.ModCtrl},
		{"Ctrl+K", core.KeyK, core.ModCtrl},
		{"Ctrl+N", core.KeyN, core.ModCtrl},
		{"Ctrl+P", core.KeyP, core.ModCtrl},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, leaf, wraps := macWrappedEditor(t, src, macWrapWidth)
			if len(wraps) != 3 {
				t.Fatalf("expected 3 wrap lines at W=%d, got %d", macWrapWidth, len(wraps))
			}
			second := wraps[1]
			off := (second.RuneStart + second.RuneEnd) / 2
			caret := macSetCaret(e, leaf, off)
			macPress(e, tc.key, tc.mods)
			if got := e.Source(); got != src {
				t.Errorf("Source = %q, want unchanged %q", got, src)
			}
			if e.Selection.Focus != caret {
				t.Errorf("focus = %+v, want unchanged %+v", e.Selection.Focus, caret)
			}
			if e.Selection.Anchor != caret {
				t.Errorf("anchor = %+v, want unchanged %+v", e.Selection.Anchor, caret)
			}
		})
	}
}

func TestMacKeys_CtrlWordMotionOnMac(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	const src = "alpha beta"
	e := NewEditorFromSource("e", src, PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	e.focused = true
	leaf := LeavesInOrder(e.Doc)[0]
	macSetCaret(e, leaf, len(src))
	macPress(e, core.KeyArrowLeft, core.ModCtrl)
	if e.Selection.Focus.Offset != 6 {
		t.Errorf("Ctrl+Left offset = %d, want previous word boundary 6", e.Selection.Focus.Offset)
	}
}
