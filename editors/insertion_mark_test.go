package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// placeBefore is the position right before the first text want.
func placeBefore(t *testing.T, e *Editor, want string) Position {
	t.Helper()
	for _, l := range LeavesInOrder(e.Doc) {
		if i := strings.Index(l.Text(), want); i >= 0 {
			return Position{NodeID: l.NodeID(), Offset: len([]rune(l.Text()[:i]))}
		}
	}
	t.Fatalf("no %q in %q", want, e.Source())
	return Position{}
}

func setCaret(e *Editor, p Position) { e.Selection = Range{Anchor: p, Focus: p} }

func TestPlaceStaysWithItsText(t *testing.T) {
	const src = "One two three.\n\nFour five **six** seven."
	cases := []struct {
		name string
		edit func(t *testing.T, e *Editor)
		want string
	}{
		{"nothing changed", func(*testing.T, *Editor) {}, "One two three.\n\nFour five **six** @seven."},
		{"text before it", func(t *testing.T, e *Editor) { e.InsertText(placeBefore(t, e, "two"), "and ") },
			"One and two three.\n\nFour five **six** @seven."},
		{"text after it", func(t *testing.T, e *Editor) { e.InsertText(placeBefore(t, e, "even."), "l") },
			"One two three.\n\nFour five **six** @sleven."},
		{"text right at it", func(t *testing.T, e *Editor) { e.InsertText(placeBefore(t, e, "seven"), "and ") },
			"One two three.\n\nFour five **six** and @seven."},
		{"both sides at once", func(t *testing.T, e *Editor) {
			e.InsertText(placeBefore(t, e, "One"), "Zero ")
			e.InsertText(placeBefore(t, e, "."), "!")
			e.InsertText(placeBefore(t, e, "even."), "l")
		}, "Zero One two three!.\n\nFour five **six** @sleven."},
		{"its paragraph cut in two before it", func(t *testing.T, e *Editor) {
			setCaret(e, placeBefore(t, e, "five"))
			e.applyKeymap(&core.KeyEvent{Key: core.KeyEnter})
		}, "One two three.\n\nFour \n\nfive **six** @seven."},
		{"its text taken out", func(t *testing.T, e *Editor) {
			end := placeBefore(t, e, "seven")
			end.Offset += 3
			e.DeleteRange(Range{Anchor: placeBefore(t, e, "five"), Focus: end})
		}, "One two three.\n\nFour @en."},
		{"undone", func(t *testing.T, e *Editor) {
			e.InsertText(placeBefore(t, e, "two"), "and ")
			e.Undo()
		}, "One two three.\n\nFour five **six** @seven."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := mdEditor(src)
			pl := e.Track(placeBefore(t, e, "seven"))
			c.edit(t, e)
			p, ok := pl.Position()
			if !ok {
				t.Fatal("the place is gone")
			}
			e.InsertText(p, "@")
			if got := strings.TrimSpace(e.Source()); got != c.want {
				t.Errorf("the place is wrong\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestInsertionMarkInsertsWhereItIsNow(t *testing.T) {
	e := mdEditor("Alpha omega.")
	setCaret(e, placeBefore(t, e, "omega"))
	m := e.MarkInsertion(e.Selection.Focus, InsertionListening)
	setCaret(e, placeBefore(t, e, "Alpha"))
	typeText(e, "So: ")
	was := e.Selection
	m.SetState(InsertionWorking)
	if !m.Insert("beta ") {
		t.Fatal("nothing went in")
	}
	if got, want := strings.TrimSpace(e.Source()), "So: Alpha beta omega."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if e.Selection != was {
		t.Errorf("the caret moved from %v to %v", was, e.Selection)
	}
	if m.Insert("again") || len(e.insertionMarks) != 0 {
		t.Error("the mark did not end")
	}
	e.Undo()
	if got, want := strings.TrimSpace(e.Source()), "So: Alpha omega."; got != want {
		t.Errorf("one step back: got %q, want %q", got, want)
	}
}

func TestInsertionMarkTakesTheCaretAlong(t *testing.T) {
	e := mdEditor("Alpha omega.")
	setCaret(e, placeBefore(t, e, "omega"))
	m := e.MarkInsertion(e.Selection.Focus, InsertionListening)
	m.Insert("beta ")
	typeText(e, "gamma ")
	if got, want := strings.TrimSpace(e.Source()), "Alpha beta gamma omega."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestInsertionMarkLeavesNothingBehind(t *testing.T) {
	e := mdEditor("Alpha omega.")
	src := e.Source()
	m := e.MarkInsertion(placeBefore(t, e, "omega"), InsertionListening)
	if e.Source() != src || e.IsDirty() {
		t.Error("the mark is in the document")
	}
	m.Remove()
	if m.Insert("late") || e.Source() != src {
		t.Error("a removed mark still inserts")
	}
	m = e.MarkInsertion(placeBefore(t, e, "omega"), InsertionListening)
	e.SetEditable(false)
	if m.Insert("late") || e.Source() != src {
		t.Error("it inserts into a document that may not be edited")
	}
}

func TestInsertionMarkIsASuggestionWhileSuggesting(t *testing.T) {
	e := mdEditor("Alpha omega.")
	e.Author = "ana"
	e.SetSuggesting(true)
	m := e.MarkInsertion(placeBefore(t, e, "omega"), InsertionListening)
	m.Insert("beta ")
	list := e.Suggestions()
	if len(list) != 1 || list[0].Insert != "beta " || list[0].By != "ana" {
		t.Errorf("suggestions: %+v", list)
	}
}

func TestInsertionMarkNeighbors(t *testing.T) {
	e := mdEditor("Alpha omega.\n\nNext.")
	for _, c := range []struct {
		at            string
		before, after rune
	}{{"Alpha", 0, 'A'}, {"omega", ' ', 'o'}, {"mega", 'o', 'm'}, {"Next", 0, 'N'}} {
		m := e.MarkInsertion(placeBefore(t, e, c.at), InsertionListening)
		if b, a := m.Neighbors(); b != c.before || a != c.after {
			t.Errorf("at %q: %q and %q", c.at, b, a)
		}
	}
}
