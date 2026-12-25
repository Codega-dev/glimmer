package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// pressArrow drives one Up/Down key through the composer's wrapped handler —
// the same entry point the dispatcher uses.
func pressArrow(in *TextInput, key core.Key, mods core.Modifiers) {
	in.Base().OnKeyDown(&core.KeyEvent{Key: key, Modifiers: mods})
}

func TestChat_SentRecallUpDown(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SubscribeSend(func(ChatSubmission) {})

	sendText(t, c, "first")
	sendText(t, c, "second")
	sendText(t, c, "third")

	in := c.input
	for i, want := range []string{"third", "second", "first", "first"} {
		pressArrow(in, core.KeyArrowUp, 0)
		if got := in.Text(); got != want {
			t.Fatalf("up %d = %q, want %q", i+1, got, want)
		}
	}
	for i, want := range []string{"second", "third", ""} {
		pressArrow(in, core.KeyArrowDown, 0)
		if got := in.Text(); got != want {
			t.Fatalf("down %d = %q, want %q", i+1, got, want)
		}
	}
	// Past the newest the composer is empty and idle: a further Down is a
	// caret move, not a recall — the text stays put.
	pressArrow(in, core.KeyArrowDown, 0)
	if got := in.Text(); got != "" {
		t.Errorf("down past newest = %q, want empty", got)
	}
	// Recalled text lands with the caret at the end, ready to edit or send.
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.CaretPosition(); got != len([]rune("third")) {
		t.Errorf("caret after recall = %d, want end of %q", got, "third")
	}
}

// A draft in progress keeps caret behavior: Up with text is a caret move,
// not a recall that would clobber what is being typed.
func TestChat_RecallNeedsEmptyInput(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	sendText(t, c, "sent earlier")

	in := c.input
	in.SetText("draft")
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.Text(); got != "draft" {
		t.Errorf("up with draft = %q, want the draft untouched", got)
	}
}

// Editing a recalled entry exits navigation: the next Up is a caret move
// on the edited text, not a step to an older send.
func TestChat_RecallEditExitsNavigation(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	sendText(t, c, "older")
	sendText(t, c, "newer")

	in := c.input
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.Text(); got != "newer" {
		t.Fatalf("up = %q, want newer", got)
	}
	in.SetText("newer, edited")
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.Text(); got != "newer, edited" {
		t.Errorf("up after edit = %q, want the edited text untouched", got)
	}
}

// Modified arrows always move the caret: Shift+Up must not recall.
func TestChat_RecallIgnoresModifiers(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SubscribeSend(func(ChatSubmission) {})
	sendText(t, c, "sent earlier")

	in := c.input
	pressArrow(in, core.KeyArrowUp, core.ModShift)
	if got := in.Text(); got != "" {
		t.Errorf("shift+up = %q, want empty (caret behavior)", got)
	}
}

// The stack is bounded: only the freshest 50 sends recall.
func TestChat_RecallCap(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SubscribeSend(func(ChatSubmission) {})
	for i := 0; i < sentHistoryCap+10; i++ {
		sendText(t, c, fmt.Sprintf("msg %d", i))
	}
	if len(c.sent) != sentHistoryCap {
		t.Fatalf("sent len = %d, want cap %d", len(c.sent), sentHistoryCap)
	}
	in := c.input
	pressArrow(in, core.KeyArrowUp, 0)
	if got, want := in.Text(), fmt.Sprintf("msg %d", sentHistoryCap+9); got != want {
		t.Errorf("up = %q, want newest %q", got, want)
	}
}

// A send exits navigation, and Clear empties the stack: a new conversation
// recalls nothing from before it.
func TestChat_SendAndClearResetRecall(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	sendText(t, c, "one")
	sendText(t, c, "two")

	in := c.input
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.Text(); got != "two" {
		t.Fatalf("up = %q, want two", got)
	}
	sendText(t, c, "three")
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.Text(); got != "three" {
		t.Errorf("up after send = %q, want three (navigation reset)", got)
	}

	c.Clear()
	// Clear is transcript-only: the composer still holds the recall. With
	// a fresh empty composer, nothing from before Clear recalls.
	c.input.SetText("")
	pressArrow(in, core.KeyArrowUp, 0)
	if got := in.Text(); got != "" {
		t.Errorf("up after clear = %q, want empty", got)
	}
}
