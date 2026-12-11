package inputs

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// registerBigPalette installs a swatch set large enough to make the picker body
// taller than a normal viewport, the way a full theme's palettes do live.
func registerBigPalette(t *testing.T) {
	t.Helper()
	big := make([]theme.Swatch, 60)
	for i := range big {
		big[i] = theme.Swatch{
			Name:  fmt.Sprintf("c%d", i),
			Group: fmt.Sprintf("g%d", i/6),
			Color: color.RGBA{R: uint8(i * 4), G: 0x40, B: 0x80, A: 0xff},
		}
	}
	theme.RegisterPalette("ReproBig", func() theme.Palette {
		return theme.Palette{Name: "ReproBig", Swatches: big}
	})
	t.Cleanup(func() { theme.UnregisterPalette("ReproBig") })
}

func openPickerFromSwatch(t *testing.T, d *dispatch.Dispatcher, root core.Widget, cf *ColorField) {
	t.Helper()
	sb := cf.swatch.Bounds()
	swPt := render.ScreenPoint{X: sb.X + sb.W/2, Y: sb.Y + sb.H/2}
	d.SimulateClick(root, core.MouseButtonLeft, swPt, core.Modifiers(0), time.Now())
	if !cf.DialogOpen() {
		t.Fatal("swatch click should open the picker")
	}
}

// TestColorField_PickerActionsStayOnScreen is the regression for the
// "dialog won't close / hangs" report: a tall swatch grid must not push the
// picker's Cancel/Apply band off the viewport. A non-scrollable dialog centres
// its overflow, sliding the pinned action band off the bottom edge; scrollable
// caps the body to the screen and keeps title + actions on-screen.
func TestColorField_PickerActionsStayOnScreen(t *testing.T) {
	registerBigPalette(t)

	pd := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(pd) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	const screenW, screenH = 1280, 720
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: screenW, H: screenH})

	cf := NewColorField("cf")
	root.AddChild(cf)
	cf.Layout(render.Rect{X: 20, Y: 20, W: 200, H: 48})

	openPickerFromSwatch(t, d, root, cf)
	// The Themes tab's tall swatch grid drives the dialog height; re-show so it
	// re-measures against the active tab.
	cf.picker.selectTab(pickerTabThemes)
	cf.picker.dialog.Show(screenW, screenH)

	db := cf.picker.dialog.Bounds()
	ab := cf.picker.dialog.Actions[len(cf.picker.dialog.Actions)-1].Bounds()
	if db.Y < 0 || db.Y+db.H > screenH {
		t.Errorf("dialog extends past screen: bounds %+v, screenH=%d", db, screenH)
	}
	if ab.Y < 0 || ab.Y+ab.H > screenH {
		t.Errorf("Apply button off-screen: bounds %+v, screenH=%d — user cannot close the dialog", ab, screenH)
	}
}

// TestColorField_PickerApplyCommitsAndCloses drives the full close path through
// the dispatcher on a tall picker: clicking Apply must commit the chosen value
// and dismiss the dialog.
func TestColorField_PickerApplyCommitsAndCloses(t *testing.T) {
	registerBigPalette(t)

	pd := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(pd) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	const screenW, screenH = 1280, 720
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: screenW, H: screenH})

	cf := NewColorField("cf")
	root.AddChild(cf)
	cf.Layout(render.Rect{X: 20, Y: 20, W: 200, H: 48})

	var committed int
	cf.SubscribeValueChanged(func(string) { committed++ })

	openPickerFromSwatch(t, d, root, cf)
	// Change the working colour so Apply has something to commit.
	cf.picker.chooser.SetColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff})

	applyBtn := cf.picker.dialog.Actions[len(cf.picker.dialog.Actions)-1].Bounds()
	applyPt := render.ScreenPoint{X: applyBtn.X + applyBtn.W/2, Y: applyBtn.Y + applyBtn.H/2}
	d.SimulateClick(root, core.MouseButtonLeft, applyPt, core.Modifiers(0), time.Now())

	if cf.DialogOpen() {
		t.Fatal("clicking Apply should close the picker")
	}
	if committed == 0 {
		t.Error("Apply should commit the edited colour")
	}
	if got := cf.Color(); got.R != 0x12 || got.G != 0x34 || got.B != 0x56 {
		t.Errorf("Apply did not change the value: got %+v", got)
	}
}

// TestColorField_PickerHasThemesTab pins that the palette (Themes) tab is
// available by default — the token-linking surface must stay reachable.
func TestColorField_PickerHasThemesTab(t *testing.T) {
	registerBigPalette(t)
	pd := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(pd) })
	d := dispatch.ActiveDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 1280, H: 720})
	cf := NewColorField("cf")
	root.AddChild(cf)
	cf.Layout(render.Rect{X: 20, Y: 20, W: 200, H: 48})

	openPickerFromSwatch(t, d, root, cf)
	if cf.picker.tabview.RailLen() != 2 {
		t.Fatal("the picker must offer a Themes tab for token linking")
	}
}

// TestColorField_LinkedFieldDoesNotReenterThemeRebuild is the regression for the
// theme-editor freeze: a token-bound field whose `changed` handler rebuilds the
// theme (as the theme page does via themestate) used to re-enter without end —
// the rebuild re-fired the token hook, which re-published `changed`, which
// rebuilt again. The hook now stays silent unless the token's resolved colour
// actually moves, so a rebuild that leaves it unchanged terminates the chain.
func TestColorField_LinkedFieldDoesNotReenterThemeRebuild(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:     color.RGBA{R: 0x30, G: 0x60, B: 0x90, A: 0xff},
		SpacingBase: 4,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	ref := theme.EncodeColorRef(theme.ThemePaletteName, "Primary")
	if _, ok := theme.ResolveColorRef(ref); !ok {
		t.Skip("token does not resolve under the minimal theme")
	}

	cf := NewColorField("cf")
	// Binding a token registers a global theme-change hook; drop the binding at
	// test end so it can't outlive the test and fire (referencing this t) during
	// a later one. Registered after the theme-restore cleanup so it runs first.
	t.Cleanup(func() { cf.SetColor(color.RGBA{A: 0xff}) })

	// Mimic the theme editor: committing a colour rebuilds and reinstalls the
	// active theme. The tokens don't change here, so the linked field's hook must
	// not treat the rebuild as an edit and echo it back — that is the loop.
	var calls int
	var runaway bool
	unsub := cf.SubscribeChanged(func(color.RGBA) {
		calls++
		if calls > 50 {
			runaway = true
			return
		}
		theme.SetTheme(theme.Active())
	})
	defer unsub()

	cf.SetColorRef(ref) // link the field → one commit → editor rebuilds once
	if runaway {
		t.Fatal("runaway: token hook re-enters the theme rebuild")
	}
	if calls == 0 {
		t.Fatal("linking should notify subscribers once")
	}
}
