package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestToolbarTooltips_ShowPlatformShortcut(t *testing.T) {
	cases := []struct {
		name     string
		platform core.Platform
		bold     string
		strike   string
		redo     string
	}{
		{"Mac", core.PlatformMac, "Bold (⌘B)", "Strike (⇧⌘X)", "Redo (⌘Y)"},
		{"Other", core.PlatformOther, "Bold (Ctrl+B)", "Strike (Ctrl+Shift+X)", "Redo (Ctrl+Y)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Cleanup(core.SetPlatformForTest(c.platform))
			e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
			defer e.Close()
			e.OnSave = func(string, string) {}
			tb := NewEditorToolbar(e)

			if got := btnForLabel(tb, "Bold").Tooltip; got != c.bold {
				t.Errorf("Bold tooltip = %q, want %q", got, c.bold)
			}
			if got := btnForLabel(tb, "Strike").Tooltip; got != c.strike {
				t.Errorf("Strike tooltip = %q, want %q", got, c.strike)
			}
			if got := btnForLabel(tb, "Redo").Tooltip; got != c.redo {
				t.Errorf("Redo tooltip = %q, want %q", got, c.redo)
			}
			if got := btnForLabel(tb, "Underline").Tooltip; got != "Underline" {
				t.Errorf("Underline tooltip = %q, want %q", got, "Underline")
			}
		})
	}
}

func TestCommandShortcutsMatchKeymap(t *testing.T) {
	type flavor interface {
		Commands() []Command
		Keymap() Keymap
	}
	flavors := []flavor{MarkdownFlavor{}, RichTextFlavor{}}
	for _, f := range flavors {
		for _, cmd := range f.Commands() {
			if cmd.ShortcutKey == core.KeyNone {
				continue
			}
			found := false
			for _, b := range f.Keymap() {
				if b.Key == cmd.ShortcutKey && b.Mods == cmd.ShortcutMods {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("command %q shortcut %v/%v has no matching keymap binding", cmd.Label, cmd.ShortcutKey, cmd.ShortcutMods)
			}
		}
	}
}
