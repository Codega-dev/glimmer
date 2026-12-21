package inputs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// approvalOutcome runs AwaitApproval off the UI goroutine (as a service
// would) and returns its verdict on a buffered channel — the test pumps
// Update on the main goroutine while the proposal waits.
type approvalOutcome struct {
	ok  bool
	err error
}

func awaitInBackground(c *Chat, p ChatToolProposal) <-chan approvalOutcome {
	out := make(chan approvalOutcome, 1)
	go func() {
		ok, err := c.AwaitApproval(context.Background(), p)
		out <- approvalOutcome{ok: ok, err: err}
	}()
	return out
}

func awaitInBackgroundCtx(c *Chat, ctx context.Context, p ChatToolProposal) <-chan approvalOutcome {
	out := make(chan approvalOutcome, 1)
	go func() {
		ok, err := c.AwaitApproval(ctx, p)
		out <- approvalOutcome{ok: ok, err: err}
	}()
	return out
}

// findApprovalRow pumps until the proposal row exists and returns it — the
// headless stand-in for seeing the Approve/Deny buttons on screen.
func findApprovalRow(t *testing.T, c *Chat, id string) *chatApprovalCard {
	t.Helper()
	var found *chatApprovalCard
	pumpUntil(t, c, func() bool {
		c.approvalMu.Lock()
		defer c.approvalMu.Unlock()
		req, ok := c.approvals[id]
		if !ok || req.rowID == "" {
			return false
		}
		if i := c.indexOfID(req.rowID); i >= 0 {
			if row, ok := c.cards[i].(*chatApprovalCard); ok {
				found = row
				return true
			}
		}
		return false
	})
	return found
}

func awaitOutcome(t *testing.T, c *Chat, out <-chan approvalOutcome) approvalOutcome {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case res := <-out:
			return res
		case <-deadline:
			t.Fatal("timed out waiting for approval verdict (deadlock?)")
			return approvalOutcome{}
		case <-time.After(20 * time.Millisecond):
			c.Update()
		}
	}
}

func TestChat_ApproveRendersVerdict(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	p := ChatToolProposal{ID: "t1", Name: "file_edit", Summary: "patch button.go"}
	out := awaitInBackground(c, p)

	row := findApprovalRow(t, c, "t1")
	row.approve.TriggerClick()
	res := awaitOutcome(t, c, out)
	if !res.ok || res.err != nil {
		t.Fatalf("verdict = %v, %v; want true, nil", res.ok, res.err)
	}
	pumpUntil(t, c, func() bool { return row.decided })

	msgs := c.Messages()
	if len(msgs) != 1 || msgs[0].Role != ChatRoleApproval {
		t.Fatalf("messages = %+v, want one approval row", msgs)
	}
	if msgs[0].Text != "Approved: file_edit: patch button.go" {
		t.Errorf("verdict text = %q", msgs[0].Text)
	}
	if row.IsVisible() || visibleChildren(row) != 0 {
		t.Errorf("approved row visible=%v visible children=%d, want hidden and empty", row.IsVisible(), visibleChildren(row))
	}
	if h := row.Measure(render.Constraints{MaxW: 400}).H; h != 0 {
		t.Errorf("approved row height = %d, want 0", h)
	}
}

func TestChat_DenyRendersVerdict(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	out := awaitInBackground(c, ChatToolProposal{ID: "t2", Name: "go_run", Summary: "./cmd/x"})

	row := findApprovalRow(t, c, "t2")
	row.deny.TriggerClick()
	res := awaitOutcome(t, c, out)
	if res.ok || res.err != nil {
		t.Fatalf("verdict = %v, %v; want false, nil", res.ok, res.err)
	}
	pumpUntil(t, c, func() bool { return row.decided })
	if got := c.Messages()[0].Text; got != "Denied: go_run: ./cmd/x" {
		t.Errorf("verdict text = %q", got)
	}
}

func TestChat_ApprovalContextCancelDenies(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	ctx, cancel := context.WithCancel(context.Background())
	out := awaitInBackgroundCtx(c, ctx, ChatToolProposal{ID: "t3", Name: "file_write", Summary: "new file"})

	findApprovalRow(t, c, "t3")
	cancel()
	res := awaitOutcome(t, c, out)
	if res.ok || !errors.Is(res.err, context.Canceled) {
		t.Fatalf("verdict = %v, %v; want false, Canceled", res.ok, res.err)
	}
	pumpUntil(t, c, func() bool {
		for _, m := range c.Messages() {
			if m.Text == "Denied (cancelled): file_write: new file" {
				return true
			}
		}
		return false
	})
}

func TestChat_ClearDeniesPendingApproval(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	out := awaitInBackground(c, ChatToolProposal{ID: "t4", Name: "x", Summary: "y"})

	findApprovalRow(t, c, "t4")
	c.Clear()
	res := awaitOutcome(t, c, out)
	// Denied, not errored: the human dismissed the transcript, which is a
	// verdict on every pending proposal in it.
	if res.ok || res.err != nil {
		t.Fatalf("verdict = %v, %v; want false, nil", res.ok, res.err)
	}
	if len(c.Messages()) != 0 {
		t.Errorf("messages after Clear = %d, want 0", len(c.Messages()))
	}
}

func TestChat_ApprovalRequiresIDAndUniqueness(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	if _, err := c.AwaitApproval(context.Background(), ChatToolProposal{Name: "x"}); err == nil {
		t.Error("empty proposal ID: expected refusal")
	}

	out := awaitInBackground(c, ChatToolProposal{ID: "dup", Name: "x"})
	findApprovalRow(t, c, "dup")
	if _, err := c.AwaitApproval(context.Background(), ChatToolProposal{ID: "dup"}); err == nil {
		t.Error("duplicate pending ID: expected refusal")
	}
	// Release the first so the background goroutine exits with the test.
	c.decideApproval("dup", false)
	res := awaitOutcome(t, c, out)
	if res.ok {
		t.Error("cleanup deny returned true")
	}
}

// TestChat_ClearBeforeRowCreationLeavesNoGhost: a Clear landing after the
// proposal registered but before Update creates its row must unblock the
// waiter denied with no transcript — never a ghost row with dead buttons,
// never a hang (the 5s deadline in awaitOutcome fails a strand).
func TestChat_ClearBeforeRowCreationLeavesNoGhost(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	out := awaitInBackground(c, ChatToolProposal{ID: "ghost", Name: "x", Summary: "y"})

	// No Update yet: creation is still queued, registration is live.
	time.Sleep(50 * time.Millisecond)
	c.approvalMu.Lock()
	_, registered := c.approvals["ghost"]
	c.approvalMu.Unlock()
	if !registered {
		t.Fatal("proposal not registered before Clear — test proves nothing")
	}
	c.Clear()

	res := awaitOutcome(t, c, out)
	if res.ok || res.err != nil {
		t.Fatalf("verdict = %v, %v; want false, nil (Clear denies)", res.ok, res.err)
	}
	for range 3 {
		c.Update()
	}
	if len(c.Messages()) != 0 {
		t.Errorf("messages after raced Clear = %d, want 0 (no ghost row)", len(c.Messages()))
	}
	for _, row := range c.cards {
		if _, ok := row.(*chatApprovalCard); ok {
			t.Error("ghost approval row survived a raced Clear")
		}
	}
}

// A ChatRoleApproval message arriving through a bound source (not
// AwaitApproval) renders the same Approve / Deny buttons while
// Meta["decision"] is empty. Clicks publish through
// SubscribeApprovalDecided and decide nothing locally — the verdict
// renders only after the host's source update sets the decision, so the
// transcript stays the single record.
func TestChat_SourceFedApprovalPublishesAndRendersVerdictFromSource(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "ap1", Role: ChatRoleApproval, Text: "file_edit: patch button.go"})
	c.SetSource(src)

	if n := len(c.cards); n != 1 {
		t.Fatalf("transcript rows = %d, want 1", n)
	}
	row, ok := c.cards[0].(*chatApprovalCard)
	if !ok {
		t.Fatalf("row is a %T, want the approval card", c.cards[0])
	}
	if row.decided {
		t.Fatal("source-fed approval row with no decision should be pending")
	}

	var got []struct {
		id    string
		allow bool
	}
	unsub := c.SubscribeApprovalDecided(func(messageID string, allow bool) {
		got = append(got, struct {
			id    string
			allow bool
		}{messageID, allow})
	})
	defer unsub()

	row.approve.TriggerClick()
	if len(got) != 1 || got[0].id != "ap1" || !got[0].allow {
		t.Fatalf("approval clicks = %+v, want one (ap1, true)", got)
	}
	// No local decision: the row stays pending until the source flips it.
	if row.decided {
		t.Fatal("source-fed click decided the row locally; the source update must flip it")
	}
	if msgs := c.Messages(); len(msgs) != 1 || msgs[0].Text != "file_edit: patch button.go" {
		t.Fatalf("click rewrote the transcript: %+v", c.Messages())
	}

	// The host's source update (a reload carrying the decision) renders
	// the verdict and unmounts the buttons.
	src.SetAll([]ChatMessage{{
		ID:   "ap1",
		Role: ChatRoleApproval,
		Text: "file_edit: patch button.go",
		Meta: map[string]string{"decision": "allow"},
	}})
	msgs := c.Messages()
	if len(msgs) != 1 || msgs[0].Text != "file_edit: patch button.go" {
		t.Fatalf("reload rewrote the summary text: %+v", msgs)
	}
	decided := c.cards[0].(*chatApprovalCard)
	if !decided.decided {
		t.Fatal("approval row did not render the source verdict")
	}
	if decided.IsVisible() {
		t.Error("approved source row should be hidden")
	}
	if n := visibleChildren(decided); n != 0 {
		t.Errorf("hidden row keeps %d visible children, want none", n)
	}
	if h := decided.Measure(render.Constraints{MaxW: 400}).H; h != 0 {
		t.Errorf("hidden row height = %d, want 0", h)
	}
}

// A source-fed denial renders the Denied line once its decision lands.
func TestChat_SourceFedApprovalDenialRendersDeniedLine(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "ap2", Role: ChatRoleApproval, Text: "go_run: ./cmd/x"})
	c.SetSource(src)

	var denied bool
	c.SubscribeApprovalDecided(func(messageID string, allow bool) {
		denied = !allow && messageID == "ap2"
	})
	c.cards[0].(*chatApprovalCard).deny.TriggerClick()
	if !denied {
		t.Fatal("deny click did not publish (ap2, false)")
	}

	src.SetAll([]ChatMessage{{
		ID:   "ap2",
		Role: ChatRoleApproval,
		Text: "go_run: ./cmd/x",
		Meta: map[string]string{"decision": "deny"},
	}})
	if got := c.cards[0].(*chatApprovalCard).summary.Text; got != "Denied: go_run: ./cmd/x" {
		t.Errorf("verdict = %q, want Denied line", got)
	}
}

// Unsubscribing stops approval click delivery.
func TestChat_ApprovalDecidedUnsubscribeStopsDelivery(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "ap3", Role: ChatRoleApproval, Text: "x"})
	c.SetSource(src)

	fired := 0
	unsub := c.SubscribeApprovalDecided(func(string, bool) { fired++ })
	c.cards[0].(*chatApprovalCard).approve.TriggerClick()
	unsub()
	c.cards[0].(*chatApprovalCard).approve.TriggerClick()
	if fired != 1 {
		t.Fatalf("approval clicks delivered %d times, want 1 (unsubscribed before second)", fired)
	}
}

// approvalGapFixture builds a transcript of user, approval, approval, user
// rows (approvals decided per the given decisions) and returns it.
func approvalGapFixture(t *testing.T, d1, d2 string) *Chat {
	t.Helper()
	installChatTheme(t)
	c := NewChat("chat")
	mk := func(id, dec string) ChatMessage {
		m := ChatMessage{ID: id, Role: ChatRoleApproval, Text: "x"}
		if dec != "" {
			m.Meta = map[string]string{"decision": dec}
		}
		return m
	}
	c.SetSource(NewChatSliceSource(
		ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"},
		mk("a1", d1), mk("a2", d2),
		ChatMessage{ID: "u2", Role: ChatRoleUser, Text: "yo"},
	))
	return c
}

func TestChat_HiddenApprovalsAddNoGaps(t *testing.T) {
	const w = 500
	pending := approvalGapFixture(t, "", "")
	one := approvalGapFixture(t, "allow", "")
	both := approvalGapFixture(t, "allow", "yes")

	hPending := transcriptContentHeight(pending, w)
	hOne := transcriptContentHeight(one, w)
	hBoth := transcriptContentHeight(both, w)

	tok := theme.Active().Tokens
	cw := w - tok.ScrollbarGutter(tok.Space(theme.ScrollbarUnits))
	ah := pending.cards[1].Measure(render.Constraints{MaxW: cw}).H
	gap := transcriptGap()
	if ah <= 0 {
		t.Fatalf("pending approval height = %d", ah)
	}
	if want := hPending - (ah + gap); hOne != want {
		t.Errorf("one hidden: height %d, want %d (row + one gap removed)", hOne, want)
	}
	if want := hPending - 2*(ah+gap); hBoth != want {
		t.Errorf("two hidden: height %d, want %d (zero gaps for hidden rows)", hBoth, want)
	}

	// Layout agrees with contentHeight and skips the hidden rows.
	both.transcript.Layout(render.Rect{W: w, H: 2000})
	if got := transcriptContentH(both); got != hBoth {
		t.Errorf("Layout contentH = %d, contentHeight = %d", got, hBoth)
	}
	for _, i := range []int{1, 2} {
		if b := both.cards[i].Bounds(); b.H != 0 {
			t.Errorf("hidden row %d laid out with rect %+v", i, b)
		}
		if n := visibleChildren(both.cards[i]); n != 0 {
			t.Errorf("hidden row %d has %d children to lay out", i, n)
		}
	}
	u1, u2 := both.cards[0].Bounds(), both.cards[3].Bounds()
	if u2.Y != u1.Y+u1.H+gap {
		t.Errorf("rows around hidden approvals: y=%d, want %d", u2.Y, u1.Y+u1.H+gap)
	}
}

func TestChat_SourceFedDenyKeepsVisibleLine(t *testing.T) {
	c := approvalGapFixture(t, "deny", "")
	row := c.cards[1].(*chatApprovalCard)
	if !row.IsVisible() {
		t.Fatal("denied row must not be hidden")
	}
	if got := row.summary.Text; got != "Denied: x" {
		t.Errorf("verdict = %q", got)
	}
	if h := row.Measure(render.Constraints{MaxW: 400}).H; h <= 0 {
		t.Errorf("denied row height = %d, want > 0", h)
	}
}

// detailHost is the card's .detail host, resolved by its declared id.
func detailHost(card *chatApprovalCard) *core.BaseWidget {
	return core.FindByID(card, card.ID()+".detail").Base()
}

// A source-fed approval row with a Detail shows it while pending: one
// message view in the .detail host. Clearing the Detail hides the host again.
func TestApprovalCardShowsDetailWhilePending(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{
		ID:     "ap4",
		Role:   ChatRoleApproval,
		Text:   "file_edit: patch button.go",
		Detail: "```diff\n- old\n+ new\n```",
	})
	c.SetSource(src)

	row := c.cards[0].(*chatApprovalCard)
	host := detailHost(row)
	if !host.IsVisible() {
		t.Fatal("pending row with a Detail should show .detail")
	}
	if n := len(host.Children()); n != 1 {
		t.Fatalf(".detail holds %d children, want one message view", n)
	}
	if row.decided {
		t.Fatal("row with a Detail should still be pending")
	}

	src.SetAll([]ChatMessage{{ID: "ap4", Role: ChatRoleApproval, Text: "file_edit: patch button.go"}})
	if detailHost(c.cards[0].(*chatApprovalCard)).IsVisible() {
		t.Error("cleared Detail should hide .detail")
	}
}

// A denied card hides its Detail: the verdict line is the whole card, and a
// later sync of the same row never re-shows the host.
func TestDeniedCardHidesDetail(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	msg := ChatMessage{
		ID:     "ap6",
		Role:   ChatRoleApproval,
		Text:   "go_run: ./cmd/x",
		Detail: "```diff\n- old\n+ new\n```",
	}
	src := NewChatSliceSource(msg)
	c.SetSource(src)

	row := c.cards[0].(*chatApprovalCard)
	if !detailHost(row).IsVisible() {
		t.Fatal("pending row with a Detail should show .detail")
	}

	msg.Meta = map[string]string{"decision": "deny"}
	src.SetAll([]ChatMessage{msg})
	row = c.cards[0].(*chatApprovalCard)
	if detailHost(row).IsVisible() {
		t.Error("denied card should hide .detail")
	}
	if got := row.summary.Text; got != "Denied: go_run: ./cmd/x" {
		t.Errorf("verdict = %q, want Denied line", got)
	}

	src.SetAll([]ChatMessage{msg})
	if detailHost(c.cards[0].(*chatApprovalCard)).IsVisible() {
		t.Error("a later sync of a denied card re-showed .detail")
	}
}

// An AwaitApproval row draws its proposal's Detail, and the transcript is
// re-laid out for it right away.
func TestAwaitApprovalShowsProposalDetail(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.Layout(render.Rect{W: 500, H: 2000})
	out := awaitInBackground(c, ChatToolProposal{
		ID: "t5", Name: "file_edit", Summary: "patch button.go",
		Detail: "```diff\n- old\n+ new\n```",
	})
	row := findApprovalRow(t, c, "t5")
	host := detailHost(row)
	if !host.IsVisible() {
		t.Fatal("AwaitApproval row should show the proposal's Detail")
	}
	if n := len(host.Children()); n != 1 {
		t.Fatalf(".detail holds %d children, want one message view", n)
	}
	if h := row.Measure(render.Constraints{MaxW: 400}).H; h <= 0 {
		t.Errorf("row height = %d, want > 0", h)
	}
	// The re-sync is followed by a relayout, so the row is laid out at the
	// detail's height in the same pass.
	if h := row.Bounds().H; h < row.Measure(render.Constraints{MaxW: row.Bounds().W}).H {
		t.Errorf("laid-out row height = %d, shorter than its measured height", h)
	}

	c.decideApproval("t5", false)
	if res := awaitOutcome(t, c, out); res.ok {
		t.Error("cleanup deny returned true")
	}
}

// An approved source-fed row carrying Meta["outcome"] stays visible with the
// buttons hidden and the outcome as its label; a later sync updates the label.
func TestApprovedCardWithOutcomeStaysVisible(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "ap5", Role: ChatRoleApproval, Text: "file_edit: patch button.go"})
	c.SetSource(src)

	next := func(outcome string) {
		src.SetAll([]ChatMessage{{
			ID:   "ap5",
			Role: ChatRoleApproval,
			Text: "file_edit: patch button.go",
			Meta: map[string]string{"decision": "approved", "outcome": outcome},
		}})
	}
	next("Saving…")
	row := c.cards[0].(*chatApprovalCard)
	if !row.IsVisible() {
		t.Fatal("approved row with an outcome should stay visible")
	}
	if !row.decided {
		t.Error("row with a decision should be decided")
	}
	if row.approve.IsVisible() || row.deny.IsVisible() {
		t.Error("decided row keeps a button visible")
	}
	if got := row.summary.Text; got != "Saving…" {
		t.Errorf("label = %q, want Saving…", got)
	}

	next("Confirmed.")
	row = c.cards[0].(*chatApprovalCard)
	if got := row.summary.Text; got != "Confirmed." {
		t.Errorf("label after update = %q, want Confirmed.", got)
	}
	if !row.IsVisible() {
		t.Error("row hid on the outcome update")
	}
}

// An approved row without Meta["outcome"] hides and measures zero high, as
// before.
func TestApprovedCardWithoutOutcomeStillHides(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetSource(NewChatSliceSource(ChatMessage{
		ID:   "ap6",
		Role: ChatRoleApproval,
		Text: "file_edit: patch button.go",
		Meta: map[string]string{"decision": "approved"},
	}))

	row := c.cards[0].(*chatApprovalCard)
	if row.IsVisible() {
		t.Error("approved row without an outcome should be hidden")
	}
	if h := row.Measure(render.Constraints{MaxW: 400}).H; h != 0 {
		t.Errorf("hidden row height = %d, want 0", h)
	}
}
