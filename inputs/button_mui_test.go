package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func TestButton_SizeSmallShrinksPadding(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Click")
	b.SetVariant(theme.ButtonFilled)
	b.applyVisualState()
	med := b.EffectiveStyle().Padding
	b.SetSize(theme.ButtonSizeSmall)
	small := b.EffectiveStyle().Padding
	if small.Top >= med.Top || small.Bottom >= med.Bottom {
		t.Errorf("ButtonSizeSmall should reduce vertical padding (med=%v small=%v)", med, small)
	}
}

func TestButton_SizeLargeGrowsPadding(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Click")
	b.SetVariant(theme.ButtonFilled)
	b.applyVisualState()
	med := b.EffectiveStyle().Padding
	b.SetSize(theme.ButtonSizeLarge)
	large := b.EffectiveStyle().Padding
	if large.Top <= med.Top {
		t.Errorf("ButtonSizeLarge should increase vertical padding (med=%v large=%v)", med, large)
	}
}

func TestButton_LoadingBlocksClick(t *testing.T) {
	b := NewButton("b", "Submit")
	clicked := 0
	b.SubscribeClicked(func() { clicked++ })
	b.SetLoading(true)
	b.TriggerClick()
	if clicked != 0 {
		t.Errorf("loading button should suppress clicks, got %d", clicked)
	}
	b.SetLoading(false)
	b.TriggerClick()
	if clicked != 1 {
		t.Errorf("non-loading button should accept clicks, got %d", clicked)
	}
}

func TestButton_StartAndEndIcon(t *testing.T) {
	b := NewButton("b", "Save")
	b.SetStartIcon("save")
	b.SetEndIcon("arrow_forward")
	if b.Label.IconName != "save" {
		t.Errorf("StartIcon set IconName=%q, want %q", b.Label.IconName, "save")
	}
	if b.Label.EndIconName != "arrow_forward" {
		t.Errorf("EndIcon set EndIconName=%q, want %q", b.Label.EndIconName, "arrow_forward")
	}
}

func TestButton_CheckableTogglesVisualState(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Toggle")
	b.Checkable = true
	b.applyVisualState()
	off := b.DerivedStyle()

	b.TriggerClick() // checkable: first click toggles Checked on
	if !b.Checked() {
		t.Fatal("checkable button should be Checked after a click")
	}
	on := b.DerivedStyle()
	if on == off {
		t.Error("DerivedStyle() did not change when the button became checked — no toggled affordance")
	}
	// Button now computes its variant styles fresh from tokens each rebuild (the
	// shared per-variant theme table is gone), so compare the checked style to the
	// variant's Checked by value rather than by pointer identity.
	want := buttonStylesForVariant(theme.Active().Tokens, b.Variant).Checked
	if on.BackgroundColor == nil || want.BackgroundColor == nil || *on.BackgroundColor != *want.BackgroundColor {
		t.Errorf("checked DerivedStyle() background = %v, want the variant's Checked background %v", on.BackgroundColor, want.BackgroundColor)
	}

	b.TriggerClick() // toggle back off
	if b.Checked() {
		t.Fatal("second click should un-check")
	}
	if b.DerivedStyle() != off {
		t.Errorf("DerivedStyle() did not return to the un-checked style after toggling off")
	}
}

func TestButton_FullWidthSetsStretch(t *testing.T) {
	b := NewButton("b", "Wide")
	b.SetFullWidth(true)
	if b.Base().Hints.StretchH == 0 {
		t.Errorf("FullWidth=true should set horizontal stretch, got %d", b.Base().Hints.StretchH)
	}
	b.SetFullWidth(false)
	if b.Base().Hints.StretchH != 0 {
		t.Errorf("FullWidth=false should clear horizontal stretch, got %d", b.Base().Hints.StretchH)
	}
}

func TestTextInput_MultilineScrollOnWheel(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 2
	// 5 lines; visible window is 2.
	ti.SetText("a\nb\nc\nd\ne")
	if ti.scrollLine != 0 {
		t.Fatalf("initial scrollLine should be 0, got %d", ti.scrollLine)
	}
	// Scroll down 2 notches.
	ti.OnWheel(&core.WheelEvent{DY: -2})
	if ti.scrollLine != 2 {
		t.Errorf("after wheel down 2, scrollLine = %d, want 2", ti.scrollLine)
	}
	// Try to scroll past the end — clamps to maxScroll = 5-2 = 3.
	ti.OnWheel(&core.WheelEvent{DY: -10})
	if ti.scrollLine != 3 {
		t.Errorf("scrollLine should clamp to %d, got %d", 3, ti.scrollLine)
	}
	// Scroll up.
	ti.OnWheel(&core.WheelEvent{DY: 10})
	if ti.scrollLine != 0 {
		t.Errorf("scrolling up should clamp to 0, got %d", ti.scrollLine)
	}
}

func TestTextInput_RevealCaretLineFollowsTyping(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 2
	ti.SetText("a\nb")
	ti.caretPos = 3 // end of line 1
	ti.selAnchor = 3
	// Insert two newlines — caret moves to line 3 which is below the
	// visible window. revealCaretLine should scroll the window down.
	ti.replaceSelection("\n\n")
	caretLine, _ := runeIndexToLineCol(ti.Text(), ti.caretPos)
	if ti.scrollLine > caretLine || ti.scrollLine+ti.MaxRows <= caretLine {
		t.Errorf("caret line %d should be inside scroll window [%d, %d)",
			caretLine, ti.scrollLine, ti.scrollLine+ti.MaxRows)
	}
}
