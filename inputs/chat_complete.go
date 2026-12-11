package inputs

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
