package inputs

import "github.com/ricochet2200/glimmer/data"

// SetSource binds a data.PagedSource[string] as the option provider.
// Each item from the source becomes one option (the string is the label).
// SetSource starts a root-page fetch immediately; the source's Changes
// publisher triggers re-fetches when row-level deltas arrive.
//
// Pass nil to detach: subscriptions are dropped and the option list is
// left at its current contents. To clear options, call SetOptions(nil)
// after SetSource(nil).
func (c *ComboBox) SetSource(src data.PagedSource[string]) {
	if c.sourceUnsub != nil {
		c.sourceUnsub()
		c.sourceUnsub = nil
	}
	c.source = src
	if src == nil {
		return
	}
	c.sourceUnsub = src.Changes().Subscribe(func(data.Change[string]) {
		c.refetchFromSource()
	})
	c.refetchFromSource()
}

// refetchFromSource reads the source's complete option set (data.FetchAll)
// and replaces the option list with it. The editable variants filter that
// list locally as the user types, so it must be the whole set: a first page
// would hide every option past it from the search. Bind SetQuerySource
// instead when the option set is too large to hold — the server then
// answers each typed query.
func (c *ComboBox) refetchFromSource() {
	if c.source == nil {
		return
	}
	src := c.source
	c.fetch.Begin()
	data.FetchAll(src, "", func(items []string, err error) {
		if err != nil {
			c.fetch.Fail(err)
			return
		}
		c.fetch.Succeed()
		if src != c.source {
			return // detached mid-flight; the newer binding owns the options
		}
		c.SetOptions(items)
	})
}

// Update pumps a bound source's Poller so async option fetches drain on the
// UI goroutine, then runs the base update. A server-backed ComboBox needs
// this: paged sources (e.g. a GraphQL source) enqueue fetch results and
// only deliver
// them from Poll, so without a per-frame pump the SetSource / SetQuerySource
// callbacks never fire and the option list stays empty. Mirrors Tree.Update
// and Container.Update.
func (c *ComboBox) Update() {
	data.PollIfPoller(c.source)
	data.PollIfPoller(c.querySource)
	if c.waitingData() {
		c.dataTick++
		if c.progress != nil {
			c.progress.Update()
		}
	}
	c.BaseWidget.Update()
}

// sourcePageLimit is the suggestion window SetQuerySource asks the server
// for per typed query. The server applies the query itself, so the window
// bounds how many matches the dropdown lists, never which rows are searched.
const sourcePageLimit = 1000

// SetQuerySource binds a data.QuerySource[string] as the suggestion provider
// for the editable variants (ComboAutocomplete / ComboFreeSolo): every trigger-
// text change pushes the text into src.Query(text, 0, sourcePageLimit, …) and
// the returned items replace the option list, on top of which the local
// substring filter still runs. The source's Changes publisher re-triggers the
// active query so refreshed data surfaces while the dropdown is open.
//
// This is the type-to-query counterpart to SetSource (paged). Pass nil to
// detach: subscriptions are dropped and the local options stay put.
func (c *ComboBox) SetQuerySource(src data.QuerySource[string]) {
	if c.querySourceUnsub != nil {
		c.querySourceUnsub()
		c.querySourceUnsub = nil
	}
	if c.querySourceTextUnsub != nil {
		c.querySourceTextUnsub()
		c.querySourceTextUnsub = nil
	}
	c.querySource = src
	if src == nil {
		return
	}
	c.querySourceUnsub = src.Changes().Subscribe(func(data.Change[string]) {
		c.queryFromSource(c.input.Text())
	})
	c.querySourceTextUnsub = c.input.SubscribeChanged(func(s string) {
		c.queryFromSource(s)
	})
	c.queryFromSource(c.input.Text())
}

// queryFromSource issues one Query against the bound query source and replaces
// the option list with the result, then re-filters so the typed substring
// filter applies on top of whatever pre-filtering the source did. The list
// opens only under a focused trigger: options that arrive for a field nobody
// is in (at the bind, on a change) must not pop it up, and an open list draws
// the trigger focused. Writes c.options directly (not SetOptions, which would
// collapse the popup).
func (c *ComboBox) queryFromSource(filter string) {
	if c.querySource == nil {
		return
	}
	src := c.querySource
	src.Query(filter, 0, sourcePageLimit, func(p data.Page[string], err error) {
		if err != nil {
			return
		}
		c.options = append(c.options[:0], p.Items...)
		if c.input.IsFocused() {
			c.refilterAndOpen()
		} else {
			c.refilter()
		}
	})
}

// Source returns the bound paged option source, or nil when none is bound.
func (c *ComboBox) Source() data.PagedSource[string] { return c.source }

// DataState reports the bound source's load state.
func (c *ComboBox) DataState() (data.State, error) { return c.fetch.Get() }
