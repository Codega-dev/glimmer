package editors

// LinkSuggestion is one page a host offers for a markdown link.
// Target is written between the parentheses; Title is shown beside it.
type LinkSuggestion struct{ Target, Title string }

// LinkSource supplies link targets when the user types a markdown link.
//
// **invariant:** SuggestLinks runs on the UI goroutine; it only reads memory
// the host already holds and never blocks on I/O; it returns at most limit
// suggestions in the order to show them.
type LinkSource interface {
	SuggestLinks(query string, limit int) []LinkSuggestion
}
