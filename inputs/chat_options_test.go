package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// Submitting with dropdowns installed snapshots their values into the
// published submission; clearing the bar returns an empty context.
func TestChat_SubmitCarriesDropdownContext(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetDropdowns([]ChatDropdown{
		{ID: "model", Options: []string{"a", "b"}, Selected: 1},
		{ID: "thinking", Options: []string{"off", "full"}, Selected: 0},
	})

	var got *ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { got = &sub })

	c.input.SetText("hello")
	c.trySend()
	if got == nil {
		t.Fatal("no submission published")
	}
	if got.Context.Get("model") != "b" || got.Context.Get("thinking") != "off" {
		t.Fatalf("context = %+v, want model=b thinking=off", got.Context.Values)
	}

	c.SetDropdowns(nil)
	if v := c.DropdownValue("model"); v != "" {
		t.Fatalf("DropdownValue after clear = %q, want empty", v)
	}
}

// The Compact button appears trailing the input only while idle with a
// compact handler — never a dead control, and never beside the spinner
// while a turn owns the transcript.
func TestChat_CompactButtonOnlyWithHandlerWhileIdle(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	visible := func() bool { return c.compactBtn.Base().IsVisible() }

	if visible() {
		t.Fatal("compact button visible with no handler; want hidden")
	}
	unsub := c.SubscribeCompactRequest(func() {})
	if !visible() {
		t.Fatal("compact button hidden while idle with a subscriber; want visible")
	}
	c.SetBusy(true)
	if visible() {
		t.Fatal("compact button visible while busy; the turn owns the transcript")
	}
	c.SetBusy(false)
	if !visible() {
		t.Fatal("compact button hidden after the turn; want visible again")
	}
	unsub()
	if visible() {
		t.Fatal("compact button still visible after the last subscriber left; want hidden")
	}
}

// Clicking the Compact button publishes to subscribers without touching
// the transcript; RequestCompact does the same programmatically.
func TestChat_CompactButtonClickPublishesToSubscribers(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	fired := 0
	unsub := c.SubscribeCompactRequest(func() { fired++ })
	defer unsub()

	c.compactBtn.TriggerClick()
	c.RequestCompact()
	if fired != 2 {
		t.Fatalf("compact delivered %d times, want 2 (click + request)", fired)
	}
	if len(c.Messages()) != 0 {
		t.Errorf("compact publish recorded %d messages, want 0", len(c.Messages()))
	}
}

// SetComposerText stages input without submitting: the text lands, the
// caret parks at the end, and nothing publishes.
func TestChat_SetComposerTextStagesWithoutSending(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	sent := false
	c.SubscribeSend(func(ChatSubmission) { sent = true })
	c.SetComposerText("/he")
	if sent {
		t.Fatal("SetComposerText submitted")
	}
}

// SetPlusMenu replaces the plus menu; OnClick handlers run when invoked.
func TestChat_PlusMenuReplaceAndClick(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	fired := false
	c.SetPlusMenu([]menus.MenuItem{{Label: "Do", OnClick: func() { fired = true }}})
	if got := c.PlusMenu(); len(got) != 1 || got[0].Label != "Do" {
		t.Fatalf("PlusMenu = %+v, want the replacement", got)
	}
	c.PlusMenu()[0].OnClick()
	if !fired {
		t.Error("plus menu OnClick did not run")
	}
	c.AppendPlusMenuItem(menus.MenuItem{Label: "More"})
	if len(c.PlusMenu()) != 2 {
		t.Fatalf("PlusMenu has %d items, want 2 after append", len(c.PlusMenu()))
	}
}

// The dropdowns sit in the bar beside the icon buttons and are no taller
// than them, so installing dropdowns does not change the composer's height.
func TestChat_DropdownsAddNoComposerHeight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	bare := c.composerBox.Measure(render.Constraints{MaxW: 400}).H
	c.SetDropdowns([]ChatDropdown{{ID: "model", Options: []string{"a"}}})
	with := c.composerBox.Measure(render.Constraints{MaxW: 400}).H
	if with != bare {
		t.Fatalf("composer height with dropdowns = %d, bare = %d, want equal", with, bare)
	}
}
