package inputs

import (
	"context"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/action"
)

// SetActions binds the action registry the chat lists and runs locally.
// Nil detaches: the popup falls back to consumer-supplied rows only and
// sends go down the existing path. Resolution always starts from the chat
// widget itself, so a chat placed inside a sealed scope sees only that
// scope's actions.
func (c *Chat) SetActions(reg *action.Registry) {
	if c.actionsUnsub != nil {
		c.actionsUnsub()
		c.actionsUnsub = nil
	}
	c.actionsReg = reg
	if reg != nil {
		c.actionsUnsub = reg.SubscribeChanged(c.rebuildCompletionItems)
	}
	c.rebuildCompletionItems()
}

// actionUsage builds the popup usage line for one action: "/id" followed
// by its parameter names in order, optional ones in square brackets.
// Detail carries the human label; Name is the action id.
func actionUsage(a action.Action) string {
	var b strings.Builder
	b.WriteString("/" + a.ID)
	for _, p := range a.Params {
		if p.Required {
			b.WriteString(" " + p.Name)
		} else {
			b.WriteString(" [" + p.Name + "]")
		}
	}
	return b.String()
}

// chatActionItems converts the actions available from the chat widget into
// completion rows: name is the action id, usage its parameter names,
// detail its label.
func chatActionItems(avail []action.Action) []CompletionItem {
	out := make([]CompletionItem, 0, len(avail))
	for _, a := range avail {
		out = append(out, CompletionItem{
			Name:   a.ID,
			Usage:  actionUsage(a),
			Detail: a.Label,
		})
	}
	return out
}

// availableChatActions returns the actions that resolve to an enabled
// handler from the chat widget itself, in declaration order. Nil registry
// means none.
func (c *Chat) availableChatActions() []action.Action {
	if c.actionsReg == nil {
		return nil
	}
	return c.actionsReg.Available(c)
}

// rebuildCompletionItems refreshes the completer rows: the actions
// available from the chat widget followed by the consumer-supplied items.
// When an action and a supplied item share a name, the action wins.
func (c *Chat) rebuildCompletionItems() {
	if c.completer == nil {
		return
	}
	avail := c.availableChatActions()
	combined := make([]CompletionItem, 0, len(avail)+len(c.consumerItems))
	seen := map[string]bool{}
	for _, it := range chatActionItems(avail) {
		combined = append(combined, it)
		seen[it.Name] = true
	}
	for _, it := range c.consumerItems {
		if seen[it.Name] {
			continue
		}
		combined = append(combined, it)
	}
	c.completer.SetItems(combined)
	if len(combined) == 0 {
		c.completer.Hide()
	}
}

// maybeFetchConsumer runs the consumer's one-shot completion supplier once
// per "/" trigger, for the consumer's items. Actions are already in the
// rows, so the completer's own one-shot latch (which only fires while its
// rows are empty) would never fire for them — the chat owns this latch
// instead. The latch resets when the trigger word goes away.
func (c *Chat) maybeFetchConsumer() {
	if c.completer == nil {
		return
	}
	if _, _, ok := c.completer.triggerWord(c.input.Text()); !ok {
		c.consumerFetched = false
		return
	}
	if c.consumerSupplier == nil || c.consumerFetched {
		return
	}
	c.consumerFetched = true
	fn := c.consumerSupplier
	fn()
}

// splitSlashCommand splits trimmed composer text of the form "/id rest"
// into its id and argument text. It reports false when the text is not a
// slash word at all (missing trigger, empty id, or a space right after
// the trigger).
func splitSlashCommand(text string) (id, rest string, ok bool) {
	if len(text) < 2 || text[0] != '/' {
		return "", "", false
	}
	after := text[1:]
	if after == "" {
		return "", "", false
	}
	if r := rune(after[0]); unicode.IsSpace(r) {
		return "", "", false
	}
	if i := strings.IndexFunc(after, unicode.IsSpace); i < 0 {
		return after, "", true
	} else {
		return after[:i], strings.TrimSpace(after[i:]), true
	}
}

// isLocalChatAction reports whether trimmed text names an action available
// from the chat widget itself. A non-action "/word" falls through to the
// existing service or Send path untouched.
func (c *Chat) isLocalChatAction(text string) bool {
	if c.actionsReg == nil {
		return false
	}
	id, _, ok := splitSlashCommand(text)
	if !ok {
		return false
	}
	_, found := c.lookupChatAction(id)
	return found
}

// lookupChatAction returns the available action with id, from the chat
// widget itself.
func (c *Chat) lookupChatAction(id string) (action.Action, bool) {
	for _, a := range c.availableChatActions() {
		if a.ID == id {
			return a, true
		}
	}
	return action.Action{}, false
}

// runChatActionLocally handles a trimmed "/id args" line that names an
// available action: it echoes the typed line as a user row, parses the
// rest with action.ParseArgs, runs the action through the registry, and
// records a system row with the result message or the error text. A parse
// error records the error with the usage and runs nothing. It reports
// whether the line named an available action (handled, even on parse or
// run failure). The busy state is never touched and neither the service
// nor the Send signal is used.
func (c *Chat) runChatActionLocally(text string, atts []ChatAttachment) bool {
	if c.actionsReg == nil {
		return false
	}
	id, rest, ok := splitSlashCommand(text)
	if !ok {
		return false
	}
	act, found := c.lookupChatAction(id)
	if !found {
		return false
	}
	c.AppendMessage(ChatRoleUser, text, atts...)
	args, err := action.ParseArgs(act, rest)
	if err != nil {
		c.AppendMessage(ChatRoleSystem, err.Error()+"\n"+actionUsage(act))
		return true
	}
	res, err := c.actionsReg.Run(context.Background(), c, id, args)
	if err != nil {
		c.AppendMessage(ChatRoleSystem, err.Error())
		return true
	}
	if res.Message != "" {
		c.AppendMessage(ChatRoleSystem, res.Message)
	}
	return true
}
