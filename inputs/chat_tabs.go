package inputs

import (
	"strconv"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ChatTabs is a tabbed workspace of independent chat sessions: a Closable
// TabView whose every tab is one chatSession — a dismissible error banner (a
// NotificationList in the NotificationListLayoutStack layout, capped at one item) pinned
// above that tab's body. A trailing "+" affordance opens a new
// session. Like Chat, it holds state and renders only — it never speaks the
// network: the consumer wires each session's Send (every session is delivered
// through SubscribeNewSession) and reports failures back through ShowError so
// the banner surfaces on the right tab.
//
// A tab's body is the built-in bare Chat by default; SetSessionFactory lets a
// consumer show a larger widget that contains the Chat instead. OpenSession
// reuses the tab keyed by the consumer's session id, and closing a tab
// publishes ChatTabsClosed. A strip-end history menu lists earlier sessions,
// and a double-click on a tab header publishes SubscribeRenameRequested.
//
// Errors live on the tab, not in a global snackbar: a failure in one session
// stays with that session's transcript and persists until read/dismissed,
// rather than flashing over whichever tab happens to be active.
//
// Variants: none — a single presentation; the tab strip and per-tab error
// banner derive entirely from TabView / NotificationList tokens.
//
// **invariant:** every tab's content is a chatSession, and Session(i) returns
// the Chat of the i-th tab; indices track the TabView's tab order.
// **invariant:** a session's error banner occupies space only while it carries
// a message — cleared or dismissed, the transcript reclaims the full tab.
// **invariant:** a tab's body may be the consumer's widget (SetSessionFactory);
// Session/Active/ShowError and the other Chat-keyed methods identify the tab
// by the Chat inside it.
// **invariant:** a tab in the background carries a dot while its session
// answers, and one in the attention colour from the end of the answer until
// the tab is in front; the tab in front never does. There is no switch for it: the
// answer of a chat that is not in front is said nowhere else.
// **invariant:** keys are unique among open tabs because OpenSession reuses a
// tab whose key matches instead of opening a second one.
type ChatTabs struct {
	*core.BaseWidget

	// TitleLimit is the most characters of a title that its tab shows, the last of them
	// "…" when there are more: titles are often whole questions, and a strip beside a page
	// is narrow. Zero, the default, cuts no title. It holds for titles set after it.
	TitleLimit int

	tabs     *TabView
	sessions []*chatSession
	seq      int
	active   int

	factory func(id string) (core.Widget, *Chat)

	closeConfirm func(c *Chat, proceed func())

	newSession      core.Publisher[*Chat]
	closed          core.Publisher[ChatTabsClosed]
	activeChanged   core.Publisher[*Chat]
	renameRequested core.Publisher[*Chat]
}

// ChatTabsClosed is published once per closed tab, after the tab is removed,
// carrying the closed session's chat, its consumer key ("" when unkeyed) and
// its tab body.
type ChatTabsClosed struct {
	Chat *Chat
	Key  string
	Body core.Widget
}

// NewChatTabs constructs an empty tabbed chat workspace from Build() (the
// chat_tabs.glimmer.go declaration) and wires its behaviour. A consumer
// typically SubscribeNewSession(...) then NewSession(...) for the first tab;
// the "+" affordance creates further sessions through the same path, so one
// Send-wiring handler covers every session.
func NewChatTabs(id string) *ChatTabs {
	ct := &ChatTabs{BaseWidget: core.NewBaseWidget(id)}
	ct.SetSelf(ct)
	ct.Build()
	ct.wire()
	rowH := theme.Active().Tokens.Space(theme.RowUnitDefault)
	ct.SetMinSize(6*rowH, 6*rowH)
	return ct
}

// wire resolves the widget Build() declared — by its fixed id — into the
// struct's field and attaches the behaviour: session closing, the "+"
// new-session affordance, and active-tab tracking. It runs once from
// NewChatTabs.
func (ct *ChatTabs) wire() {
	ct.tabs = core.FindByID(ct, ct.ID()+".tabs").(*TabView)
	ct.tabs.SubscribeTabClose(ct.requestClose)
	ct.tabs.SubscribeAddTab(func() { ct.NewSession("") })
	ct.tabs.SubscribeTabChanged(func(i int) {
		ct.active = i
		ct.activeChanged.Publish(ct.Active())
	})
}

// NewSession adds a chat tab and returns its Chat. title defaults to
// "Chat <n>" when empty. Every session — added here or through the "+"
// affordance — is published to SubscribeNewSession subscribers, so a consumer
// wires Send once and it applies to all tabs. The new tab becomes active.
//
// The tab body comes from the session factory when one is set (SetSessionFactory),
// else it is the built-in bare Chat.
func (ct *ChatTabs) NewSession(title string) *Chat {
	ct.seq++
	if title == "" {
		title = "Chat " + strconv.Itoa(ct.seq)
	}
	sid := ct.ID() + ".session." + strconv.Itoa(ct.seq)
	var body core.Widget
	var chat *Chat
	if ct.factory != nil {
		body, chat = ct.factory(sid)
		if chat == nil {
			panic("ChatTabs: session factory returned nil chat")
		}
	}
	s := newChatSession(sid, body, chat)
	s.title = title
	prevCount := len(ct.sessions)
	ct.sessions = append(ct.sessions, s)
	ct.tabs.AddTab(ct.label(title), s)
	idx := len(ct.sessions) - 1
	ct.active = idx
	ct.tabs.Select(idx)
	if prevCount == 0 {
		ct.activeChanged.Publish(s.chat)
	}
	if btn := ct.tabs.HeaderButton(idx); btn != nil {
		sess := s
		btn.OnDoubleClick = func(*core.MouseEvent) {
			ct.renameRequested.Publish(sess.chat)
		}
	}
	ct.newSession.Publish(s.chat)
	return s.chat
}

// SetSessionFactory sets the factory NewSession (and so the "+") calls with
// the new session's id to build each tab's body. body is shown under the
// error banner and chat is the Chat inside it that Session, Active,
// ShowError and the other methods identify the tab by. A factory that returns
// a nil chat is a programming error and panics. A nil fn restores the
// built-in bare Chat.
func (ct *ChatTabs) SetSessionFactory(fn func(id string) (body core.Widget, chat *Chat)) {
	ct.factory = fn
}

// SessionBody returns the tab body for c, or nil when c is not one of this
// workspace's sessions.
func (ct *ChatTabs) SessionBody(c *Chat) core.Widget {
	if s := ct.sessionOf(c); s != nil {
		return s.body
	}
	return nil
}

// Sessions returns the chats in tab order.
func (ct *ChatTabs) Sessions() []*Chat {
	out := make([]*Chat, len(ct.sessions))
	for i, s := range ct.sessions {
		out[i] = s.chat
	}
	return out
}

// SetSessionKey sets the consumer's identity for c's tab (a stored session's
// id). Empty by default. No-op when c is not one of this workspace's
// sessions.
func (ct *ChatTabs) SetSessionKey(c *Chat, key string) {
	if s := ct.sessionOf(c); s != nil {
		s.key = key
	}
}

// SessionKey returns the consumer's identity for c's tab, or "" when c is not
// one of this workspace's sessions or no key was set.
func (ct *ChatTabs) SessionKey(c *Chat) string {
	if s := ct.sessionOf(c); s != nil {
		return s.key
	}
	return ""
}

// OpenSession selects the tab whose key matches the non-empty key and returns
// its chat and true; otherwise it creates a tab through NewSession(title),
// sets its key, and returns its chat and false. An empty key never matches
// and always creates.
func (ct *ChatTabs) OpenSession(key, title string) (*Chat, bool) {
	if key != "" {
		for i, s := range ct.sessions {
			if s.key == key {
				ct.tabs.Select(i)
				return s.chat, true
			}
		}
	}
	c := ct.NewSession(title)
	ct.SetSessionKey(c, key)
	return c, false
}

// SetCloseConfirm installs fn to ask the host before a tab's own close button
// closes it. While fn is set, clicking a tab's close button does not close
// the tab: ChatTabs calls fn with that tab's chat and a proceed callback.
// Calling proceed — at once or later, for example from a confirmation dialog —
// closes the tab through the same path as before; never calling it keeps the
// tab open. proceed closes at most once and does nothing when that session is
// already closed. The programmatic CloseSession never asks. A nil fn restores
// immediate closing. ChatTabs shows no dialog of its own.
func (ct *ChatTabs) SetCloseConfirm(fn func(c *Chat, proceed func())) {
	ct.closeConfirm = fn
}

// CloseSession closes c's tab through the same path as the tab's own close
// button, without asking SetCloseConfirm. No-op when c is not one of this
// workspace's sessions.
func (ct *ChatTabs) CloseSession(c *Chat) {
	for i, s := range ct.sessions {
		if s.chat == c {
			ct.closeSession(i)
			return
		}
	}
}

// SubscribeSessionClosed registers fn to be called once per closed tab, after
// the tab is removed, with the closed session's chat, key and body. Returns
// an unsubscribe handle.
func (ct *ChatTabs) SubscribeSessionClosed(fn func(ChatTabsClosed)) func() {
	return ct.closed.Subscribe(fn)
}

// SubscribeActiveChanged registers fn to be called when the selected tab
// changes, with the new active chat (nil when no tab is left). Returns an
// unsubscribe handle.
func (ct *ChatTabs) SubscribeActiveChanged(fn func(c *Chat)) func() {
	return ct.activeChanged.Subscribe(fn)
}

// SubscribeRenameRequested registers fn to be called when the person
// double-clicks a tab's header, with that tab's chat. Returns an unsubscribe
// handle.
func (ct *ChatTabs) SubscribeRenameRequested(fn func(c *Chat)) func() {
	return ct.renameRequested.Subscribe(fn)
}

// SetHistoryMenu installs the strip-end history menu: the TabView's strip
// menu with the history glyph and "Recent chats" tooltip carrying items. An
// empty list hides the affordance and frees its space.
func (ct *ChatTabs) SetHistoryMenu(items []menus.MenuItem) {
	ct.tabs.SetStripMenu(theme.IconHistory, "Recent chats", items)
}

// HistoryMenu returns the strip-end history menu's current items.
func (ct *ChatTabs) HistoryMenu() []menus.MenuItem {
	return ct.tabs.StripMenu()
}

// SetSessionTitle renames c's tab to title. No-op when c is not one of this
// workspace's sessions or title is empty (tabs are never left untitled).
func (ct *ChatTabs) SetSessionTitle(c *Chat, title string) {
	if title == "" {
		return
	}
	for i, s := range ct.sessions {
		if s.chat == c {
			s.title = title
			ct.tabs.SetTabLabel(i, ct.label(title))
			return
		}
	}
}

// label is title as its tab shows it.
func (ct *ChatTabs) label(title string) string {
	r := []rune(title)
	if ct.TitleLimit <= 0 || len(r) <= ct.TitleLimit {
		return title
	}
	return strings.TrimRight(string(r[:ct.TitleLimit-1]), " ") + "…"
}

// SessionTitle returns the current tab title for c, or "" when c is not one
// of this workspace's sessions.
func (ct *ChatTabs) SessionTitle(c *Chat) string {
	if s := ct.sessionOf(c); s != nil {
		return s.title
	}
	return ""
}

// Preview seeds an empty workspace with one sample conversation so the host
// canvas and headless previews (page-render, pagecheck) show a realistic chat —
// composer plus a short exchange — instead of a blank tab. It satisfies
// core.Previewable: idempotent (a no-op once any session exists) and only ever
// called by preview harnesses, never the live app (which wires its own session
// in Wire()).
func (ct *ChatTabs) Preview() {
	if len(ct.sessions) > 0 {
		return
	}
	c := ct.NewSession("Chat 1")
	c.SetPlaceholder("Ask about the project…")
	c.AppendMessage(ChatRoleUser, "How do I add a new widget to the catalog?")
	c.AppendMessage(ChatRoleAssistant, "Register it in the catalog and give it a sourcetrip constructor, then regenerate the widget schema. Want the exact steps?")
	c.AppendMessage(ChatRoleUser, "Yes, please walk me through it.")
}

// Active returns the Chat of the currently selected tab, or nil when there are
// no sessions. Consumers route ambient input (a page-level voice hold, a system
// notice) to the session the user is looking at.
func (ct *ChatTabs) Active() *Chat {
	if ct.active < 0 || ct.active >= len(ct.sessions) {
		return nil
	}
	return ct.sessions[ct.active].chat
}

// SubscribeNewSession registers fn to be called with each session's Chat as it
// is created. Returns an unsubscribe handle.
func (ct *ChatTabs) SubscribeNewSession(fn func(*Chat)) func() {
	return ct.newSession.Subscribe(fn)
}

// Count returns the number of open sessions.
func (ct *ChatTabs) Count() int { return len(ct.sessions) }

// Session returns the Chat of the tab at idx, or nil when out of range.
func (ct *ChatTabs) Session(idx int) *Chat {
	if idx < 0 || idx >= len(ct.sessions) {
		return nil
	}
	return ct.sessions[idx].chat
}

// Select activates the tab at idx.
func (ct *ChatTabs) Select(idx int) { ct.tabs.Select(idx) }

// ShowError raises the tab error banner for c's session with msg. No-op when c
// is not one of this workspace's sessions.
func (ct *ChatTabs) ShowError(c *Chat, msg string) {
	if s := ct.sessionOf(c); s != nil {
		s.showError(msg)
	}
}

// ClearError dismisses c's session error banner (the transcript reclaims the
// space). No-op when c is unknown or has no error showing.
func (ct *ChatTabs) ClearError(c *Chat) {
	if s := ct.sessionOf(c); s != nil {
		s.clearError()
	}
}

func (ct *ChatTabs) sessionOf(c *Chat) *chatSession {
	for _, s := range ct.sessions {
		if s.chat == c {
			return s
		}
	}
	return nil
}

// requestClose handles the tab's own close button (subscribed to
// TabView.SubscribeTabClose): when SetCloseConfirm is set it asks the host
// with the tab's chat and a proceed callback, otherwise it closes at once.
func (ct *ChatTabs) requestClose(idx int) {
	if idx < 0 || idx >= len(ct.sessions) {
		return
	}
	if ct.closeConfirm == nil {
		ct.closeSession(idx)
		return
	}
	closing := ct.sessions[idx]
	var once sync.Once
	ct.closeConfirm(closing.chat, func() {
		once.Do(func() { ct.closeSessionOf(closing) })
	})
}

// closeSessionOf closes s's tab when it is still open; a no-op once the
// session has already closed.
func (ct *ChatTabs) closeSessionOf(s *chatSession) {
	for i, cur := range ct.sessions {
		if cur == s {
			ct.closeSession(i)
			return
		}
	}
}

// closeSession removes the tab and its session.
// It publishes ChatTabsClosed once per closed tab, after the tab is removed,
// then publishes the active change when the active chat changed.
func (ct *ChatTabs) closeSession(idx int) {
	if idx < 0 || idx >= len(ct.sessions) {
		return
	}
	prev := ct.Active()
	closing := ct.sessions[idx]
	ct.tabs.RemoveTab(idx)
	ct.sessions = append(ct.sessions[:idx], ct.sessions[idx+1:]...)
	if ct.active >= len(ct.sessions) {
		ct.active = len(ct.sessions) - 1
	}
	ct.closed.Publish(ChatTabsClosed{Chat: closing.chat, Key: closing.key, Body: closing.body})
	if next := ct.Active(); next != prev {
		ct.activeChanged.Publish(next)
	}
}

func (ct *ChatTabs) Measure(c render.Constraints) render.Size {
	// ChatTabs has no layout engine of its own (Layout hands the whole
	// rect to the tab view), so its children's natural size is the tab view's.
	sz := ct.tabs.Measure(render.Constraints{MaxW: c.MaxW})
	natural := render.Size{W: c.MaxW, H: sz.H}
	if natural.W <= 0 {
		natural.W = ct.Hints.Min.W
	}
	if c.MaxH > 0 && natural.H > c.MaxH {
		natural.H = c.MaxH
	}
	return ct.ClampToHints(natural, c)
}

func (ct *ChatTabs) Layout(r render.Rect) {
	ct.SetBounds(r)
	ct.tabs.Layout(r)
}

// ── per-tab session ──────────────────────────────────────────────────────────

// chatSession is one tab's body: a dismissible error banner (a
// NotificationList in the NotificationListLayoutStack layout, MaxVisible 1) stacked above a
// body slot holding the tab's content. The banner occupies space only while
// it carries a message, so a healthy session is all body. The body is the
// built-in bare Chat by default, or the session factory's widget; chat is
// the Chat inside it that ChatTabs identifies the tab by.
type chatSession struct {
	*core.BaseWidget
	alert *NotificationList
	body  core.Widget
	chat  *Chat
	// title is the tab's current label (what NewSession set, later renamed
	// via SetSessionTitle). Stored here because TabView exposes no label
	// getter — the session is the source of truth for SessionTitle.
	title string
	// key is the consumer's identity for the tab (a stored session's id),
	// set via SetSessionKey. Empty by default.
	key string
	// mark is what the tab says of its answer.
	mark tabMark
}

// tabMark is what a tab in the background says of its session's answer.
type tabMark int

const (
	tabMarkNone      tabMark = iota
	tabMarkAnswering         // a quiet dot
	tabMarkAnswered          // a dot in the attention colour: nobody has looked yet
)

// Update marks the tabs in the background whose session is answering, or has answered since
// it was last in front. The tab in front needs no mark: its transcript shows.
func (ct *ChatTabs) Update() {
	for i, s := range ct.sessions {
		want := s.mark
		switch {
		case i == ct.active:
			want = tabMarkNone
		case s.chat.Busy():
			want = tabMarkAnswering
		case s.mark == tabMarkAnswering:
			want = tabMarkAnswered
		}
		if want == s.mark {
			continue
		}
		s.mark = want
		if want == tabMarkNone {
			ct.tabs.SetTabBadge(i, nil)
			continue
		}
		b := NewBadge("")
		if want == tabMarkAnswering {
			b.Fill = theme.TokenColor(theme.ColorOutline)
		}
		ct.tabs.SetTabBadge(i, b)
	}
}

func newChatSession(id string, body core.Widget, chat *Chat) *chatSession {
	s := &chatSession{BaseWidget: core.NewBaseWidget(id)}
	s.SetSelf(s)
	s.Build()
	if body == nil {
		chat = NewChat(id + ".chat")
		chat.SetStretch(1, 1)
		body = chat
	}
	s.body = body
	s.chat = chat
	if host := core.FindByID(s, s.ID()+".body"); host != nil {
		host.AddChild(body)
	}
	s.wire()
	return s
}

// wire resolves the declared banner and attaches the banner's
// behaviour: its own ✕ dismisses it, which hides it so the transcript
// reclaims the space. It runs once from newChatSession.
func (s *chatSession) wire() {
	s.alert = core.FindByID(s, s.ID()+".error").(*NotificationList)
	// The banner shows one message at a time and starts closed: not
	// declarable in the glimmer file, so set here (the SetVisible(false) in
	// Build keeps it out of the layout until showError).
	s.alert.SetLayout(NotificationListLayoutStack)
	s.alert.Hide()
	s.alert.SubscribeClosed(func() {
		s.alert.SetVisible(false)
		s.relayout()
	})
}

func (s *chatSession) showError(msg string) {
	s.alert.ShowError(msg)
	s.alert.SetVisible(true)
	s.relayout()
}

func (s *chatSession) clearError() {
	s.alert.Clear()
	s.alert.Hide()
	s.alert.SetVisible(false)
	s.relayout()
}

// relayout re-runs the session's layout at its current bounds so toggling the
// error banner's visibility reflows the transcript immediately.
func (s *chatSession) relayout() {
	if b := s.Bounds(); b.W > 0 && b.H > 0 {
		s.Layout(b)
	}
	s.Repaint()
}
