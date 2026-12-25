package editors

import (
	"strings"
	"testing"
)

func listed(e *Editor) string {
	var out []string
	for _, s := range e.Suggestions() {
		v := s.By + ": +" + s.Insert + " -" + s.Delete
		if s.Restyled {
			v += " restyled"
		}
		if s.Lost {
			v += " lost"
		}
		out = append(out, v)
	}
	return strings.Join(out, "; ")
}

func TestSuggestions_ListedAsAPersonSeesThem(t *testing.T) {
	e := reviewCase(t, "one two three\n\nfour five", func(e *Editor, at func(string, int) Position) {
		e.InsertText(at("five", 0), "and ")
		e.Author = "ben"
		e.ReplaceRange(Range{Anchor: at("two", 0), Focus: at("two", 3)}, "2")
		e.Selection = Range{Anchor: at("three", 0), Focus: at("three", 5)}
		e.ToggleMark("bold")
	})
	if got := listed(e); got != "ben: +2 -two; ben: +three -three restyled; ana: +and  -" {
		t.Fatalf("listed %q", got)
	}
	first := FirstPosition(e.Doc)
	e.Selection = Range{Anchor: first, Focus: first}
	for range 2 { // round once and again
		for _, want := range []string{"2", "three", "and "} {
			if !e.NextSuggestion(1) {
				t.Fatal("no next suggestion")
			}
			if s, ok := e.SuggestionAt(e.Selection.Focus); !ok || s.Insert != want {
				t.Fatalf("at %+v, want the insertion of %q", s, want)
			}
		}
	}
	e.NextSuggestion(-1)
	if s, _ := e.SuggestionAt(e.Selection.Focus); s.Insert != "three" {
		t.Fatalf("before the last is %+v", s)
	}
}

// Settling by name: the whole of it, only it, and one undo step.
func TestSuggestions_SettleByName(t *testing.T) {
	const src = "one two three\n\nfour five"
	edit := func(e *Editor, at func(string, int) Position) {
		e.ReplaceRange(Range{Anchor: at("two", 0), Focus: at("two", 3)}, "2")
		e.InsertText(at("five", 0), "and ")
	}
	for _, c := range []struct {
		accept   bool
		one, all string
	}{
		{true, "one 2 three\n\nfour five", "one 2 three\n\nfour and five"},
		{false, src, src},
	} {
		e := reviewCase(t, src, edit)
		settle := e.RejectSuggestion
		if c.accept {
			settle = e.AcceptSuggestion
		}
		was := marked(e.Doc)
		if !settle(e.Suggestions()[0].IDs...) || e.Source() != c.one || listed(e) != "ana: +and  -" {
			t.Fatalf("accept %v: %q with %q left", c.accept, e.Source(), listed(e))
		}
		if !e.Suggesting {
			t.Error("settling switched suggesting off")
		}
		e.Undo()
		if marked(e.Doc) != was {
			t.Fatalf("one undo gives %q, want %q", marked(e.Doc), was)
		}
		var all []string
		for _, s := range e.Suggestions() {
			all = append(all, s.IDs...)
		}
		settle(all...)
		if e.Source() != c.all || listed(e) != "" {
			t.Fatalf("all: %q with %q left", e.Source(), listed(e))
		}
		e.Undo()
		if marked(e.Doc) != was {
			t.Fatalf("one undo of all gives %q", marked(e.Doc))
		}
	}
	e := reviewCase(t, src, edit)
	if e.AcceptSuggestion("s_unknown") || e.RejectSuggestion() {
		t.Error("something was settled that is not there")
	}
}

// Declining an item that only a suggestion filled leaves the list as it was.
func TestSuggestions_RejectedItemLeavesNoHole(t *testing.T) {
	const src = "- one\n- two"
	e := reviewCase(t, src, func(e *Editor, at func(string, int) Position) {
		e.SplitNode(at("two", 3))
		e.InsertText(e.Selection.Focus, "three")
	})
	e.RejectSuggestion(e.Suggestions()[0].IDs...)
	if e.Source() != src || marked(e.Doc) != "one\ntwo" {
		t.Fatalf("source %q, shown %q", e.Source(), marked(e.Doc))
	}
}

// Two people who suggest deleting one word: declining one leaves the other's.
func TestSuggestions_OverlapSettlesOne(t *testing.T) {
	const src = "one two three"
	del := func(who string) Review {
		return suggestedBy(t, src, who, func(e *Editor, at func(string, int) Position) {
			e.DeleteRange(Range{Anchor: at("two", 0), Focus: at("two", 3)})
		})
	}
	e := syncCase(t, src, MergeReview(del("ben"), del("cat")))
	list := e.Suggestions()
	if len(list) != 2 {
		t.Fatalf("listed %q", listed(e))
	}
	e.RejectSuggestion(list[0].IDs...)
	if got := listed(e); got != list[1].By+": + -two" {
		t.Fatalf("left %q", got)
	}
}

// One whose text is gone can be put aside.
func TestSuggestions_Lost(t *testing.T) {
	r := suggestedBy(t, "one two three four five", "ben", func(e *Editor, at func(string, int) Position) {
		e.DeleteRange(Range{Anchor: at("three", 0), Focus: at("three", 5)})
	})
	e := syncCase(t, "something else entirely", r)
	if got := listed(e); got != "ben: + -three lost" {
		t.Fatalf("listed %q", got)
	}
	id := e.Suggestions()[0].ID()
	if e.AcceptSuggestion(id) || e.GoToSuggestion(id) {
		t.Error("it was accepted or gone to without a place")
	}
	if !e.RejectSuggestion(id) || len(e.SavePoint().Review.Suggestions) != 0 {
		t.Error("it is still there")
	}
}

// Kept apart, suggestions are the host's to store, and the text is not unsaved
// for them.
func TestReviewApart(t *testing.T) {
	e := syncCase(t, "one two", Review{})
	e.ReviewApart, e.Suggesting = true, true
	e.InsertText(at(t, e, "two", 0), "new ")
	if e.IsDirty() {
		t.Error("a suggestion makes the text unsaved")
	}
	if _, any := DiffReview(Review{}, e.SavePoint().Review, false); !any {
		t.Error("nothing to store")
	}
	e.AcceptSuggestion(e.Suggestions()[0].IDs...)
	if !e.IsDirty() {
		t.Error("an accepted suggestion does not make the text unsaved")
	}
}

// The toolbar's mode button says which mode is on, however it was switched, and
// switches it.
func TestSuggestModeCommand(t *testing.T) {
	e := syncCase(t, "one two three", Review{})
	c := SuggestModeCommand()
	var told []bool
	e.SubscribeSuggestingChanged(func(on bool) { told = append(told, on) })
	if c.DynamicLabel(e) != "Editing" {
		t.Errorf("label %q", c.DynamicLabel(e))
	}
	for _, m := range c.Menu {
		if m.Label == "Suggesting" {
			m.Apply(e)
			m.Apply(e)
		}
	}
	if !e.Suggesting || c.DynamicLabel(e) != "Suggesting" || len(told) != 1 {
		t.Errorf("suggesting %v, label %q, told %v", e.Suggesting, c.DynamicLabel(e), told)
	}
}
