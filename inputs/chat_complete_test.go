package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// Typing "/" opens the completion popup anchored to the composer; typing
// narrows it, Enter commits the highlighted command, Escape closes it.
func TestChat_SlashOpensFiltersAndCommits(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	c.SetCompletionItems([]CompletionItem{
		{Name: "help", Usage: "/help"},
		{Name: "search", Usage: "/search <query>"},
		{Name: "model", Usage: "/model [executor/model]"},
	})

	c.input.SetText("do a thing")
	if c.completeMenu != nil && c.completeMenu.IsOpen() {
		t.Fatal("popup opened without a slash trigger")
	}

	c.input.SetText("/se")
	if c.completeMenu == nil || !c.completeMenu.IsOpen() {
		t.Fatal("popup did not open on slash trigger")
	}
	if n := c.completeMenu.MatchCount(); n != 1 {
		t.Fatalf("MatchCount = %d, want 1 for %q", n, "/se")
	}

	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got := c.input.Text(); got != "/search " {
		t.Fatalf("composer = %q, want committed %q", got, "/search ")
	}
	if c.completeMenu.IsOpen() {
		t.Fatal("popup still open after commit")
	}
}

// Escape closes without committing; Up/Down steps the highlight.
func TestChat_CompletionKeysNavigateAndDismiss(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	c.SetCompletionItems([]CompletionItem{
		{Name: "search", Usage: "/search <query>"},
		{Name: "stop", Usage: "/stop"},
	})

	c.input.SetText("/")
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got := c.input.Text(); got != "/stop " {
		t.Fatalf("composer = %q, want second match %q", got, "/stop ")
	}

	c.input.SetText("/x")
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if c.completeMenu.IsOpen() {
		t.Fatal("popup still open after Escape")
	}
	if got := c.input.Text(); got != "/x" {
		t.Fatalf("composer = %q, want untouched text after dismiss", got)
	}
}

// With no items the supplier loads once per trigger; delivering opens the
// popup, and retyping after dismiss does not refetch until it succeeds.
func TestChat_CompletionSupplierLoadsOnce(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	calls := 0
	c.SetCompletionSupplier(func() {
		calls++
		c.SetCompletionItems([]CompletionItem{{Name: "help", Usage: "/help"}})
	})

	c.input.SetText("/")
	if calls != 1 {
		t.Fatalf("supplier calls = %d, want exactly 1", calls)
	}
	if c.completeMenu == nil || !c.completeMenu.IsOpen() {
		t.Fatal("popup did not open once items arrived")
	}
	c.input.SetText("/h")
	c.input.SetText("/he")
	if calls != 1 {
		t.Fatalf("supplier calls = %d, want no refetch while items are set", calls)
	}
}

// Sending hides an open popup.
func TestChat_SendClosesCompletion(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	c.SubscribeSend(func(ChatSubmission) {})
	c.SetCompletionItems([]CompletionItem{{Name: "help", Usage: "/help"}})
	c.input.SetText("/")

	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter, Modifiers: core.ModShift})
	if !c.completeMenu.IsOpen() {
		t.Fatal("Shift+Enter should not commit or close the popup (newline instead)")
	}
	c.trySend()
	if c.completeMenu.IsOpen() {
		t.Fatal("popup still open after send")
	}
}
