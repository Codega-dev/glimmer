package inputs

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
)

// CompletionItem is one row in a Completer's popup: the Name committed on
// pick (by default as trigger+Name+" "), the Usage line shown as the row's
// label (the trigger+Name when empty), an optional quiet second line Detail
// and optional leading Avatar Initials.
type CompletionItem struct {
	Name     string
	Usage    string
	Detail   string
	Initials string
}

// Completer turns a TextInput into a trigger-rune autocomplete: typing the
// trigger at the start of the text or after whitespace opens a Menu in
// Complete mode anchored to the input, the word after the trigger filters its
// rows, and picking a row replaces the trigger word with the commit text.
// Chat's slash commands ("/") and a discussion composer's mentions ("@") are
// the same behaviour with different triggers and rows.
//
// The host routes the input's key events through HandleKey ahead of its own
// handling; the Completer follows the input's text through its change
// publisher.
//
// **invariant:** the popup is open only while the input's text ends in a
// trigger word with at least one matching row.
type Completer struct {
	input   *TextInput
	trigger rune
	items   []CompletionItem
	commit  func(CompletionItem) string

	supplier func()
	fetched  bool // supplier's one-shot latch per trigger

	queryFn   func(string)
	wordFunc  func(rune) bool
	lastQuery string
	queried   bool

	menu *Menu
}

// NewCompleter attaches a completer for trigger to input.
func NewCompleter(input *TextInput, trigger rune) *Completer {
	c := &Completer{input: input, trigger: trigger}
	c.menu = NewMenu(input.ID()+".complete", nil)
	c.menu.SetComplete(true)
	input.SubscribeChanged(func(string) { c.check() })
	return c
}

// SetItems replaces the rows and re-runs the trigger check.
func (c *Completer) SetItems(items []CompletionItem) {
	c.items = append([]CompletionItem(nil), items...)
	c.check()
}

// SetSupplier installs the one-shot loader called when the trigger is active
// but no items are set yet: fetch (off the UI goroutine) and deliver through
// SetItems on the UI goroutine. Nil means no completion without items.
// SetSupplier is ignored while a query function is set via SetQuery.
func (c *Completer) SetSupplier(fn func()) { c.supplier = fn }

// SetQuery installs a live-query function. While fn is non-nil, check calls
// fn(query) each time the trigger word's query changes (not again for the same
// query); the host delivers matching rows through SetItems on the UI goroutine,
// as with the supplier. In query mode the rows are shown as given: check sets
// the menu filter to "" instead of the query, and closes the popup when there
// are no rows. When the trigger word goes away, check closes the popup and does
// not call fn. SetQuery(nil) restores local filtering.
//
// **invariant:** in query mode the popup shows exactly the rows last delivered.
func (c *Completer) SetQuery(fn func(query string)) {
	c.queryFn = fn
	c.lastQuery = ""
	c.queried = false
	c.check()
}

// SetWordFunc sets the predicate deciding which runes may follow the trigger in
// the word. Nil (the default) keeps letters, digits, '-' and '_'. Whitespace
// never belongs to the word whatever fn says.
func (c *Completer) SetWordFunc(fn func(rune) bool) {
	c.wordFunc = fn
	c.check()
}

// SetCommit sets the function returning the text that replaces the trigger
// word for a picked item. Nil restores the default, string(trigger)+Name+" ".
func (c *Completer) SetCommit(fn func(item CompletionItem) string) { c.commit = fn }

// IsOpen reports whether the popup is showing.
func (c *Completer) IsOpen() bool { return c.menu.IsOpen() }

// Hide closes the popup. Safe with nothing showing.
func (c *Completer) Hide() {
	if c.IsOpen() {
		c.menu.Hide()
	}
}

// HandleKey routes Up/Down/Enter/Tab/Escape to an open popup and reports
// whether it consumed the event (marking it Handled).
func (c *Completer) HandleKey(ev *core.KeyEvent) bool {
	if !c.IsOpen() {
		return false
	}
	switch ev.Key {
	case core.KeyArrowUp:
		c.menu.MoveHighlight(-1)
	case core.KeyArrowDown:
		c.menu.MoveHighlight(1)
	case core.KeyEnter:
		if ev.Modifiers != 0 {
			return false
		}
		c.menu.PickHighlighted()
	case core.KeyTab:
		c.menu.PickHighlighted()
	case core.KeyEscape:
		c.Hide()
	default:
		return false
	}
	ev.Handled = true
	return true
}

// triggerWord splits a trailing trigger word off text: prefix is everything
// before the trigger, query the word after it. Only a trigger that starts the
// text or follows whitespace counts — "a/b" is a path, not a command. The
// word runes are decided by the word function (default: letters, digits, '-'
// and '_'); whitespace never belongs to the word.
func (c *Completer) triggerWord(text string) (prefix, query string, ok bool) {
	i := strings.LastIndex(text, string(c.trigger))
	if i < 0 {
		return "", "", false
	}
	if i > 0 {
		if r, _ := utf8.DecodeLastRuneInString(text[:i]); !unicode.IsSpace(r) {
			return "", "", false
		}
	}
	word := text[i+utf8.RuneLen(c.trigger):]
	for _, r := range word {
		if unicode.IsSpace(r) {
			return "", "", false
		}
		if c.wordFunc != nil {
			if !c.wordFunc(r) {
				return "", "", false
			}
		} else {
			if r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return "", "", false
			}
		}
	}
	return text[:i], word, true
}

// check opens, filters, or closes the popup from the input's current text.
// Runs on the UI goroutine from the input's change publisher; a supplier
// fetch it starts delivers back through SetItems, which re-runs it.
func (c *Completer) check() {
	_, query, ok := c.triggerWord(c.input.Text())
	if !ok {
		c.fetched = false
		c.lastQuery = ""
		c.queried = false
		c.Hide()
		return
	}
	if c.queryFn != nil {
		if !c.queried || c.lastQuery != query {
			c.lastQuery = query
			c.queried = true
			c.queryFn(query)
		}
		if len(c.items) == 0 {
			c.Hide()
			return
		}
		c.menu.SetItems(c.menuItems())
		c.menu.SetFilter("")
		if c.menu.MatchCount() == 0 {
			c.Hide()
			return
		}
		if !c.menu.IsOpen() {
			c.menu.ShowAnchored(c.input)
		}
		return
	}
	if len(c.items) == 0 {
		if c.supplier != nil && !c.fetched {
			c.fetched = true
			c.supplier()
		}
		return
	}
	c.menu.SetItems(c.menuItems())
	c.menu.SetFilter(query)
	if c.menu.MatchCount() == 0 {
		c.Hide()
		return
	}
	if !c.menu.IsOpen() {
		c.menu.ShowAnchored(c.input)
	}
}

// menuItems renders the items as Complete-mode rows; picking one commits.
func (c *Completer) menuItems() []menus.MenuItem {
	out := make([]menus.MenuItem, 0, len(c.items))
	for _, it := range c.items {
		it := it
		label := strings.TrimSpace(it.Usage)
		if label == "" {
			label = string(c.trigger) + it.Name
		}
		out = append(out, menus.MenuItem{Label: label, Detail: it.Detail, Initials: it.Initials, OnClick: func() {
			c.pick(it)
		}})
	}
	return out
}

// pick replaces the trailing trigger word with the item's commit text, leaves
// the caret after it and closes the popup. Runs on the UI goroutine.
func (c *Completer) pick(it CompletionItem) {
	prefix, _, ok := c.triggerWord(c.input.Text())
	c.Hide()
	if !ok {
		return
	}
	text := string(c.trigger) + it.Name + " "
	if c.commit != nil {
		text = c.commit(it)
	}
	replaceTriggerWord(c.input, c.menu, prefix, text)
}

// replaceTriggerWord puts text where input's value has the word a pick in menu
// completes, which is all that follows prefix. It is an edit like typing: the
// caret stands after text with nothing selected, and undo brings the word back.
// A pick by pointer took the keyboard focus to the menu's list; it returns to
// input, so typing goes on there. A field that takes no typing, because it
// was locked while the menu was open, keeps its text.
func replaceTriggerWord(input *TextInput, menu *Menu, prefix, text string) {
	if menu.ownsFocus(dispatch.Focused()) {
		dispatch.SetFocus(input)
	}
	if !input.Enabled || input.ReadOnlyEffective() {
		return
	}
	input.replaceRange(utf8.RuneCountInString(prefix), utf8.RuneCountInString(input.Text()), text)
}
