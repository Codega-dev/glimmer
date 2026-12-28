package editors

import (
	"image/color"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// embedAtPoint reverse-scans the per-frame embed bounds and returns the
// NodeID of the embed under the bounds-local point local, or "" if no
// embed sits there. Bounds are populated by RenderCtx.OnPaintEmbed each
// Draw, so this only resolves embeds that painted in the last frame.
func (e *Editor) embedAtPoint(local render.Point) string {
	for id, rect := range e.embedBounds {
		if rect.ContainsPoint(local) {
			return id
		}
	}
	return ""
}

// taskMarkerAtPoint returns the NodeID of the task-list item whose checkbox
// indicator contains the bounds-local point local, or "" if none. The hit
// area is padded so the small (12px) box is comfortable to click. Bounds are
// populated by RenderCtx.OnPaintTaskMarker each Draw.
func (e *Editor) taskMarkerAtPoint(local render.Point) string {
	const pad = 4 // conformance:ignore custom-spacing -- hit slop around the task checkbox, not layout spacing
	for id, r := range e.taskMarkerBounds {
		hit := render.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
		if hit.ContainsPoint(local) {
			return id
		}
	}
	return ""
}

// linkRegion records where one inline link painted, for click / hover
// hit-testing. The rect is bounds-local (matches the OnMouseDown local point).
type linkRegion struct {
	rect render.Rect
	href string
}

// linkAtPoint returns the href of the inline link under the bounds-local point
// local, and whether one was found. Regions are populated by
// RenderCtx.OnPaintLinkRun each Draw.
func (e *Editor) linkAtPoint(local render.Point) (string, bool) {
	for _, lr := range e.linkRegions {
		if lr.rect.ContainsPoint(local) {
			return lr.href, true
		}
	}
	return "", false
}

// pointedLink is the link under the pointer: its address, and where the pointer
// is, which tells it from a link to the same address in another paragraph.
type pointedLink struct {
	href string
	at   render.Point
}

// between is the pointed link's address when the pointer is between top and
// bottom, else "".
func (p pointedLink) between(top, bottom int) string {
	if p.at.Y < top || p.at.Y >= bottom {
		return ""
	}
	return p.href
}

// pointAt notes the link under the pointer, "" for none, when the theme
// underlines only that one (EditorStyles.LinkUnderlineOnHover).
func (e *Editor) pointAt(href string, at render.Point) {
	if href == "" || !theme.Active().Editor.LinkUnderlineOnHover {
		href, at = "", render.Point{}
	}
	changed := e.pointed.href != href || e.linkTop(e.pointed.at) != e.linkTop(at)
	e.pointed = pointedLink{href: href, at: at}
	if changed {
		e.Repaint()
	}
}

// linkTop is the top of the link drawn at p, so that a move along one link
// repaints nothing.
func (e *Editor) linkTop(p render.Point) int {
	for _, lr := range e.linkRegions {
		if lr.rect.ContainsPoint(p) {
			return lr.rect.Y
		}
	}
	return -1
}

// updateLinkCursor shows the pointer cursor while hovering a followable link:
// always in a read-only view, and while editing only when Ctrl/Cmd is held
// (the modifier that follows the link rather than placing the caret).
func (e *Editor) updateLinkCursor(local render.Point) {
	follow := !e.effectiveEditable() || e.heldMods.Primary()
	href, ok := e.linkAtPoint(local)
	e.pointAt(href, local)
	if ok && follow {
		core.SetCursorShape(core.CursorShapePointer)
		return
	}
	core.SetCursorShape(core.CursorShapeDefault)
}

// activateLink follows a link's href: an in-document anchor scrolls to the
// matching heading; an app URL ("#/…") is published to SubscribeLinkActivated
// subscribers and then opened with nav.Open, the way inputs.Link does, and
// never scrolls; every other target is classified and published to
// subscribers, which resolve it (external → browser, internal slug / custom
// scheme → app plugin).
func (e *Editor) activateLink(href string) {
	t := core.ClassifyLink(href)
	switch t.Kind {
	case core.LinkAnchor:
		e.ScrollToAnchor(t.Href) // best-effort; no-op when no heading matches
		return
	case core.LinkApp:
		e.linkActivatedPub.Publish(t)
		// Errors (no router, unknown page or route) are ignored: subscribers
		// have the target already and a link must never fail a click.
		_ = nav.Open(strings.TrimSpace(t.Href))
		return
	}
	e.linkActivatedPub.Publish(t)
}

// SubscribeLinkActivated registers fn to receive a LinkTarget whenever a link
// is followed. Anchors never reach subscribers — the editor scrolls to those
// itself; app URLs ("#/…") do, and the editor then opens them with nav.Open.
// Returns an unsubscribe handle. The host resolves the target.
func (e *Editor) SubscribeLinkActivated(fn func(core.LinkTarget)) func() {
	return e.linkActivatedPub.Subscribe(fn)
}

// ScrollToAnchor scrolls the document to the heading whose slug matches
// fragment, with or without a leading "#". The fragment is percent-decoded
// first — one that does not decode is used as written — and matched against
// every heading in the document tree, at any depth and in document order,
// with the same slug rule heading text gets. It reports whether a heading
// matched; an empty fragment matches nothing.
//
// When the matched heading has no layout yet — the call landed right after a
// Reload or SetSource, before the next Layout — the request is remembered
// and applied by that Layout, once. A further Reload or SetSource drops a
// remembered request: it named the old document.
func (e *Editor) ScrollToAnchor(fragment string) bool {
	frag := anchorFragment(fragment)
	if frag == "" {
		return false
	}
	node := e.findHeadingNode(slugifyHeading(frag))
	if node == nil {
		return false
	}
	lo, ok := e.layoutCache[node.NodeID()]
	if !ok {
		e.pendingAnchor = frag
		return true
	}
	e.scrollHeadingTo(lo)
	return true
}

// applyPendingAnchor applies a scroll requested before the layout existed,
// once, after populateLayoutCache has given every block an origin.
func (e *Editor) applyPendingAnchor() {
	if e.pendingAnchor == "" {
		return
	}
	frag := e.pendingAnchor
	e.pendingAnchor = ""
	node := e.findHeadingNode(slugifyHeading(frag))
	if node == nil {
		return
	}
	if lo, ok := e.layoutCache[node.NodeID()]; ok {
		e.scrollHeadingTo(lo)
	}
}

// scrollHeadingTo brings the heading laid out at lo to the top of the
// viewport — the position an anchor click has always used.
func (e *Editor) scrollHeadingTo(lo nodeLayout) {
	e.offsetY = lo.Origin.Y - render.BasicTextHeight
	e.clampScrollOffset()
	e.Repaint()
}

// anchorFragment normalizes an href or host-supplied fragment: the leading
// "#" and surrounding space are dropped, then the fragment is
// percent-decoded. One that does not decode is used as written.
func anchorFragment(s string) string {
	frag := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if frag == "" {
		return ""
	}
	if dec, err := url.PathUnescape(frag); err == nil {
		return dec
	}
	return frag
}

// findHeadingNode returns the heading whose numbered slug equals slug,
// searching the whole document tree — headings inside block quotes and list
// items included — in document order. Repeated heading text is numbered
// GitHub-style: the first keeps the slug, the second gains -1, the third -2.
func (e *Editor) findHeadingNode(slug string) Node {
	if e.Doc == nil {
		return nil
	}
	counts := map[string]int{}
	var found Node
	walkNodes(e.Doc, func(n Node) bool {
		if found != nil {
			return false
		}
		para, ok := n.(*ParagraphNode)
		if !ok {
			return !n.IsLeaf()
		}
		if hl, _ := para.Attr("headerLevel").(int); hl <= 0 {
			return !para.IsLeaf()
		}
		// Heading text lives in the paragraph's child runs, not on the
		// ParagraphNode itself — aggregate the leaves before slugifying.
		base := slugifyHeading(blockSourceText(para))
		nth := counts[base]
		counts[base]++
		if nth > 0 {
			base += "-" + strconv.Itoa(nth)
		}
		if base == slug {
			found = para
			return false
		}
		return !para.IsLeaf()
	})
	return found
}

// slugifyHeading converts heading text (or a fragment) to GitHub's anchor
// slug: lowercased, Unicode letters, Unicode digits, "-" and "_" kept, each
// space turned into a hyphen, every other character dropped. One function
// produces the slug for headings and for fragments, so an anchor written for
// GitHub matches here.
func slugifyHeading(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// SetEmbedAttr mutates one durable attr on the EmbedNode identified by
// nodeID, routed through OpLog so the change participates in undo/redo
// and any future collab pipeline. Use this from a host's prop-editing
// path (property panel, command palette, etc) to keep mutations consistent
// with the rest of the editor's mutation model. Call
// RebuildEmbedRenderer afterwards so the process-local Renderer
// reflects the new attrs.
func (e *Editor) SetEmbedAttr(nodeID, key string, value any) error {
	op := &OpSetAttr{
		NodeID:   nodeID,
		Key:      key,
		Value:    value,
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	}
	return e.applyOp(op)
}

// RebuildEmbedRenderer swaps the process-local Renderer on the
// EmbedNode identified by nodeID. Used after SetEmbedAttr so the host
// can re-run its registry factory with refreshed attrs and surface the
// new renderer without rebuilding the doc. No-op when nodeID doesn't
// resolve to an EmbedNode.
func (e *Editor) RebuildEmbedRenderer(nodeID string, r EmbedRenderer) {
	if e.Doc == nil {
		return
	}
	node := FindNode(e.Doc, nodeID)
	if node == nil {
		return
	}
	eb, ok := node.(*EmbedNode)
	if !ok {
		return
	}
	eb.Renderer = r
	e.wireEmbedCallbacks(eb)
	e.invalidateLayout()
	e.Repaint()
}

// requestSave invokes OnSave when one is wired and the editor is dirty.
// Used by the Ctrl+S binding. Kept as a method so flavor-specific keymaps
// (or future programmatic save calls) can share the gating logic.
//
// Reports handled only when this editor owns a save. An editor with no OnSave
// has no document to persist — it's a design-time node on a host's canvas, a
// preview, an embedded snippet — and claiming Ctrl+S there swallows the host's
// own save shortcut with nothing to show for it (the host: clicking an Editor
// on the design canvas focuses it, and Ctrl+S then silently stopped writing
// the page). A wired-but-clean editor still reports handled: it owns the key
// and correctly declines to write.
func (e *Editor) requestSave() bool {
	if e.OnSave == nil {
		return false
	}
	if !e.IsDirty() {
		return true
	}
	e.OnSave(e.Path, e.Source())
	return true
}

func (e *Editor) invalidateLayout() {
	e.layoutCache = map[string]nodeLayout{}
	// Repopulate eagerly so the next paint never sees an empty cache.
	// paintCaret reads layoutCache to position the caret; without an
	// immediate repopulate, the frame between an edit and the next
	// Layout() pass renders the caret at the editor's padding origin
	// (top-left) — a visible flicker on every keystroke. Populate is
	// cheap (one pass over blocks + measure) so doing it on every edit
	// is fine.
	if e.Bounds().W > 0 && e.Bounds().H > 0 {
		e.populateLayoutCache()
	}
	e.Repaint()
}

// SetEditable switches between edit and read-only mode: read-only drops the
// caret and the editing affordances (RenderCtx.Editable is false), but the text
// stays selectable and copyable (Ctrl+C is not gated on Editable) and
// interactive embeds remain live (Children exposes them when !Editable).
//
// It does NOT change the chrome — that is SetVariant's job. A read-only
// EditorField keeps its box; call SetVariant(theme.EditorPage) for the
// borderless reading look. Safe to call at runtime; it clears edit-only
// selection state and re-lays out.
func (e *Editor) SetEditable(on bool) {
	if e.editable == on {
		return
	}
	e.editable = on
	if !on {
		// selectedEmbedID is an edit-mode concept (the embed-resize ring);
		// drop it so read-only never paints the selection chrome.
		e.selectedEmbedID = ""
	}
	e.invalidateLayout()
}

// Editable reports whether the editor accepts edits; SetEditable changes it.
func (e *Editor) Editable() bool { return e.editable }

// Variant reports the editor's chrome; SetVariant changes it.
func (e *Editor) Variant() theme.EditorVariant { return e.variant }

// SetVariant selects the editor's chrome: theme.EditorField (the default) for a
// form-control box, theme.EditorPage for a chrome-free document surface. Safe to
// call at runtime — the two variants' padding differs, so it re-lays out.
//
// It also switches the growth policy, since the row bounds and the stretch
// weight both default from the variant (see variantRowBounds / variantStretch):
// a Field sizes to its content, caps, and scrolls internally; a Page stretches
// to fill its pane. An explicitly set MinRows/MaxRows survives the switch — the
// variant only supplies what the caller left at zero — but the stretch weight
// does not, so call SetStretch after SetVariant, not before.
func (e *Editor) SetVariant(v theme.EditorVariant) {
	if e.variant == v {
		return
	}
	e.variant = v
	e.SetStretch(variantStretch(v))
	e.invalidateLayout()
}

// wireEvents installs the focus, mouse, key, and text-input handlers. Kept
// in one place so subclasses (rich-text flavors) can reuse it.
// wireEvents hooks the editor's focus, text, key, and mouse inputs.
func (e *Editor) wireEvents() {
	e.wireFocus()
	e.wireTextInput()
	e.wireKeys()
	e.wireMouse()
}

// wireFocus hooks unmount and focus gain/loss.
func (e *Editor) wireFocus() {
	e.OnUnmount = func() { e.Close() }

	e.OnFocus = func(ev *core.FocusEvent) {
		e.focused = ev.Gained
		if !ev.Gained {
			e.blinkCounter = 0
			e.caretVisible = false
			e.dismissHover()
		}
		e.Repaint()
	}
}

// wireTextInput routes typed runes through the find bar, flavors, and insertion.
func (e *Editor) wireTextInput() {
	e.OnTextInput = func(r rune) {
		// Find-bar fields are real TextInput widgets — when focused the
		// dispatcher routes characters straight into them. Tests and any
		// caller that drives e.OnTextInput directly skip the dispatcher,
		// though, so forward to the focused field here so the bar still
		// captures typed runes in those paths.
		if e.findFieldFocused() {
			if d := dispatch.Focused(); d != nil {
				if cb := d.Base().OnTextInput; cb != nil {
					cb(r)
					return
				}
			}
		}
		if !e.effectiveEditable() {
			return
		}
		// Reject control characters here; the keymap handles Enter / Tab
		// / arrows separately. Newline / tab arriving via OnTextInput is
		// platform-dependent; safer to ignore and let OnKeyDown decide.
		if r < 32 {
			return
		}
		// Space at offset 0 of a paragraph whose first leaf is a
		// checkbox embed toggles the embed instead of inserting a
		// literal space. Matches Notion's checkbox UX — the only
		// reasonable thing for Space-at-checkbox-start to do.
		if r == ' ' && e.Selection.IsCollapsed() && e.toggleCheckboxAtCaret() {
			return
		}
		// A typed character with a live intra-leaf selection runs as a
		// single OpReplaceRange so one Ctrl+Z reverts the whole
		// "type over selection" gesture rather than just the insert.
		// Cross-leaf selections fall back to the two-op path until the
		// editor has multi-leaf delete (and flavor.OnTextInput
		// auto-pair hooks would need re-thinking under composite ops
		// anyway).
		if !e.Selection.IsCollapsed() &&
			e.Selection.Anchor.NodeID == e.Selection.Focus.NodeID {
			e.ReplaceRange(e.Selection, string(r))
			e.refreshCompletion(false)
			return
		}
		if !e.Selection.IsCollapsed() {
			e.DeleteRange(e.Selection)
		}
		// Flavors get first crack at the rune so they can implement
		// bracket auto-close, smart quotes, etc.
		if e.Flavor != nil && e.Flavor.OnTextInput(e, r) {
			e.refreshCompletion(false)
			return
		}
		e.InsertText(e.Selection.Focus, string(r))
		e.refreshCompletion(false)
	}
}

// wireKeys dispatches key down/up through find, completion, and the keymap.
func (e *Editor) wireKeys() {
	e.OnKeyDown = func(ev *core.KeyEvent) {
		e.heldMods = ev.Modifiers
		// Find bar gets first crack when open (and claims Ctrl+F to open).
		if e.handleFindKey(ev) {
			ev.Handled = true
			return
		}
		// A key a field of the bar has no use for is not one for the document:
		// Backspace in an empty field would delete the selected match.
		if e.findFieldFocused() {
			return
		}
		if e.handleCompletionKey(ev) {
			ev.Handled = true
			return
		}
		if e.applyKeymap(ev) {
			ev.Handled = true
		}
		// After non-popup keys land (arrows, Backspace, etc.) refresh
		// the popup against the new caret position. Backspace shrinks
		// the prefix; arrows often move the caret off it, in which
		// case refreshCompletion hides the popup.
		if e.hasCompletion() {
			e.refreshCompletion(false)
		}
	}
	// Track modifier releases so heldMods reflects a Ctrl/Shift key-up too —
	// not just the last key-down. Bubbles up from a focused child, so the
	// find bar's Shift state stays correct.

	e.OnKeyUp = func(ev *core.KeyEvent) {
		e.heldMods = ev.Modifiers
	}
}

// wireMouse hooks double-click, press, release, move, and wheel.
func (e *Editor) wireMouse() {
	e.OnDoubleClick = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		local := render.Point{X: ev.Pos.X - e.Bounds().X, Y: ev.Pos.Y - e.Bounds().Y}
		pos := e.caretFromPoint(local)
		if pos.IsZero() {
			return
		}
		e.lastDoubleClickTime = ev.When
		e.lastDoubleClickLocalPos = local
		// A double-click on an image opens its dialog instead of selecting
		// the word: the embed is one atomic slot, and editing its alt, name,
		// location and width is what a user means by clicking it twice.
		if e.effectiveEditable() {
			if eb, ok := leafAtPosition(e, pos).(*EmbedNode); ok && eb.Kind() == "image" {
				if e.OpenImageDialog(eb.NodeID()) {
					ev.Handled = true
					return
				}
			}
		}
		e.selectWordAt(pos)
		ev.Handled = true
	}

	e.OnMouseDown = e.handleEditorMouseDown

	// OnHover is explicit so the touch popup's survival is not an accident
	// of a nil callback: the dispatcher reports a touch lift as a hover
	// leave, and the popup opened by a long-press must stay until the next
	// press (mouse hover is driven by OnMouseMove, so only the underline of a
	// pointed link goes).
	e.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			e.pointAt("", render.Point{})
		}
	}

	// A finger cannot hover, so when hover is unavailable a long-press opens
	// the hover popup at the pressed point at once, in the same bounds-local
	// space noteHoverCursor uses. With hover available, resting opens it.
	e.OnLongPress = func(ev *core.MouseEvent) {
		if core.HoverAvailable() {
			return
		}
		local := render.Point{X: ev.Pos.X - e.Bounds().X, Y: ev.Pos.Y - e.Bounds().Y}
		e.hoverPos = local
		e.hoverHasPos = true
		e.fireHover()
	}

	e.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		if e.scrollDragging {
			e.scrollDragging = false
		}
		e.selectDragging = false
	}

	e.OnMouseMove = func(ev *core.MouseMoveEvent) {
		// Track the cursor for hover-popup triggering. Any motion
		// dismisses an open popup; a sustained rest re-fires it via
		// Update.
		local := render.Point{X: ev.Pos.X - e.Bounds().X, Y: ev.Pos.Y - e.Bounds().Y}
		e.noteHoverCursor(local)
		e.updateLinkCursor(local)
		if e.scrollDragging {
			// Scrollbar drag wins over text selection; map the cursor
			// delta to a scroll offset delta. The thumb's vertical
			// travel covers (trackH - thumbH) pixels and the content
			// has maxScrollOffset() pixels to scroll, so the cursor-
			// to-content scale is content / travel.
			max := e.maxScrollOffset()
			if max <= 0 {
				return
			}
			thumb := e.scrollbarThumbRect()
			travel := e.scrollTrack().H - thumb.H
			if travel <= 0 {
				return
			}
			dy := ev.Pos.Y - e.scrollDragStartY
			e.offsetY = e.scrollDragStartOffset + dy*max/travel
			e.clampScrollOffset()
			e.Repaint()
			return
		}
		if !e.selectDragging {
			return
		}
		// Defensive: if the OS dropped a release event somewhere off-
		// editor, stop dragging on the first move that arrives without
		// the button held.
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			e.selectDragging = false
			return
		}
		pos := e.caretFromPoint(local)
		if pos.IsZero() {
			return
		}
		e.Selection.Focus = pos
		e.blinkCounter = 0
		e.caretVisible = true
		e.Repaint()
	}

	e.OnWheel = func(ev *core.WheelEvent) {
		e.scrollByWheelDelta(ev.DY)
	}
}

// handleEditorMouseDown routes a press through the find bar,
// completion popup, scrollbar, links, task markers, embeds, and caret
// placement.
func (e *Editor) handleEditorMouseDown(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft {
		return
	}
	// With hover unavailable (touch), a long-press opens the hover popup and
	// it stays until the next press: dismiss it here. With hover available
	// the resting-hover behavior is unchanged.
	if !core.HoverAvailable() {
		e.dismissHover()
	}
	// Translate from absolute to bounds-local coordinates.
	local := render.Point{X: ev.Pos.X - e.Bounds().X, Y: ev.Pos.Y - e.Bounds().Y}
	// Find bar overlays the top-right corner; clicks on it (buttons or
	// the query field) are consumed before anything else.
	if e.handleFindMouseDown(local) {
		ev.Handled = true
		return
	}
	// Clicking the editor body while a find-bar field had focus is
	// handled by the dispatcher: the click moves keyboard focus to
	// the editor automatically, so the bar's TextInputs lose focus
	// without explicit help here. The bar itself stays open.
	// Completion popup takes precedence over caret-move; a click on a
	// suggestion accepts it. Click outside the popup falls through and
	// hides via the next refreshCompletion (caret moved off prefix).
	if e.handleCompletionMouseDown(local) {
		ev.Handled = true
		return
	}
	// Scrollbar takes precedence — clicking the thumb starts a drag
	// instead of moving the caret.
	if e.pointInScrollbar(local) {
		e.scrollDragging = true
		e.scrollDragStartY = ev.Pos.Y
		e.scrollDragStartOffset = e.offsetY
		return
	}
	// Ctrl+click on a symbol jumps to its declaration (same gesture as
	// VS Code et al.). Falls through to a normal click when the flavor
	// can't resolve the symbol.
	if ev.Modifiers.Primary() {
		if pos := e.caretFromPoint(local); !pos.IsZero() && e.gotoDefinitionAt(pos) {
			ev.Handled = true
			return
		}
	}
	// A click on an inline link follows it. In a read-only view a plain
	// click navigates; while editing a click places the caret and only
	// Ctrl/Cmd+click follows (so link text is still editable). Anchors
	// scroll within the doc; everything else is published for the host.
	if href, ok := e.linkAtPoint(local); ok && (!e.effectiveEditable() || ev.Modifiers.Primary()) {
		e.activateLink(href)
		ev.Handled = true
		return
	}
	// Triple-click: the third press arrives as a normal OnMouseDown
	// (the dispatcher resets its double-click record after firing
	// OnDoubleClick). Detect it by checking whether a double-click
	// just fired within the system's window and the cursor hasn't
	// moved far. When matched, select the whole line.
	const tripleClickWindow = 300 * time.Millisecond
	const tripleClickRadius = 5
	dx, dy := local.X-e.lastDoubleClickLocalPos.X, local.Y-e.lastDoubleClickLocalPos.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if !e.lastDoubleClickTime.IsZero() &&
		ev.When.Sub(e.lastDoubleClickTime) < tripleClickWindow &&
		dx <= tripleClickRadius && dy <= tripleClickRadius {
		e.lastDoubleClickTime = time.Time{}
		pos := e.caretFromPoint(local)
		if !pos.IsZero() {
			e.selectLineAt(pos)
		}
		ev.Handled = true
		return
	}
	// A click on a task-list checkbox toggles it. The indicator is a
	// painted marker (not a child widget with its own hit target), so the
	// editor hit-tests the recorded box here. Edit-mode only — view-only
	// is read-only.
	if e.effectiveEditable() {
		if id := e.taskMarkerAtPoint(local); id != "" {
			if item, ok := FindNode(e.Doc, id).(*ListItemNode); ok && e.toggleTaskItem(item) {
				ev.Handled = true
				return
			}
		}
	}
	// Edit mode click landing on an embed selects it (no caret
	// placement, no widget dispatch — Children() doesn't expose the
	// widget in edit mode). Present mode skips this branch so the
	// widget receives the click via the dispatcher's normal hit-test.
	if e.effectiveEditable() {
		if id := e.embedAtPoint(local); id != "" {
			// A focusable embed (table) is a live dispatcher child:
			// the click is routed into the table widget, not used to
			// select the whole embed.
			if e.focusableEmbedByID(id) == nil {
				e.SelectEmbed(id)
				ev.Handled = true
				return
			}
		} else if e.selectedEmbedID != "" {
			// Click landed outside any embed; clear any prior selection.
			e.SelectEmbed("")
		}
	}
	pos := e.caretFromPoint(local)
	if pos.IsZero() {
		return
	}
	// Shift+click extends the existing selection's Focus instead of
	// resetting the Anchor — standard editor behavior.
	if ev.Modifiers.Has(core.ModShift) && !e.Selection.Anchor.IsZero() {
		e.Selection.Focus = pos
	} else {
		e.Selection = Range{Anchor: pos, Focus: pos}
	}
	e.selectDragging = true
	e.blinkCounter = 0
	e.caretVisible = true
	e.Repaint()
}

// applyKeymap dispatches an OnKeyDown event to flavor + default keymaps.
func (e *Editor) applyKeymap(ev *core.KeyEvent) bool {
	if core.CurrentPlatform() == core.PlatformMac {
		if macEditorKeymap.Match(ev.Key, ev.Modifiers, e) {
			return true
		}
	}
	if e.Flavor != nil {
		if e.Flavor.Keymap().Match(ev.Key, ev.Modifiers, e) {
			return true
		}
	}
	return defaultEditorKeymap.Match(ev.Key, ev.Modifiers, e)
}

// moveAndCollapse sets selection to a single (Anchor=Focus=p) caret.
func (e *Editor) moveAndCollapse(p Position) {
	p = normalizePosition(e.Doc, p)
	e.Selection = Range{Anchor: p, Focus: p}
	e.blinkCounter = 0
	e.broadcastAwareness()
	e.revealCaret()
	e.Repaint()
}

// extendFocus sets only the Focus end of the selection, keeping Anchor.
// Used for shift+arrow extension.
func (e *Editor) extendFocus(p Position) {
	p = normalizePosition(e.Doc, p)
	e.Selection.Focus = p
	e.blinkCounter = 0
	e.revealCaret()
	e.broadcastAwareness()
	e.Repaint()
}

// broadcastAwareness pushes the editor's local selection / username /
// color into its AwarenessLog so any peer (LocalAwarenessLog: nobody;
// SharedAwarenessLog: every other editor in-process) sees the update.
// Called on every selection change.
func (e *Editor) broadcastAwareness() {
	if e.Awareness == nil {
		return
	}
	username := e.Username
	if username == "" {
		username = e.Author
	}
	e.Awareness.SetLocal(Awareness{
		UserID:    e.Author,
		Username:  username,
		Color:     hashColor(e.Author),
		Selection: e.Selection,
	})
}

// hashColor maps an author ID to a stable RGB color so each user's cursor
// gets a distinct, deterministic hue. FNV-1a → 4 hue buckets at fixed
// saturation / lightness — enough variety for the small-team collab
// scenarios small-team collab supports without going full HSL.
func hashColor(authorID string) color.RGBA {
	var h uint32 = 2166136261
	for _, b := range []byte(authorID) {
		h ^= uint32(b)
		h *= 16777619
	}
	palette := theme.Active().Editor.RemoteCursorPalette
	if len(palette) == 0 {
		// No theme palette set — derive a single fallback from the
		// Primary token so cursors are still visible.
		return theme.Active().Tokens.Primary
	}
	return palette[int(h)%len(palette)]
}

// AcceptFocus moves keyboard focus from wherever it sits back to the
// editor. Interactive embed widgets that grab focus (text inputs,
// dropdowns inside a doc) should call this from their Esc handler so
// the user can return to text editing without reaching for the mouse.
//
// No-op when there's no active dispatcher (e.g. some test setups).
func (e *Editor) AcceptFocus() { dispatch.SetFocus(e) }

// WireEmbedEsc installs an Esc-key handler on w that calls
// editor.AcceptFocus and marks the event Handled. Preserves any
// existing OnKeyDown by chaining to it for non-Esc keys.
//
// Convenience for interactive-embed authors whose widget grabs focus —
// without this, Esc would just bubble up unhandled and the user would
// have to click back into the doc to keep typing.
func WireEmbedEsc(w core.Widget, editor *Editor) {
	if w == nil || editor == nil {
		return
	}
	prev := w.Base().OnKeyDown
	w.Base().OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyEscape {
			editor.AcceptFocus()
			ev.Handled = true
			return
		}
		if prev != nil {
			prev(ev)
		}
	}
}

// placeEmbedWidget syncs an interactive embed widget into the editor's
// coordinate space at the embed's last-painted localRect and parents it to
// the editor. A FocusableEmbed widget (a inputs.Tree) is laid out so its
// internal cells reposition with the new bounds; a simple hit-target widget
// (checkbox) only needs its bounds set.
// embedVisible reports whether an embed painted at localRect (editor-relative)
// still intersects the editor after the scroll offset is applied.
//
// OnPaintEmbed records a rect for EVERY embed the document paints, including
// ones the scroll has carried far above or below the viewport — the surface
// clips them, so nothing showed, but Children() went on exposing their widgets
// and the dispatcher could hit-test a widget at y=-3776.
func (e *Editor) embedVisible(localRect render.Rect) bool {
	b := e.Bounds()
	if b.W <= 0 || b.H <= 0 || localRect.W <= 0 || localRect.H <= 0 {
		return false
	}
	x0, y0 := b.X+localRect.X, b.Y+localRect.Y
	return x0 < b.X+b.W && y0 < b.Y+b.H && x0+localRect.W > b.X && y0+localRect.H > b.Y
}

func (e *Editor) placeEmbedWidget(w core.Widget, eb *EmbedNode, localRect render.Rect) {
	b := e.Bounds()
	abs := render.Rect{
		X: b.X + localRect.X,
		Y: b.Y + localRect.Y,
		W: localRect.W,
		H: localRect.H,
	}
	fer, _ := eb.Renderer.(*fenceEmbedRenderer)
	switch _, focusable := eb.Renderer.(FocusableEmbed); {
	case focusable:
		w.Layout(abs)
	case fer != nil && fer.laysOut():
		// A diagram sets its zoom and places its frames in Layout. Laying it
		// out only when its rectangle changes keeps a reader's pan.
		if w.Bounds() != abs {
			w.Layout(abs)
		}
	default:
		w.Base().SetBounds(abs)
	}
	// Make sure the widget knows the editor is its parent — needed for
	// dispatcher walk-up so OnContextMenu / OnClick bubble back through
	// the editor when handlers aren't set.
	if w.Parent() != core.Widget(e) {
		w.SetParent(e)
	}
}

// wireEmbedCallbacks installs the host-side callbacks an interactive embed
// renderer needs so a state change inside the widget becomes one OpSetAttr
// on the doc: a checkbox toggle, a table cell-commit. It wires a renderer
// once: RebuildEmbedRenderer wires the renderer it installs, and
// collectEmbeds wires an embed the first time this editor lays it out (a
// parsed, pasted or replayed embed is created without an editor). A call for
// a renderer this editor already wired, under the same NodeID, is a no-op.
func (e *Editor) wireEmbedCallbacks(eb *EmbedNode) {
	embedID := eb.NodeID()
	// wired only ever holds one of the pointer renderers below, so the
	// comparison never meets an uncomparable dynamic type.
	if eb.wiredBy == e && eb.wired != nil && eb.wired == eb.Renderer && eb.wiredID == embedID {
		return
	}
	switch r := eb.Renderer.(type) {
	case *CheckboxEmbedRenderer:
		eb.wiredBy, eb.wired, eb.wiredID = e, r, embedID
		r.OnToggle = func(v bool) { _ = e.SetEmbedAttr(embedID, "checked", v) }
	case *tableEmbedRenderer:
		eb.wiredBy, eb.wired, eb.wiredID = e, r, embedID
		r.OnCommit = func(grid map[string]any) {
			_ = e.SetEmbedAttr(embedID, tableGridAttr, grid)
		}
		r.canEdit = e.Editable
		if r.flavor == nil {
			r.flavor = e.Flavor
			r.table.CellsResized()
		}
		r.follow = e.activateLink
		r.onResize = func() {
			e.invalidateLayout()
			e.Repaint()
		}
		r.onRemove = func() { e.removeTableEmbed(embedID) }
		// Install the exit handler unconditionally so the caret can leave
		// the table however it was entered — a click into a cell focuses
		// the table widget directly, without going through focusEmbed.
		r.SetExitHandler(func(edge EmbedEdge) {
			e.placeCaretAdjacentToEmbed(embedID, edge)
		})
	case *imageEmbedRenderer:
		eb.wiredBy, eb.wired, eb.wiredID = e, r, embedID
		r.cards.follow = e.activateLink
	case *rawEmbedRenderer:
		eb.wiredBy, eb.wired, eb.wiredID = e, r, embedID
		r.frames.follow = e.activateLink
	case *fenceEmbedRenderer:
		eb.wiredBy, eb.wired, eb.wiredID = e, r, embedID
		r.host.commit = func(body string) {
			_ = e.SetEmbedAttr(embedID, fenceBodyAttr, body)
		}
		r.host.follow = e.activateLink
	}
}
