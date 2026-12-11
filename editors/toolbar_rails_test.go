package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestToolbar_RailsMirrorRuns pins the section structure: one MultiToggle
// ButtonGroup section per separator-delimited run of button commands,
// dividers between runs, custom widgets mounted as embedded sections —
// with btns mirroring cmds 1:1 (nil for separators).
func TestToolbar_RailsMirrorRuns(t *testing.T) {
	e := NewEditorFromSource("e", "**bold** plain", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	if len(tb.rails) == 0 {
		t.Fatal("no rails built")
	}
	wantGap := themedToolbar().ButtonGap
	seenRails := map[*inputs.ButtonGroup]bool{}
	for i, cmd := range tb.cmds {
		switch {
		case cmd.Separator:
			if tb.railOfCmd[i] != -1 {
				t.Errorf("cmd %d (separator) has rail %d, want none", i, tb.railOfCmd[i])
			}
			if tb.btns[i] != nil {
				t.Errorf("cmd %d (separator) built %T, want nil", i, tb.btns[i])
			}
		case cmd.Widget != nil:
			if tb.railOfCmd[i] != -1 {
				t.Errorf("cmd %d (custom widget) has rail %d, want none", i, tb.railOfCmd[i])
			}
		default:
			ri := tb.railOfCmd[i]
			if ri < 0 || ri >= len(tb.rails) {
				t.Fatalf("cmd %d (%q) has rail %d, want 0..%d", i, cmd.Label, ri, len(tb.rails)-1)
			}
			rail := tb.rails[ri]
			seenRails[rail] = true
			if !rail.MultiToggle {
				t.Errorf("rail %d is not MultiToggle", ri)
			}
			if rail.Gap != wantGap {
				t.Errorf("rail %d gap = %d, want toolbar ButtonGap %d", ri, rail.Gap, wantGap)
			}
			btn, ok := tb.btns[i].(*inputs.Button)
			if !ok || btn == nil {
				t.Fatalf("cmd %d (%q) built %T, want *inputs.Button", i, cmd.Label, tb.btns[i])
			}
			found := false
			for j := 0; j < rail.Len(); j++ {
				if rail.Button(j) == btn {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("cmd %d (%q) not parented to its rail section", i, cmd.Label)
			}
		}
	}
	if len(seenRails) != len(tb.rails) {
		t.Errorf("%d rails built but only %d referenced", len(tb.rails), len(seenRails))
	}
	// Bold and Italic share the first flavor run (one rail, two toggles).
	bold, italic := -1, -1
	for i, c := range tb.cmds {
		if c.Label == "Bold" {
			bold = tb.railOfCmd[i]
		}
		if c.Label == "Italic" {
			italic = tb.railOfCmd[i]
		}
	}
	if bold < 0 || italic < 0 || bold != italic {
		t.Errorf("Bold rail=%d Italic rail=%d, want the same rail", bold, italic)
	}
	// Every rail is a bar section; separators are divider sections.
	for _, rail := range tb.rails {
		found := false
		for _, ch := range tb.bar.AuthoredChildren() {
			if ch == rail {
				found = true
			}
		}
		if !found {
			t.Errorf("rail %q is not a bar section", rail.ID())
		}
	}
}

// TestToolbar_RailTogglesAreIndependent pins multitoggle clicks through
// the real toolbar: clicking Bold checks only Bold (no single-select
// steal), Active stays -1, and the menu button never checks.
func TestToolbar_RailTogglesAreIndependent(t *testing.T) {
	e := NewEditorFromSource("e", "**bold** plain", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	bold := btnForLabel(tb, "Bold")
	italic := btnForLabel(tb, "Italic")
	if bold == nil || italic == nil {
		t.Fatal("Bold/Italic buttons not built")
	}
	bold.TriggerClick()
	if !bold.Checked() || italic.Checked() {
		t.Fatalf("after Bold click: bold=%v italic=%v, want true/false", bold.Checked(), italic.Checked())
	}
	var rail *inputs.ButtonGroup
	for _, r := range tb.rails {
		for j := 0; j < r.Len(); j++ {
			if r.Button(j) == bold {
				rail = r
			}
		}
	}
	if rail == nil {
		t.Fatal("Bold button not in any rail")
	}
	if rail.Active() != -1 {
		t.Errorf("rail Active = %d, want -1 (no single selection)", rail.Active())
	}
	italic.TriggerClick()
	if !bold.Checked() || !italic.Checked() {
		t.Fatalf("after Italic click: bold=%v italic=%v, want true/true", bold.Checked(), italic.Checked())
	}
}

// TestToolbar_MenuButtonIsAction pins menu commands as non-checking rail
// entries: opening the block menu must never paint a checked pill.
func TestToolbar_MenuButtonIsAction(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	idx := -1
	for i, c := range tb.cmds {
		if c.Menu != nil {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("no menu command in markdown flavor")
	}
	b, ok := tb.btns[idx].(*inputs.Button)
	if !ok || b == nil {
		t.Fatalf("menu entry built %T, want *inputs.Button", tb.btns[idx])
	}
	if b.Checkable {
		t.Error("menu button must not be checkable (it opens a popup, never toggles)")
	}
	ri := tb.railOfCmd[idx]
	if ri < 0 || !tb.rails[ri].IsAction(memberIndex(tb.rails[ri], b)) {
		t.Error("menu button should be an action entry (never checks)")
	}
	b.TriggerClick()
	if b.Checked() {
		t.Error("menu button checked after click — menus must never show the toggle pill")
	}
}

// TestToolbar_CustomWidgetMountsDirectly pins the ButtonGroup boundary:
// custom Widget commands mount on the bar itself as embedded sections,
// never into a rail (groups silently ignore non-Buttons, which would drop
// the widget).
func TestToolbar_CustomWidgetMountsDirectly(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	w := core.NewBaseWidget("custom-host")
	tb.PrefixCommands = []Command{{Widget: w, WidgetWidth: 120}}
	tb.Refresh()
	found := false
	for i, c := range tb.cmds {
		if c.Widget == nil {
			continue
		}
		found = true
		if tb.railOfCmd[i] != -1 {
			t.Errorf("custom widget cmd %d in rail %d, want a bar section", i, tb.railOfCmd[i])
		}
		if c.Widget.Base().Parent() != tb.bar {
			t.Errorf("custom widget cmd %d must parent to the bar", i)
		}
	}
	if !found {
		t.Fatal("prefix custom widget did not survive Refresh")
	}
}

// TestToolbar_HeadSectionIsPinned pins the fixed head: the leading
// app/editor rail never folds, however narrow the grant.
func TestToolbar_HeadSectionIsPinned(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.OnSave = func(string, string) {}
	tb := NewEditorToolbar(e)
	if len(tb.rails) == 0 {
		t.Fatal("no rails built")
	}
	nat := tb.Measure(render.Constraints{})
	tb.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 4, H: nat.H})
	for _, label := range []string{"Save", "Undo", "Redo"} {
		b := btnForLabel(tb, label)
		if b == nil {
			t.Fatalf("%s button not built", label)
		}
		if !b.Base().IsVisible() {
			t.Errorf("%s folded under a squeeze — the head section must stay fixed", label)
		}
	}
}

// TestToolbar_SectionsCollapseByPriority pins group-aware stops: a hard
// squeeze degrades flavor sections (toggle clusters compact behind one
// icon slot, action runs spill into ⋮) while the pinned head stays whole.
func TestToolbar_SectionsCollapseByPriority(t *testing.T) {
	e := NewEditorFromSource("e", "**bold** plain", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	// Squeeze past every tail section: the flavor runs (spills and
	// compacts, rightmost-first) must all degrade before the pinned head.
	nat := tb.Measure(render.Constraints{})
	tb.Layout(render.Rect{X: 0, Y: 0, W: 120, H: nat.H})
	if !tb.Bar().IsOverflowing() {
		t.Fatal("a squeezed toolbar must degrade flavor sections")
	}
	// The Bold toggle cluster compacts: its buttons hide, one dropdown
	// stands in their place.
	bold := btnForLabel(tb, "Bold")
	if bold == nil {
		t.Fatal("Bold button not built")
	}
	compacted := false
	for _, ch := range tb.Bar().Children() {
		if _, ok := ch.(*inputs.IconDropdown); ok {
			compacted = true
		}
	}
	if !compacted {
		t.Error("expected a toggle section to compact behind an IconDropdown")
	}
	if bold.Base().IsVisible() {
		t.Error("a compacted section's buttons must hide (the dropdown stands in)")
	}
}

func memberIndex(rail *inputs.ButtonGroup, want *inputs.Button) int {
	for j := 0; j < rail.Len(); j++ {
		if rail.Button(j) == want {
			return j
		}
	}
	return -1
}

// TestToolbarMenuButtonFitsItsLongestLabel pins the block-type dropdown width:
// the menu button is sized to max(MenuButtonWidth, widest menu label plus its
// own horizontal padding and trailing chevron slot) so "Normal text" never
// truncates, and the width grows when UI text grows.
func TestToolbarMenuButtonFitsItsLongestLabel(t *testing.T) {
	menuButtonWidth := func(tb *EditorToolbar) (Command, *inputs.Button) {
		for i, c := range tb.cmds {
			if c.Menu != nil {
				b, ok := tb.btns[i].(*inputs.Button)
				if !ok || b == nil {
					t.Fatalf("menu entry built %T, want *inputs.Button", tb.btns[i])
				}
				return c, b
			}
		}
		t.Fatal("no menu command in markdown flavor")
		return Command{}, nil
	}
	buttonFixedWidth := func(b *inputs.Button) int {
		if w := b.Hints.Max.W; w > 0 {
			return w
		}
		return b.Measure(render.Constraints{}).W
	}
	buttonPadAndSlot := func(b *inputs.Button) (padW, slotW int) {
		if st := b.EffectiveStyle(); st != nil {
			padW = st.Padding.Left + st.Padding.Right
		}
		full := b.Measure(render.Constraints{})
		endName := b.Label.EndIconName
		endImg := b.Label.EndIcon
		b.Label.EndIconName = ""
		b.Label.EndIcon = nil
		bare := b.Measure(render.Constraints{})
		b.Label.EndIconName = endName
		b.Label.EndIcon = endImg
		if d := full.W - bare.W; d > 0 {
			slotW = d
		}
		return padW, slotW
	}

	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	cmd, b := menuButtonWidth(tb)
	widest := render.MeasureUITextWidth(cmd.Label)
	longest := cmd.Label
	for _, sub := range cmd.Menu {
		if w := render.MeasureUITextWidth(sub.Label); w > widest {
			widest = w
			longest = sub.Label
		}
	}
	_ = longest
	width := buttonFixedWidth(b)
	minWidth := themedToolbar().MenuButtonWidth
	if width < minWidth {
		t.Errorf("menu button width = %d, want at least MenuButtonWidth %d", width, minWidth)
	}
	padW, slotW := buttonPadAndSlot(b)
	if width < widest+padW+slotW {
		t.Errorf("menu button width = %d, want at least longest label %d + padding %d + chevron %d", width, widest, padW, slotW)
	}
	if got := render.MeasureUITextWidth("Normal text"); got > width-padW-slotW {
		t.Errorf("Normal text measured %d exceeds button inner width %d (truncated)", got, width-padW-slotW)
	}

	prevScale := render.UIScale()
	t.Cleanup(func() { render.SetUIScale(prevScale) })
	render.SetUIScale(prevScale + prevScale)
	tbScaled := NewEditorToolbar(e)
	_, bScaled := menuButtonWidth(tbScaled)
	scaledWidth := buttonFixedWidth(bScaled)
	if scaledWidth <= width {
		t.Errorf("scaled menu button width = %d, want more than default %d", scaledWidth, width)
	}
	scaledMin := themedToolbar().MenuButtonWidth
	if scaledWidth < scaledMin {
		t.Errorf("scaled menu button width = %d, want at least MenuButtonWidth %d", scaledWidth, scaledMin)
	}
	scaledWidest := render.MeasureUITextWidth(cmd.Label)
	for _, sub := range cmd.Menu {
		if w := render.MeasureUITextWidth(sub.Label); w > scaledWidest {
			scaledWidest = w
		}
	}
	scaledPad, scaledSlot := buttonPadAndSlot(bScaled)
	if scaledWidth < scaledWidest+scaledPad+scaledSlot {
		t.Errorf("scaled menu button width = %d, want at least longest label %d + padding %d + chevron %d", scaledWidth, scaledWidest, scaledPad, scaledSlot)
	}
}

// TestToolbar_SetFloatingSwitchesFaces pins the floating option: the bar
// rests docked (flat), raises on SetFloating(true), and returns to flat
// on SetFloating(false) — symmetric through the catalog variants, so no
// elevation leaks across the switch.
func TestToolbar_SetFloatingSwitchesFaces(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)
	if tb.Bar().Floating() {
		t.Fatal("a fresh toolbar bar must rest docked (flat)")
	}
	if err := tb.SetFloating(true); err != nil {
		t.Fatalf("SetFloating(true): %v", err)
	}
	if !tb.Bar().Floating() {
		t.Error("a floating bar must read Elevation above flat")
	}
	if err := tb.SetFloating(false); err != nil {
		t.Fatalf("SetFloating(false): %v", err)
	}
	if tb.Bar().Floating() {
		t.Error("switching back must clear the raised elevation (no leak)")
	}
}
