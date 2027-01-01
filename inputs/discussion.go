package inputs

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// DiscussionMode is one way the composer can post: a ticket host passes
// Note and Email, a document host Selection and Document. One mode renders
// no toggle. A non-empty Unavailable disables that option and shows the
// reason as its caption.
type DiscussionMode struct {
	Key, Label, Placeholder, SubmitLabel string
	// Tinted washes the composer with the Primary tint, like a note row.
	Tinted bool
	// WithAudience shows the audience picker; WithRecipients the To/Cc
	// chip inputs (and requires a To before submit).
	WithAudience, WithRecipients bool
	Unavailable                  string
}

// DiscussionSubmission is what the composer (or an inline reply) publishes.
type DiscussionSubmission struct {
	ModeKey, AudienceKey string
	To, Cc               []string
	Text                 string
	// Mentions are the @picks still present in Text; the host writes the
	// GLFM link form `[@Name](user:<id>)`.
	Mentions    []Mention
	ParentID    string
	Attachments []string
}

// DiscussionEdit is an inline edit's submission.
type DiscussionEdit struct{ ID, Text string }

// DiscussionResolve asks the host to move a comment to State (Resolved =
// Resolve, Unresolved = Reopen, Accepted / Rejected for a proposal).
type DiscussionResolve struct {
	ID    string
	State ResolutionState
}

// DiscussionAttachment names the attachment chip a user opened.
type DiscussionAttachment struct{ ID, Name string }

// MentionCandidate is one @mention completion row.
type MentionCandidate struct{ ID, Name, Detail string }

// DiscussionBodyView renders one comment body (GLFM, read-only). The
// default is a wrapped label with mention links flattened to "@Name";
// importing editors upgrades every subsequently built row to the
// read-only GlimmerDocFlavor editor (RegisterDiscussionBodyView).
//
// **invariant:** SetSource fully replaces the rendered content.
type DiscussionBodyView interface {
	core.Widget
	SetSource(glfm string)
}

var discussionBodyFactory func(id, glfm string) DiscussionBodyView

// RegisterDiscussionBodyView installs the body renderer. editors registers
// from its init because editors imports inputs, not the reverse.
func RegisterDiscussionBodyView(f func(id, glfm string) DiscussionBodyView) {
	discussionBodyFactory = f
}

var mentionLinkRE = regexp.MustCompile(`\[(@[^\]]+)\]\(user:[^)]+\)`)

type plainDiscussionBody struct{ *Label }

func (v *plainDiscussionBody) SetSource(glfm string) {
	v.SetText(mentionLinkRE.ReplaceAllString(glfm, "$1"))
}

func newDiscussionBody(id, glfm string) DiscussionBodyView {
	if discussionBodyFactory != nil {
		return discussionBodyFactory(id, glfm)
	}
	l := NewLabel(id, "")
	l.Wrap = true
	l.SetSelectable(true)
	v := &plainDiscussionBody{Label: l}
	v.SetSource(glfm)
	return v
}

const (
	discussionMaxIndent     = 3
	discussionMaxReplies    = 3
	discussionRepliesShown  = 2
	discussionLoadPageLimit = 100
)

// Discussion is one general thread of posts — notes, messages, anchored
// comments, suggestions, mentions — with a composer. Hosts (a
// ticket, a document margin, a design review) bind it; it knows nothing of
// them. Rows arrive from a DiscussionSource (SetSource) and the widget
// mutates nothing itself: every user intent is published as a command and
// the rows change when the source publishes.
//
// Row treatments: a group-audience note is tinted Primary with an audience
// chip, a channel post (email) is plain with an outlined channel chip, an
// anchored post shows its quote with Jump and Resolve/Reopen (or the
// orphaned caption and no Jump), a resolved post collapses to one line, a
// proposal shows its summary with an expandable diff and Accept/Reject
// until decided, then a verdict line. A failed delivery shows Retry. The
// overflow menu exists only for a row that has entries.
//
// Threading indents one Space(6) step per level, capped at three; a post
// with more than three replies shows the newest two under "Show N earlier
// replies". The thread bar (filters + count) hides under two comments. The
// composer sits one row gap (the timeline's Space(3)) below the last row.
//
// OverflowY is the timeline's overflow and decides who scrolls. Absorbing
// (Auto, the default; Scroll; Hidden): the timeline scrolls inside the
// height left over and follows the newest post only while scrolled to its
// end. OverflowVisible: the widget takes its content height and the host
// scrolls; a new post is followed by revealing the composer in the nearest
// vertically scrolling ancestor Container only when the composer was in its
// view, and never on the first load after SetSource. SetTarget reveals the
// row through the timeline and every core.Revealer ancestor in either mode.
//
// Parts (ids are the widget's id + "." + the anatomy id): thread-bar,
// thread-filter, thread-count, timeline, comment-composer, composer-mode,
// composer-audience, composer-recipients, composer-recipients-cc,
// composer-text, composer-attach, composer-submit; per row
// "<id>.<comment id>.<part>" with the parts comment-row, row-header,
// row-avatar, row-author, row-audience, row-time, row-menu, row-body
// (present only for a non-empty body),
// row-quote, row-jump, row-resolve, row-resolved-label, row-proposal,
// row-proposal-detail, row-proposal-diff, row-proposal-accept,
// row-proposal-reject, row-verdict, row-attachments, row-delivery,
// row-delivery-retry, row-delivery-warn, row-reply, and replies-collapsed.
//
// **invariant:** the widget publishes a command exactly once per user
// action and never edits the comment set itself.
// **invariant:** the rows shown are always a rebuild of the source's last
// full fetch; a filter is handed to the source, never applied to a window.
// **invariant:** with an absorbing OverflowY only the timeline gives up
// height: the thread bar, state parts and composer are laid out at their
// natural height and the composer's bottom edge is the widget's (until the
// given height is below what they need).
// **invariant:** Measure reports the content height at the offered width
// whatever MaxH is, for every OverflowY; an absorbing Discussion fills a
// shorter or taller box only through its parent's stretch or a fixed size.
// **invariant:** with OverflowVisible the timeline never clips or
// scrolls, every row is laid out, and the composer is the last part.
type Discussion struct {
	*core.BaseWidget

	// OverflowY is the timeline's vertical overflow.
	OverflowY Overflow

	// EmptyIcon is the icon of the empty state shown in place of an empty
	// timeline (empty hides the icon).
	EmptyIcon string
	// EmptyTitle is the title of the empty state. Set, it fills the empty
	// slot while the Discussion lists zero comments, has finished loading
	// and reports no source error — the rule that shows the "No comments
	// yet" label today, which hides instead; empty keeps the label.
	EmptyTitle string
	// EmptyHint is the muted sentence under the empty state's title (empty
	// hides it).
	EmptyHint string
	// EmptyAction is the label of the empty state's Filled action button,
	// with an add icon (empty hides it). A click publishes the EmptyAction
	// signal.
	EmptyAction string
	// emptyState is the owned empty-state slot, built on first use (emptyStateFor)
	// and parented to the Discussion; its publisher re-publishes the action.
	emptyState emptySlot

	source   DiscussionSource
	unsub    func()
	comments []Comment
	loading  bool
	refetch  bool // a refetch over held rows: keep the rows, hide the loadBox
	errMsg   string
	fetch    data.FetchState
	filters  []ComboOption
	filter   string

	modes       []DiscussionMode
	modeIdx     int
	audiences   []ComboOption
	suggestions []string
	supplier    func(query string, deliver func([]MentionCandidate))
	candidates  []MentionCandidate
	picked      []Mention
	staged      []string

	target       string
	scrollTarget bool
	followNewest bool
	stay         bool // SetFollowNewest(false)
	// followHost is followNewest for a Visible timeline: reveal the composer
	// in the host's scroll. delivered records that the source has delivered
	// once since SetSource, so opening a thread never jumps the page.
	followHost    bool
	delivered     bool
	expandedKids  map[string]bool
	openResolved  map[string]bool
	openProposals map[string]bool
	inline        discussionInline
	rowsStale     bool // the rows are not those of comments
	rowsByID      map[string]*Container

	bar       *Container
	filterBtn *ButtonGroup
	count     *Label
	timeline  *Container
	empty     *Label
	loadBox   *Container
	notice    *Notice
	composer  *Container
	modeNote  *Label
	audience  *ComboBox
	to, cc    *ChipInput
	text      *TextInput
	stagedLbl *Label
	attach    *Button
	submit    *Button
	modeGroup *ButtonGroup
	mentions  *Menu
	// mentionRound tells the answers still wanted from those asked for before
	// the popup was dropped (see dropMentions).
	mentionRound int

	submitted         core.Publisher[DiscussionSubmission]
	replyRequested    core.Publisher[string]
	editRequested     core.Publisher[DiscussionEdit]
	deleteRequested   core.Publisher[string]
	resolveRequested  core.Publisher[DiscussionResolve]
	retryRequested    core.Publisher[string]
	jumpRequested     core.Publisher[string]
	attachmentOpened  core.Publisher[DiscussionAttachment]
	originalRequested core.Publisher[string]
	attachRequested   core.Publisher[struct{}]
}

// discussionInline is the one open inline composer (reply or edit). box is the
// widget, which moves to the new row when the rows are rebuilt, so what is typed
// in it, its caret and the focus stay.
type discussionInline struct {
	commentID string
	edit      bool
	text      *TextInput
	box       core.Widget
}

// NewDiscussion builds an empty discussion with one "Comment" mode. Show /
// hide rules: the thread bar needs two comments (or an applied filter), the
// mode toggle needs two modes, the audience picker needs audiences and a
// WithAudience mode, the recipients need a WithRecipients mode, and attach
// is offered only to a host that has either (a ticket host).
func NewDiscussion(id string) *Discussion {
	d := &Discussion{
		BaseWidget:    core.NewBaseWidget(id),
		OverflowY:     OverflowAuto,
		EmptyIcon:     treeEmptyIconDefault,
		expandedKids:  map[string]bool{},
		openResolved:  map[string]bool{},
		openProposals: map[string]bool{},
		rowsByID:      map[string]*Container{},
		modes:         []DiscussionMode{{Key: "comment", Label: "Comment", Placeholder: "Write a comment…", SubmitLabel: "Comment"}},
	}
	d.SetSelf(d)
	d.Build()
	d.wire()
	d.rebuildModes()
	d.refresh()
	return d
}

func (d *Discussion) part(name string) string { return d.ID() + "." + name }

func (d *Discussion) rowPart(commentID, name string) string {
	return d.ID() + "." + commentID + "." + name
}

// wire resolves the widgets Build declares and attaches behaviour.
func (d *Discussion) wire() {
	find := func(name string) core.Widget { return core.FindByID(d, d.part(name)) }
	d.bar = find("thread-bar").(*Container)
	d.filterBtn = find("thread-filter").(*ButtonGroup)
	d.count = find("thread-count").(*Label)
	d.timeline = find("timeline").(*Container)
	d.empty = find("empty").(*Label)
	d.loadBox = find("loading").(*Container)
	d.notice = find("error").(*Notice)
	d.composer = find("comment-composer").(*Container)
	d.modeNote = find("composer-mode-note").(*Label)
	d.audience = find("composer-audience").(*ComboBox)
	d.to = find("composer-recipients").(*ChipInput)
	d.cc = find("composer-recipients-cc").(*ChipInput)
	d.text = find("composer-text").(*TextInput)
	d.stagedLbl = find("composer-staged").(*Label)
	d.attach = find("composer-attach").(*Button)
	d.submit = find("composer-submit").(*Button)

	d.filterBtn.SubscribeChanged(func(i int) {
		key := ""
		if i >= 0 && i < len(d.filters) {
			key = d.filters[i].Value
		}
		d.applyFilter(key)
	})
	d.text.SubscribeChanged(func(string) {
		d.refreshSubmit()
		d.checkMention()
	})
	d.text.SubscribeBlurred(func() {
		// A press on a row of the popup takes the focus too, and keeps it open.
		if d.mentions == nil || !d.mentions.IsOpen() {
			d.dropMentions()
		}
	})
	d.AddUnmountCancel(d.dropMentions)
	d.to.SubscribeChanged(func([]string) { d.refreshSubmit() })
	d.attach.SubscribeClicked(func() { d.attachRequested.Publish(struct{}{}) })
	d.submit.SubscribeClicked(func() { d.submitComposer() })
	prevKey := d.text.OnKeyDown
	d.text.OnKeyDown = func(ev *core.KeyEvent) {
		if d.handleMentionKey(ev) {
			return
		}
		if prevKey != nil {
			prevKey(ev)
		}
	}
}

// SetSource binds the comments. nil unbinds and clears. The full set is
// fetched (page by page) and rebuilt on every change the source publishes.
func (d *Discussion) SetSource(src DiscussionSource) {
	if d.unsub != nil {
		d.unsub()
		d.unsub = nil
	}
	d.source = src
	d.comments = nil
	d.rowsStale = true
	d.delivered = false
	d.errMsg = ""
	if src == nil {
		d.loading = false
		d.refetch = false
		d.fetch = data.FetchState{}
		d.rebuildRows()
		d.refresh()
		return
	}
	d.unsub = src.Changes().Subscribe(func(data.Change[Comment]) { d.reload() })
	d.reload()
}

// DataState reports the bound source's load state.
func (d *Discussion) DataState() (data.State, error) { return d.fetch.Get() }

// Poll drains a background source on the UI goroutine.
func (d *Discussion) Update() {
	d.BaseWidget.Update()
	if p, ok := d.source.(data.Poller); ok {
		p.Poll()
	}
}

// reload fetches every page, then rebuilds. A source that answers later
// leaves the loading state showing until it does, and the comments from
// the previous fetch stay painted meanwhile: a refetch never clears
// held rows before its answer arrives.
func (d *Discussion) reload() {
	d.loading = true
	d.refetch = len(d.comments) > 0
	d.fetch.Begin()
	d.refresh()
	var all []Comment
	var fetch func(offset int)
	fetch = func(offset int) {
		d.source.Page("", offset, discussionLoadPageLimit, func(p data.Page[Comment], err error) {
			if err != nil {
				d.loading = false
				d.refetch = false
				d.fetch.Fail(err)
				d.errMsg = err.Error()
				d.rebuildRows()
				d.rowsStale = true
				d.refresh()
				return
			}
			all = append(all, p.Items...)
			if len(p.Items) > 0 && (p.Total < 0 || len(all) < p.Total) {
				fetch(len(all))
				return
			}
			d.loading = false
			d.refetch = false
			d.fetch.Succeed()
			d.errMsg = ""
			d.setComments(all)
		})
	}
	fetch(0)
}

// setComments records both "at the end" readings before the rows change —
// the timeline's own end, and (after the first delivery) the composer in a
// host's view — and the next Layout follows the one OverflowY selects.
func (d *Discussion) setComments(cs []Comment) {
	atEnd := d.atEnd()
	inView := d.delivered && d.composerInHostView()
	again := d.delivered
	d.delivered = true
	grew := len(cs) > len(d.comments)
	same := again && slices.EqualFunc(cs, d.comments, sameComment)
	d.comments = cs
	if !same || d.rowsStale {
		// Rows that show the same stay as they are: a host that republishes on
		// every keystroke elsewhere must not cost the reader a click.
		d.rebuildRows()
	}
	d.refresh()
	if grew && atEnd && !d.stay {
		d.followNewest = true
	}
	if grew && inView {
		d.followHost = true
	}
}

// SetFollowNewest says whether an absorbing timeline that is scrolled to its end
// moves on to a new post. It starts on, for a conversation; a list in the order of
// a document turns it off.
func (d *Discussion) SetFollowNewest(on bool) { d.stay = !on }

// atEnd reports whether the timeline is scrolled to its end (or fits).
func (d *Discussion) atEnd() bool {
	return d.timeline.scroll.OffsetY >= d.timeline.scroll.maxOffY()
}

// SetFilters supplies the thread bar's options (Value is the key handed to
// the source's SetFilter; the first is "all"). Hidden under two comments.
func (d *Discussion) SetFilters(opts []ComboOption) {
	d.filters = append([]ComboOption(nil), opts...)
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.Label
	}
	d.filterBtn.SetSource(data.NewStrings(labels...))
	d.filterBtn.SetActive(0)
	d.filter = ""
	d.refresh()
}

// HasFilters reports whether SetFilters gave the thread bar options.
func (d *Discussion) HasFilters() bool { return len(d.filters) > 0 }

func (d *Discussion) applyFilter(key string) {
	if len(d.filters) > 0 && key == d.filters[0].Value {
		key = ""
	}
	d.filter = key
	if f, ok := d.source.(DiscussionFilterer); ok {
		f.SetFilter(key)
	}
}

// SetModes supplies the composer's modes (empty keeps the current ones).
func (d *Discussion) SetModes(modes []DiscussionMode) {
	if len(modes) == 0 {
		return
	}
	d.modes = append([]DiscussionMode(nil), modes...)
	d.modeIdx = 0
	for i, m := range d.modes {
		if m.Unavailable == "" {
			d.modeIdx = i
			break
		}
	}
	d.rebuildModes()
	d.refresh()
}

// SetAudiences supplies the audience picker's options (Value = key).
func (d *Discussion) SetAudiences(opts []ComboOption) {
	d.audiences = append([]ComboOption(nil), opts...)
	d.audience.SetOptionPairs(opts)
	if len(opts) > 0 {
		d.audience.SetValue(opts[0].Value)
	}
	d.refresh()
}

// SetRecipientSuggestions seeds the To / Cc inputs. The inputs commit
// typed text; suggestions are kept for hosts that wire completion.
func (d *Discussion) SetRecipientSuggestions(s []string) { d.suggestions = append([]string(nil), s...) }

// RecipientSuggestions returns what SetRecipientSuggestions supplied.
func (d *Discussion) RecipientSuggestions() []string { return append([]string(nil), d.suggestions...) }

// SetMentionSupplier installs the "@" completion source: fn(query, deliver)
// calls deliver on the UI goroutine with the candidates, at once or later; an
// answer that comes when query is no longer what is typed after the "@" is
// dropped. Until the answer comes the popup shows the rows of the one before.
// An answer also opens nothing once the popup was closed with Escape, the
// writer left the composer, or another supplier took over.
// nil disables it.
// A pick inserts plain "@Name" in the composer and Submitted.Mentions
// carries the resolved id.
func (d *Discussion) SetMentionSupplier(fn func(query string, deliver func([]MentionCandidate))) {
	d.supplier = fn
	d.dropMentions()
}

// SetTarget highlights a comment and scrolls it into view on the next
// layout (the deep-link state). "" clears it.
func (d *Discussion) SetTarget(commentID string) {
	d.target = commentID
	d.scrollTarget = commentID != ""
	d.rebuildRows()
}

// StageAttachment lists a file name with the next submission (the host
// answers AttachRequested with it).
func (d *Discussion) StageAttachment(name string) {
	d.staged = append(d.staged, name)
	d.refresh()
}

func (d *Discussion) SubscribeSubmitted(fn func(DiscussionSubmission)) func() {
	return d.submitted.Subscribe(fn)
}
func (d *Discussion) SubscribeReplyRequested(fn func(string)) func() {
	return d.replyRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeEditRequested(fn func(DiscussionEdit)) func() {
	return d.editRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeDeleteRequested(fn func(string)) func() {
	return d.deleteRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeResolveRequested(fn func(DiscussionResolve)) func() {
	return d.resolveRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeRetryRequested(fn func(string)) func() {
	return d.retryRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeJumpRequested(fn func(string)) func() {
	return d.jumpRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeAttachmentOpened(fn func(DiscussionAttachment)) func() {
	return d.attachmentOpened.Subscribe(fn)
}
func (d *Discussion) SubscribeOriginalRequested(fn func(string)) func() {
	return d.originalRequested.Subscribe(fn)
}
func (d *Discussion) SubscribeAttachRequested(fn func()) func() {
	return d.attachRequested.Subscribe(func(struct{}) { fn() })
}

// GiveBack puts the text of a submission the host could not take back where it
// was typed: in the reply box under its parent, or in the composer. Text typed
// there since stays, after it. A host calls it from its Submitted subscriber or
// later.
func (d *Discussion) GiveBack(sub DiscussionSubmission) {
	if _, ok := d.findComment(sub.ParentID); ok {
		if d.inline.commentID != sub.ParentID || d.inline.edit {
			d.rescueInline()
			d.openInline(sub.ParentID, false)
		}
		d.inline.text.SetText(joinText(sub.Text, d.inline.text.Text()))
		return
	}
	d.text.SetText(joinText(sub.Text, d.text.Text()))
	d.refreshSubmit()
	d.Repaint()
}

// Unsent reports whether text stands in the composer or in the reply box that
// nobody has submitted.
func (d *Discussion) Unsent() bool {
	return strings.TrimSpace(d.text.Text()) != "" || d.inline.text != nil && !d.inline.edit && strings.TrimSpace(d.inline.text.Text()) != ""
}

func joinText(a, b string) string {
	switch {
	case strings.TrimSpace(a) == "":
		return b
	case strings.TrimSpace(b) == "":
		return a
	}
	return a + "\n" + b
}

// rescueInline closes the reply box and keeps what was typed in it, in the
// composer.
func (d *Discussion) rescueInline() {
	in := d.inline
	d.inline = discussionInline{}
	if in.text == nil || in.edit || strings.TrimSpace(in.text.Text()) == "" {
		return
	}
	d.text.SetText(joinText(d.text.Text(), in.text.Text()))
	d.refreshSubmit()
}

// AcceptsChildren reports false: the discussion owns its parts.
func (d *Discussion) AcceptsChildren() bool { return false }

// refresh syncs every state-dependent part: bar, empty / loading / error,
// the composer's mode-dependent fields and the submit label.
func (d *Discussion) refresh() {
	d.bar.SetVisible(len(d.filters) > 0 && (d.filter != "" || len(d.comments) >= 2))
	d.count.SetText(d.countText())
	d.loadBox.SetVisible(d.loading && !d.refetch)
	d.syncEmptyState()
	d.notice.SetVisible(d.errMsg != "")
	d.notice.SetBody(d.errMsg)

	m := d.modes[d.modeIdx]
	d.audience.SetVisible(m.WithAudience && len(d.audiences) > 0)
	d.to.SetVisible(m.WithRecipients)
	d.cc.SetVisible(m.WithRecipients)
	hostHasAttach := false
	for _, x := range d.modes {
		hostHasAttach = hostHasAttach || x.WithAudience || x.WithRecipients
	}
	d.attach.SetVisible(hostHasAttach)
	d.text.SetPlaceholder(m.Placeholder)
	d.submit.Label.Text = m.SubmitLabel
	d.submit.Repaint()
	d.stagedLbl.SetVisible(len(d.staged) > 0)
	d.stagedLbl.SetText("Attached: " + strings.Join(d.staged, ", "))
	d.refreshComposerTint(m)
	d.refreshSubmit()
	d.Repaint()
}

// countText counts what is listed, suggested changes apart.
func (d *Discussion) countText() string {
	proposals := 0
	for _, c := range d.comments {
		if c.Proposal != nil {
			proposals++
		}
	}
	posts := len(d.comments) - proposals
	suggested := fmt.Sprintf("%d suggestions", proposals)
	if proposals == 1 {
		suggested = "1 suggestion"
	}
	switch {
	case proposals == 0:
		return fmt.Sprintf("%d comments", posts)
	case posts == 0:
		return suggested
	case posts == 1:
		return "1 comment, " + suggested
	}
	return fmt.Sprintf("%d comments, %s", posts, suggested)
}

func (d *Discussion) refreshComposerTint(m DiscussionMode) {
	if m.Tinted {
		tok := theme.Active().Tokens
		d.composer.Fill = theme.LiteralColor(render.MixRGB(tok.Surface, tok.Primary, render.SoftContainerOpacity))
	} else {
		d.composer.Fill = theme.ColorValue{}
	}
}

func (d *Discussion) refreshSubmit() {
	m := d.modes[d.modeIdx]
	ok := strings.TrimSpace(d.text.Text()) != ""
	if m.WithRecipients && len(d.to.Values()) == 0 {
		ok = false
	}
	d.submit.SetEnabled(ok)
}

// rebuildModes replaces the mode toggle. One mode renders none.
func (d *Discussion) rebuildModes() {
	if d.modeGroup != nil {
		d.composer.RemoveChild(d.modeGroup)
		d.modeGroup = nil
	}
	note := ""
	if len(d.modes) > 1 {
		g := NewSegmentedGroup(d.part("composer-mode"))
		for _, m := range d.modes {
			b := g.AddButton(d.part("composer-mode-"+m.Key), m.Label)
			if m.Unavailable != "" {
				b.SetEnabled(false)
				note = m.Label + " unavailable: " + m.Unavailable
			}
		}
		g.SetActive(d.modeIdx)
		g.SubscribeChanged(func(i int) {
			if i < 0 || i >= len(d.modes) || d.modes[i].Unavailable != "" {
				d.modeGroup.SetActive(d.modeIdx)
				return
			}
			d.modeIdx = i
			d.refresh()
		})
		d.modeGroup = g
		d.composer.InsertChild(g, 0)
	}
	d.modeNote.SetText(note)
	d.modeNote.SetVisible(note != "")
}

// submitComposer publishes the composer's submission and clears it.
func (d *Discussion) submitComposer() {
	text := strings.TrimSpace(d.text.Text())
	m := d.modes[d.modeIdx]
	if text == "" || (m.WithRecipients && len(d.to.Values()) == 0) {
		return
	}
	sub := DiscussionSubmission{
		ModeKey:     m.Key,
		Text:        text,
		Mentions:    d.liveMentions(text),
		Attachments: append([]string(nil), d.staged...),
	}
	if m.WithAudience {
		sub.AudienceKey = d.audience.Value()
	}
	if m.WithRecipients {
		sub.To, sub.Cc = d.to.Values(), d.cc.Values()
	}
	d.picked, d.staged = nil, nil
	d.text.SetText("")
	d.refresh()
	d.submitted.Publish(sub)
}

// liveMentions keeps the picks whose "@Name" is still in text.
func (d *Discussion) liveMentions(text string) []Mention {
	var out []Mention
	for _, m := range d.picked {
		if strings.Contains(text, "@"+m.Name) {
			out = append(out, m)
		}
	}
	return out
}

// mentionTrigger splits a trailing "@word" off text: only an "@" that starts
// the text or follows whitespace triggers.
func mentionTrigger(text string) (prefix, query string, ok bool) {
	i := strings.LastIndexByte(text, '@')
	if i < 0 {
		return "", "", false
	}
	if i > 0 {
		if r, _ := utf8.DecodeLastRuneInString(text[:i]); !unicode.IsSpace(r) {
			return "", "", false
		}
	}
	word := text[i+1:]
	for _, r := range word {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-' && r != '_' {
			return "", "", false
		}
	}
	return text[:i], word, true
}

func (d *Discussion) checkMention() {
	if d.supplier == nil {
		return
	}
	_, query, ok := mentionTrigger(d.text.Text())
	if !ok {
		d.hideMentions()
		return
	}
	round := d.mentionRound
	d.supplier(query, func(c []MentionCandidate) {
		if _, now, ok := mentionTrigger(d.text.Text()); !ok || now != query || round != d.mentionRound {
			return // an answer to letters that are no longer the ones typed, or not wanted any more
		}
		d.candidates = c
		d.showMentions(query)
	})
}

func (d *Discussion) showMentions(query string) {
	if len(d.candidates) == 0 {
		d.hideMentions()
		return
	}
	if d.mentions == nil {
		d.mentions = NewMenu(d.part("mentions"), nil)
		d.mentions.SetComplete(true)
	}
	items := make([]menus.MenuItem, 0, len(d.candidates))
	for _, c := range d.candidates {
		c := c
		label := c.Name
		if c.Detail != "" {
			label += " — " + c.Detail
		}
		items = append(items, menus.MenuItem{Label: label, OnClick: func() { d.pickMention(c) }})
	}
	d.mentions.SetItems(items)
	if !d.mentions.IsOpen() {
		d.mentions.ShowAnchored(d.text)
	}
}

// pickMention replaces the trailing "@query" with plain "@Name " and
// remembers the id for the submission.
func (d *Discussion) pickMention(c MentionCandidate) {
	prefix, _, ok := mentionTrigger(d.text.Text())
	d.hideMentions()
	if !ok {
		return
	}
	d.picked = append(d.picked, Mention{ID: c.ID, Name: c.Name})
	replaceTriggerWord(d.text, d.mentions, prefix, "@"+c.Name+" ")
}

// dropMentions closes the popup and drops the answers still to come; the next
// letter asks again.
func (d *Discussion) dropMentions() {
	d.mentionRound++
	d.hideMentions()
}

func (d *Discussion) hideMentions() {
	if d.mentions != nil && d.mentions.IsOpen() {
		d.mentions.Hide()
	}
}

func (d *Discussion) handleMentionKey(ev *core.KeyEvent) bool {
	if d.mentions == nil || !d.mentions.IsOpen() {
		return false
	}
	switch ev.Key {
	case core.KeyArrowUp:
		d.mentions.MoveHighlight(-1)
	case core.KeyArrowDown:
		d.mentions.MoveHighlight(1)
	case core.KeyEnter, core.KeyTab:
		d.mentions.PickHighlighted()
	case core.KeyEscape:
		d.dropMentions()
	default:
		return false
	}
	ev.Handled = true
	return true
}
