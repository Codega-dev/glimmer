package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func anchoredComment(id string, status AnchorStatus) Comment {
	c := cm(id, "", "Is this clause still right?")
	c.Anchor.Kind, c.Anchor.Before, c.Anchor.Target, c.Anchor.After = AnchorQuote, "renewal clause reads ", "auto-renews annually", " unless"
	c.Anchor.Status = status
	return c
}

func TestDiscussionAnchoredRowShowsQuoteJumpAndResolve(t *testing.T) {
	d, _ := newTestDiscussion(t, anchoredComment("a", AnchorAttached))
	q, ok := d.find("a", "row-quote").(*Label)
	if !ok || q.Text != "…renewal clause reads auto-renews annually unless…" {
		t.Fatalf("quote = %v", d.find("a", "row-quote"))
	}
	if d.find("a", "row-jump") == nil {
		t.Error("anchored row lacks Jump")
	}
	if l, ok := d.find("a", "row-resolve").(*Link); !ok || l.Text != "Resolve" {
		t.Errorf("resolve link = %v", d.find("a", "row-resolve"))
	}
	if d.find("a", "row-orphaned") != nil {
		t.Error("attached row shows the orphaned caption")
	}
}

func TestDiscussionOrphanedRowShowsCaptionAndNoJump(t *testing.T) {
	d, _ := newTestDiscussion(t, anchoredComment("o", AnchorOrphaned))
	if d.find("o", "row-orphaned") == nil {
		t.Error("orphaned row lacks its caption")
	}
	if d.find("o", "row-jump") != nil {
		t.Error("orphaned row must not offer Jump")
	}
	if d.find("o", "row-quote") == nil {
		t.Error("orphaned row still shows the quote")
	}
}

func TestDiscussionResolvedRowCollapsesAndExpandsWithReopen(t *testing.T) {
	c := anchoredComment("r", AnchorAttached)
	c.Resolution.State = Resolved
	d, _ := newTestDiscussion(t, c)
	if d.find("r", "row-resolved-label") == nil {
		t.Fatal("no Resolved label")
	}
	if d.find("r", "row-body") != nil || d.find("r", "row-quote") != nil {
		t.Error("collapsed row must show one line, no body or quote")
	}
	click(d.find("r", "row-resolved-toggle"))
	if d.find("r", "row-body") == nil {
		t.Fatal("expanding must show the body")
	}
	if l, ok := d.find("r", "row-resolve").(*Link); !ok || l.Text != "Reopen" {
		t.Errorf("expanded resolved row must offer Reopen, got %v", d.find("r", "row-resolve"))
	}
	click(d.find("r", "row-resolved-toggle"))
	if d.find("r", "row-body") != nil {
		t.Error("collapsing must hide the body again")
	}
}

func TestDiscussionProposalShowsAcceptRejectThenVerdict(t *testing.T) {
	c := cm("p", "", "")
	c.Proposal = &CommentProposal{Summary: `Suggests changing "Q1" to "Q2".`, Detail: "- Q1\n+ Q2"}
	d, src := newTestDiscussion(t, c)
	if d.find("p", "row-proposal-accept") == nil || d.find("p", "row-proposal-reject") == nil {
		t.Fatal("undecided proposal lacks Accept/Reject")
	}
	if d.find("p", "row-verdict") != nil {
		t.Error("undecided proposal shows a verdict")
	}
	if d.find("p", "row-proposal-detail") != nil {
		t.Error("detail must start collapsed")
	}
	click(d.find("p", "row-proposal-toggle"))
	if d.find("p", "row-proposal-detail") == nil || d.find("p", "row-proposal-diff-1") == nil {
		t.Error("toggle must expand the diff")
	}

	c.Resolution.State, c.Resolution.By, c.Resolution.At = Accepted, "Priya S.", discNow.Add(-2*time.Hour)
	src.Update(c)
	if d.find("p", "row-proposal-accept") != nil || d.find("p", "row-proposal-reject") != nil {
		t.Error("decided proposal still offers Accept/Reject")
	}
	v, ok := d.find("p", "row-verdict").(*Label)
	if !ok || v.Text != "Accepted by Priya S. · 2h ago" {
		t.Errorf("verdict = %v", d.find("p", "row-verdict"))
	}
}

func TestDiscussionFailedDeliveryShowsRetry(t *testing.T) {
	c := cm("f", "", "Following up")
	c.Channel.Name = "Email"
	c.Delivery.State, c.Delivery.Detail = DeliveryFailed, "relay refused connection"
	ok := cm("s", "", "Sent one")
	ok.Channel.Name = "Email"
	ok.Delivery.State, ok.Delivery.Detail = DeliverySent, "Sent to jane@acme.com"
	d, _ := newTestDiscussion(t, c, ok)
	if d.find("f", "row-delivery-retry") == nil {
		t.Error("failed delivery lacks Retry")
	}
	if l, _ := d.find("f", "row-delivery-text").(*Label); l == nil || l.Text != "Not sent: relay refused connection" {
		t.Errorf("failure caption = %v", d.find("f", "row-delivery-text"))
	}
	if d.find("s", "row-delivery-retry") != nil {
		t.Error("sent row offers Retry")
	}
}

func TestDiscussionOverflowMenuAbsentWithoutItems(t *testing.T) {
	plain := cm("p", "", "someone else's note")
	mine := cm("m", "", "my note")
	mine.Mine = true
	inbound := cm("i", "", "email")
	inbound.Channel.Name, inbound.Channel.Inbound = "Email", true
	d, _ := newTestDiscussion(t, plain, mine, inbound)
	if d.find("p", "row-menu") != nil {
		t.Error("row without entries has an overflow menu")
	}
	if d.find("m", "row-menu") == nil || d.find("i", "row-menu") == nil {
		t.Error("rows with entries lack the overflow menu")
	}
}

func TestDiscussionSetTargetHighlightsAndScrolls(t *testing.T) {
	d, _ := newTestDiscussion(t, manyComments(14)...)
	r := render.Rect{W: 500, H: 400}
	d.Measure(render.Constraints{MaxW: 500, MaxH: 400})
	d.Layout(r)
	d.timeline.ScrollTo(0, 0)
	d.Layout(r)
	if _, y := d.timeline.ScrollOffset(); y != 0 {
		t.Fatalf("starts scrolled: %d", y)
	}
	d.SetTarget("c12")
	d.Layout(r)
	if _, y := d.timeline.ScrollOffset(); y == 0 {
		t.Error("SetTarget did not scroll the row into view")
	}
	row := d.find("c12", "comment-row").(*Container)
	if row.BorderColor != theme.TokenColor(theme.ColorPrimary) {
		t.Errorf("target ring = %v, want Primary", row.BorderColor)
	}
	if other := d.find("c01", "comment-row").(*Container); !other.BorderColor.IsZero() {
		t.Error("a non-target row is highlighted")
	}
}
