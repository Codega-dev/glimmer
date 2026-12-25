package inputs

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// pageCompleter adds a "#" completer with one row to c.
func pageCompleter(c *Chat) *Completer {
	pages := c.AddCompleter('#')
	pages.SetItems([]CompletionItem{{Name: "roadmap"}})
	return pages
}

func TestChatAddCompleterOpensOnTrigger(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	c.SetCompletionItems([]CompletionItem{{Name: "help", Usage: "/help"}})
	pages := pageCompleter(c)

	c.input.SetText("#")
	if !pages.IsOpen() {
		t.Fatal(`"#" popup did not open on its trigger`)
	}
	if c.completer.IsOpen() {
		t.Fatal(`slash popup opened on "#"`)
	}
}

func TestChatAddCompleterRoutesKeys(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	pages := pageCompleter(c)
	var picked []string
	pages.SetCommit(func(it CompletionItem) string {
		picked = append(picked, it.Name)
		return ""
	})
	sent := 0
	c.SubscribeSend(func(ChatSubmission) { sent++ })

	c.input.SetText("#")
	pressEnter(t, c.input, 0)

	if len(picked) != 1 || picked[0] != "roadmap" {
		t.Fatalf("picked = %q, want the highlighted row once", picked)
	}
	if sent != 0 {
		t.Fatalf("Enter on an open popup sent %d messages, want 0", sent)
	}
	if pages.IsOpen() {
		t.Fatal("popup still open after the pick")
	}
}

func TestChatAddCompleterHiddenOnSend(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	c.SubscribeSend(func(ChatSubmission) {})
	pages := pageCompleter(c)

	c.input.SetText("see #")
	if !pages.IsOpen() {
		t.Fatal(`"#" popup did not open`)
	}
	// Shift+Enter is not a pick, so it leaves the popup for send to close.
	pressEnter(t, c.input, core.ModShift)
	if !pages.IsOpen() {
		t.Fatal("Shift+Enter closed the popup")
	}
	c.trySend()
	if pages.IsOpen() {
		t.Fatal("popup still open after send")
	}
}

func TestChatAddCompleterRejectsSlash(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	mustPanic := func(trigger rune) {
		t.Helper()
		defer func() {
			t.Helper()
			msg := fmt.Sprint(recover())
			if !strings.Contains(msg, fmt.Sprintf("%q", trigger)) {
				t.Fatalf("AddCompleter(%q) recovered %q, want a panic naming the trigger", trigger, msg)
			}
		}()
		c.AddCompleter(trigger)
	}

	mustPanic('/')
	c.AddCompleter('#')
	mustPanic('#')
}
