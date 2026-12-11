package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func walkDiscussionWidgets(w core.Widget, fn func(core.Widget)) {
	fn(w)
	for _, ch := range w.Children() {
		walkDiscussionWidgets(ch, fn)
	}
}

func TestDiscussionContactAvatarUsesIcon(t *testing.T) {
	c := cm("m", "", "Hello from Jane")
	c.Author.Kind = AuthorContact
	c.Author.Name = "Jane Doe"
	c.Author.Detail = "jane@acme.com"
	d, _ := newTestDiscussion(t, c)
	av, ok := d.find("m", "row-avatar").(*Avatar)
	if !ok {
		t.Fatalf("row-avatar = %T, want *Avatar", d.find("m", "row-avatar"))
	}
	if av.Icon != "mail" {
		t.Errorf("avatar Icon = %q, want mail", av.Icon)
	}
	if av.Label != "" {
		t.Errorf("avatar Label = %q, want empty for a contact author", av.Label)
	}
	var bad []string
	walkDiscussionWidgets(d.timeline, func(w core.Widget) {
		if a, ok := w.(*Avatar); ok {
			for _, r := range a.Label {
				if r > 0x2000 {
					bad = append(bad, a.Label)
					break
				}
			}
		}
	})
	if len(bad) > 0 {
		t.Errorf("avatar labels with runes above U+2000: %q", bad)
	}
}

func TestDiscussionFailedDeliveryIsErrorStyled(t *testing.T) {
	c := cm("f", "", "Following up")
	c.Channel.Name = "Email"
	c.Delivery.State, c.Delivery.Detail = DeliveryFailed, "relay refused connection"
	d, _ := newTestDiscussion(t, c)
	lbl, ok := d.find("f", "row-delivery-text").(*Label)
	if !ok {
		t.Fatalf("row-delivery-text = %T, want *Label", d.find("f", "row-delivery-text"))
	}
	if lbl.TextColor != theme.TokenColor(theme.ColorError) {
		t.Errorf("delivery text colour = %v, want the Error token", lbl.TextColor)
	}
	retry, ok := d.find("f", "row-delivery-retry").(*Link)
	if !ok {
		t.Fatalf("row-delivery-retry = %T, want *Link", d.find("f", "row-delivery-retry"))
	}
	if retry.Typography != theme.UITextStyleCaption {
		t.Errorf("retry Typography = %v, want Caption", retry.Typography)
	}
	d.Measure(render.Constraints{MaxW: 500, MaxH: 1000})
	d.Layout(render.Rect{W: 500, H: 1000})
	line := d.find("f", "row-delivery")
	if line.Bounds().H > 2*lbl.Bounds().H {
		t.Errorf("row-delivery height %d exceeds twice the caption line height %d", line.Bounds().H, lbl.Bounds().H)
	}
}

func TestDiscussionInlineLinksShareCaptionSize(t *testing.T) {
	r := cm("r", "", "done")
	r.Resolution.State = Resolved
	d, _ := newTestDiscussion(t, anchoredComment("a", AnchorAttached), r)
	jump, ok := d.find("a", "row-jump").(*Link)
	if !ok {
		t.Fatalf("row-jump = %T, want *Link", d.find("a", "row-jump"))
	}
	if jump.Typography != theme.UITextStyleCaption {
		t.Errorf("row-jump Typography = %v, want Caption", jump.Typography)
	}
	tg, ok := d.find("r", "row-resolved-toggle").(*Link)
	if !ok {
		t.Fatalf("row-resolved-toggle = %T, want *Link", d.find("r", "row-resolved-toggle"))
	}
	if tg.Typography != theme.UITextStyleCaption {
		t.Errorf("row-resolved-toggle Typography = %v, want Caption", tg.Typography)
	}
	reply, ok := d.find("a", "row-reply").(*Link)
	if !ok {
		t.Fatalf("row-reply = %T, want *Link", d.find("a", "row-reply"))
	}
	if reply.Typography != theme.UITextStyleInherit {
		t.Errorf("row-reply Typography = %v, want the default size", reply.Typography)
	}
}

func TestDiscussionProposalHasNoBodyView(t *testing.T) {
	p := cm("p", "", "")
	p.Proposal = &CommentProposal{Summary: `Suggests changing "Q1" to "Q2".`}
	q := cm("q", "", "has a body")
	d, _ := newTestDiscussion(t, p, q)
	if d.find("p", "row-body") != nil {
		t.Error("proposal with an empty body still stamps row-body")
	}
	if d.find("p", "row-proposal") == nil {
		t.Error("proposal row lacks row-proposal")
	}
	if d.find("q", "row-body") == nil {
		t.Error("comment with a body lacks row-body")
	}
}

type pendingDiscussionSource struct{ CommentSliceSource }

func (*pendingDiscussionSource) Page(_ data.Key, _, _ int, _ func(data.Page[Comment], error)) {
}

func TestDiscussionLoadingRowsMimicComments(t *testing.T) {
	d, _ := newTestDiscussion(t)
	d.SetSource(&pendingDiscussionSource{})
	for _, id := range []string{"loading-1", "loading-2", "loading-3"} {
		row := core.FindByID(d, d.part(id))
		if row == nil {
			t.Fatalf(".%s did not resolve", id)
		}
		var circular, text int
		walkDiscussionWidgets(row, func(w core.Widget) {
			if s, ok := w.(*Skeleton); ok {
				switch s.Variant {
				case SkeletonCircular:
					circular++
				case SkeletonText:
					text++
				}
			}
		})
		if circular != 1 || text != 2 {
			t.Errorf(".%s holds %d circular and %d text skeletons, want 1 and 2", id, circular, text)
		}
	}
}
