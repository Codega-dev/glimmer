package inputs

import (
	"fmt"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var discNow = time.Date(2026, 1, 7, 12, 0, 0, 0, time.UTC)

// newTestDiscussion binds a CommentSliceSource over items.
func newTestDiscussion(t *testing.T, items ...Comment) (*Discussion, *CommentSliceSource) {
	t.Helper()
	installChatTheme(t)
	installPopupLayer(t)
	t.Cleanup(clock.Set(clock.Fixed(discNow)))
	d := NewDiscussion("disc")
	src := &CommentSliceSource{Items: items}
	d.SetSource(src)
	return d, src
}

func cm(id, parent, body string) Comment {
	c := Comment{ID: id, ParentID: parent, Body: body, At: discNow.Add(-time.Hour)}
	c.Author.Name, c.Author.Initials = "Pat", "P"
	return c
}

func (d *Discussion) find(cid, part string) core.Widget {
	return core.FindByID(d, d.rowPart(cid, part))
}

func click(w core.Widget) {
	switch x := w.(type) {
	case *Link:
		x.fire()
	case *Button:
		x.clicked.Publish(struct{}{})
	case *Chip:
		x.Button.clicked.Publish(struct{}{})
	}
}

func TestDiscussionIndentsOneSpaceStepPerLevelCappedAtThree(t *testing.T) {
	d, _ := newTestDiscussion(t,
		cm("a", "", "0"), cm("b", "a", "1"), cm("c", "b", "2"),
		cm("d", "c", "3"), cm("e", "d", "4"), cm("f", "e", "5"))
	d.Measure(render.Constraints{MaxW: 600, MaxH: 2000})
	d.Layout(render.Rect{W: 600, H: 2000})
	step := theme.Active().Tokens.Space(6)
	want := map[string]int{"a": 0, "b": 1, "c": 2, "d": 3, "e": 3, "f": 3}
	for id, lvl := range want {
		row := d.find(id, "comment-row")
		if row == nil {
			t.Fatalf("no row for %s", id)
		}
		got := row.Bounds().X - d.timeline.Bounds().X
		if got != step*lvl {
			t.Errorf("%s: indent %d, want %d (level %d)", id, got, step*lvl, lvl)
		}
	}
}

func TestDiscussionCollapsesBeyondThreeReplies(t *testing.T) {
	three := []Comment{cm("p", "", "parent"), cm("r1", "p", ""), cm("r2", "p", ""), cm("r3", "p", "")}
	d, _ := newTestDiscussion(t, three...)
	for _, id := range []string{"r1", "r2", "r3"} {
		if d.find(id, "comment-row") == nil {
			t.Errorf("%s hidden with exactly 3 replies", id)
		}
	}
	if d.find("p", "replies-collapsed") != nil {
		t.Error("expander shown with 3 replies")
	}

	five := append(three, cm("r4", "p", ""), cm("r5", "p", ""))
	d, _ = newTestDiscussion(t, five...)
	for _, id := range []string{"r1", "r2", "r3"} {
		if d.find(id, "comment-row") != nil {
			t.Errorf("%s shown; only the newest two replies should be", id)
		}
	}
	for _, id := range []string{"r4", "r5"} {
		if d.find(id, "comment-row") == nil {
			t.Errorf("%s missing", id)
		}
	}
	more := d.find("p", "replies-collapsed").(*Link)
	if more.Text != "Show 3 earlier replies" {
		t.Errorf("expander = %q", more.Text)
	}
	click(more)
	if d.find("r1", "comment-row") == nil || d.find("p", "replies-collapsed") != nil {
		t.Error("expanding must show every reply and drop the expander")
	}
}

func manyComments(n int) []Comment {
	var cs []Comment
	for i := 0; i < n; i++ {
		cs = append(cs, cm(fmt.Sprintf("c%02d", i), "", "line one of a body\nline two\nline three"))
	}
	return cs
}

func TestDiscussionFollowsNewestOnlyWhenAtEnd(t *testing.T) {
	d, src := newTestDiscussion(t, manyComments(12)...)
	r := render.Rect{W: 500, H: 400}
	d.Measure(render.Constraints{MaxW: 500, MaxH: 400})
	d.Layout(r)
	d.timeline.ScrollTo(0, 1<<30)
	if _, y := d.timeline.ScrollOffset(); y == 0 {
		t.Fatal("timeline does not overflow; test needs more rows")
	}

	src.Append(cm("new1", "", "x"))
	d.Layout(r)
	_, endY := d.timeline.ScrollOffset()
	if endY != d.timeline.scroll.maxOffY() {
		t.Errorf("at end: offset %d, want end %d", endY, d.timeline.scroll.maxOffY())
	}

	d.timeline.ScrollTo(0, 0)
	d.Layout(r)
	src.Append(cm("new2", "", "x"))
	d.Layout(r)
	if _, y := d.timeline.ScrollOffset(); y != 0 {
		t.Errorf("scrolled up: offset %d, must stay 0", y)
	}
}

func TestDiscussionOneModeHasNoToggleAndTwoModesDo(t *testing.T) {
	d, _ := newTestDiscussion(t)
	if d.modeGroup != nil {
		t.Fatal("single mode rendered a toggle")
	}
	d.SetModes([]DiscussionMode{
		{Key: "note", Label: "Note", SubmitLabel: "Add note", Tinted: true, WithAudience: true},
		{Key: "email", Label: "Email", SubmitLabel: "Send email", WithRecipients: true},
	})
	if d.modeGroup == nil || d.modeGroup.Len() != 2 {
		t.Fatal("two modes must render a two-option toggle")
	}
	if d.submit.Label.Text != "Add note" || d.to.IsVisible() {
		t.Errorf("note mode: submit %q, to visible %v", d.submit.Label.Text, d.to.IsVisible())
	}
	d.modeGroup.Select(1)
	if !d.to.IsVisible() || d.submit.Label.Text != "Send email" {
		t.Errorf("email mode: submit %q, to visible %v", d.submit.Label.Text, d.to.IsVisible())
	}
}

func TestDiscussionUnavailableModeIsDisabledAndOtherStaysLive(t *testing.T) {
	d, _ := newTestDiscussion(t)
	d.SetModes([]DiscussionMode{
		{Key: "note", Label: "Note", SubmitLabel: "Add note"},
		{Key: "email", Label: "Email", SubmitLabel: "Send email", Unavailable: "no sender is configured"},
	})
	if d.modeGroup.Button(1).Enabled {
		t.Error("unavailable mode is enabled")
	}
	if !d.modeGroup.Button(0).Enabled {
		t.Error("the other mode must stay live")
	}
	if !d.modeNote.IsVisible() || d.modeNote.Text != "Email unavailable: no sender is configured" {
		t.Errorf("caption = %q visible=%v", d.modeNote.Text, d.modeNote.IsVisible())
	}
	d.modeGroup.Select(1)
	if d.modeIdx != 0 {
		t.Errorf("selecting the unavailable mode switched to %d", d.modeIdx)
	}
}

func TestDiscussionMentionPickInsertsPlainNameAndSubmitCarriesID(t *testing.T) {
	d, _ := newTestDiscussion(t)
	d.SetMentionSupplier(func(q string, deliver func([]MentionCandidate)) {
		deliver([]MentionCandidate{{ID: "u-1", Name: "Alex Chen", Detail: "alex@example.com"}})
	})
	var got []DiscussionSubmission
	d.SubscribeSubmitted(func(s DiscussionSubmission) { got = append(got, s) })

	d.text.SetText("thanks @Al")
	if d.mentions == nil || !d.mentions.IsOpen() {
		t.Fatal("mention popup did not open")
	}
	d.mentions.PickHighlighted()
	if d.text.Text() != "thanks @Alex Chen " {
		t.Fatalf("composer = %q, want plain @Name", d.text.Text())
	}
	click(d.submit)
	if len(got) != 1 {
		t.Fatalf("Submitted fired %d times", len(got))
	}
	if len(got[0].Mentions) != 1 || got[0].Mentions[0] != (Mention{ID: "u-1", Name: "Alex Chen"}) {
		t.Errorf("Mentions = %v", got[0].Mentions)
	}
	if got[0].Text != "thanks @Alex Chen" {
		t.Errorf("Text = %q", got[0].Text)
	}
}

func TestDiscussionSubmitDisabledWhenEmptyAndNeedsToInEmail(t *testing.T) {
	d, _ := newTestDiscussion(t)
	d.SetModes([]DiscussionMode{{Key: "email", Label: "Email", SubmitLabel: "Send", WithRecipients: true},
		{Key: "note", Label: "Note", SubmitLabel: "Add"}})
	if d.submit.Enabled {
		t.Error("empty body must disable submit")
	}
	d.text.SetText("hello")
	if d.submit.Enabled {
		t.Error("email without To must disable submit")
	}
	d.to.SetValues([]string{"a@b.c"})
	d.to.changed.Publish([]string{"a@b.c"})
	if !d.submit.Enabled {
		t.Error("body + To must enable submit")
	}
}

func TestDiscussionEveryCommandPublishesOnce(t *testing.T) {
	mine := cm("m", "", "mine")
	mine.Mine = true
	inbound := cm("i", "", "inbound")
	inbound.Channel.Name, inbound.Channel.Inbound = "Email", true
	inbound.Attachments = []CommentAttachment{{Name: "a.pdf", Size: "1 KB"}}
	failed := cm("f", "", "failed")
	failed.Channel.Name = "Email"
	failed.Delivery.State, failed.Delivery.Detail = DeliveryFailed, "refused"
	anchored := cm("q", "", "anchored")
	anchored.Anchor.Kind, anchored.Anchor.Target = AnchorQuote, "text"
	prop := cm("p", "", "prop")
	prop.Proposal = &CommentProposal{Summary: "change"}

	d, _ := newTestDiscussion(t, mine, inbound, failed, anchored, prop)
	d.SetModes([]DiscussionMode{{Key: "note", Label: "Note", WithAudience: true}, {Key: "email", Label: "Email"}})
	counts := map[string]int{}
	d.SubscribeReplyRequested(func(id string) { counts["reply:"+id]++ })
	d.SubscribeEditRequested(func(e DiscussionEdit) { counts["edit:"+e.ID+":"+e.Text]++ })
	d.SubscribeDeleteRequested(func(id string) { counts["delete:"+id]++ })
	d.SubscribeResolveRequested(func(r DiscussionResolve) { counts[fmt.Sprintf("resolve:%s:%d", r.ID, r.State)]++ })
	d.SubscribeRetryRequested(func(id string) { counts["retry:"+id]++ })
	d.SubscribeJumpRequested(func(id string) { counts["jump:"+id]++ })
	d.SubscribeAttachmentOpened(func(a DiscussionAttachment) { counts["open:"+a.ID+":"+a.Name]++ })
	d.SubscribeOriginalRequested(func(id string) { counts["original:"+id]++ })
	d.SubscribeAttachRequested(func() { counts["attach"]++ })

	click(d.find("m", "row-reply"))
	d.menuItems(mine)[1].OnClick() // Delete
	d.menuItems(inbound)[0].OnClick()
	click(d.find("f", "row-delivery-retry"))
	click(d.find("q", "row-jump"))
	click(d.find("q", "row-resolve"))
	click(d.find("p", "row-proposal-accept"))
	click(d.find("p", "row-proposal-reject"))
	click(core.FindByID(d, d.rowPart("i", "row-attachment-0")))
	click(d.attach)
	// Edit goes through the inline composer.
	d.menuItems(mine)[0].OnClick()
	d.inline.text.SetText("edited")
	click(core.FindByID(d, d.rowPart("m", "inline-submit")))

	want := []string{"reply:m", "delete:m", "original:i", "retry:f", "jump:q",
		"resolve:q:1", "resolve:p:2", "resolve:p:3", "open:i:a.pdf", "attach", "edit:m:edited"}
	for _, k := range want {
		if counts[k] != 1 {
			t.Errorf("%s published %d times, want 1", k, counts[k])
		}
	}
	if len(counts) != len(want) {
		t.Errorf("unexpected publications: %v", counts)
	}
}

func TestDiscussionInlineReplyInheritsParentMode(t *testing.T) {
	email := cm("e", "", "hello")
	email.Channel.Name, email.Channel.Inbound = "Email", true
	d, _ := newTestDiscussion(t, email)
	d.SetModes([]DiscussionMode{{Key: "note", Label: "Note", Tinted: true}, {Key: "email", Label: "Email"}})
	var got []DiscussionSubmission
	d.SubscribeSubmitted(func(s DiscussionSubmission) { got = append(got, s) })
	click(d.find("e", "row-reply"))
	d.inline.text.SetText("sure")
	click(core.FindByID(d, d.rowPart("e", "inline-submit")))
	if len(got) != 1 || got[0].ModeKey != "email" || got[0].ParentID != "e" || got[0].Text != "sure" {
		t.Errorf("submission = %+v", got)
	}
}

func TestDiscussionThreadBarHiddenUnderTwoComments(t *testing.T) {
	d, src := newTestDiscussion(t, cm("a", "", "x"))
	d.SetFilters([]ComboOption{{Value: "", Label: "All"}, {Value: "notes", Label: "Notes"}})
	if d.bar.IsVisible() {
		t.Error("bar visible with one comment")
	}
	src.Append(cm("b", "", "y"))
	if !d.bar.IsVisible() {
		t.Error("bar hidden with two comments")
	}
}

// TestDiscussionFilterAndModeAreSegmented pins the one-segmented-control
// contract: the thread filter and the composer mode toggle are Segmented
// groups; SetFilters with three options selects the first without publishing;
// choosing an unavailable mode snaps back silently.
func TestDiscussionFilterAndModeAreSegmented(t *testing.T) {
	d, _ := newTestDiscussion(t)
	if d.filterBtn.Look != ButtonGroupSegmented {
		t.Errorf("thread filter Look = %v, want Segmented", d.filterBtn.Look)
	}

	var fired []int
	unsub := d.filterBtn.SubscribeChanged(func(i int) { fired = append(fired, i) })
	defer unsub()
	d.SetFilters([]ComboOption{
		{Value: "", Label: "All"},
		{Value: "notes", Label: "Notes"},
		{Value: "email", Label: "Email"},
	})
	if d.filterBtn.Len() != 3 {
		t.Fatalf("thread filter members = %d, want 3", d.filterBtn.Len())
	}
	if got := d.filterBtn.Active(); got != 0 {
		t.Errorf("thread filter Active() = %d, want 0 (first selected)", got)
	}
	if len(fired) != 0 {
		t.Errorf("SetFilters published %d changes, want none", len(fired))
	}

	d.SetModes([]DiscussionMode{
		{Key: "note", Label: "Note", SubmitLabel: "Add note"},
		{Key: "email", Label: "Email", SubmitLabel: "Send email", Unavailable: "no sender is configured"},
	})
	if d.modeGroup == nil {
		t.Fatal("two modes must render a mode toggle")
	}
	if d.modeGroup.Look != ButtonGroupSegmented {
		t.Errorf("mode toggle Look = %v, want Segmented", d.modeGroup.Look)
	}

	var modeFired []int
	unsubMode := d.modeGroup.SubscribeChanged(func(i int) { modeFired = append(modeFired, i) })
	defer unsubMode()
	d.modeGroup.Select(1) // unavailable: the handler snaps back
	if d.modeIdx != 0 {
		t.Errorf("choosing the unavailable mode switched to %d, want snap-back to 0", d.modeIdx)
	}
	if got := d.modeGroup.Active(); got != 0 {
		t.Errorf("mode toggle Active() = %d after unavailable pick, want 0", got)
	}
	if len(modeFired) != 1 {
		t.Errorf("unavailable pick published %d changes, want 1 (the click only, snap-back silent)", len(modeFired))
	}
}

func TestDiscussionStates(t *testing.T) {
	d, src := newTestDiscussion(t)
	if !d.empty.IsVisible() || d.empty.Text != "No comments yet" {
		t.Error("empty state missing")
	}
	src.Append(cm("a", "", "x"))
	if d.empty.IsVisible() {
		t.Error("empty state stays with a comment")
	}
	d.errMsg = "source offline"
	d.refresh()
	if !d.notice.IsVisible() || d.notice.Body != "source offline" {
		t.Error("source error notice missing")
	}
	d.errMsg, d.loading = "", true
	d.refresh()
	if !d.loadBox.IsVisible() || d.empty.IsVisible() {
		t.Error("loading state wrong")
	}
}
