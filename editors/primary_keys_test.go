package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestPrimaryKeys_UndoRedo(t *testing.T) {
	// Mac: Cmd (Meta) drives undo/redo; Ctrl does nothing.
	t.Run("mac", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformMac)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "", MarkdownFlavor{})
		defer e.Close()
		e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
		e.focused = true
		for _, r := range "abc" {
			e.OnTextInput(r)
		}
		if got := e.Source(); got != "abc" {
			t.Fatalf("typed Source = %q", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta})
		if got := e.Source(); got != "" {
			t.Fatalf("Cmd+Z Source = %q, want empty", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta | core.ModShift})
		if got := e.Source(); got != "abc" {
			t.Fatalf("Cmd+Shift+Z Source = %q, want abc", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta})
		if got := e.Source(); got != "" {
			t.Fatalf("Cmd+Z Source = %q, want empty", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyY, Modifiers: core.ModMeta})
		if got := e.Source(); got != "abc" {
			t.Fatalf("Cmd+Y Source = %q, want abc", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl})
		if got := e.Source(); got != "abc" {
			t.Fatalf("Ctrl+Z changed Source to %q, want abc", got)
		}
	})

	// Other: Ctrl drives undo/redo; Meta does nothing.
	t.Run("other", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformOther)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "", MarkdownFlavor{})
		defer e.Close()
		e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
		e.focused = true
		for _, r := range "abc" {
			e.OnTextInput(r)
		}
		if got := e.Source(); got != "abc" {
			t.Fatalf("typed Source = %q", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl})
		if got := e.Source(); got != "" {
			t.Fatalf("Ctrl+Z Source = %q, want empty", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl | core.ModShift})
		if got := e.Source(); got != "abc" {
			t.Fatalf("Ctrl+Shift+Z Source = %q, want abc", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl})
		if got := e.Source(); got != "" {
			t.Fatalf("Ctrl+Z Source = %q, want empty", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyY, Modifiers: core.ModCtrl})
		if got := e.Source(); got != "abc" {
			t.Fatalf("Ctrl+Y Source = %q, want abc", got)
		}
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta})
		if got := e.Source(); got != "abc" {
			t.Fatalf("Meta+Z changed Source to %q, want abc", got)
		}
	})
}

func selectAllText(e *Editor) {
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
	}
}

func TestPrimaryKeys_MarkdownMarks(t *testing.T) {
	run := func(t *testing.T, primary core.Modifiers) {
		e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
		defer e.Close()
		selectAllText(e)
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyB, Modifiers: primary})
		if got := e.Source(); got != "**abc**" {
			t.Fatalf("bold Source = %q, want **abc**", got)
		}
		selectAllText(e)
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyB, Modifiers: primary})
		if got := e.Source(); got != "abc" {
			t.Fatalf("bold toggle-off Source = %q, want abc", got)
		}

		selectAllText(e)
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyI, Modifiers: primary})
		if got := e.Source(); got != "*abc*" {
			t.Fatalf("italic Source = %q, want *abc*", got)
		}

		// fresh editor for code
		e2 := NewEditorFromSource("e2", "abc", MarkdownFlavor{})
		defer e2.Close()
		selectAllText(e2)
		e2.OnKeyDown(&core.KeyEvent{Key: core.KeyE, Modifiers: primary})
		if got := e2.Source(); got != "`abc`" {
			t.Fatalf("code Source = %q, want `abc`", got)
		}

		e3 := NewEditorFromSource("e3", "abc", MarkdownFlavor{})
		defer e3.Close()
		selectAllText(e3)
		e3.OnKeyDown(&core.KeyEvent{Key: core.KeyX, Modifiers: primary | core.ModShift})
		if got := e3.Source(); got != "~~abc~~" {
			t.Fatalf("strike Source = %q, want ~~abc~~", got)
		}
	}

	t.Run("mac", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformMac)
		t.Cleanup(restore)
		run(t, core.ModMeta)
	})
	t.Run("other", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformOther)
		t.Cleanup(restore)
		run(t, core.ModCtrl)
	})
}

func TestPrimaryKeys_RichTextMarks(t *testing.T) {
	restore := core.SetPlatformForTest(core.PlatformMac)
	t.Cleanup(restore)
	e := NewEditorFromSource("e", "abc", RichTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 3},
	}
	e.OnKeyDown(&core.KeyEvent{Key: core.KeyB, Modifiers: core.ModMeta})
	leaves := LeavesInOrder(e.Doc)
	gotBold := false
	for _, l := range leaves {
		if v, _ := l.Attr("bold").(bool); v {
			gotBold = true
		}
	}
	if !gotBold {
		t.Fatal("Cmd+B did not set bold")
	}

	// italic
	e2 := NewEditorFromSource("e2", "abc", RichTextFlavor{})
	defer e2.Close()
	leaf2 := LeavesInOrder(e2.Doc)[0]
	e2.Selection = Range{Anchor: Position{NodeID: leaf2.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf2.NodeID(), Offset: 3}}
	e2.OnKeyDown(&core.KeyEvent{Key: core.KeyI, Modifiers: core.ModMeta})
	gotItalic := false
	for _, l := range LeavesInOrder(e2.Doc) {
		if v, _ := l.Attr("italic").(bool); v {
			gotItalic = true
		}
	}
	if !gotItalic {
		t.Fatal("Cmd+I did not set italic")
	}

	// underline
	e3 := NewEditorFromSource("e3", "abc", RichTextFlavor{})
	defer e3.Close()
	leaf3 := LeavesInOrder(e3.Doc)[0]
	e3.Selection = Range{Anchor: Position{NodeID: leaf3.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf3.NodeID(), Offset: 3}}
	e3.OnKeyDown(&core.KeyEvent{Key: core.KeyU, Modifiers: core.ModMeta})
	gotUnderline := false
	for _, l := range LeavesInOrder(e3.Doc) {
		if v, _ := l.Attr("underline").(bool); v {
			gotUnderline = true
		}
	}
	if !gotUnderline {
		t.Fatal("Cmd+U did not set underline")
	}
}

func TestPrimaryKeys_FindOpens(t *testing.T) {
	t.Run("mac", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformMac)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
		defer e.Close()
		e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyF, Modifiers: core.ModMeta})
		if !e.findActive() {
			t.Fatal("Cmd+F did not open find bar")
		}
	})
	t.Run("other", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformOther)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
		defer e.Close()
		e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
		e.OnKeyDown(&core.KeyEvent{Key: core.KeyF, Modifiers: core.ModCtrl})
		if !e.findActive() {
			t.Fatal("Ctrl+F did not open find bar")
		}
	})
}

func TestPrimaryKeys_CaretMotionStaysCtrl(t *testing.T) {
	restore := core.SetPlatformForTest(core.PlatformOther)
	t.Cleanup(restore)
	e := NewEditorFromSource("e", "foo bar", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
	// caret at end
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}, Focus: Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}}
	e.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft, Modifiers: core.ModCtrl})
	if got := e.Selection.Focus.Offset; got != 4 {
		t.Fatalf("Ctrl+Left offset = %d, want 4", got)
	}
	e.OnKeyDown(&core.KeyEvent{Key: core.KeyHome, Modifiers: core.ModCtrl})
	if got := e.Selection.Focus.Offset; got != 0 {
		t.Fatalf("Ctrl+Home offset = %d, want 0", got)
	}
}

func TestPrimaryKeys_PrimaryClickFollowsLink(t *testing.T) {
	clickWithMods := func(t *testing.T, plat core.Platform, mods core.Modifiers) {
		restore := core.SetPlatformForTest(plat)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "[x](https://example.test)", MarkdownFlavor{})
		defer e.Close()
		e.SetEditable(true)
		e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
		e.Draw(core.NewOffscreenSurface(320, 120))
		if len(e.linkRegions) == 0 {
			t.Fatal("no link regions")
		}
		r := e.linkRegions[0].rect
		n := 0
		e.SubscribeLinkActivated(func(core.LinkTarget) { n++ })

		// plain click fires nothing
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: e.Bounds().X + r.X + r.W/2, Y: e.Bounds().Y + r.Y + r.H/2}}
		e.OnMouseDown(ev)
		if n != 0 {
			t.Fatalf("plain click fired %d, want 0", n)
		}

		// primary click fires once
		ev2 := &core.MouseEvent{Button: core.MouseButtonLeft, Modifiers: mods, Pos: render.Point{X: e.Bounds().X + r.X + r.W/2, Y: e.Bounds().Y + r.Y + r.H/2}}
		e.OnMouseDown(ev2)
		if n != 1 {
			t.Fatalf("primary click fired %d, want 1", n)
		}
	}

	t.Run("mac", func(t *testing.T) {
		clickWithMods(t, core.PlatformMac, core.ModMeta)
	})
	t.Run("other", func(t *testing.T) {
		clickWithMods(t, core.PlatformOther, core.ModCtrl)
	})
}

func TestPrimaryKeys_ClaimsChord(t *testing.T) {
	t.Run("mac", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformMac)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
		defer e.Close()
		if !e.ClaimsChord(core.KeyF, core.ModMeta) {
			t.Error("mac: should claim Cmd+F")
		}
		if !e.ClaimsChord(core.KeyB, core.ModMeta) {
			t.Error("mac: should claim Cmd+B")
		}
		if !e.ClaimsChord(core.KeyZ, core.ModMeta|core.ModShift) {
			t.Error("mac: should claim Cmd+Shift+Z")
		}
		if e.ClaimsChord(core.KeyS, core.ModCtrl) {
			t.Error("mac: should not claim Ctrl+S")
		}
		for _, k := range []core.Key{core.KeyR, core.KeyL, core.KeyP} {
			if e.ClaimsChord(k, core.ModPrimary) {
				t.Errorf("mac: should not claim Primary+%v", k)
			}
		}
		if e.ClaimsChord(core.KeyEqual, core.ModPrimary) {
			t.Error("mac: should not claim Primary+=")
		}
		if e.ClaimsChord(core.KeyF5, 0) {
			t.Error("mac: should not claim F5")
		}
	})
	t.Run("other", func(t *testing.T) {
		restore := core.SetPlatformForTest(core.PlatformOther)
		t.Cleanup(restore)
		e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
		defer e.Close()
		if !e.ClaimsChord(core.KeyF, core.ModCtrl) {
			t.Error("other: should claim Ctrl+F")
		}
		for _, k := range []core.Key{core.KeyR, core.KeyL, core.KeyP} {
			if e.ClaimsChord(k, core.ModPrimary) {
				t.Errorf("other: should not claim Primary+%v", k)
			}
		}
		if e.ClaimsChord(core.KeyEqual, core.ModPrimary) {
			t.Error("other: should not claim Primary+=")
		}
		if e.ClaimsChord(core.KeyF5, 0) {
			t.Error("other: should not claim F5")
		}
	})
}

func TestPrimaryKeys_NoOSReservedChords(t *testing.T) {
	reserved := map[core.Key]bool{
		core.KeyQ: true, core.KeyW: true, core.KeyH: true,
		core.KeyM: true, core.KeyT: true, core.KeyN: true,
	}
	keymaps := []Keymap{defaultEditorKeymap, MarkdownFlavor{}.Keymap(), RichTextFlavor{}.Keymap()}
	for _, km := range keymaps {
		for _, b := range km {
			if b.Mods&(core.ModPrimary|core.ModCtrl|core.ModMeta) == 0 {
				continue
			}
			if reserved[b.Key] {
				t.Errorf("reserved chord %v with mods %v", b.Key, b.Mods)
			}
		}
	}
}

func TestPrimaryKeys_MacKeymapOnlyOnMac(t *testing.T) {
	saved := macEditorKeymap
	t.Cleanup(func() { macEditorKeymap = saved })
	macEditorKeymap = Keymap{{Key: core.KeyP, Mods: core.ModCtrl, Run: func(e *Editor) bool { return true }}}

	e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
	defer e.Close()

	restore := core.SetPlatformForTest(core.PlatformMac)
	if !e.ClaimsChord(core.KeyP, core.ModCtrl) {
		t.Error("on Mac, macEditorKeymap binding should be claimed")
	}
	restore()

	restore2 := core.SetPlatformForTest(core.PlatformOther)
	if e.ClaimsChord(core.KeyP, core.ModCtrl) {
		t.Error("off Mac, macEditorKeymap binding should not be claimed")
	}
	restore2()
}
