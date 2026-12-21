package inputs

import "fmt"

// SetCompletionItems replaces the consumer-supplied slash-command rows
// the composer completes. Picking a row commits "/"+Name+" " at the trigger.
// Empty (the default) disables the consumer rows; suppliers refill them on
// first use. Action rows from SetActions list first; a same-named action
// wins over a supplied item.
func (c *Chat) SetCompletionItems(items []CompletionItem) {
	c.consumerItems = append([]CompletionItem(nil), items...)
	c.rebuildCompletionItems()
}

// SetCompletionSupplier installs the one-shot loader the composer calls when
// a "/" trigger is active but the consumer rows are not set yet: fetch (off
// the UI goroutine) and deliver through SetCompletionItems on the UI
// goroutine. Nil (the default) means no consumer completion — typing "/"
// shows only action rows, if any. Runs once per trigger even while action
// rows keep the popup non-empty.
func (c *Chat) SetCompletionSupplier(fn func()) {
	c.consumerSupplier = fn
	c.consumerFetched = false
}

// AddCompleter attaches another trigger popup to the composer input, beside
// the slash one — a "#" page search, an "@" mention — and returns it. The
// host sets its rows, supplier, query, word rule and commit on the returned
// value. It panics on "/", which is the Chat's own, and on a trigger already
// added: both are programming errors.
func (c *Chat) AddCompleter(trigger rune) *Completer {
	if trigger == '/' {
		panic(fmt.Sprintf("inputs: Chat %q: AddCompleter(%q): the trigger is the Chat's own", c.ID(), trigger))
	}
	for _, other := range c.completers {
		if other.trigger == trigger {
			panic(fmt.Sprintf("inputs: Chat %q: AddCompleter(%q): the trigger is already added", c.ID(), trigger))
		}
	}
	added := NewCompleter(c.input, trigger)
	c.completers = append(c.completers, added)
	return added
}
