package inputs

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func zeroBounds(t *testing.T, what string, w core.Widget) {
	t.Helper()
	if b := w.Bounds(); b.W != 0 || b.H != 0 {
		t.Errorf("%s bounds = %+v while hidden, want zero", what, b)
	}
}

// newChatCard is the only place a role chooses structure.
func TestNewChatCard_PicksTheCardByRole(t *testing.T) {
	installChatTheme(t)
	want := map[ChatRole]reflect.Type{
		ChatRoleUser:      reflect.TypeOf(&chatMessageCard{}),
		ChatRoleAssistant: reflect.TypeOf(&chatMessageCard{}),
		ChatRoleThinking:  reflect.TypeOf(&chatThinkingCard{}),
		ChatRoleTool:      reflect.TypeOf(&chatToolCard{}),
		ChatRoleApproval:  reflect.TypeOf(&chatApprovalCard{}),
		ChatRoleSystem:    reflect.TypeOf(&chatNoticeCard{}),
	}
	for role, typ := range want {
		if got := reflect.TypeOf(newChatCard(nil, "r", ChatMessage{ID: "m", Role: role, Text: "x"})); got != typ {
			t.Errorf("role %v card = %v, want %v", role, got, typ)
		}
	}
}

// chat_message_card.glimmer.go: the bubble row over the accessory slot; the
// bubble holds the strip then the view; the empty strip and slot take neither
// space nor a gap.
func TestChatMessageCard_BuildDeclaresBubbleStripViewSlot(t *testing.T) {
	installChatTheme(t)
	c := newChatMessageCard("m")
	wantIDs(t, "card", c, "m.row", "m.accessory")
	wantIDs(t, "row", c.row, "m.bubble")
	wantIDs(t, "bubble", c.bubble, "m.bubble.attachments", "m.view")
	if c.bubble.Shape() != render.Soft {
		t.Errorf("bubble shape = %v, want Soft", c.bubble.Shape())
	}
	if c.strip.IsVisible() || c.slot.IsVisible() {
		t.Error("empty strip or accessory slot starts visible")
	}

	c.sync(ChatMessage{ID: "x", Role: ChatRoleAssistant, Text: "hi"})
	c.Layout(render.Rect{W: 400, H: 200})
	zeroBounds(t, "empty strip", c.strip)
	zeroBounds(t, "empty accessory slot", c.slot)
	pad := theme.Active().Tokens.Space(1)
	if vb, bb := c.view.Bounds(), c.bubble.Bounds(); vb.Y != bb.Y+pad || vb.X != bb.X+pad {
		t.Errorf("view %+v not inset by Space(1)=%d in bubble %+v (an empty strip adds no gap)", vb, pad, bb)
	}

	// With an attachment the strip shows above the view, Space(1) apart.
	c2 := newChatMessageCard("m2")
	c2.sync(ChatMessage{ID: "y", Role: ChatRoleUser, Text: "look", Attachments: []ChatAttachment{{Name: "a.png"}}})
	c2.Layout(render.Rect{W: 400, H: 200})
	sb, vb := c2.strip.Bounds(), c2.view.Bounds()
	if !c2.strip.IsVisible() || sb.H == 0 {
		t.Fatal("strip with an attachment is not shown")
	}
	if vb.Y != sb.Y+sb.H+pad {
		t.Errorf("view y = %d, want strip bottom %d + Space(1) %d", vb.Y, sb.Y+sb.H, pad)
	}
}

// The bubble is a Container painted by Container: the Chat's fill slots win,
// else the variant's derived token, and a variant switch follows live.
func TestChatMessageCard_BubbleFillFollowsSlotsAndVariant(t *testing.T) {
	installChatTheme(t)
	tk := theme.Active().Tokens
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "q")
	c.AppendMessage(ChatRoleAssistant, "a")
	user, assistant := msgCard(c, 0), msgCard(c, 1)
	if got := user.bubble.EffectiveFill(); got != tk.SurfaceHigh {
		t.Errorf("user fill = %v, want SurfaceHigh", got)
	}
	if got := assistant.bubble.EffectiveFill(); got != tk.SurfaceHighest {
		t.Errorf("assistant fill = %v, want SurfaceHighest", got)
	}
	c.SetVariant(ChatFlat)
	for name, b := range map[string]*Container{"user": user.bubble, "assistant": assistant.bubble} {
		if got := b.EffectiveFill(); got != tk.Surface {
			t.Errorf("flat %s fill = %v, want plain Surface", name, got)
		}
	}
	c.SetVariant(ChatBubbles)
	if got := assistant.bubble.EffectiveFill(); got != tk.SurfaceHighest {
		t.Errorf("fill after switching back = %v, want SurfaceHighest", got)
	}
	slot := color.RGBA{R: 9, G: 8, B: 7, A: 255}
	c.FillOutgoing = theme.LiteralColor(slot)
	c.AppendMessage(ChatRoleUser, "again")
	if got := msgCard(c, 2).bubble.EffectiveFill(); got != slot {
		t.Errorf("user fill with FillOutgoing set = %v, want the slot", got)
	}
}

func TestChatThinkingCard_BuildDeclaresSectionAndSlot(t *testing.T) {
	installChatTheme(t)
	c := newChatThinkingCard("t")
	wantIDs(t, "card", c, "t.thinking", "t.accessory")
	wantIDs(t, "section", c.thinking, "t.thinking_hdr", "t.thinking_body_auto")
	wantIDs(t, "section body", core.FindByID(c.thinking, "t.thinking_body_auto"), "t.view")
	if !c.thinking.Expanded {
		t.Error("thinking section should start expanded")
	}
	if !c.view.Selectable || !c.view.Wrap {
		t.Error("reasoning label must wrap and select")
	}
	c.sync(ChatMessage{Role: ChatRoleThinking, Text: "hmm"})
	c.Layout(render.Rect{W: 400, H: 300})
	zeroBounds(t, "empty accessory slot", c.slot)
	if got := c.Measure(render.Constraints{MaxW: 400}).H; got != c.thinking.Bounds().H {
		t.Errorf("card height %d, want the section's %d: an empty slot adds no gap", got, c.thinking.Bounds().H)
	}
}

// chat_tool_card.glimmer.go: chip row, detail, slot; exactly one of the chip
// and the detail shows; the Detail's view is mounted on the first Detail.
func TestChatToolCard_ShowsExactlyOneOfChipAndDetail(t *testing.T) {
	installChatTheme(t)
	c := newChatToolCard("tool")
	wantIDs(t, "card", c, "tool.chips", "tool.detail", "tool.accessory")
	wantIDs(t, "chip row", c.chips, "tool.chip")
	body := core.FindByID(c.detail, "tool.detail_body_auto")
	if got := childIDs(body); len(got) != 0 {
		t.Fatalf("detail body = %v, want empty before any Detail", got)
	}
	if c.detailView != nil {
		t.Fatal("Build mounted a detail view; it belongs to the first Detail")
	}

	// No Detail: the chip alone, the accordion takes no space.
	c.sync(ChatMessage{Role: ChatRoleTool, Text: "ran tests"})
	c.Layout(render.Rect{W: 400, H: 300})
	if !c.chip.IsVisible() || c.detail.IsVisible() {
		t.Fatalf("no Detail: chip visible=%v detail visible=%v", c.chip.IsVisible(), c.detail.IsVisible())
	}
	zeroBounds(t, "hidden detail", c.detail)
	zeroBounds(t, "empty accessory slot", c.slot)
	if got, want := c.Measure(render.Constraints{MaxW: 400}).H, c.chip.Bounds().H; got != want {
		t.Errorf("chip card height = %d, want the chip's %d (no gap for hidden parts)", got, want)
	}

	// Detail arrives: the accordion alone, the chip takes no space; it starts
	// collapsed and keeps its state across syncs.
	c.sync(ChatMessage{Role: ChatRoleTool, Text: "ran tests", Detail: "out"})
	c.Layout(render.Rect{W: 400, H: 300})
	if c.chip.IsVisible() || !c.detail.IsVisible() || c.detailView == nil {
		t.Fatalf("Detail: chip visible=%v detail visible=%v view=%v", c.chip.IsVisible(), c.detail.IsVisible(), c.detailView)
	}
	wantIDs(t, "detail body", body, "tool.detail.view")
	zeroBounds(t, "hidden chip", c.chip)
	zeroBounds(t, "hidden chip row", c.chips)
	if c.detail.Expanded {
		t.Error("detail should start collapsed")
	}
	c.detail.SetExpanded(true)
	view := c.detailView
	c.sync(ChatMessage{Role: ChatRoleTool, Text: "ran tests", Detail: "more out", Meta: map[string]string{"status": "done"}})
	if !c.detail.Expanded {
		t.Error("a sync collapsed the section; its expanded state must survive")
	}
	if c.detailView != view {
		t.Error("a sync re-mounted the detail view")
	}

	// And back: the chip returns, the accordion collapses and hides.
	c.sync(ChatMessage{Role: ChatRoleTool, Text: "ran tests"})
	if !c.chip.IsVisible() || c.detail.IsVisible() || c.detail.Expanded {
		t.Errorf("Detail removed: chip visible=%v detail visible=%v expanded=%v", c.chip.IsVisible(), c.detail.IsVisible(), c.detail.Expanded)
	}
	c.sync(ChatMessage{Role: ChatRoleTool, Text: "ran tests", Detail: "again"})
	if c.detail.Expanded || c.detailView != view {
		t.Errorf("Detail back: expanded=%v, view reused=%v; want collapsed and the same view", c.detail.Expanded, c.detailView == view)
	}
}

// chat_approval_card.glimmer.go: the proposal row of summary, Approve, Deny,
// then the slot. A decided card hides its buttons; an approved one hides
// whole and takes no height, no gap and no accessory.
func TestChatApprovalCard_BuildAndDecidedStates(t *testing.T) {
	installChatTheme(t)
	c := newChatApprovalCard("ap")
	wantIDs(t, "card", c, "ap.approval", "ap.detail", "ap.accessory")
	wantIDs(t, "proposal row", c.content, "ap.summary", "ap.approve", "ap.deny")
	if !c.summary.Wrap || !c.summary.Selectable {
		t.Error("summary must wrap and select")
	}

	c.sync(ChatMessage{ID: "m", Role: ChatRoleApproval, Text: "file_edit: patch button.go"})
	c.Layout(render.Rect{W: 400, H: 100})
	gap := theme.Active().Tokens.Space(1)
	ab, db := c.approve.Bounds(), c.deny.Bounds()
	if ab.W == 0 || db.W == 0 || db.X != ab.X+ab.W+gap {
		t.Errorf("approve %+v, deny %+v: want both shown, Space(1) apart", ab, db)
	}
	if sb := c.summary.Bounds(); sb.X+sb.W+gap != ab.X {
		t.Errorf("summary %+v does not stretch to Approve %+v less one gap", sb, ab)
	}

	// Denied: verdict in the label, no buttons, card still shown.
	d := newChatApprovalCard("ap2")
	d.sync(ChatMessage{Role: ChatRoleApproval, Text: "go_run", Meta: map[string]string{"decision": "deny"}})
	if d.summary.Text != "Denied: go_run" || d.approve.IsVisible() || d.deny.IsVisible() || !d.IsVisible() {
		t.Errorf("denied: text=%q approve=%v deny=%v card=%v", d.summary.Text, d.approve.IsVisible(), d.deny.IsVisible(), d.IsVisible())
	}
	d.Layout(render.Rect{W: 400, H: 100})
	zeroBounds(t, "denied approve", d.approve)
	zeroBounds(t, "denied deny", d.deny)

	// Approved: the whole card is gone, accessory included.
	a := newChatApprovalCard("ap3")
	a.sync(ChatMessage{Role: ChatRoleApproval, Text: "go_run", Meta: map[string]string{"decision": "allow"}})
	a.setAccessory(newAccessoryBox("ap3.card", 100, 30))
	if a.IsVisible() || a.slot.IsVisible() {
		t.Errorf("approved: card visible=%v slot visible=%v, want both hidden", a.IsVisible(), a.slot.IsVisible())
	}
	if h := a.Measure(render.Constraints{MaxW: 400}).H; h != 0 {
		t.Errorf("approved card height = %d, want 0", h)
	}
	if visibleChildren(a) != 0 {
		t.Error("approved card keeps a visible child")
	}
}

func TestChatNoticeCard_BuildDeclaresLabelAndSlot(t *testing.T) {
	installChatTheme(t)
	c := newChatNoticeCard("n")
	wantIDs(t, "card", c, "n.notice", "n.accessory")
	if !c.notice.Wrap || !c.notice.Selectable || c.notice.Align != TextAlignCenter {
		t.Error("notice must wrap, select and centre")
	}
	c.sync(ChatMessage{Role: ChatRoleSystem, Text: "Filed it"})
	c.Layout(render.Rect{W: 300, H: 100})
	zeroBounds(t, "empty accessory slot", c.slot)
	if got, want := c.Measure(render.Constraints{MaxW: 300}).H, c.notice.Bounds().H; got != want {
		t.Errorf("notice card height = %d, want the label's %d", got, want)
	}
}

// An accessory appears under the content, takes its height plus the Space(1)
// gap, and gives both back when it goes; a hidden host widget takes neither.
func TestChatCards_AccessoryAppearsAndDisappears(t *testing.T) {
	installChatTheme(t)
	gap := theme.Active().Tokens.Space(1)
	for _, role := range []ChatRole{ChatRoleUser, ChatRoleAssistant, ChatRoleThinking, ChatRoleTool, ChatRoleApproval, ChatRoleSystem} {
		card := newChatCard(nil, "c", ChatMessage{ID: "m", Role: role, Text: "x"})
		base := card.Measure(render.Constraints{MaxW: 400}).H
		box := newAccessoryBox("c.box", 120, 30)
		card.setAccessory(box)
		if got := card.Measure(render.Constraints{MaxW: 400}).H; got != base+gap+30 {
			t.Errorf("role %v: height with accessory = %d, want %d", role, got, base+gap+30)
		}
		card.setAccessory(nil)
		if got := card.Measure(render.Constraints{MaxW: 400}).H; got != base {
			t.Errorf("role %v: height after removal = %d, want %d", role, got, base)
		}
		box.SetVisible(false)
		card.setAccessory(box)
		if got := card.Measure(render.Constraints{MaxW: 400}).H; got != base {
			t.Errorf("role %v: hidden accessory changed height to %d, want %d", role, got, base)
		}
	}
}

// Accessories sit on the side the content does: right under a user bubble,
// left under an assistant one, centred under a notice.
func TestChatCards_AccessoryAlignsWithItsRole(t *testing.T) {
	installChatTheme(t)
	const w = 400
	for role, want := range map[ChatRole]func(b render.Rect) bool{
		ChatRoleUser:      func(b render.Rect) bool { return b.X+b.W == w },
		ChatRoleAssistant: func(b render.Rect) bool { return b.X == 0 },
		ChatRoleSystem:    func(b render.Rect) bool { return b.X == (w-b.W)/2 },
	} {
		card := newChatCard(nil, "c", ChatMessage{ID: "m", Role: role, Text: "x"})
		box := newAccessoryBox("c.box", 120, 30)
		card.setAccessory(box)
		card.Layout(render.Rect{W: w, H: card.Measure(render.Constraints{MaxW: w}).H})
		if b := box.Bounds(); b.W != 120 || !want(b) {
			t.Errorf("role %v: accessory at %+v", role, b)
		}
	}
}

// The bubble hugs its text: a user bubble is capped and right-aligned, an
// assistant bubble may take the whole row and is left-aligned; the height is
// the one measured at the laid-out width, so the view never scrolls.
func TestChatMessageCard_BubbleWidthRulePerRole(t *testing.T) {
	installChatTheme(t)
	const w = 500
	long := densityLongText + " " + densityLongText
	user := newChatCard(nil, "u", ChatMessage{ID: "u", Role: ChatRoleUser, Text: long}).(*chatMessageCard)
	asst := newChatCard(nil, "a", ChatMessage{ID: "a", Role: ChatRoleAssistant, Text: long}).(*chatMessageCard)
	short := newChatCard(nil, "s", ChatMessage{ID: "s", Role: ChatRoleUser, Text: "hi"}).(*chatMessageCard)
	for _, c := range []*chatMessageCard{user, asst, short} {
		c.Layout(render.Rect{W: w, H: c.Measure(render.Constraints{MaxW: w}).H})
	}
	if b := user.bubble.Bounds(); b.W > bubbleMaxW(w) || b.X+b.W != w {
		t.Errorf("user bubble %+v: want <= %d wide, flush right", b, bubbleMaxW(w))
	}
	if b := asst.bubble.Bounds(); b.X != 0 || b.W <= bubbleMaxW(w) {
		t.Errorf("assistant bubble %+v: want flush left and past the user cap %d", b, bubbleMaxW(w))
	}
	if b := short.bubble.Bounds(); b.W >= bubbleMaxW(w) || b.X+b.W != w {
		t.Errorf("short user bubble %+v: want it to hug its text, flush right", b)
	}
	for name, c := range map[string]*chatMessageCard{"user": user, "assistant": asst} {
		bb, vb := c.bubble.Bounds(), c.view.Bounds()
		need := c.view.Measure(render.Constraints{MaxW: vb.W}).H
		if vb.H < need || vb.Y+vb.H > bb.Y+bb.H {
			t.Errorf("%s view %+v: needs %d high inside bubble %+v", name, vb, need, bb)
		}
	}
}

// Every card is Previewable with one realistic sample, and Preview is
// idempotent and leaves a card that already holds a message alone.
func TestChatCards_PreviewFillsOnceAndOnlyEmptyCards(t *testing.T) {
	installChatTheme(t)
	cards := []interface {
		chatCard
		core.Previewable
	}{
		newChatMessageCard("m"), newChatThinkingCard("t"), newChatToolCard("tool"),
		newChatApprovalCard("ap"), newChatNoticeCard("n"),
	}
	for _, c := range cards {
		c.Preview()
		first := c.Measure(render.Constraints{MaxW: 400}).H
		if first <= 0 {
			t.Errorf("%T previews empty (height %d)", c, first)
		}
		c.Preview()
		if got := c.Measure(render.Constraints{MaxW: 400}).H; got != first {
			t.Errorf("%T: second Preview changed the card (%d -> %d)", c, first, got)
		}
	}
	// A live Chat's cards already hold their messages: previewing the tree
	// must not touch them.
	chat := NewChat("chat")
	chat.AppendMessage(ChatRoleAssistant, "real answer")
	chat.AppendMessage(ChatRoleSystem, "real notice")
	core.PreviewTree(chat)
	if got := chat.Messages(); len(got) != 2 || got[0].Text != "real answer" || got[1].Text != "real notice" {
		t.Errorf("PreviewTree changed live messages: %+v", got)
	}
	if got := noticeCardAt(chat, 1).notice.Text; got != "real notice" {
		t.Errorf("PreviewTree overwrote a live notice: %q", got)
	}
}
