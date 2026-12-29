package editors

import (
	"strings"
	"testing"
)

// all is the whole document as a range.
func all(e *Editor) Range { return Range{Anchor: FirstPosition(e.Doc), Focus: LastPosition(e.Doc)} }

// between is the range from the start of the text from to the end of the text to.
func between(t *testing.T, e *Editor, from, to string) Range {
	t.Helper()
	end := placeBefore(t, e, to)
	end.Offset += len([]rune(to))
	return Range{Anchor: placeBefore(t, e, from), Focus: end}
}

// decide accepts or rejects everything pending.
func decide(e *Editor, accept bool) string {
	var ids []string
	for _, s := range e.Suggestions() {
		ids = append(ids, s.IDs...)
	}
	if accept {
		e.AcceptSuggestion(ids...)
	} else {
		e.RejectSuggestion(ids...)
	}
	// A paragraph whose text is all gone is still there, empty, until the page is read
	// again.
	return strings.TrimSpace(strings.ReplaceAll(e.Source(), "\n\n\n\n", "\n\n"))
}

func TestSuggestReplacement(t *testing.T) {
	const table = "| A | B |\n| --- | --- |\n| 1 | 2 |"
	cases := []struct {
		name, old, next string
		want            Replacement
		accepted        string // next, when empty
	}{
		{"nothing to change", "The valve opens.", "The valve opens.", Replacement{}, ""},
		{"one word", "The valve opens slow.", "The valve opens slowly.", Replacement{Changes: 1}, ""},
		{"two words apart", "The vlave opens and than closes.", "The valve opens and then closes.", Replacement{Changes: 2}, ""},
		{"words side by side are one change", "It is a big dog here.", "It is one small dog here.", Replacement{Changes: 1}, ""},
		{"a word more", "Close the valve.", "Close the red valve.", Replacement{Changes: 1}, ""},
		{"a word less", "Close the the valve.", "Close the valve.", Replacement{Changes: 1}, ""},
		{"at both ends", "close the valve", "Close the valve.", Replacement{Changes: 2}, ""},
		{"a link stays", "See teh [setup page](/setup) first.", "See the [setup page](/setup) first.", Replacement{Changes: 1}, ""},
		{"a new link", "See the setup page first.", "See the [setup page](/setup) first.", Replacement{Changes: 1}, ""},
		{"bold", "Never open it.", "**Never** open it.", Replacement{Changes: 1}, ""},
		{"a heading and its text", "## Setup teh pump\n\nTurn it on.", "## Set up the pump\n\nTurn it on.", Replacement{Changes: 1}, ""},
		{"list items", "- turn it on\n- wait an minute", "- Turn it on\n- Wait a minute", Replacement{Changes: 2}, ""},
		{"another paragraph", "First one here.", "First one here.\n\nA second one.", Replacement{Changes: 1}, ""},
		{"another paragraph in front", "The first one here.\n\nLast words.", "Something new.\n\nThe first one here.\n\nLast words.", Replacement{Changes: 1}, ""},
		{"another list item", "- turn it on\n- wait a minute", "- turn it on\n- open the valve\n- wait a minute", Replacement{Changes: 1}, ""},
		{"a whole list", "Do this.", "Do this.\n\n- turn it on\n- wait", Replacement{Changes: 2}, ""},
		{"a paragraph less", "Keep this text.\n\nDrop that one.\n\nAnd keep these words.", "Keep this text.\n\nAnd keep these words.", Replacement{Changes: 1}, ""},
		{"a word with an apostrophe", "It don't open.", "It doesn't open.", Replacement{Changes: 1}, ""},
		{"one paragraph less and another more", "Keep this text.\n\nDrop that old one.\n\nAnd keep these words.", "A fresh start here.\n\nKeep this text.\n\nAnd keep these words.", Replacement{Changes: 2}, ""},
		{"a table is left alone", "Teh table:\n\n" + table, "The table:\n\n" + strings.Replace(table, "2", "3", 1), Replacement{Changes: 1, Skipped: 1}, "The table:\n\n" + table},
		{"code is left alone", "Teh code:\n\n```sh\nls -a\n```", "The code:\n\n```sh\nls -l\n```", Replacement{Changes: 1, Skipped: 1}, "The code:\n\n```sh\nls -a\n```"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, accept := range []bool{true, false} {
				e := mdEditor(c.old)
				e.Author = "ana"
				before := strings.TrimSpace(e.Source())
				if got := e.SuggestReplacement(all(e), c.next); got != c.want {
					t.Errorf("it did %+v, want %+v", got, c.want)
				}
				if now := strings.TrimSpace(e.Source()); now != before {
					t.Errorf("the text changed before anybody accepted: %q", now)
				}
				for _, s := range e.Suggestions() {
					if s.By != "ana" {
						t.Errorf("a suggestion by %q", s.By)
					}
				}
				want := before
				if accept {
					if want = c.accepted; want == "" {
						want = c.next
					}
					want = strings.TrimSpace(mdEditor(want).Source())
				}
				if got := decide(e, accept); got != want {
					t.Errorf("accept %v:\n got %q\nwant %q", accept, got, want)
				}
			}
			e := mdEditor(c.old)
			before := e.Source()
			e.SuggestReplacement(all(e), c.next)
			if c.want.Changes > 0 {
				e.Undo()
			}
			if len(e.Suggestions()) != 0 || e.Source() != before {
				t.Errorf("one step back leaves %+v in %q", e.Suggestions(), e.Source())
			}
		})
	}
}

func TestSuggestReplacementOfAPart(t *testing.T) {
	e := mdEditor("One teh two teh three.\n\nFour teh five.\n\nSix teh seven.")
	r := between(t, e, "two", "three")
	if got, want := e.SourceIn(r), "two teh three"; got != want {
		t.Errorf("SourceIn: %q, want %q", got, want)
	}
	if got := e.SuggestReplacement(r, "two the three"); got.Changes != 1 {
		t.Errorf("%+v", got)
	}
	// From the middle of one paragraph to the middle of another: whole paragraphs are
	// asked about, and what is outside the range stays.
	r = between(t, e, "five", "Six")
	if got, want := e.SourceIn(r), "Four teh five.\n\nSix teh seven."; got != want {
		t.Errorf("SourceIn: %q, want %q", got, want)
	}
	if got := e.SuggestReplacement(r, "Four the five!\n\nSixth the seven."); got.Changes != 2 {
		t.Errorf("%+v", got)
	}
	if got, want := decide(e, true), "One teh two the three.\n\nFour teh five!\n\nSixth teh seven."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSuggestReplacementBesideOtherSuggestions(t *testing.T) {
	e := mdEditor("Open teh valve now.")
	e.Author = "ben"
	e.SetSuggesting(true)
	e.InsertText(placeBefore(t, e, "valve"), "red ")
	e.SetSuggesting(false)
	e.Author = "ana"
	if got, want := e.SourceIn(all(e)), "Open teh valve now."; got != want {
		t.Errorf("SourceIn: %q, want %q", got, want)
	}
	e.SuggestReplacement(all(e), "Open the valve slowly.")
	by := map[string]int{}
	for _, s := range e.Suggestions() {
		by[s.By]++
	}
	if by["ben"] != 1 || by["ana"] != 2 {
		t.Errorf("suggestions: %+v", e.Suggestions())
	}
	if got, want := decide(e, true), "Open the red valve slowly."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSuggestReplacementIsSavedAndReadBack(t *testing.T) {
	const old, next = "First teh one.\n\n- a thing\n- a pump", "First the one.\n\nIn between.\n\n- a thing\n- a valve\n- a pump"
	e := mdEditor(old)
	e.Author = "ana"
	e.SuggestReplacement(all(e), next)
	saved := e.SavePoint().Review
	n := len(e.Suggestions())
	back := mdEditor(old)
	back.LoadReview(saved)
	if got := len(back.Suggestions()); got != n || n != 3 {
		t.Errorf("%d suggestions came back of %d", got, n)
	}
	if got, want := decide(back, true), strings.TrimSpace(mdEditor(next).Source()); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSuggestReplacementNeedsAnEditableEditor(t *testing.T) {
	e := mdEditor("Teh text.")
	e.SetEditable(false)
	if got := e.SuggestReplacement(all(e), "The text."); got != (Replacement{}) || len(e.Suggestions()) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestSplitWords(t *testing.T) {
	for in, want := range map[string]string{
		"open the valve.":   "open| |the| |valve|.",
		"don't, it’s 'red'": "don't|,| |it’s| |'|red|'",
		"the valves' end":   "the| |valves|'| |end",
		"港町 tour":           "港|町| |tour",
	} {
		if got := strings.Join(splitWords(in), "|"); got != want {
			t.Errorf("splitWords(%q) = %q, want %q", in, got, want)
		}
	}
}
