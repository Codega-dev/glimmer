package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// primaryClickRig builds an explorer over the temp fixture and returns a
// left-click helper. Row geometry mirrors the multi-select test's rig:
// rows are 0=root, 1=sub, 2=a.txt, 3=b.txt.
func primaryClickRig(t *testing.T) (*FileExplorer, func(row int, mods core.Modifiers)) {
	t.Helper()
	fe, _ := newExplorerOnTempTree(t)
	rowY := func(i int) int { return fe.Bounds().Y + fe.RowOffset + i*fe.RowHeightPx() + 5 }
	clickAt := func(row int, mods core.Modifiers) {
		fe.handleMouseDown(&core.MouseEvent{
			Pos:       render.Point{X: fe.Bounds().X + 100, Y: rowY(row)},
			Button:    core.MouseButtonLeft,
			Modifiers: mods,
		})
	}
	return fe, clickAt
}

// TestFileExplorer_PrimaryClickTogglesSelection proves primary+click is the
// platform chord: Cmd+click toggles a row on macOS, Ctrl+click elsewhere,
// and the "wrong" modifier is inert on each platform.
func TestFileExplorer_PrimaryClickTogglesSelection(t *testing.T) {
	cases := []struct {
		name     string
		platform core.Platform
		primary  core.Modifiers
		wrong    core.Modifiers
	}{
		{"mac", core.PlatformMac, core.ModMeta, core.ModCtrl},
		{"other", core.PlatformOther, core.ModCtrl, core.ModMeta},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(core.SetPlatformForTest(tc.platform))
			fe, clickAt := primaryClickRig(t)

			selectByRow(fe, 1)
			// The non-primary modifier is not a chord on this platform, so the
			// click falls through to the plain-click branch: it replaces the
			// selection instead of toggling.
			clickAt(2, tc.wrong)
			if got := selectedRows(fe); !(len(got) == 1 && got[0] == 2) {
				t.Fatalf("%s: wrong modifier click should act as a plain click: rows=%v", tc.name, got)
			}
			selectByRow(fe, 1)
			clickAt(2, tc.primary)
			if got := selectedRows(fe); !(len(got) == 2 && got[0] == 1 && got[1] == 2) {
				t.Fatalf("%s: primary+click row 2 should add it: rows=%v", tc.name, got)
			}
			clickAt(2, tc.primary)
			if got := selectedRows(fe); !(len(got) == 1 && got[0] == 1) {
				t.Fatalf("%s: second primary+click row 2 should toggle it off: rows=%v", tc.name, got)
			}
		})
	}
}

// TestFileExplorer_PrimaryASelectsAll proves Cmd+A selects every visible
// row on macOS and Ctrl+A elsewhere, and that the non-primary modifier does
// not fire the chord on the platform it is not.
func TestFileExplorer_PrimaryASelectsAll(t *testing.T) {
	cases := []struct {
		name     string
		platform core.Platform
		primary  core.Modifiers
		wrong    core.Modifiers
	}{
		{"mac", core.PlatformMac, core.ModMeta, core.ModCtrl},
		{"other", core.PlatformOther, core.ModCtrl, core.ModMeta},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(core.SetPlatformForTest(tc.platform))
			fe, _ := primaryClickRig(t)

			fe.handleExplorerKey(&core.KeyEvent{Key: core.KeyA, Modifiers: tc.wrong})
			if got := fe.SelectionCount(); got != 0 {
				t.Fatalf("%s: wrong modifier must not select all; got %d selected", tc.name, got)
			}
			fe.handleExplorerKey(&core.KeyEvent{Key: core.KeyA, Modifiers: tc.primary})
			if got := fe.SelectionCount(); got != len(fe.VisibleNodes()) {
				t.Fatalf("%s: primary+A should select all %d rows; got %d",
					tc.name, len(fe.VisibleNodes()), got)
			}
		})
	}
}
