package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// wireComposer resolves the declared composer parts into Chat's fields and
// attaches everything Build cannot declare: the run-time token values, sizes
// derived from other widgets and the subscriptions. Chat.wire calls it once.
//
// The composer is one outlined box: the staged-attachment strip, a multiline
// text input (Enter submits, Shift+Enter inserts a newline) and under it a bar
// of the + menu button, the dropdowns, Compact and one trailing slot. The
// slot holds Send while idle; while busy it holds Stop when a stop handler
// exists (a Stop subscriber or an in-flight service turn; it routes to
// Chat.Stop) and an indeterminate spinner when nothing can stop the turn
// (refreshTrailing).
func (c *Chat) wireComposer() {
	find := func(name string) core.Widget { return core.FindByID(c, c.ID()+".composer"+name) }
	c.composerBox = find("").(*Container)
	c.strip = find(".attachments").(*chatAttachmentStrip)
	c.plusBtn = find(".plus").(*Button)
	c.input = find(".input").(*TextInput)
	c.compactBtn = find(".compact").(*Button)
	c.stopBtn = find(".stop").(*Button)
	c.spinner = find(".busy").(*ProgressBar)
	c.sendBtn = find(".send").(*Button)
	c.optBar = find(".options").(*Container)
	c.composerBarAccessorySlot = find(".bar.accessory").(*Container)
	c.optCombos = map[string]*ComboBox{}
	tk := theme.Active().Tokens

	c.input.MaxRows = tk.ChatInputMaxRows
	if c.input.MaxRows <= 0 {
		c.input.MaxRows = 4
	}
	c.input.SubscribeSubmitted(c.trySend)
	// The composer grows with wrapped lines (up to MaxRows, past which the
	// input scrolls): a text change that moved the painted row count
	// re-splits transcript and composer at the current bounds. Row-count
	// gating keeps per-keystroke layout out of the steady state — most
	// keystrokes reflow within the same rows and cost nothing.
	c.inputRows = c.input.visibleRows()
	c.input.SubscribeChanged(func(string) { c.syncComposerHeight() })
	// Claim Ctrl+V when the clipboard holds an image; otherwise the text
	// branch runs as before.
	c.input.SubscribePasteImage(func(ev *PasteImageEvent) {
		if c.pasteClipboardImage() {
			ev.Consumed = true
		}
	})

	c.strip.onRemove = c.removeAttachment

	// The box shows focus, not the input: while the input has focus the
	// box's border takes the Primary token, and on blur the declared colour
	// returns. The input's own handler runs first, as wire() does for
	// OnKeyDown. Only the colour changes, never the border width.
	declaredBorder := c.composerBox.BorderColor
	origFocus := c.input.OnFocus
	c.input.OnFocus = func(ev *core.FocusEvent) {
		if origFocus != nil {
			origFocus(ev)
		}
		if c.input.IsFocused() {
			c.composerBox.BorderColor = theme.TokenColor(theme.ColorPrimary)
		} else {
			c.composerBox.BorderColor = declaredBorder
		}
		c.composerBox.Repaint()
	}

	// The icons are runtime chrome owned here, not declared in
	// chat.glimmer.go's Build (the designer cannot read IconName back, so
	// declaring one there forks it on the next designer save); the padding
	// is a run-time token value, the same on all four so each is the same
	// square. Each icon carries its verb as Tooltip.
	c.plusBtn.IconName = "add"
	c.compactBtn.IconName = "compress"
	c.stopBtn.IconName = "stop"
	c.sendBtn.IconName = "arrow_upward"
	c.plusBtn.SetTooltip("Add")
	c.compactBtn.SetTooltip("Compact")
	c.stopBtn.SetTooltip("Stop")
	c.sendBtn.SetTooltip("Send")
	for _, b := range []*Button{c.plusBtn, c.compactBtn, c.stopBtn, c.sendBtn} {
		b.setIconPad(tk.Space(1))
	}
	c.sendBtn.SubscribeClicked(c.trySend)
	c.compactBtn.SubscribeClicked(c.RequestCompact)
	c.stopBtn.SubscribeClicked(c.Stop)

	// The spinner takes the send button's slot exactly, so nothing shifts
	// when a turn starts. Stop needs nothing: it is an icon button with
	// Send's padding, so it is already the same square.
	sendSz := c.sendBtn.Measure(render.Constraints{})
	c.spinner.Size = tk.Space(theme.IconUnitLg)
	c.spinner.SetFixedSize(sendSz.W, sendSz.H)

	// The host slot in the bar never makes the bar taller than its buttons:
	// capped at their height, a widget taller than the bar is laid out at the
	// bar's height (chat_accessory.go).
	c.composerBarAccessorySlot.SetMaxSize(0, sendSz.H)
}

// refreshAttachments re-renders the staged-attachment chips and re-lays
// the composer, which grows and shrinks as chips come and go.
func (c *Chat) refreshAttachments() {
	c.strip.setAttachments(c.pending)
	c.strip.SetVisible(len(c.pending) > 0)
	// The composer's height changed, so the whole chat has to re-split
	// between transcript and composer, not just this row.
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.composerBox.Repaint()
}

// syncComposerHeight re-splits transcript and composer after an input edit
// that changed the painted row count, so the composer grows with wrapped
// text and shrinks back when lines go away. Row-count gating keeps the
// steady-state keystroke cheap: same rows, no layout.
func (c *Chat) syncComposerHeight() {
	rows := c.input.visibleRows()
	if rows == c.inputRows {
		return
	}
	c.inputRows = rows
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.Repaint()
}

// refreshTrailing sets the bar's trailing slot from the chat's state:
// exactly one of Send, Stop and the spinner shows. Idle shows Send; busy
// shows Stop while something can stop the turn (a Stop subscriber or an
// in-flight service turn) and the spinner otherwise. The other two are
// hidden, never disabled (no dead controls). The three are the same size,
// so the swap re-lays the composer without moving anything else.
func (c *Chat) refreshTrailing() {
	if c.sendBtn == nil {
		return
	}
	stoppable := c.busy && (c.stopSubs > 0 || c.turn != nil)
	send, stop, spin := !c.busy, stoppable, c.busy && !stoppable
	if c.sendBtn.Base().IsVisible() == send && c.stopBtn.Base().IsVisible() == stop &&
		c.spinner.Base().IsVisible() == spin {
		return
	}
	c.sendBtn.SetVisible(send)
	c.stopBtn.SetVisible(stop)
	c.spinner.SetVisible(spin)
	if b := c.composerBox.Bounds(); b.W > 0 && b.H > 0 {
		c.composerBox.Layout(b)
	}
	c.composerBox.Repaint()
}

// firstLine returns s up to its first line break — the short label a tool
// row's chip shows.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
