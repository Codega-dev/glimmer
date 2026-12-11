package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// tipRootH leaves room below the button for a hover-leave point.
const tipRootH = 200

// tipHost puts btn at the top of a w-wide vertical container, so the cursor
// can move off it onto the container below.
func tipHost(btn *inputs.Button) *inputs.Container {
	root := inputs.NewContainer("tip-root")
	root.SetLayout(layout.NewVerticalLayout(0))
	root.AddChild(btn)
	return root
}

// updateTree advances one frame of per-widget Update (the app loop's job;
// RunGesture only dispatches input and paints).
func updateTree(w core.Widget) {
	w.Update()
	for _, c := range w.Children() {
		updateTree(c)
	}
}

// hoverRun drives hover onto btn for hold frames, then off it for one frame,
// through the scripted input source. It returns, per frame, the text of the
// hosted tooltip when it is visible ("" when nothing shows).
func hoverRun(t *testing.T, root core.Widget, btn *inputs.Button, w, hold int) []string {
	t.Helper()
	d, si := gestureEnv(t)
	var shown []string
	observe := func(f testutil.Frame) {
		updateTree(f.Root)
		text := ""
		if tip := inputs.ButtonHostedTip(btn); tip != nil && tip.Visible() {
			text = tip.Text
		}
		shown = append(shown, text)
	}
	// Lay out first so the hover point lands on the button.
	root.Layout(render.Rect{W: w, H: tipRootH})
	b := btn.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	problems := testutil.RunGesture(t, root, w, tipRootH, testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: cx, Y: cy, Frames: hold},
		{Kind: testutil.GestureMove, X: cx, Y: tipRootH - 2},
	}}, observe, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	return shown
}

// hoverShows runs a long hover and reports the text shown at its end.
func hoverShows(t *testing.T, root core.Widget, btn *inputs.Button, w int) string {
	t.Helper()
	shown := hoverRun(t, root, btn, w, 45)
	return shown[len(shown)-2]
}

func TestButtonTooltip_ShownAfterHoverDelayAndHiddenOnLeave(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("save", "Save")
	root := tipHost(btn)
	btn.SetTooltip("Save the file")
	tip := inputs.ButtonHostedTip(btn)
	if tip == nil {
		t.Fatal("SetTooltip(non-empty) hosted no tooltip")
	}
	shown := hoverRun(t, root, btn, 200, tip.HoverDelay+10)
	if shown[0] != "" || shown[tip.HoverDelay/2] != "" {
		t.Errorf("tooltip shown before the hover delay: %q", shown[:tip.HoverDelay/2+1])
	}
	if got := shown[len(shown)-2]; got != "Save the file" {
		t.Errorf("after the hover delay the tooltip shows %q, want %q", got, "Save the file")
	}
	if got := shown[len(shown)-1]; got != "" {
		t.Errorf("after leaving, the tooltip still shows %q", got)
	}
}

func TestButtonTooltip_TextFollowsSetTooltip(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("save", "Save")
	root := tipHost(btn)
	btn.SetTooltip("Save")
	btn.SetTooltip("Save all files")
	if got := hoverShows(t, root, btn, 200); got != "Save all files" {
		t.Errorf("hover shows %q, want the latest SetTooltip text", got)
	}
}

func TestButtonTooltip_ClearedShowsNothing(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("save", "Save")
	root := tipHost(btn)
	btn.SetTooltip("Save the file")
	btn.SetTooltip("")
	if got := hoverShows(t, root, btn, 200); got != "" {
		t.Errorf("SetTooltip(\"\") still shows %q on hover", got)
	}
}

func TestButtonTooltip_NeverSetHostsNoTooltip(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("save", "Save")
	root := tipHost(btn)
	if got := hoverShows(t, root, btn, 200); got != "" {
		t.Errorf("a button without Tooltip shows %q on hover", got)
	}
	if inputs.ButtonHostedTip(btn) != nil {
		t.Error("a button that never set Tooltip created a tooltip object")
	}
	btn.SetTooltip("")
	if inputs.ButtonHostedTip(btn) != nil {
		t.Error("SetTooltip(\"\") on a fresh button created a tooltip object")
	}
}

// A truncated label already hosts the overflow tooltip; the declared text
// takes it over, so the one tooltip shows Tooltip, not the full label.
func TestButtonTooltip_DeclaredWinsOverTruncatedLabel(t *testing.T) {
	inputs.PlainFaceTheme(t)
	label := "Export every selected record to a spreadsheet"
	btn := inputs.NewButton("export", label)
	root := tipHost(btn)
	btn.Truncate = inputs.TruncateEllipsis
	btn.SetTooltip("Export")
	got := hoverShows(t, root, btn, 160)
	if !inputs.ButtonLabelDropped(btn) {
		t.Fatalf("precondition: the label should be ellipsized at %dpx", btn.Bounds().W)
	}
	if got != "Export" {
		t.Errorf("truncated button hover shows %q, want the declared %q", got, "Export")
	}
	tips := 0
	for _, c := range btn.Children() {
		if _, ok := c.(*inputs.ToolTip); ok {
			tips++
		}
	}
	if tips != 1 {
		t.Errorf("truncated button with Tooltip hosts %d tooltips, want exactly one", tips)
	}
	// Without the declared text the same button explains its label.
	btn.SetTooltip("")
	if got := hoverShows(t, root, btn, 160); got != label {
		t.Errorf("truncated button without Tooltip shows %q, want the full label", got)
	}
}

func TestButtonTooltip_IconVariantWithEmptyText(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("undo", "")
	root := tipHost(btn)
	catalog.ApplyVariant(btn, "Button", "Icon")
	btn.IconName = theme.IconUndo
	btn.Tooltip = "Undo" // the direct field write a generated Build() emits
	if got := hoverShows(t, root, btn, 200); got != "Undo" {
		t.Errorf("icon button hover shows %q, want %q", got, "Undo")
	}
}

func TestButtonTooltip_DisabledStillExplains(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("save", "Save")
	root := tipHost(btn)
	btn.SetEnabled(false)
	btn.SetTooltip("Nothing to save")
	if got := hoverShows(t, root, btn, 200); got != "Nothing to save" {
		t.Errorf("disabled button hover shows %q, want its Tooltip", got)
	}
}

func TestButtonTooltip_SurvivesThemeSwitch(t *testing.T) {
	overlayTheme(t)
	btn := inputs.NewButton("save", "")
	root := tipHost(btn)
	catalog.ApplyVariant(btn, "Button", "Close")
	btn.SetTooltip("Close panel")
	if got := hoverShows(t, root, btn, 200); got != "Close panel" {
		t.Fatalf("light theme: hover shows %q", got)
	}
	theme.SetTheme(themes.Dark())
	if got := hoverShows(t, root, btn, 200); got != "Close panel" {
		t.Errorf("dark theme: hover shows %q, want the tooltip kept", got)
	}
	theme.SetTheme(themes.Light())
	if got := hoverShows(t, root, btn, 200); got != "Close panel" {
		t.Errorf("back to light: hover shows %q, want the tooltip kept", got)
	}
}
