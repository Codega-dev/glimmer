package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// accessoryBox is a host accessory with a fixed natural size.
type accessoryBox struct {
	*core.BaseWidget
	w, h int
}

func newAccessoryBox(id string, w, h int) *accessoryBox {
	b := &accessoryBox{BaseWidget: core.NewBaseWidget(id), w: w, h: h}
	b.SetSelf(b)
	return b
}

func (b *accessoryBox) Measure(c render.Constraints) render.Size {
	return render.Size{W: min(b.w, max(c.MaxW, b.w)), H: b.h}
}

// The composer accessory sits directly above the composer and the
// transcript gives up its height; hidden, it takes nothing.
func TestChat_ComposerAccessoryDocksAboveTheComposer(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.Layout(render.Rect{W: 600, H: 600})
	before := c.transcript.Bounds().H

	strip := newAccessoryBox("strip", 600, 60)
	c.SetComposerAccessory(strip)
	c.Layout(render.Rect{W: 600, H: 600})
	sb, cb := strip.Bounds(), c.composerBox.Bounds()
	if sb.H != 60 {
		t.Errorf("accessory height = %d, want its measured 60", sb.H)
	}
	if sb.Y+sb.H > cb.Y || cb.Y-(sb.Y+sb.H) > 16 {
		t.Errorf("accessory %v not directly above the composer %v", sb, cb)
	}
	if got := c.transcript.Bounds(); got.Y+got.H > sb.Y || got.H >= before {
		t.Errorf("transcript %v overlaps the accessory %v or kept its height (%d)", got, sb, before)
	}

	strip.SetVisible(false)
	c.Layout(render.Rect{W: 600, H: 600})
	if got := c.transcript.Bounds().H; got != before {
		t.Errorf("hidden accessory: transcript height = %d, want %d", got, before)
	}

	c.SetComposerAccessory(nil)
	if c.ComposerAccessory() != nil {
		t.Error("SetComposerAccessory(nil) kept the accessory")
	}
}

// A tall accessory is capped at half the space above the composer: the
// drawer holds to the cap (its panel scrolls the rest) and the transcript
// keeps the other half.
func TestChat_ComposerAccessoryIsCapped(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	strip := newAccessoryBox("strip", 600, 5000)
	c.SetComposerAccessory(strip)
	c.Layout(render.Rect{W: 600, H: 600})
	above := 600 - c.composerBox.Bounds().H
	if got := c.accessorySlot.Bounds().H; got > above/2 || got <= 0 {
		t.Errorf("drawer height = %d, want in (0, %d]", got, above/2)
	}
	wb, in := c.accessorySlot.Bounds(), theme.Active().Tokens.Space(3)
	if want := (render.Rect{X: wb.X + in, Y: wb.Y, W: wb.W - 2*in, H: wb.H}); c.accessoryPanel.Bounds() != want {
		t.Errorf("panel %v, wrapper %v: want the panel to fill the wrapper inside its inset", c.accessoryPanel.Bounds(), c.accessorySlot.Bounds())
	}
	if c.transcript.Bounds().H <= 0 {
		t.Error("the transcript was squeezed out")
	}
}

// indexOf reports w's index among parent's children, or -1.
func indexOf(parent core.Widget, w core.Widget) int {
	for i, ch := range parent.Children() {
		if ch == w {
			return i
		}
	}
	return -1
}

// The composer bar accessory mounts in the bar's slot between the spacer and
// Compact: the slot shows, holds exactly the host's widget, and sits in that
// order.
func TestComposerBarAccessoryMountsBetweenSpacerAndCompact(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	bar := core.FindByID(c, "chat.composer.bar")
	w := newAccessoryBox("meter", 40, 16)
	c.SetComposerBarAccessory(w)

	if !c.composerBarAccessorySlot.IsVisible() {
		t.Error("the slot is hidden with a visible widget mounted")
	}
	if kids := c.composerBarAccessorySlot.Children(); len(kids) != 1 || kids[0] != core.Widget(w) {
		t.Errorf("slot children = %v, want exactly the host widget", kids)
	}
	spacer, compact := core.FindByID(c, "chat.composer.spacer"), core.FindByID(c, "chat.composer.compact")
	si, ai, ci := indexOf(bar, spacer), indexOf(bar, c.composerBarAccessorySlot), indexOf(bar, compact)
	if si < 0 || ci < 0 || ai < 0 || !(si < ai && ai < ci) {
		t.Errorf("bar order: spacer %d, accessory %d, compact %d; want spacer < accessory < compact", si, ai, ci)
	}
	if c.ComposerBarAccessory() != core.Widget(w) {
		t.Error("ComposerBarAccessory did not return the mounted widget")
	}
}

// A hidden accessory takes no space: the slot is hidden, and Send's laid-out
// rectangle is the one it has with no accessory at all.
func TestComposerBarAccessoryHiddenTakesNoSpace(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	r := render.Rect{W: 600, H: 400}
	c.Layout(r)
	plain := c.sendBtn.Bounds()

	w := newAccessoryBox("meter", 40, 16)
	c.SetComposerBarAccessory(w)
	c.Layout(r)
	w.SetVisible(false)
	c.syncAccessories()
	c.Layout(r)
	if c.composerBarAccessorySlot.IsVisible() {
		t.Error("the slot is visible while its widget is hidden")
	}
	if got := c.sendBtn.Bounds(); got != plain {
		t.Errorf("Send %v with a hidden accessory, want %v as with none", got, plain)
	}

	w.SetVisible(true)
	c.Layout(r)
	c.SetComposerBarAccessory(nil)
	c.Layout(r)
	if c.composerBarAccessorySlot.IsVisible() || c.ComposerBarAccessory() != nil {
		t.Error("SetComposerBarAccessory(nil) left the slot visible or the widget mounted")
	}
	if got := c.sendBtn.Bounds(); got != plain {
		t.Errorf("Send %v after nil, want %v as with none", got, plain)
	}
}

// The bar never grows for its accessory: with a 20-high widget mounted the
// idle composer is exactly as tall as it is with none.
func TestComposerBarAccessoryKeepsComposerHeight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	r := render.Rect{W: 600, H: 400}
	c.Layout(r)
	idle := c.composerBox.Bounds().H

	c.SetComposerBarAccessory(newAccessoryBox("mic", 24, 20))
	c.Layout(r)
	if got := c.composerBox.Bounds().H; got != idle {
		t.Errorf("composer H = %d with a 20-high bar accessory, want the idle %d", got, idle)
	}
	if c.composerBarAccessorySlot.Bounds().H > idle {
		t.Errorf("slot H = %d, taller than the composer %d", c.composerBarAccessorySlot.Bounds().H, idle)
	}
}

// accessoryHost hands out one accessory per message whose Meta asks.
type accessoryHost struct {
	boxes map[string]*accessoryBox
	asked int
}

func (h *accessoryHost) AccessoryFor(m ChatMessage) core.Widget {
	h.asked++
	if m.Meta["card"] == "" {
		return nil
	}
	if b, ok := h.boxes[m.ID]; ok {
		return b
	}
	b := newAccessoryBox(m.ID+".card", 120, 30)
	h.boxes[m.ID] = b
	return b
}

// Row accessories follow the message: built with the row, kept across
// syncs, laid out beneath the content, and dropped when the host says nil.
func TestChat_RowAccessoriesFollowTheMessage(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	host := &accessoryHost{boxes: map[string]*accessoryBox{}}
	c.SetRowAccessories(host)

	plain := c.AppendMessage(ChatRoleAssistant, "no card")
	c.AppendMessage(ChatRoleSystem, "Filed it")
	c.SetMessage(1, ChatMessage{Text: "Filed it", Meta: map[string]string{"card": "x"}})
	if msgCard(c, plain).accessory != nil {
		t.Error("a message without a card got an accessory")
	}
	row := noticeCardAt(c, 1)
	card := host.boxes[c.Messages()[1].ID]
	if card == nil || row.accessory != core.Widget(card) {
		t.Fatalf("row accessory = %v, want the host's card", row.accessory)
	}

	rowH := row.Measure(render.Constraints{MaxW: 600}).H
	c.Layout(render.Rect{W: 600, H: 600})
	if rowH < 30 {
		t.Errorf("row height %d does not hold the 30px card", rowH)
	}
	rb, cbnds := row.Bounds(), card.Bounds()
	if cbnds.H != 30 || cbnds.Y+cbnds.H != rb.Y+rb.H {
		t.Errorf("card %v not at the bottom of its row %v", cbnds, rb)
	}
	if got := row.notice.Bounds(); got.Y+got.H > cbnds.Y {
		t.Errorf("notice %v overlaps the card %v", got, cbnds)
	}

	// The same widget survives a resync; nil from the host removes it.
	c.SetMessageText(1, "Filed it again")
	if row.accessory != core.Widget(card) {
		t.Error("a resync replaced the cached card")
	}
	c.SetMessage(1, ChatMessage{Text: "Filed it", Meta: nil})
	if row.accessory != nil {
		t.Error("the card stayed after the host returned nil")
	}

	// Refresh asks again for every row; removing the provider clears all.
	asked := host.asked
	c.RefreshRowAccessories()
	if host.asked != asked+2 {
		t.Errorf("refresh asked %d times, want once per row", host.asked-asked)
	}
	c.SetMessage(1, ChatMessage{Text: "Filed it", Meta: map[string]string{"card": "x"}})
	c.SetRowAccessories(nil)
	if row.accessory != nil {
		t.Error("SetRowAccessories(nil) left a card behind")
	}
}
