package inputs

import (
	"image/color"
	"sync"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/theme"
)

// ChatRole identifies who authored a chat message and selects the row
// treatment the transcript renders it with.
type ChatRole int

const (
	// ChatRoleUser renders right-aligned in a SurfaceHigh bubble — one step
	// above Surface so the outgoing message reads as a box on any host
	// background at or below Surface.
	ChatRoleUser ChatRole = iota
	// ChatRoleAssistant renders left-aligned in a SurfaceDim bubble —
	// the same shape and padding as the user's, one surface level apart so
	// the two speakers read as distinct without a hue change.
	ChatRoleAssistant
	// ChatRoleTool renders as a compact icon + label chip row.
	ChatRoleTool
	// ChatRoleSystem renders as a subdued centered notice line.
	ChatRoleSystem
	// ChatRoleThinking renders as a collapsible "Thinking" section holding
	// the model's reasoning. It arrives before the answer it produced and
	// is usually far longer, so it folds away rather than pushing the
	// answer off-screen.
	ChatRoleThinking
	// ChatRoleApproval renders a tool-call proposal awaiting a human
	// verdict: a summary line with Approve / Deny buttons while pending.
	// Approval is silent (the decided row collapses to nothing; the tool
	// row that follows is the record), denial is recorded on the row as a
	// "Denied:" line, and errors belong to the tool row. Rows are appended
	// by AwaitApproval (service goroutine) and decided on the UI goroutine
	// — see chat_approval.go.
	ChatRoleApproval
)

// ChatMessage is one transcript entry: who said it, its markdown source,
// and any files that rode along with it. ID is the stable identity of the
// entry across source updates — AppendMessage mints one, and a bound
// ChatSource supplies its own; consumers that track messages across
// source-driven inserts must retain IDs, not positional indices.
//
// Detail holds markdown shown when a tool row is expanded; empty means the
// row has nothing to expand and renders the compact chip only. Meta carries
// small host key/values — e.g. a tool row's `status`, an approval row's
// `decision` — that the row treatment reads at render time.
type ChatMessage struct {
	ID          string
	Role        ChatRole
	Text        string
	Detail      string
	Meta        map[string]string
	Attachments []ChatAttachment
}

// ChatSubmission is one composer submission: the trimmed text plus the
// attachments staged with it, plus the composer's option snapshot (the
// dropdown values at send time — model, thinking, backend — empty when the
// chat has no dropdowns). Both may be present; either may be empty,
// but never both — a submission with neither is not published.
type ChatSubmission struct {
	Text        string
	Attachments []ChatAttachment
	Context     ChatContext
}

// ChatMessageView renders one user/assistant message body. The default
// implementation is a plain wrapped label; importing editors
// upgrades every subsequently constructed Chat to the read-only markdown
// editor (RegisterChatMessageView).
//
// **invariant:** SetSource(s) fully replaces the rendered content with s —
// calling it repeatedly with growing prefixes of a streamed message is
// valid and accumulates no state beyond the latest source.
type ChatMessageView interface {
	core.Widget
	SetSource(markdown string)
}

// ChatLinkView is optionally implemented by a ChatMessageView whose body can
// follow inline links (the read-only markdown editor). A view that does not
// implement it (the plain-text fallback) is left alone: links in its body do
// nothing beyond what the view itself does.
//
// A card that creates such a view subscribes to it once and forwards each
// followed target to the owning Chat's SubscribeLinkActivated subscribers,
// tagged with that card's message ID. In-document anchors never reach that
// signal — the view resolves them itself.
//
// **invariant:** a view that implements it publishes each followed target once
// per subscriber and never publishes in-document anchors.
type ChatLinkView interface {
	SubscribeLinkActivated(fn func(core.LinkTarget)) func()
}

// chatMessageViewFactory builds the per-message body widget. nil until a
// richer renderer registers itself (editors does in its init).
var chatMessageViewFactory func(id, markdown string) ChatMessageView

// RegisterChatMessageView installs the factory Chat uses for user and
// assistant message bodies. editors registers its read-only
// markdown editor here from an init func, so any program that imports
// editors gets markdown chat transcripts without inputs importing editors
// (which would cycle — editors already imports inputs). Rows constructed
// before registration keep the fallback plain-text view.
func RegisterChatMessageView(f func(id, markdown string) ChatMessageView) {
	chatMessageViewFactory = f
}
func newChatMessageView(id, markdown string) ChatMessageView {
	if chatMessageViewFactory != nil {
		return chatMessageViewFactory(id, markdown)
	}
	return newPlainMessageView(id, markdown)
}

// plainMessageView is the fallback ChatMessageView: a word-wrapped label
// showing the raw markdown source.
type plainMessageView struct {
	*Label
}

func newPlainMessageView(id, markdown string) *plainMessageView {
	l := NewLabel(id, markdown)
	l.Wrap = true
	// A transcript is read-only text the user reads and quotes from, so every
	// message body selects and copies (the markdown ChatMessageView already
	// does; the fallback must not silently lose it).
	l.SetSelectable(true)
	return &plainMessageView{Label: l}
}
func (v *plainMessageView) SetSource(markdown string) { v.SetText(markdown) }

// chatLinkEvent is the internal payload carried by Chat's linkActivated
// publisher: a followed link's target tagged with the message ID of the row
// whose body carried it.
type chatLinkEvent struct {
	messageID string
	target    core.LinkTarget
}

// Chat is a chat transcript with a message composer: a scrollable message
// list (user bubbles right, assistant bubbles left, reasoning in a
// collapsible "Thinking" section, tool rows as compact chips, system rows
// as subdued centered notices) above the composer: one outlined box holding
// the staged-attachment chips (a wrapping row), a multiline input with no
// border of its own, and a bar of the + menu button, the dropdowns, Compact
// and one trailing slot for Send, Stop or the busy spinner. The box's border
// takes the Primary token while the input has focus. An optional drawer (the
// composer accessory) docks flush on the box's top edge.
//
// A submission reaches a backend one of two ways, in precedence order:
// an explicitly bound ChatService (SetService — a local function, an agent
// loop), or — with none — a plain Send publication the consumer subscribes
// to, performing its I/O and streaming responses back via AppendMessage /
// SetMessageText or a bound ChatSource. With no service the chat is in the
// unbound mode the widget started life in: it holds state and renders only.
//
// Variants: Bubbles (the default — the two speakers' bubbles separate by
// elevation) and Flat (both bubbles on the plain Surface, so speakers read
// by alignment alone), picked with SetVariant. The per-role row treatments
// derive from theme tokens and the variant, overlaid by the FillIncoming /
// FillOutgoing style slots.
//
// The transcript is a scrolling Container declared in chat.glimmer.go with
// follow-end on: it stays on the newest message while the user is already at
// the bottom; scrolling up (wheel or thumb) releases it so streaming updates
// never yank the scroll position, and scrolling back to the bottom re-engages.
//
// **invariant:** in static mode the message indices returned by
// AppendMessage are stable until Clear — SetMessageText never reorders,
// inserts, or removes entries, so index i always addresses the i-th
// appended message.
// **invariant:** in Source mode the stable identity is ChatMessage.ID —
// source-driven inserts may shift positional indices, so consumers that
// track messages across source updates retain IDs, not indices.
// **invariant:** ChangeRemove broadcasts from a bound source are ignored —
// Clear (or a source-driven ChangeReload) is the removal path.
// **invariant:** len(Messages()) equals the number of transcript rows,
// and row i renders messages[i] with its Role's treatment.
// **invariant:** the composer's trailing slot shows exactly one of Send,
// Stop and the busy spinner, all the same size: Send while idle; while busy
// (SetBusy(true)) Stop when a Stop subscriber or an in-flight service turn
// can stop the turn, the spinner when nothing can. The other two are hidden
// — never disabled — and Enter-to-send is ignored while busy (no dead
// controls).
// **invariant:** each composer icon button (+, Compact, Stop, Send) carries
// a non-empty Tooltip naming its verb.
// **invariant:** with an empty composer menu the send button acts
// send-only and opens no popup; with menu items it fires send and opens
// the menu (Button.TriggerClick semantics).
// **invariant:** key publishers observe composer key events without
// altering submit handling — Enter / Shift+Enter behavior is unchanged.
// **invariant:** Up/Down on an empty composer (or while navigating) recalls
// sent messages newest-first instead of moving the caret; any manual edit
// or send exits navigation, and Shift+Up/Down always moves the caret.
// **invariant:** Chat is always compact: row, composer and transcript gaps
// are one Space unit and bubble padding is one Space unit, whatever the
// theme's density. The bubble owns the reduction: the registered message
// editor keeps its own Space(1) padding (a zero box would bring back the Page
// variant's reading margin), so text sits two Space units from the bubble
// edge. The composer is compact too: Space(2) box padding, a Bare
// TextInputSizeSmall input (20 tall on one empty line, no floating-label
// reserve), one Space(1) gap, and a 28-tall bar whose plus, compact, stop
// and send icon buttons are 28 square (20 glyph + Space(1) padding) and whose
// dropdowns are no taller, so the idle composer is 68 tall with or without
// dropdowns and the same idle and busy.
// **invariant:** width is asymmetric: user bubbles are capped at
// Tokens.ChatBubbleMaxWidthPct and right-aligned; assistant answers and
// thinking sections take the full row width.
// **invariant:** a submission takes exactly one backend path:
// explicit service when bound, else Send publication — never two, so
// a serviced chat never double-delivers to Send subscribers.
// **invariant:** service chunks land on the transcript only through the
// Update-drained queue; service goroutines never touch widgets directly.
// **invariant:** a failed service turn records exactly one system line and
// clears busy; Clear cancels any in-flight turn and clears busy with it.
// **invariant:** every transcript row that renders text renders it
// selectable — message bodies and system notices alike — so any line the
// transcript shows can be selected and copied.
type Chat struct {
	*core.BaseWidget

	transcript *Container
	cards      []chatCard // the transcript's children, one per message, in message order
	// accessorySlot is the drawer's wrapper (shown, hidden and height-pinned
	// by the Chat); accessoryPanel, inside it, is the host widget's parent.
	accessorySlot  *Container
	accessoryPanel *Container
	// dock holds the drawer and the composer with no gap between them.
	dock *Container

	// The composer's parts, resolved by wireComposer from the tree that
	// chat.glimmer.go declares.
	composerBox *Container
	plusBtn     *Button
	input       *TextInput
	sendBtn     *Button
	spinner     *ProgressBar
	stopBtn     *Button
	compactBtn  *Button
	strip       *chatAttachmentStrip
	optBar      *Container
	// composerBarAccessorySlot is the bar's host slot, resolved by
	// wireComposer (chat_composer.go) from chat.glimmer.go's declaration.
	composerBarAccessorySlot *Container
	// optCombos maps dropdown ID to its live combo; empty means the
	// option bar is hidden.
	optCombos map[string]*ComboBox
	// Model picker state (chat_models.go): modelCombo is the first control in
	// optBar (id "<id>.composer.opt.model"), effortLabel the muted label after
	// it. models / modelChoice / modelChanged hold the picker's data.
	modelCombo   *ComboBox
	effortLabel  *Label
	models       []ChatModel
	modelChoice  ChatModelChoice
	modelChanged core.Publisher[ChatModelChoice]
	// inputRows is the painted row count the composer last laid out at.
	// syncComposerHeight compares against it so only a row-count change
	// re-runs the chat split — and clearing the input after a send
	// shrinks the composer back instead of sticking tall.
	inputRows int

	messages []ChatMessage
	rowSeq   int // monotonically increasing row-id counter, survives Clear
	busy     bool

	// variant selects the bubble treatment (SetVariant / Variant).
	variant ChatVariant

	// FillIncoming overlays the assistant (left) bubble fill; FillOutgoing
	// overlays the user (right) bubble fill. Zero follows the variant's
	// derived token default (see chatBubbleFill).
	FillIncoming theme.ColorValue
	FillOutgoing theme.ColorValue

	// service, when non-nil, fulfills turns directly (SetService).
	service ChatService
	// turn is the in-flight service turn, or nil. Cleared on completion
	// and on Clear (which cancels its context).
	turn *serviceTurn

	// serviceQ holds background service callbacks for the UI goroutine;
	// Update drains it. Guarded because Respond sinks off-thread.
	serviceMu sync.Mutex
	serviceQ  []func()

	// source, when non-nil, feeds the transcript: SetSource pages it in and
	// subscribes to its Changes. nil is static/imperative mode.
	source      ChatSource
	sourceUnsub func()
	fetch       data.FetchState
	dataTick    int
	dataErr     *DataError

	// pending holds attachments staged on the composer but not yet sent;
	// attachSeq names them and keeps climbing so two pastes in one session
	// never collide on a filename.
	pending   []ChatAttachment
	attachSeq int

	// sent is the trimmed text of past text sends, oldest first, capped —
	// the Up/Down recall stack. sentIdx names the entry under navigation,
	// or -1 when idle.
	sent    []string
	sentIdx int

	// lastSub is the most recent submission, whatever backend carried it —
	// the RetryLast source. Cleared with the transcript (a fresh session
	// has nothing to retry); retained across turns, failures, and stops.
	lastSub *ChatSubmission

	// approvals tracks tool-call proposals awaiting a verdict, by
	// proposal ID. AwaitApproval registers (service goroutine), button
	// clicks and Clear resolve (UI goroutine) — see chat_approval.go.
	approvalMu sync.Mutex
	approvals  map[string]*approvalReq

	send    core.Publisher[ChatSubmission]
	keyDown core.Publisher[*core.KeyEvent]
	// linkActivated publishes a followed link's target tagged with the message
	// ID of the row whose body carried it. Anchors never reach it — the view
	// resolves those itself. Hosts resolve external targets via browser.OpenURL
	// and everything else via their own navigation.
	linkActivated core.Publisher[chatLinkEvent]
	// approvalDecided publishes clicks on source-fed approval rows: the
	// row is not decided locally — the host's source update flips it, so
	// the transcript stays the single record. AwaitApproval rows never
	// publish here; they resolve through the approvals map instead.
	approvalDecided core.Publisher[approvalDecision]
	// stop publishes Stop button presses for source-driven hosts (which
	// have no service turn to cancel). stopSubs counts live subscribers
	// so the composer shows the Stop button only when a handler exists
	// (or a service turn is in flight) — never a dead control.
	stop     core.Publisher[struct{}]
	stopSubs int
	// completer is the slash-command autocomplete on the composer input;
	// completeMenu is its anchored popup.
	completer    *Completer
	completeMenu *Menu // the completer's popup, kept for tests and shots
	// completers are the host's other trigger popups on the composer input
	// (AddCompleter), in the order added.
	completers []*Completer
	// actionsReg, when non-nil, supplies local slash actions (SetActions).
	// Popup rows and send handling resolve from the chat widget itself, so
	// a chat inside a sealed scope sees only that scope's actions.
	actionsReg *action.Registry
	// actionsUnsub releases the registry change subscription; nil when
	// detached.
	actionsUnsub func()
	// consumerItems are the hand-supplied slash rows (SetCompletionItems);
	// consumerSupplier is the one-shot loader for them
	// (SetCompletionSupplier) and consumerFetched is its per-trigger latch.
	consumerItems    []CompletionItem
	consumerSupplier func()
	consumerFetched  bool
	// compact publishes Compact button presses the same way: compactSubs
	// counts live subscribers so the button shows only when a handler
	// exists — and never while busy, since a turn owns the transcript.
	compact     core.Publisher[struct{}]
	compactSubs int

	// composerAccessory is the host widget docked between the transcript
	// and the composer, composerBarAccessory the host widget mounted in the
	// composer bar's slot; rowAccessories supplies host widgets beneath
	// rows. All are placed, never owned (chat_accessory.go).
	composerAccessory    core.Widget
	composerBarAccessory core.Widget
	rowAccessories       ChatRowAccessories
}

// NewChat constructs an empty chat widget from Build() (the
// chat.glimmer.go declaration) and wires its behaviour. The intrinsic
// minimum keeps a couple of transcript rows plus the composer legible when
// a parent layout shrinks; the widget stretches to fill leftover space by
// default.
// ChatVariant selects the transcript's bubble treatment.
type ChatVariant int

const (
	// ChatBubbles separates the speakers by elevation: assistant bubbles
	// on SurfaceHighest, user bubbles on SurfaceHigh.
	ChatBubbles ChatVariant = iota
	// ChatFlat puts both bubbles on the plain Surface, terminal-style, so
	// the speakers read by alignment alone.
	ChatFlat
)

// chatBubbleFill is the derived bubble fill for a side under a variant —
// what an unset FillIncoming / FillOutgoing slot follows.
func chatBubbleFill(t theme.Tokens, v ChatVariant, incoming bool) color.RGBA {
	switch {
	case v == ChatFlat:
		return t.Surface
	case incoming:
		return t.SurfaceHighest
	default:
		return t.SurfaceHigh
	}
}

// Variant reports the bubble treatment.
func (c *Chat) Variant() ChatVariant { return c.variant }

// SetVariant switches the bubble treatment. Every message card re-resolves
// its bubble's fill, so the switch shows without rebuilding the transcript.
func (c *Chat) SetVariant(v ChatVariant) {
	c.variant = v
	for _, row := range c.cards {
		if card, ok := row.(*chatMessageCard); ok {
			card.refreshFill()
		}
	}
	c.Repaint()
}
func NewChat(id string) *Chat {
	c := &Chat{BaseWidget: core.NewBaseWidget(id)}
	c.SetSelf(c)
	c.Build()
	c.wire()
	rowH := theme.Active().Tokens.Space(theme.RowUnitDefault)
	c.SetMinSize(4*rowH, 4*rowH)
	c.sentIdx = -1
	return c
}

// wire resolves the declared transcript, accessory slot and composer into
// the struct's fields, and attaches the behaviour: publishing
// composer key events to the Chat-level subscribers before the input's own
// handling runs, so observers see every keystroke without disturbing
// submit behavior. It runs once from NewChat.
func (c *Chat) wire() {
	c.transcript = core.FindByID(c, c.ID()+".transcript").(*Container)
	c.transcript.SetFollowEnd(true)
	c.dock = core.FindByID(c, c.ID()+".dock").(*Container)
	c.accessorySlot = core.FindByID(c, c.ID()+".accessory-slot").(*Container)
	c.accessoryPanel = core.FindByID(c, c.ID()+".accessory-slot.panel").(*Container)
	c.wireComposer()
	c.completer = NewCompleter(c.input, '/')
	c.completeMenu = c.completer.menu
	c.input.SubscribeChanged(func(string) { c.maybeFetchConsumer() })
	// The shared event pointer carries Handled back in both directions.
	origDown := c.input.OnKeyDown
	c.input.OnKeyDown = func(ev *core.KeyEvent) {
		c.keyDown.Publish(ev)
		if c.completer.HandleKey(ev) {
			return
		}
		for _, added := range c.completers {
			if added.HandleKey(ev) {
				return
			}
		}
		if c.recallHistory(ev) {
			return
		}
		if origDown != nil {
			origDown(ev)
		}
	}
	origUp := c.input.OnKeyUp
	c.input.OnKeyUp = func(ev *core.KeyEvent) {
		if origUp != nil {
			origUp(ev)
		}
	}
}

// Preview seeds an empty chat with a short sample exchange so the host canvas
// and headless previews show a transcript above the composer instead of a
// blank box. It satisfies core.Previewable: idempotent (a no-op once the chat
// holds messages or is bound to a source) and only ever called by preview
// harnesses, never the live app.
func (c *Chat) Preview() {
	if len(c.messages) > 0 || c.source != nil {
		return
	}
	c.SetPlaceholder("Ask about the project…")
	c.AppendMessage(ChatRoleUser, "How do I add a new widget to the catalog?")
	c.AppendMessage(ChatRoleAssistant, "Register it in the catalog and give it a sourcetrip constructor, then regenerate the widget schema. Want the exact steps?")
	c.AppendMessage(ChatRoleUser, "Yes, please walk me through it.")
}

// SubscribeLinkActivated registers fn to be called with the message ID of the
// row whose body carried a followed link and the classified target, whenever
// a link is followed in any message body. The view resolves in-document
// anchors itself, so anchors never reach subscribers. Chat opens nothing
// itself, so with no subscriber the Chat does nothing with a followed link; the host
// resolves the target (external targets via browser.OpenURL, everything else
// via its own navigation). Returns an unsubscribe handle.
func (c *Chat) SubscribeLinkActivated(fn func(messageID string, target core.LinkTarget)) func() {
	return c.linkActivated.Subscribe(func(e chatLinkEvent) {
		fn(e.messageID, e.target)
	})
}
