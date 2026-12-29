package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// TestPasteAsPlainText: the key takes the text of the clipboard and nothing else of it.
func TestPasteAsPlainText(t *testing.T) {
	for _, c := range []struct {
		name     string
		platform core.Platform
		mods     core.Modifiers
		pasted   bool
	}{
		{"the platform's key", core.PlatformOther, core.ModCtrl | core.ModShift, true},
		{"a browser's on a Mac", core.PlatformMac, core.ModMeta | core.ModShift, true},
		{"a Mac's own", core.PlatformMac, core.ModMeta | core.ModShift | core.ModAlt, true},
		{"a Mac's own elsewhere", core.PlatformOther, core.ModCtrl | core.ModShift | core.ModAlt, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Cleanup(core.SetPlatformForTest(c.platform))
			e := newExploratoryEditor(t, "one  two")
			caretAfter(t, e, "one ")
			putHTML(t, "*plain*\ntext", "<h1>rich</h1><p><b>text</b></p>")
			pressKey(e, core.KeyV, c.mods)
			want := "one two"
			if c.pasted {
				want = "one *plain* text two"
			}
			if got := strings.Join(strings.Fields(PlainTextFlavor{}.Serialize(e.Doc)), " "); got != want {
				t.Errorf("the text is %q, want %q", got, want)
			}
		})
	}
	t.Run("a read-only editor", func(t *testing.T) {
		e := newExploratoryEditor(t, "one")
		e.SetEditable(false)
		putHTML(t, "two", "<b>two</b>")
		pressKey(e, core.KeyV, core.ModCtrl|core.ModShift)
		if e.Source() != "one" {
			t.Errorf("source %q", e.Source())
		}
	})
	t.Run("text that this program copied", func(t *testing.T) {
		e := newExploratoryEditor(t, "**bold**")
		pressKey(e, core.KeyA, core.ModCtrl)
		clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
		t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
		pressKey(e, core.KeyC, core.ModCtrl)
		pressKey(e, core.KeyV, core.ModCtrl|core.ModShift)
		if got := e.Source(); !strings.Contains(got, `\*\*bold\*\*`) { // its source, as text
			t.Errorf("source %q", got)
		}
	})
}
