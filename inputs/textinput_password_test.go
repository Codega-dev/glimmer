package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func newPasswordInput(t *testing.T) *TextInput {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{}})
	t.Cleanup(func() { theme.SetTheme(prev) })
	ti := NewTextInput("pw")
	if err := catalog.ApplyVariant(ti, "TextInput", "Password"); err != nil {
		t.Fatalf("ApplyVariant(Password): %v", err)
	}
	return ti
}

func TestPasswordVariantMasksByDefault(t *testing.T) {
	ti := newPasswordInput(t)
	if ti.Type != theme.TextInputTypePassword || !ti.RevealToggle {
		t.Fatalf("variant should pin Type=Password and RevealToggle; got %v %v", ti.Type, ti.RevealToggle)
	}
	ti.SetText("hunter2")
	if got := ti.displayText(); got != strings.Repeat("•", 7) {
		t.Errorf("displayText = %q, want 7 bullets", got)
	}
	if ti.Text() != "hunter2" {
		t.Errorf("Text() = %q, want real value", ti.Text())
	}
}

func TestPasswordRevealToggleRevealsAndRemasks(t *testing.T) {
	ti := newPasswordInput(t)
	ti.SetText("hunter2")
	if ti.revealBtn == nil || ti.EndAdornment != core.Widget(ti.revealBtn) {
		t.Fatal("non-empty password field should carry the reveal button as EndAdornment")
	}
	ti.revealBtn.TriggerClick()
	if ti.displayText() != "hunter2" || ti.Type != theme.TextInputTypePassword {
		t.Errorf("after reveal: display %q, Type %v (Type must not change)", ti.displayText(), ti.Type)
	}
	if ti.Text() != "hunter2" {
		t.Errorf("Text() changed to %q", ti.Text())
	}
	ti.revealBtn.TriggerClick()
	if ti.displayText() != strings.Repeat("•", 7) {
		t.Errorf("after second click want masked, got %q", ti.displayText())
	}
}

func TestPasswordToggleAbsentWhenEmpty(t *testing.T) {
	ti := newPasswordInput(t)
	ti.Layout(render.Rect{W: 240, H: 56})
	if ti.EndAdornment != nil {
		t.Error("empty field must not show the toggle")
	}
	ti.SetText("a")
	if ti.EndAdornment == nil {
		t.Error("toggle should appear once there is text")
	}
	ti.revealBtn.TriggerClick()
	ti.SetText("")
	if ti.EndAdornment != nil || ti.revealed {
		t.Error("clearing the field should drop the toggle and re-mask")
	}
}

func TestPasswordCopyCutNoopWhileMasked(t *testing.T) {
	ti := newPasswordInput(t)
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	ti.SetText("secret")
	ti.SelectAll()
	pressKey(ti, core.KeyC, core.ModCtrl)
	if s, _ := clipboard.GetClipboard(); s != "" {
		t.Errorf("masked copy leaked %q", s)
	}
	pressKey(ti, core.KeyX, core.ModCtrl)
	if ti.Text() != "secret" {
		t.Errorf("masked cut changed the text to %q", ti.Text())
	}
	ti.revealBtn.TriggerClick()
	pressKey(ti, core.KeyC, core.ModCtrl)
	if s, _ := clipboard.GetClipboard(); s != "secret" {
		t.Errorf("revealed copy = %q, want secret", s)
	}
}

func TestPasswordVariantHidesTypeAndMultiline(t *testing.T) {
	fields, ok := catalog.InspectorFields("TextInput", "Password")
	if !ok {
		t.Fatal("Password variant not registered")
	}
	for _, f := range fields {
		if f == "Type" || f == "Multiline" {
			t.Errorf("inspector allow-list must hide %q", f)
		}
	}
}
