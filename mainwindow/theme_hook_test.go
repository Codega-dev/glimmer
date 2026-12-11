package mainwindow

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// repaintCounter counts the Repaint calls it receives, so a test can tell how
// many times a theme-change hook actually invalidated a given root.
type repaintCounter struct {
	*core.BaseWidget
	count int
}

func newRepaintCounter(id string) *repaintCounter {
	w := &repaintCounter{BaseWidget: core.NewBaseWidget(id)}
	w.SetSelf(w)
	return w
}

func (w *repaintCounter) Repaint() {
	w.count++
	w.BaseWidget.Repaint()
}

// TestNewMainWindow_TwiceDoesNotAccumulateHooks is the regression for the old
// permanent theme.RegisterThemeChangeHook: building a second MainWindow used
// to leave the first one's hook (and its root) reachable forever, so a single
// SetTheme would invalidate every root ever built in the process, not just the
// live ones. With the cancellable SubscribeThemeChange each window's hook
// fires exactly once per SetTheme, independent of how many other windows
// exist.
func TestNewMainWindow_TwiceDoesNotAccumulateHooks(t *testing.T) {
	root1 := newRepaintCounter("root1")
	root2 := newRepaintCounter("root2")
	m1 := NewMainWindow(root1)
	m2 := NewMainWindow(root2)
	t.Cleanup(m1.Close)
	t.Cleanup(m2.Close)

	theme.SetTheme(&theme.Theme{})

	if root1.count != 1 {
		t.Fatalf("root1 invalidated %d times by one SetTheme, want 1", root1.count)
	}
	if root2.count != 1 {
		t.Fatalf("root2 invalidated %d times by one SetTheme, want 1", root2.count)
	}
}

// TestMainWindow_Close_StopsThemeInvalidation verifies Close cancels the
// window's theme-change subscription, so a host that replaces its MainWindow
// after calling Close does not keep the old root reachable from theme.
func TestMainWindow_Close_StopsThemeInvalidation(t *testing.T) {
	root := newRepaintCounter("root")
	m := NewMainWindow(root)
	m.Close()

	theme.SetTheme(&theme.Theme{})

	if root.count != 0 {
		t.Fatalf("root invalidated %d times after Close, want 0", root.count)
	}
}
