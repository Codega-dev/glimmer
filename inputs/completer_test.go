package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
)

func newTestCompleter(t *testing.T, trigger rune, items []CompletionItem) (*Completer, *TextInput) {
	t.Helper()
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, trigger)
	c.SetItems(items)
	return c, in
}

func key(c *Completer, k core.Key) bool { return c.HandleKey(&core.KeyEvent{Key: k}) }

var mentionItems = []CompletionItem{
	{Name: "ada", Usage: "Ada Lovelace", Detail: "ada@example.com", Initials: "AL"},
	{Name: "alan", Usage: "Alan Turing", Detail: "alan@example.com", Initials: "AT"},
	{Name: "grace", Usage: "Grace Hopper", Initials: "GH"},
}

// A trigger opens the popup only at the start or after whitespace.
func TestCompleter_TriggerOnlyAtBoundary(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	for _, s := range []string{"mail a@b", "x@", "hello"} {
		in.SetText(s)
		if c.IsOpen() {
			t.Fatalf("popup open for %q", s)
		}
	}
	in.SetText("@")
	if !c.IsOpen() {
		t.Fatal("popup closed for start-of-text trigger")
	}
	in.SetText("hi @")
	if !c.IsOpen() {
		t.Fatal("popup closed for trigger after whitespace")
	}
	in.SetText("hi @a.")
	if c.IsOpen() {
		t.Fatal("popup open past a non-word rune")
	}
}

func TestCompleter_FilterAndNoMatchCloses(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	in.SetText("@")
	if n := c.menu.MatchCount(); n != 3 {
		t.Fatalf("MatchCount = %d, want 3", n)
	}
	in.SetText("@gr")
	if n := c.menu.MatchCount(); n != 1 {
		t.Fatalf("MatchCount = %d, want 1 for @gr... label filter", n)
	}
	in.SetText("@zzz")
	if c.IsOpen() {
		t.Fatal("popup still open with no match")
	}
}

func TestCompleter_KeysAndDefaultCommit(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	in.SetText("hi @")
	if !key(c, core.KeyArrowDown) || !key(c, core.KeyArrowDown) || !key(c, core.KeyArrowUp) {
		t.Fatal("arrow keys not consumed")
	}
	if !key(c, core.KeyEnter) {
		t.Fatal("Enter not consumed")
	}
	if got := in.Text(); got != "hi @alan " {
		t.Fatalf("text = %q, want %q", got, "hi @alan ")
	}
	if c.IsOpen() {
		t.Fatal("popup open after commit")
	}
	if key(c, core.KeyEnter) {
		t.Fatal("closed completer consumed a key")
	}
}

func TestCompleter_EscapeClosesWithoutCommit(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	in.SetText("@a")
	if !key(c, core.KeyEscape) || c.IsOpen() {
		t.Fatal("Escape did not close")
	}
	if in.Text() != "@a" {
		t.Fatalf("text = %q, want untouched", in.Text())
	}
}

func TestCompleter_ShiftEnterPassesThrough(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	in.SetText("@")
	if c.HandleKey(&core.KeyEvent{Key: core.KeyEnter, Modifiers: core.ModShift}) {
		t.Fatal("Shift+Enter consumed")
	}
	if !c.IsOpen() {
		t.Fatal("Shift+Enter closed the popup")
	}
}

func TestCompleter_CustomCommit(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	c.SetCommit(func(it CompletionItem) string { return "[" + it.Usage + "] " })
	in.SetText("cc @gr")
	key(c, core.KeyTab)
	if got := in.Text(); got != "cc [Grace Hopper] " {
		t.Fatalf("text = %q", got)
	}
}

func TestCompleter_SupplierLoadsOnce(t *testing.T) {
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, '@')
	calls := 0
	c.SetSupplier(func() {
		calls++
		c.SetItems(mentionItems)
	})
	in.SetText("@")
	in.SetText("@a")
	in.SetText("@al")
	if calls != 1 {
		t.Fatalf("supplier calls = %d, want 1", calls)
	}
	if !c.IsOpen() {
		t.Fatal("popup did not open once items arrived")
	}
}

// Rows carry Detail and Initials through to the Menu.
func TestCompleter_RowsCarryDetailAndInitials(t *testing.T) {
	c, in := newTestCompleter(t, '@', mentionItems)
	in.SetText("@")
	var first menus.MenuItem = c.menu.Items[0]
	if first.Detail != "ada@example.com" || first.Initials != "AL" || first.Label != "Ada Lovelace" {
		t.Fatalf("row = %+v", first)
	}
}
