package inputs

import (
	"testing"
	"unicode"
)

func TestCompleterQueryCalledPerWordChange(t *testing.T) {
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, '#')
	var calls []string
	c.SetQuery(func(q string) { calls = append(calls, q) })
	in.SetText("#in")
	in.SetText("#ins")
	in.SetText("#ins")
	if len(calls) != 2 || calls[0] != "in" || calls[1] != "ins" {
		t.Fatalf("calls = %v, want [in ins]", calls)
	}
}

func TestCompleterQueryShowsRowsUnfiltered(t *testing.T) {
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, '#')
	c.SetQuery(func(string) {})
	in.SetText("#foo")
	c.SetItems([]CompletionItem{{Name: "bar"}, {Name: "baz"}})
	if !c.IsOpen() {
		t.Fatal("popup closed after delivering rows")
	}
	if n := c.menu.MatchCount(); n != 2 {
		t.Fatalf("MatchCount = %d, want 2", n)
	}
}

func TestCompleterQueryNoRowsCloses(t *testing.T) {
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, '#')
	c.SetQuery(func(string) {})
	in.SetText("#foo")
	c.SetItems([]CompletionItem{{Name: "bar"}})
	if !c.IsOpen() {
		t.Fatal("popup did not open")
	}
	c.SetItems(nil)
	if c.IsOpen() {
		t.Fatal("popup still open after empty delivery")
	}
}

func TestCompleterQueryTriggerGoneCloses(t *testing.T) {
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, '#')
	calls := 0
	c.SetQuery(func(string) { calls++ })
	in.SetText("#foo")
	c.SetItems([]CompletionItem{{Name: "bar"}})
	if !c.IsOpen() {
		t.Fatal("popup did not open")
	}
	before := calls
	in.SetText("foo")
	if c.IsOpen() {
		t.Fatal("popup still open after trigger gone")
	}
	if calls != before {
		t.Fatalf("query called again after trigger gone: %d -> %d", before, calls)
	}
}

func TestCompleterWordFuncAllowsDot(t *testing.T) {
	installPopupLayer(t)
	in := NewTextInput("in")
	c := NewCompleter(in, '#')
	accept := func(r rune) bool {
		return r == '.' || r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
	}
	c.SetWordFunc(accept)
	in.SetText("#install.md")
	if _, q, ok := c.triggerWord(in.Text()); !ok || q != "install.md" {
		t.Fatalf("with word func: ok=%v q=%q, want ok=true q=install.md", ok, q)
	}
	c.SetWordFunc(nil)
	in.SetText("#install.md")
	if _, _, ok := c.triggerWord(in.Text()); ok {
		t.Fatal("without word func: expected not a trigger word")
	}
}
