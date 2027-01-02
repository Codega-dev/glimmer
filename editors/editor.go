package editors

import (
	"context"
	"sync"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Editor is the generic text-editor widget. The document model, selection,
// history, layout, and rendering are flavor-agnostic; everything that varies
// between editor types (parsing, serialization, key bindings, syntax,
// validation) is delegated to the attached Flavor.
//
// Mutations route through OpLog so the Editor is collab-ready: a networked
// OpLog drops in without touching the widget code.
//
// **invariant:** IsDirty is a comparison against the last saved baseline, not
// a latch: MarkSaved and MarkSavedAs are the only operations that MOVE the baseline, but any
// edit sequence that returns the text to it — an undo, or retyping what was
// deleted — reports clean again. This is what lets hosts treat IsDirty as the
// single source of truth and avoid maintaining a parallel "baseline" map
// alongside the editor.
// **invariant:** Variant selects the chrome and Editable selects the editing
// affordances; neither reads the other. A read-only Field keeps its box, and
// an editable Page stays chrome-free.
// **invariant:** the natural height Measure reports lies within the resolved
// row bounds (MinRows/MaxRows, defaulted from Variant). A capped variant
// therefore stops growing with its document and scrolls internally instead,
// which is what scroll.go assumes when it computes a thumb from
// contentHeight vs viewportHeight.
type Editor struct {
	*core.BaseWidget

	// Fill / TextColor / BorderColor / BorderWidth overlay the variant- and
	// state-derived chrome around the document; a zero value follows the theme.
	Fill        theme.ColorValue
	TextColor   theme.ColorValue
	BorderColor theme.ColorValue
	BorderWidth theme.DimValue

	chromeStyle *render.Style
	chromeKey   editorChromeKey
	Flavor      Flavor
	Doc         Node
	Selection   Range
	editable    bool

	// Suggesting routes content mutations through suggestion marks instead
	// of applying them directly: typed text stamps suggest=ins, deletions
	// stamp suggest=del, leaving accept/reject to AcceptSuggestions and
	// friends. Structural ops (split/join) stay direct. Defaults off.
	//
	// SetSuggesting switches it and tells whoever shows the mode.
	Suggesting bool

	// ReviewApart says that the host stores comments and pending suggestions by
	// themselves, and not only when the text is saved. IsDirty is then about the
	// text alone, and the host tracks the rest (DiffReview).
	ReviewApart bool

	// Variant selects the chrome: a form-control box (EditorField, the zero
	// value) or a chrome-free document surface (EditorPage). Independent of
	// Editable — see SetVariant.
	variant theme.EditorVariant

	// MinRows and MaxRows bound the height the editor takes from its content:
	// it reserves MinRows body-text rows when the document is shorter, grows
	// with the document up to MaxRows, and scrolls internally past that.
	//
	// Zero means "this Variant's default" (see variantRowBounds) — NOT
	// TextInput's zero semantics of 1 / unbounded, because a Field and a Page
	// want opposite policies and the widget can't pick one for both. Set
	// either field to override the variant.
	//
	// A MaxRows YOU set is a hard cap: Measure publishes it as Hints.Max.H so
	// a stretching parent can't grow the editor past it. That is not belt and
	// braces — NewEditor gives every editor StretchV=1 (a full-pane file editor
	// needs it), so a cap that bound the natural height alone would be silently
	// defeated by the widget's own default the moment it sat in a column with
	// room to spare. A variant DEFAULT cap (a zero MaxRows) keeps binding the
	// natural height only, so those editors still fill their pane. SetFixedSize
	// still wins over both.
	MinRows int
	MaxRows int

	// Author is the local user's identity. Used to tag every Op for
	// per-author undo. Defaults to a random per-process ID; apps may
	// override (e.g. with a username) before mounting the editor.
	Author string

	// OpLog is the mutation pipeline. Defaults to a LocalOpLog;
	// NewSharedEditor shares one across editors, and a networked impl
	// drops in for multi-peer sessions.
	OpLog OpLog

	// remoteMu guards remoteInbox: work posted from any goroutine
	// (collab transport) for the UI thread to run during Update.
	remoteMu    sync.Mutex
	remoteInbox []func()

	// History tracks per-author inverse-op stacks for undo / redo.
	History *EditorHistory

	// undoGroupDepth > 0 means applyOp is inside a begin/endUndoGroup
	// transaction: instead of pushing each op's inverse as its own undo
	// entry, inverses accumulate in pendingUndoGroup and are committed as
	// ONE entry at endUndoGroup. Lets a compound gesture (paste, multi-op
	// edit) undo in a single Ctrl+Z. The depth counter makes nesting safe
	// — only the outermost endUndoGroup commits.
	undoGroupDepth   int
	pendingUndoGroup []Op
	// changedInGroup is set by a change inside the transaction, which shows and
	// is published when endUndoGroup ends it.
	changedInGroup bool

	// mdShortcutArm is set by a markdown Space shortcut that just converted
	// the caret's block (heading, list item, quote, task item). While it
	// still matches the document and caret, Backspace reverts the shortcut
	// with one undo instead of deleting. See markdown_shortcuts.go.
	mdShortcutArm *mdShortcutArm

	// Caret blink. Counter increments per Update; visible toggles every
	// 30 frames (≈ 0.5 s at 60 fps).
	caretVisible bool
	blinkCounter int

	// heldMods is the most recent modifier snapshot the editor observed on a
	// key event. It's the headless replacement for polling the backend's live
	// key state: updateLinkCursor (a mouse-move handler, where the move event
	// carries no modifiers) and the find bar's Shift+Enter submit both need to
	// know whether Ctrl/Shift is held right now. Kept current by OnKeyDown /
	// OnKeyUp, which fire for bubbled modifier-key presses even while a child
	// (a find-bar TextInput) holds focus.
	heldMods core.Modifiers

	// Layout origin cache, keyed by NodeID. Populated during Measure;
	// invalidated on every mutation.
	layoutCache map[string]nodeLayout

	// ownedMinH / ownedMaxH are the Hints.Min.H / Hints.Max.H values Measure
	// last published from the row policy, and rowHintsPublished whether it ever
	// has. They exist so heightPinnedByCaller can tell the editor's own derived
	// bounds apart from ones a caller set with SetFixedSize / SetMinSize /
	// SetMaxSize — both live in the same two fields.
	ownedMinH, ownedMaxH int
	rowHintsPublished    bool

	// Diagnostics & validation pipeline. Validators run in a
	// worker goroutine after a debounce window so live underlines don't
	// thrash on every keystroke. Stale results are discarded via the
	// gen-counter check in Update().
	Diagnostics      []Diagnostic
	Validators       []Validator
	validateGen      int
	framesSinceEdit  int
	validateRequests chan validateRequest
	validateResults  chan validateMsg
	stopValidate     chan struct{}
	validatorsClosed bool

	// OnValidatorError is invoked when a Validator or a Flavor's Validate
	// panics; name identifies the validator (its position in Validators) or
	// the flavor (its Name()) and recovered is the value passed to
	// recover(). nil means panics are discarded, matching the
	// OnGoToDefinition convention. Debounced validation runs this from
	// the validator worker goroutine, not the UI thread; ValidateNow runs
	// it inline on whichever goroutine called ValidateNow.
	OnValidatorError func(name string, recovered any)

	// QuickFixMenu, when non-nil, is the popup spawned by Ctrl+. for the
	// caret's current diagnostic. Painted on top of the editor and
	// dismissed on selection / Esc.
	quickFixMenu *inputs.Menu

	// completion, when non-nil, is the auto-complete popup. Lives on the
	// editor (not the dispatcher's widget tree) so it can be painted as
	// part of the editor's own Draw layer and intercept keys without
	// extra focus juggling.
	completion *completionState

	// find, when non-nil, is the open find bar (Ctrl+F). Like completion
	// it lives on the editor and is painted / key-routed in-line rather
	// than being a child widget.
	find *findState

	// linkDialog is the open link dialog (OpenLinkDialog), or nil. It is a
	// screen-level modal, not a child, so it survives layout passes of the
	// editor beneath it; tests read it to drive the fields.
	linkDialog *LinkDialog

	// imageDialog is the open image dialog (OpenImageDialog), or nil, with
	// the same screen-level-modal lifetime as linkDialog.
	imageDialog *ImageDialog

	// symbolPicker is the open emoji and icon picker (OpenSymbolPicker), or
	// nil, and symbolPopover what it is shown in.
	symbolPicker  *SymbolPicker
	symbolPopover *inputs.Popover

	// offsetY is the editor's vertical scroll offset in pixels. 0 means
	// the document's first line is at the top of the viewport; larger
	// values reveal lines further down. Mouse wheel and scrollbar drag
	// adjust it; caret-driven mutations may auto-scroll via revealCaret.
	offsetY int
	wheel   core.WheelSteps // the part of a pixel the wheel has asked for so far

	// pendingAnchor is a fragment ScrollToAnchor matched while the layout
	// cache was empty — a call between Reload/SetSource and the next Layout.
	// The next Layout applies it once; a further Reload or SetSource drops
	// it, because it named the old document.
	pendingAnchor string

	// scrollDragging tracks whether the user is currently dragging the
	// scrollbar thumb. While true, mouse moves translate to offsetY
	// changes instead of caret moves.
	scrollDragging bool
	// scrollDragOffsetY is the scroll offset captured when the drag
	// started, used as the anchor for cursor-delta scrolling.
	scrollDragStartY      int
	scrollDragStartOffset int

	// selectDragging is true between an OnMouseDown that landed on text
	// and the matching OnMouseUp. While true, OnMouseMove extends the
	// selection's Focus to follow the cursor. Mirrors the TextInput
	// drag-select pattern so OnMouseMove never reacts to a button being
	// held down outside this editor.
	selectDragging bool

	// Awareness tracks local + remote cursors. Defaults to a no-op
	// LocalAwarenessLog; NewSharedEditor wires SharedAwarenessLog
	// for the in-process collab demo, and a networked log drops in
	// for multi-peer sessions.
	Awareness AwarenessLog

	// Comments holds the document's comment threads, or nil when the
	// document has none. Hosts seed it (DOCX open wires the parsed
	// comments.xml threads); NewCommentStore starts an empty one.
	// Replacing Doc (Reload/SetDoc) does not touch it — the quotes
	// re-resolve against whatever tree is current.
	Comments *CommentStore

	// Username is the human-readable label rendered above remote cursor
	// pills. Defaults to the Author ID truncated.
	Username string

	// Placeholder shown when Doc is empty and not focused.
	Placeholder string

	// highlightWired guards wireFlavorHighlight so a flavor's change-driven
	// re-highlight subscription is installed at most once across NewEditor +
	// SetFlavor calls.
	highlightWired bool

	// MaxContentWidth caps the text-wrap width (a readability "measure"): when
	// the editor is wider than this, text still wraps at MaxContentWidth and is
	// left-aligned, leaving slack on the right rather than stretching long
	// lines across the whole pane. Content (paragraphs, tables, code blocks)
	// fills this capped column, not the full bounds. 0 (the default) is
	// unbounded — text fills the available width as before. A prose / wiki
	// editor sets e.g. 1000; a code editor typically leaves it 0.
	MaxContentWidth int

	// changed fires after every successful mutation with the serialized source.
	changed core.Publisher[string]

	// Path is the source location this editor represents. Host-defined and
	// opaque to the editor — it might be a filesystem path, a URI, an
	// object key, etc. The editor never opens or writes it; OnSave receives
	// it so the host can identify what to persist.
	Path string

	// OnSave is invoked by the Ctrl+S keybinding when IsDirty() is true.
	// The host is responsible for the actual I/O (which under TinyGo/wasm
	// may be a browser sandbox, IndexedDB, an HTTP upload, or S3 — not
	// necessarily os.WriteFile). On success the host MUST call
	// MarkSavedAs(src) with the src it sent (MarkSaved() only when the save
	// is synchronous), so edits typed meanwhile stay dirty. nil callback means Ctrl+S is a no-op,
	// matching the OnGoToDefinition convention.
	OnSave func(path, src string)

	// savedBaseline is the Source() value captured at construction and at
	// every subsequent MarkSaved. IsDirty compares the current Source()
	// against this string. Cheap because Source() is what we'd hand to
	// OnSave anyway, and the comparison is amortized across mutations.
	savedBaseline string

	// savedPending is the pendingState() of the saved baseline: suggestions
	// are not in Source(), so they are compared apart from it.
	savedPending string

	// heldReview is the part of the loaded review state that found no place
	// in the document, kept to be saved again. See LoadReview.
	heldReview Review

	// insertionMarks are the places where text is still to come (MarkInsertion).
	insertionMarks []*InsertionMark

	// suggestingChanged fires when SetSuggesting switches the mode.
	suggestingChanged core.Publisher[bool]

	// synced is what SyncReview has done to the tree under the undo steps.
	synced syncedNodes

	// dirtyChanged fires when IsDirty transitions between false and true,
	// not on every mutation. Hosts subscribe to drive tab dirty-dots
	// without re-running the baseline diff themselves.
	dirtyChanged core.Publisher[bool]

	// undoRefused fires when Undo or Redo passed over a step (SubscribeUndoRefused).
	undoRefused core.Publisher[struct{}]

	// diagnosticsChanged fires when a validator run replaces Diagnostics
	// (worker result or ValidateNow). See SubscribeDiagnosticsChanged.
	diagnosticsChanged core.Publisher[[]Diagnostic]

	// metaClashes holds the front-matter clashes ApplyIncoming reported and
	// nobody has resolved, by key; incomingSeq numbers its clashes and
	// incomingAnchor is the first op of its undo group (see
	// UnresolvedClashes).
	metaClashes    map[string]Clash
	incomingSeq    int
	incomingAnchor Op

	// metaActivated fires when ActivateDiagnostic is given a diagnostic
	// with a MetaKey. See SubscribeMetaDiagnosticActivated.
	metaActivated core.Publisher[string]

	// metaChanged fires when the document's front matter changes: a local
	// or remote metadata op, an undo or redo of one, or a replaced document
	// (Reload, SetSource). See SubscribeMetaChanged.
	metaChanged core.Publisher[struct{}]

	// accessRead is the effective-access read state last observed by
	// refreshAccess (Update / Draw). The transition into it cancels edit
	// state; the transition out restores it.
	accessRead bool

	// lastDirty mirrors the most recently broadcast IsDirty value. Used
	// to suppress duplicate dirtyChanged fires when consecutive mutations
	// keep the editor dirty (the common case during typing).
	lastDirty bool

	// OnGoToDefinition is invoked when the user triggers goto-definition
	// (F12) and the active flavor (typically the LSP-backed one in
	// editors/lsp) returns at least
	// one Location. The Location's URI may belong to another file, so
	// the application — not glimmer — is responsible for opening it and
	// moving the caret. nil callback means F12 is a no-op.
	OnGoToDefinition func(loc Location)

	// HoverProvider, when non-nil, supplies hover text on hover-and-rest.
	// The flavor (typically an LSP-backed one) installs this; the editor calls
	// it on a debounce while the cursor is parked over a doc position. When
	// core.HoverAvailable reports false (touch), there is no resting cursor,
	// so a long-press on the text opens the same popup at once instead.
	HoverProvider func(ctx context.Context, root Node, pos Position) string

	// hoverState backs the on-screen hover popup. Created when a hovered
	// position has diagnostic messages and/or the HoverProvider returns
	// non-empty text; cleared on caret move, scroll, or focus loss.
	hoverState *hoverPopupState
	// hoverIdleFrames counts frames since the cursor last moved. The
	// popup triggers once it crosses hoverIdleThreshold.
	hoverIdleFrames int
	// hoverPos is the bounds-local cursor position used to anchor and
	// query the popup.
	hoverPos render.Point
	// hoverHasPos is true once the editor has seen at least one
	// MouseMove (so the popup doesn't fire on a stale (0,0)).
	hoverHasPos bool

	// focused mirrors BaseWidget focus state for convenience.
	focused bool

	// lastDoubleClickTime / lastDoubleClickLocalPos track when and where
	// the most-recent OnDoubleClick fired. OnMouseDown uses them to detect
	// a third click in quick succession and select the entire line.
	lastDoubleClickTime     time.Time
	lastDoubleClickLocalPos render.Point

	// embedBounds tracks where each EmbedNode painted on the last frame,
	// in editor-bounds-local coordinates. Populated by RenderCtx.OnPaintEmbed
	// during Draw and consumed by Children() to keep interactive embed
	// widgets' Bounds() in sync with the dispatcher.
	embedBounds map[string]render.Rect

	// embedLeaves is every EmbedNode in document order, collected once per
	// layout pass by populateLayoutCache so Children (called every frame and
	// on every hit-test) never re-walks the document.
	embedLeaves []*EmbedNode

	// taskMarkerBounds tracks where each task-list item's checkbox indicator
	// painted last frame, keyed by item NodeID, in bounds-local coordinates.
	// Populated by RenderCtx.OnPaintTaskMarker during Draw and consumed by
	// OnMouseDown so a click on the box toggles the item (the indicator is a
	// painted marker, not a child widget with its own hit target).
	taskMarkerBounds map[string]render.Rect

	// linkRegions tracks where each inline link painted last frame, in
	// bounds-local coordinates. Populated by RenderCtx.OnPaintLinkRun during
	// Draw and consumed by linkAtPoint (click navigation + hover cursor).
	// Inline links are styled text runs, not child widgets, so the editor
	// hit-tests these recorded rects itself.
	linkRegions []linkRegion

	// pointed is the link under the pointer while the theme underlines only that.
	pointed pointedLink

	// linkActivatedPub fires when a link is followed (click in a read-only
	// view, Ctrl/Cmd+click while editing) with the classified target. Anchors
	// are resolved internally (scroll) and not published; everything else is
	// handed to the host via SubscribeLinkActivated.
	linkActivatedPub core.Publisher[core.LinkTarget]

	// selectedEmbedID is the NodeID of the currently-selected embed in
	// edit mode, or "" for no selection. Hosts subscribe via
	// SubscribeEmbedSelected to receive selection changes and route them
	// into prop-editing UI (analogous to Canvas.Selected on the design
	// surface).
	selectedEmbedID string
	embedSelected   core.Publisher[string]

	// OnInsertImage persists raw image bytes (from a clipboard paste or a
	// file added through the explorer) and returns the URL to embed —
	// what serializes as ![](url) and what the flavor's OnLoadImage later
	// resolves. The host owns storage: a local file now, object storage
	// (B2) later, all behind this one seam. ext is the image's extension
	// ("png", "jpg", …) so the host can name / content-type it. nil
	// disables image paste / add (the editor falls back to text paste).
	OnInsertImage func(data []byte, ext string) (url string, err error)

	// Drop takes things dragged in the window into the text; its zero value takes none.
	Drop DropSource
	// dropping is on while something is dragged over the text, and the caret shows
	// where it would go; beforeDrag is where the caret was.
	dropping   bool
	beforeDrag Range

	// ImageImporter, when non-nil, imports an image whose address lives on
	// another site: glimmer hands the address to the host and embeds the
	// stored address the host answers with. nil means a pasted image from
	// another site pastes as text.
	ImageImporter ImageImporter

	// ImageDialogHost is the host seam behind the image dialog (its
	// locations, and whether an image may be renamed or is missing). nil
	// hides the location field and locks renaming.
	ImageDialogHost ImageDialogHost

	// imageAddressChanged fires when the image dialog moves an image to a
	// new address, for a host that must follow the stored bytes.
	imageAddressChanged core.Publisher[ImageAddressChangedEvent]

	// OnClipboardImage returns the image currently on the OS clipboard
	// (encoded bytes + extension) and true, or (nil, "", false) when the
	// clipboard holds no image. The editor consults it on paste BEFORE
	// text. Host-provided because glimmer never reads the OS clipboard's
	// binary formats directly (no leaky abstractions); nil means
	// "no image-paste support", and paste is text-only.
	OnClipboardImage func() (data []byte, ext string, ok bool)

	// storedMarks are inline marks queued at a collapsed caret by
	// ToggleMark. They apply to the NEXT InsertText at storedMarksAt
	// (creating a new leaf when the requested marks differ from the
	// caret leaf's attrs) and are then cleared. Moving the caret to a
	// different position makes them stale; takeStoredMarks discards
	// stale entries lazily on access. Modelled after ProseMirror's
	// "stored marks" — toggling bold with no selection must not
	// retroactively mutate the entire caret leaf.
	storedMarks   map[string]bool
	storedMarksAt Position

	// markHighlights are host-supplied background tints over ranges
	// (comment threads, suggestion marks, …), painted under the doc text
	// like find matches. Set via SetMarkHighlights; empty by default.
	markHighlights []MarkHighlight
}

// NewEditor constructs an empty editor of the given flavor. Under
// core.AccessRead the editor is read-only, exactly as SetEditable(false).
func NewEditor(id string, flavor Flavor) *Editor {
	if flavor == nil {
		flavor = PlainTextFlavor{}
	}
	doc := flavor.Parse("")
	first := FirstPosition(doc)
	e := &Editor{
		BaseWidget:       core.NewBaseWidget(id),
		Flavor:           flavor,
		Doc:              doc,
		Selection:        Range{Anchor: first, Focus: first},
		editable:         true,
		Author:           processAuthorID,
		OpLog:            NewLocalOpLog(doc),
		History:          NewEditorHistory(),
		layoutCache:      map[string]nodeLayout{},
		Awareness:        NewLocalAwarenessLog(),
		validateRequests: make(chan validateRequest, 4),
		validateResults:  make(chan validateMsg, 4),
		stopValidate:     make(chan struct{}),
	}
	e.Focusable = true
	e.SetStretch(variantStretch(e.variant))
	e.savedBaseline = e.Source()
	e.savedPending = e.pendingState()
	e.wireEvents()
	e.wireFlavorHighlight()
	go e.validateWorker()
	return e
}

// wireFlavorHighlight subscribes a flavor's live re-highlight pass (markdown's
// fenced-code coloring) to the change stream once, and colors the current doc
// immediately. No-op for flavors without the capability (the Go flavor wires
// its own pass via RegisterValidators). The guard makes repeat calls — e.g.
// NewEditor then SetFlavor — wire the subscription only once.
func (e *Editor) wireFlavorHighlight() {
	lh, ok := e.Flavor.(liveHighlighter)
	if !ok {
		return
	}
	if !e.highlightWired {
		lh.WireHighlight(e)
		e.highlightWired = true
	}
	highlightCodeBlocks(e.Doc)
}

// Close shuts down the validator goroutine. It's wired to OnUnmount, so it runs
// automatically when the editor is removed from the widget tree (a closed tab,
// a torn-down stack); a caller only needs it for an editor that's never mounted
// or to release eagerly. Safe to call more than once.
func (e *Editor) Close() {
	if e.validatorsClosed {
		return
	}
	e.validatorsClosed = true
	close(e.stopValidate)
	if e.OpLog != nil {
		e.OpLog.Close()
	}
}

// NewEditorFromSource parses src with the flavor and constructs an editor
// pointed at the resulting doc. Under core.AccessRead the editor is
// read-only, exactly as SetEditable(false).
func NewEditorFromSource(id, src string, flavor Flavor) *Editor {
	e := NewEditor(id, flavor)
	doc := e.Flavor.Parse(src)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	if m, ok := e.OpLog.(*MergeOpLog); ok {
		// Another document: the log starts over (MergeOpLog.SetDoc).
		m.SetDoc(doc)
	}
	first := FirstPosition(doc)
	e.Selection = Range{Anchor: first, Focus: first}
	e.savedBaseline = e.Source()
	e.savedPending = e.pendingState()
	e.invalidateLayout()
	return e
}

// NewSharedEditor constructs an Editor that shares its document, OpLog,
// and Awareness with other Editors. Used by the in-process collab demo to
// run two views over the same in-process doc; the same shape
// fronts a networked OpLog so peers across the wire stay in sync.
// Under core.AccessRead the editor is read-only, exactly as
// SetEditable(false).
//
// Each shared editor still has its own selection, layout cache, history,
// and validation worker — those are local-user concerns. Pass a unique
// `author` so per-user undo and remote-cursor rendering stay scoped.
func NewSharedEditor(id string, flavor Flavor, doc Node, opLog OpLog, awareness AwarenessLog, author string) *Editor {
	if flavor == nil {
		flavor = PlainTextFlavor{}
	}
	if doc == nil {
		doc = flavor.Parse("")
	}
	if opLog == nil {
		opLog = NewLocalOpLog(doc)
	}
	if awareness == nil {
		awareness = NewLocalAwarenessLog()
	}
	if author == "" {
		author = processAuthorID
	}
	first := FirstPosition(doc)
	e := &Editor{
		BaseWidget:       core.NewBaseWidget(id),
		Flavor:           flavor,
		Doc:              doc,
		Selection:        Range{Anchor: first, Focus: first},
		editable:         true,
		Author:           author,
		OpLog:            opLog,
		History:          NewEditorHistory(),
		layoutCache:      map[string]nodeLayout{},
		Awareness:        awareness,
		validateRequests: make(chan validateRequest, 4),
		validateResults:  make(chan validateMsg, 4),
		stopValidate:     make(chan struct{}),
	}
	e.Focusable = true
	e.SetStretch(variantStretch(e.variant))
	e.savedBaseline = e.Source()
	e.savedPending = e.pendingState()
	e.wireEvents()
	e.wireFlavorHighlight()
	go e.validateWorker()
	return e
}

// Source returns the editor's current content as text, written by the flavor:
// what a save stores. Markdown leaves pending suggestions out as if declined;
// SavePoint has them beside it. Markdown has no final newline, whatever the loaded
// text had, so a host that writes files adds it to the bytes it writes.
func (e *Editor) Source() string { return e.Flavor.Serialize(e.Doc) }

// SetSource replaces the editor's entire document with the parse of src
// and resets the selection to the document start. It is the programmatic
// "load new content" path (chat streaming, file reload): the replacement
// does not go through the OpLog as an edit, fires no Changed event, and
// is not undoable.
func (e *Editor) SetSource(src string) {
	// Collect the old tree's fence embeds before it is dropped, so an
	// unchanged fence (same info and body) can reuse its renderer instead
	// of rebuilding the host widget — which would discard its state.
	oldEmbeds := collectFenceEmbeds(e.Doc)
	doc := e.Flavor.Parse(src)
	// Walk the new tree's fence embeds in document order and reuse the
	// first not-yet-taken old embed whose info and body attrs both match.
	newEmbeds := collectFenceEmbeds(doc)
	taken := make([]bool, len(oldEmbeds))
	for _, ne := range newEmbeds {
		for i, oe := range oldEmbeds {
			if taken[i] {
				continue
			}
			if fenceEmbedAttrsEqual(oe, ne) {
				ne.Renderer = oe.Renderer
				taken[i] = true
				break
			}
		}
	}
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	if m, ok := e.OpLog.(*MergeOpLog); ok {
		// Another document: the log starts over (MergeOpLog.SetDoc).
		m.SetDoc(doc)
	}
	first := FirstPosition(doc)
	e.Selection = Range{Anchor: first, Focus: first}
	// A remembered anchor scroll named the old document.
	e.pendingAnchor = ""
	e.metaClashes = nil
	e.heldReview = Review{}
	e.synced = syncedNodes{}
	e.invalidateLayout()
	e.metaChanged.Publish(struct{}{})
}

// SubscribeChanged registers fn to be called after every successful mutation
// with the editor's serialized source. Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeChanged(fn func(string)) func() {
	return e.changed.Subscribe(fn)
}

// PostRemote enqueues fn to run on the UI thread during the next Update.
// Collab transports call it from subscription goroutines to apply
// remotely-received ops and control messages; Update drains the queue in
// post order, clamps the caret, and refreshes once. Safe from any
// goroutine; execution stays on the UI thread, so no locking around the
// doc is needed. Nil fns are dropped.
func (e *Editor) PostRemote(fn func()) {
	if fn == nil {
		return
	}
	e.remoteMu.Lock()
	e.remoteInbox = append(e.remoteInbox, fn)
	e.remoteMu.Unlock()
}

// drainRemote runs queued remote work in post order, reporting whether
// any ran. Called at the top of Update so doc mutation stays on the UI
// thread. The selection stays with the text it is at, whatever peers write
// ahead of it.
func (e *Editor) drainRemote() bool {
	e.remoteMu.Lock()
	queue := e.remoteInbox
	e.remoteInbox = nil
	e.remoteMu.Unlock()
	if len(queue) == 0 {
		return false
	}
	before := metaWatch{on: true, before: e.metaState()}
	shared, _ := e.OpLog.(*MergeOpLog)
	var seen map[string]uint64
	if shared != nil {
		seen = shared.snapshotVV()
	}
	doc, caret := e.Doc, e.Selection
	for _, fn := range queue {
		fn()
	}
	if shared != nil && e.OpLog == OpLog(shared) && e.Doc == doc && e.Selection == caret {
		e.Selection = Range{Anchor: shared.follow(caret.Anchor, seen), Focus: shared.follow(caret.Focus, seen)}
	}
	e.publishMetaIfChanged(before)
	return true
}

// IsDirty reports whether the editor has unsaved changes — i.e. its
// current Source(), or its pending suggestions where Source() leaves them out,
// differ from the baseline captured at construction or at the most recent
// MarkSaved.
func (e *Editor) IsDirty() bool {
	return e.Source() != e.savedBaseline || e.pendingState() != e.savedPending
}

// MarkSaved records the document as it stands, pending suggestions included,
// as the new clean baseline and clears IsDirty: use it only when nothing can
// have been typed between the content being sent and this call. A host whose
// save is asynchronous calls MarkSavedAt with the SavePoint it sent instead.
func (e *Editor) MarkSaved() {
	e.savedPending = e.pendingState()
	e.MarkSavedAs(e.Source())
}

// MarkSavedAs records src as the saved baseline: the text the host actually
// sent, not whatever Source() is when the reply arrives. IsDirty compares
// against it, so an edit typed while the save was in flight stays dirty. A
// host calls it from the reply to its save, passing the Source() it captured
// when it sent. SubscribeDirtyChanged fires if the call moves IsDirty.
//
// It says nothing about pending suggestions: with one that no save has stored
// the editor stays dirty. A host that stores them calls MarkSavedAt.
//
// **invariant:** MarkSavedAs is, with Reload and SetSource, an operation
// that moves the baseline; the baseline is never changed by an edit.
func (e *Editor) MarkSavedAs(src string) {
	e.savedBaseline = src
	if d := e.IsDirty(); d != e.lastDirty {
		e.lastDirty = d
		e.dirtyChanged.Publish(d)
	}
}

// SetFlavor swaps the editor's parsing/serialization flavor without
// reloading content. Hosts that change the active file's type (e.g. an
// editor page detecting a .go extension on open) call this immediately
// before Reload so the new source is parsed through the new flavor.
//
// Existing analyzers attached via AddValidator are left in place — the
// host owns the validator lifecycle and is responsible for clearing or
// adding analyzers that match the new flavor (Editor exposes no
// ClearValidators since AddValidator only appends; a stale validator on
// a no-longer-matching flavor reports diagnostics that don't make sense
// but doesn't crash).
//
// nil is ignored so callers can swap conditionally without a branch.
func (e *Editor) SetFlavor(flavor Flavor) {
	if flavor == nil {
		return
	}
	// Release the outgoing flavor's server-side document and announce the
	// incoming one. Lifecycle failures are not editing failures: the editor
	// keeps working with a flavor whose server is unreachable.
	if old, ok := e.Flavor.(LifecycleFlavor); ok && e.Flavor != flavor {
		_ = old.Close(context.Background())
	}
	e.Flavor = flavor
	e.wireFlavorHighlight()
	if lf, ok := flavor.(LifecycleFlavor); ok {
		_ = lf.Open(context.Background(), e)
	}
}

// Reload replaces the editor's document with one freshly parsed from src.
// Used by hosts that load a new file into an existing editor instance
// without rebuilding the widget — toolbars, layouts, and subscribers stay
// attached. Selection collapses to the start of the new doc, dirty resets
// to clean, and the layout cache is invalidated so the next Draw lays the
// new content out. The OpLog is repointed at the new doc when it's the
// local in-memory variant; a MergeOpLog starts over with the new tree
// (MergeOpLog.SetDoc) — Reload is still not the primitive
// for peers catching up (that rides the transport's hello exchange).
func (e *Editor) Reload(src string) { e.load(e.Flavor.Parse(src)) }

// load is Reload with the document parsed.
func (e *Editor) load(doc Node) {
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	if m, ok := e.OpLog.(*MergeOpLog); ok {
		// Another document: the log starts over (MergeOpLog.SetDoc).
		m.SetDoc(doc)
	}
	first := FirstPosition(doc)
	e.Selection = Range{Anchor: first, Focus: first}
	// A remembered anchor scroll named the old document.
	e.pendingAnchor = ""
	e.metaClashes = nil
	e.heldReview = Review{}
	e.synced = syncedNodes{}
	e.savedBaseline = e.Source()
	e.savedPending = e.pendingState()
	if e.lastDirty {
		e.lastDirty = false
		e.dirtyChanged.Publish(false)
	}
	// What the checks found was about the old text. The next run says what is
	// true of this one; until then DiagnosticsPill keeps its last count.
	e.Diagnostics = nil
	e.validateGen++
	e.framesSinceEdit = 0
	e.invalidateLayout()
	e.metaChanged.Publish(struct{}{})
	e.Repaint()
}

// SubscribeDirtyChanged registers fn to be called when IsDirty transitions
// (false→true on first edit after a save, true→false on MarkSaved or
// MarkSavedAs). It
// does NOT fire on every keystroke — that's what SubscribeChanged is for.
// Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeDirtyChanged(fn func(bool)) func() {
	return e.dirtyChanged.Subscribe(fn)
}

// SubscribeUndoRefused registers fn to be called when Undo or Redo came to a step
// that cannot be taken back any more without losing or doubling what somebody else has
// written since, and left the document alone. The step is gone from the history: the
// next Undo goes on to the one before. A host tells the person, who would otherwise
// see the key do nothing. Only a document that others edit too has such steps.
// Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeUndoRefused(fn func()) func() {
	return e.undoRefused.Subscribe(func(struct{}) { fn() })
}

// SubscribeEmbedSelected registers fn to be called when the selected
// embed changes in edit mode (Editable=true). The argument is the
// NodeID of the newly selected embed, or "" if the selection cleared.
// Hosts use this to route prop editing through the property panel. Returns
// a handle that unsubscribes fn. The analog of Canvas's selection
// publisher on the design surface.
func (e *Editor) SubscribeEmbedSelected(fn func(string)) func() {
	return e.embedSelected.Subscribe(fn)
}

// SelectedEmbedID returns the NodeID of the embed currently selected
// for property panel editing, or "" if no embed is selected. Always "" in
// present mode (Editable=false) since selection is an edit-mode concept.
func (e *Editor) SelectedEmbedID() string { return e.selectedEmbedID }

// SelectEmbed sets the selected embed to id (or clears it when id ==
// "") and fires the embed-selected publisher. Idempotent — repeat
// selections of the same id don't refire.
func (e *Editor) SelectEmbed(id string) {
	if id == e.selectedEmbedID {
		return
	}
	e.selectedEmbedID = id
	e.embedSelected.Publish(id)
	e.Repaint()
}
