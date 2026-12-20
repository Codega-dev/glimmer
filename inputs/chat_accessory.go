package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// Chat accessories are host widgets the Chat places but does not own:
//
//   - the composer accessory is the drawer: it docks between the transcript
//     and the composer, outside the scroll, so it stays in view however far
//     the conversation runs — a host's summary strip or status band. It sits
//     in a Filled panel a little narrower than the composer box (the wrapper
//     insets it Space(3) each side), flush on the box's top edge;
//   - the composer bar accessory sits inside the composer bar, between the
//     spacer and Compact, at its own measured width centred on the bar's cross
//     axis — a context-usage meter or a microphone button;
//   - row accessories sit beneath individual transcript rows, supplied per
//     message by a ChatRowAccessories provider — a card for something the
//     message produced.
//
// The host builds, caches and updates the widgets (their text, their state,
// their clicks); Chat only measures and lays them out. Nothing here knows
// what an accessory means, so a host's vocabulary never reaches glimmer.

// ChatRowAccessories supplies the host widget shown beneath a transcript
// row. AccessoryFor is asked when the row is built, whenever its message
// changes, and on RefreshRowAccessories. Return nil for no accessory;
// return the same widget again to keep it (the host caches by message ID),
// a different one to replace it.
//
// **invariant:** AccessoryFor runs on the UI goroutine and returns at once —
// it hands out a widget the host already holds or builds now, never one
// waiting on I/O; a returned widget belongs to at most one row.
type ChatRowAccessories interface {
	AccessoryFor(m ChatMessage) core.Widget
}

// SetComposerAccessory docks w in the drawer between the transcript and the
// composer: w becomes the drawer panel's only child, replacing the previous
// one. The drawer sits flush on the composer's top edge and takes its
// measured height, capped at half the space above the composer
// so the transcript stays readable; a widget that is not visible takes no
// space at all, so a host can hide it rather than detach it. nil removes
// the current accessory.
func (c *Chat) SetComposerAccessory(w core.Widget) {
	if c.composerAccessory == w {
		return
	}
	if c.composerAccessory != nil {
		c.accessoryPanel.RemoveChild(c.composerAccessory)
	}
	c.composerAccessory = w
	if w != nil {
		c.accessoryPanel.AddChild(w)
	}
	c.syncAccessorySlot()
	c.Repaint()
}

// ComposerAccessory returns the docked accessory, or nil.
func (c *Chat) ComposerAccessory() core.Widget { return c.composerAccessory }

// SetComposerBarAccessory mounts w in the composer bar's host slot, between
// the spacer and Compact: w becomes the slot's only child, replacing the
// previous one. The host owns w and the slot places it at w's own measured
// width, centred on the bar's cross axis; the slot does not stretch, so the
// bar's other children keep their widths. The slot takes no height of its
// own and never makes the bar taller: a widget taller than the bar is laid
// out at the bar's height. The slot shows only while a visible widget is
// mounted in it, so a host hides w (SetVisible(false)) rather than detaching
// it when it has nothing to show. nil removes the current accessory.
func (c *Chat) SetComposerBarAccessory(w core.Widget) {
	if c.composerBarAccessory == w {
		return
	}
	if c.composerBarAccessory != nil {
		c.composerBarAccessorySlot.RemoveChild(c.composerBarAccessory)
	}
	c.composerBarAccessory = w
	if w != nil {
		c.composerBarAccessorySlot.AddChild(w)
	}
	c.syncComposerBarAccessorySlot()
	c.Repaint()
}

// ComposerBarAccessory returns the widget mounted in the composer bar, or nil.
func (c *Chat) ComposerBarAccessory() core.Widget { return c.composerBarAccessory }

// visibleComposerBarAccessory is the bar accessory when it should take space.
func (c *Chat) visibleComposerBarAccessory() core.Widget {
	if c.composerBarAccessory == nil || !c.composerBarAccessory.Base().IsVisible() {
		return nil
	}
	return c.composerBarAccessory
}

// syncComposerBarAccessorySlot shows the bar's slot exactly while a visible
// host widget is mounted in it, so an empty slot takes neither width nor a
// gap beside it. The host toggles its widget's visibility without telling
// the Chat, so Measure and Layout re-sync before they delegate.
func (c *Chat) syncComposerBarAccessorySlot() {
	if c.composerBarAccessorySlot == nil {
		return
	}
	c.composerBarAccessorySlot.SetVisible(c.visibleComposerBarAccessory() != nil)
}

// syncAccessories re-syncs every host slot before a layout pass. The host
// toggles its widgets' visibility without telling the Chat, so the slots are
// caught up from Measure and Layout (chat_layout.go), which call this.
func (c *Chat) syncAccessories() {
	c.syncAccessorySlot()
	c.syncComposerBarAccessorySlot()
}

// visibleComposerAccessory is the accessory when it should take space.
func (c *Chat) visibleComposerAccessory() core.Widget {
	if c.composerAccessory == nil || !c.composerAccessory.Base().IsVisible() {
		return nil
	}
	return c.composerAccessory
}

// syncAccessorySlot shows the drawer's wrapper exactly while a visible host
// widget sits in its panel, so an empty slot — or a hidden widget — takes neither
// space nor a gap. The host toggles its widget's visibility without telling
// the Chat, so Measure and Layout re-sync before they delegate.
func (c *Chat) syncAccessorySlot() {
	c.accessorySlot.SetVisible(c.visibleComposerAccessory() != nil)
}

// SetRowAccessories installs the provider of per-row accessories and asks
// it about every existing row. nil removes every row accessory.
func (c *Chat) SetRowAccessories(p ChatRowAccessories) {
	c.rowAccessories = p
	c.RefreshRowAccessories()
}

// RefreshRowAccessories asks the provider again about every row — the call
// a host makes after its own data changed (a row's accessory appears,
// changes size, or goes away) without the messages changing.
func (c *Chat) RefreshRowAccessories() {
	for i, card := range c.cards {
		if i < len(c.messages) {
			card.setAccessory(c.accessoryFor(c.messages[i]))
		}
	}
	c.relayoutTranscript()
}

// accessoryFor asks the provider about m; nil without a provider.
func (c *Chat) accessoryFor(m ChatMessage) core.Widget {
	if c == nil || c.rowAccessories == nil {
		return nil
	}
	return c.rowAccessories.AccessoryFor(m)
}
