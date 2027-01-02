package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
)

// checkOpensOnScreen shows w in a dialog on a screen of 1400x900 and checks that
// each of open puts its own dialog on that screen, not in the card of the first.
func checkOpensOnScreen(t *testing.T, w core.Widget, open map[string]func()) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachOverlayLayer(overlay.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	host := dialogs.NewDialog("host")
	host.SetContent(w)
	host.Show(1400, 900)
	for name, fn := range open {
		fn()
		shown := overlay.Widgets()
		top, ok := shown[len(shown)-1].(interface {
			ScreenSize() (w, h int)
			Close()
		})
		if !ok || len(shown) != 2 {
			t.Errorf("%s: %d dialogs are shown, want 2", name, len(shown))
			continue
		}
		if w, h := top.ScreenSize(); w != 1400 || h != 900 {
			t.Errorf("%s: opened on a screen of %dx%d", name, w, h)
		}
		top.Close()
	}
}

func TestFileExplorer_DialogsOpenOnTheScreenFromADialog(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	fe.OnRename = func(FileEntry, string) error { return nil }
	fe.OnDelete = func([]FileEntry) error { return nil }
	fe.OnNewFile = func(string, string) error { return nil }
	fe.Select(fe.VisibleNodes()[1])
	checkOpensOnScreen(t, fe, map[string]func(){
		"rename":   fe.beginRename,
		"delete":   fe.deleteSelection,
		"new file": fe.PromptNewFile,
	})
}
