package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// A reply being typed stays, with its focus, while others post, and moves to
// the composer when the post it answers is deleted.
func TestDiscussionKeepsTheReplyBox(t *testing.T) {
	d, src := newTestDiscussion(t, cm("a", "", "first"), cm("b", "", "second"))
	click(d.find("a", "row-reply"))
	in := d.find("a", "inline-text").(*TextInput)
	in.SetText("half a rep")
	dispatch.SetFocus(in)
	defer dispatch.SetFocus(nil)

	src.Append(cm("c", "", "third"))
	src.Update(cm("a", "", "first, edited"))
	if got := d.find("a", "inline-text"); got != core.Widget(in) {
		t.Fatal("the box was replaced")
	}
	if in.Text() != "half a rep" || dispatch.Focused() != core.Widget(in) {
		t.Fatalf("text %q, focus %v", in.Text(), dispatch.Focused())
	}
	if core.FindByID(d.find("a", "item"), in.ID()) == nil {
		t.Error("the box is not under its post")
	}
	if !d.Unsent() {
		t.Error("the text does not count as unsent")
	}

	src.Remove("a")
	if d.text.Text() != "half a rep" {
		t.Errorf("composer = %q, want the reply that lost its post", d.text.Text())
	}
}

// What shows the same is not built again.
func TestDiscussionLeavesUnchangedRowsAlone(t *testing.T) {
	d, src := newTestDiscussion(t, cm("a", "", "first"))
	row := d.find("a", "comment-row")
	src.Reload()
	if d.find("a", "comment-row") != row {
		t.Error("the same comments rebuilt the row")
	}
	src.Update(cm("a", "", "other"))
	if d.find("a", "comment-row") == row {
		t.Error("another text did not rebuild the row")
	}
}

// A submission the host could not take goes back where it was typed.
func TestDiscussionGivesTextBack(t *testing.T) {
	d, _ := newTestDiscussion(t, cm("a", "", "first"))
	d.SubscribeSubmitted(d.GiveBack)
	d.text.SetText("a comment")
	d.submitComposer()
	if d.text.Text() != "a comment" || !d.submit.IsEnabled() {
		t.Errorf("composer = %q", d.text.Text())
	}
	click(d.find("a", "row-reply"))
	d.find("a", "inline-text").(*TextInput).SetText("a reply")
	click(d.find("a", "inline-submit"))
	if in, _ := d.find("a", "inline-text").(*TextInput); in == nil || in.Text() != "a reply" {
		t.Error("the reply is gone")
	}
}

// A row offers what this viewer may do, and nothing else.
func TestDiscussionOffersWhatIsAllowed(t *testing.T) {
	plain := cm("a", "", "x")
	plain.Anchor.Kind = AnchorDocument
	read := plain
	read.ID, read.NoReply, read.NoResolve = "b", true, true
	other := plain
	other.ID, other.NoResolve, other.CanDelete = "c", true, true
	ask := cm("p", "", "")
	ask.Proposal = &CommentProposal{Summary: "Add “x”"}
	lost := ask
	lost.ID, lost.Proposal = "q", &CommentProposal{Summary: "Add “y”", Unplaced: true}
	seen := ask
	seen.ID, seen.Proposal, seen.NoReply = "r", &CommentProposal{Summary: "Add “z”", Undecidable: true}, true
	d, _ := newTestDiscussion(t, plain, read, other, ask, lost, seen)
	for _, c := range []struct {
		id, part string
		want     bool
	}{
		{"a", "row-reply", true}, {"a", "row-resolve", true}, {"a", "row-menu", false},
		{"b", "row-reply", false}, {"b", "row-resolve", false}, {"b", "row-actions", false},
		{"c", "row-reply", true}, {"c", "row-resolve", false}, {"c", "row-menu", true},
		{"p", "row-proposal-accept", true}, {"p", "row-proposal-reject", true},
		{"q", "row-proposal-accept", false}, {"q", "row-proposal-reject", true}, {"q", "row-proposal-unplaced", true},
		{"r", "row-proposal-accept", false}, {"r", "row-proposal-reject", false}, {"r", "row-reply", false},
	} {
		if got := d.find(c.id, c.part) != nil; got != c.want {
			t.Errorf("%s of %s is there: %v, want %v", c.part, c.id, got, c.want)
		}
	}
	if got := d.countText(); got != "3 comments, 3 suggestions" {
		t.Errorf("count = %q", got)
	}
}
