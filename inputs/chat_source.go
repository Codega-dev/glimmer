package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// ChatSource feeds messages to a Chat. It is data.PagedSource[ChatMessage]
// so a transcript can observe a shared log — a server subscription, a
// federated feed, or the shipped in-memory ChatSliceSource — instead of
// owning its own copy.
//
// The two intended implementations are:
//
//   - ChatSliceSource (shipped) — wraps an in-memory []ChatMessage and
//     resolves synchronously, for tests and local feeds.
//   - A subscription-backed source (in the host) — wraps a server
//     subscription the way a GraphQL source wraps a list
//     query: deltas arrive as Changes, paging serves (re)connects.
//
// Page (inherited from data.PagedSource[ChatMessage]) is asynchronous: it
// returns immediately and invokes done later, possibly from another
// goroutine. A source that delivers from background goroutines implements
// data.Poller so Chat.Update can drain its queue on the UI goroutine;
// Change broadcasts from a background goroutine must be Poller-queued the
// same way, mirroring Tree and ComboBox sources.
//
// **invariant:** for a given message the source returns the same ID on
// every Page call, and every Change it publishes refers to IDs consistent
// with what Page has returned (or will return on the next page).
// **invariant:** ChangeRemove is never required — Chat ignores it, and a
// source that needs removal republishes via ChangeReload instead.
type ChatSource interface {
	data.PagedSource[ChatMessage]
}

// SetSource binds a ChatSource as the transcript provider. SetSource pages
// the source in immediately and subscribes to its Changes: inserts land
// mid-transcript, updates rewrite a message's text in place (the streaming
// path — thinking tokens arrive as repeated updates of one ID), and
// reloads re-page the whole log. ChangeRemove broadcasts are ignored —
// Clear (or a ChangeReload) is the removal path.
//
// Pass nil to detach: the subscription is dropped and the transcript is
// left at its current contents. To clear the transcript, call Clear()
// after SetSource(nil). Imperative AppendMessage / SetMessageText keep
// working while bound, but a source that echoes them back will double-add —
// pick one writer per Chat.
//
// Sources that deliver from background goroutines must implement
// data.Poller; Chat.Update drains it each frame.
func (c *Chat) SetSource(src ChatSource) {
	if c.sourceUnsub != nil {
		c.sourceUnsub()
		c.sourceUnsub = nil
	}
	c.source = src
	if src == nil {
		return
	}
	c.sourceUnsub = src.Changes().Subscribe(c.onSourceChange)
	c.refetchFromSource()
}

// Update pumps a bound source's Poller so async fetches and queued change
// broadcasts drain on the UI goroutine, then drains the service callback
// queue, then runs the base update. A server-backed Chat needs this:
// without a per-frame pump the SetSource callbacks and service chunks
// never land and the transcript stays empty. Mirrors ComboBox.Update and
// Tree.Update.
func (c *Chat) Update() {
	data.PollIfPoller(c.source)
	if c.waitingData() {
		c.dataTick++
	}
	c.drainService()
	c.BaseWidget.Update()
}

// refetchFromSource issues a root-page request and replaces the transcript
// with the result. limit is a generous upper bound — chat logs bound this
// way are expected to be modest; a server source windows server-side.
func (c *Chat) refetchFromSource() {
	if c.source == nil {
		return
	}
	src := c.source
	c.fetch.Begin()
	data.FetchAll(src, "", func(items []ChatMessage, err error) {
		if err != nil {
			c.fetch.Fail(err)
			return
		}
		c.fetch.Succeed()
		if src != c.source {
			return // detached mid-flight; the newer binding owns the transcript
		}
		c.messages = nil
		c.clearCards()
		for _, m := range items {
			c.insertMessage(len(c.messages), m)
		}
	})
}

// onSourceChange applies one row-level delta from the bound source. Insert
// without an Item falls back to a re-page; Update without an Item is a
// repaint of the addressed row; Remove is ignored by design (see the Chat
// invariants).
func (c *Chat) onSourceChange(ch data.Change[ChatMessage]) {
	switch ch.Kind {
	case data.ChangeInsert:
		if ch.Item == nil {
			c.refetchFromSource()
			return
		}
		idx := ch.Index
		if idx < 0 || idx > len(c.messages) {
			idx = len(c.messages)
		}
		c.insertMessage(idx, *ch.Item)
	case data.ChangeUpdate:
		id := string(ch.Key)
		if ch.Item != nil {
			if ch.Item.ID != "" {
				id = ch.Item.ID
			}
		}
		i := c.indexOfID(id)
		if i < 0 {
			return
		}
		if ch.Item == nil {
			c.relayoutTranscript()
			return
		}
		c.messages[i].Text = ch.Item.Text
		c.messages[i].Attachments = ch.Item.Attachments
		row := c.cards[i]
		row.setText(ch.Item.Text)
		if card, ok := row.(*chatMessageCard); ok {
			card.setAttachments(ch.Item.Attachments)
		}
		c.relayoutTranscript()
	case data.ChangeRemove:
		// Ignored — Clear (or a ChangeReload) is the removal path.
	default: // data.ChangeReload
		c.refetchFromSource()
	}
}

// ChatSliceSource is an in-memory, writable ChatSource: a shareable message
// log any Chat can subscribe to instead of owning its own copy. It is the
// chat-shaped sibling of data.Strings — the primitive behind "two widgets
// that display the same conversation don't each own it, they observe it."
//
// Unlike a server-backed source it resolves synchronously: Page invokes
// done before returning, so a Chat bound to a ChatSliceSource populates
// during layout with no Poller pump. Every mutator publishes a Change so
// subscribers stay in step.
//
// **invariant:** Page's done callback runs synchronously (before Page
// returns), so consumers may treat a ChatSliceSource as an immediate,
// in-memory log. Every mutator that changes the item list publishes
// exactly one Change on the same (calling) goroutine.
// **invariant:** message IDs are stable for the lifetime of the source —
// an entry keeps its ID as neighbours are appended, which is what lets a
// bound Chat track a streaming message across updates.
type ChatSliceSource struct {
	items   []ChatMessage
	seq     int
	changes core.Publisher[data.Change[ChatMessage]]
}

// NewChatSliceSource builds a ChatSliceSource seeded with items (copied, so
// later edits to the caller's slice don't leak in). Blank IDs are minted.
func NewChatSliceSource(items ...ChatMessage) *ChatSliceSource {
	s := &ChatSliceSource{items: append([]ChatMessage(nil), items...)}
	for i := range s.items {
		if s.items[i].ID == "" {
			s.items[i].ID = s.nextID()
		}
	}
	return s
}

// nextID mints a fresh stable ID. IDs are opaque and unique for the
// lifetime of this source.
func (s *ChatSliceSource) nextID() string {
	s.seq++
	return "m" + strconv.Itoa(s.seq)
}

// Changes is the broadcast point subscribers watch for log deltas.
func (s *ChatSliceSource) Changes() *core.Publisher[data.Change[ChatMessage]] {
	return &s.changes
}

// Page windows [offset, offset+limit) of the flat log and invokes done
// synchronously. parent is ignored — the log is flat (no hierarchy).
// limit == 0 means "all remaining from offset". Total is the full count.
func (s *ChatSliceSource) Page(_ data.Key, offset, limit int, done func(data.Page[ChatMessage], error)) {
	if done == nil {
		return
	}
	total := len(s.items)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	window := append([]ChatMessage(nil), s.items[offset:end]...)
	done(data.Page[ChatMessage]{Items: window, Total: total}, nil)
}

// Append adds msg at the end and publishes ChangeInsert. A blank ID is
// minted. Returns the index the message landed at.
func (s *ChatSliceSource) Append(msg ChatMessage) int {
	return s.Insert(len(s.items), msg)
}

// Insert places msg at index (clamped to [0, len]) and publishes
// ChangeInsert at that index. A blank ID is minted.
func (s *ChatSliceSource) Insert(index int, msg ChatMessage) int {
	if index < 0 {
		index = 0
	}
	if index > len(s.items) {
		index = len(s.items)
	}
	if msg.ID == "" {
		msg.ID = s.nextID()
	}
	s.items = append(s.items, ChatMessage{})
	copy(s.items[index+1:], s.items[index:])
	s.items[index] = msg
	item := msg
	s.changes.Publish(data.Change[ChatMessage]{
		Kind:  data.ChangeInsert,
		Index: index,
		Key:   data.Key(msg.ID),
		Item:  &item,
	})
	return index
}

// SetText replaces the text of the message with id in place and publishes
// ChangeUpdate carrying the refreshed item — the thinking-token path.
// No-op when id is unknown.
func (s *ChatSliceSource) SetText(id string, text string) {
	for i, m := range s.items {
		if m.ID == id {
			s.items[i].Text = text
			item := s.items[i]
			s.changes.Publish(data.Change[ChatMessage]{
				Kind:  data.ChangeUpdate,
				Index: i,
				Key:   data.Key(id),
				Item:  &item,
			})
			return
		}
	}
}

// SetAll replaces the whole log and publishes ChangeReload. Blank IDs are
// minted.
func (s *ChatSliceSource) SetAll(items []ChatMessage) {
	s.items = append([]ChatMessage(nil), items...)
	for i := range s.items {
		if s.items[i].ID == "" {
			s.items[i].ID = s.nextID()
		}
	}
	s.changes.Publish(data.Change[ChatMessage]{Kind: data.ChangeReload})
}

// Clear empties the log and publishes ChangeReload — the removal path a
// bound Chat honors.
func (s *ChatSliceSource) Clear() {
	if len(s.items) == 0 {
		return
	}
	s.items = nil
	s.changes.Publish(data.Change[ChatMessage]{Kind: data.ChangeReload})
}

// Source returns the bound ChatSource, or nil when none is bound.
func (c *Chat) Source() ChatSource { return c.source }

// DataState reports the bound source's load state.
func (c *Chat) DataState() (data.State, error) { return c.fetch.Get() }
