package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
)

// LinkDialog edits one markdown link: its text, its target (with page
// suggestions), and whether it exists at all.
//
// **invariant:** it edits exactly the range it was opened for
// (linkRange), reading the fields' live values only at Apply / Remove /
// Open time; a target the host's LinkChecker flags never blocks Apply.
type LinkDialog struct {
	*dialogs.Dialog

	editor *Editor
	// linkRange is the editor selection captured when the dialog opened.
	// A caret inside a link edits that span; the range itself is what
	// SetLink / Unlink receive, so later caret moves can't retarget it.
	linkRange Range
	// oldTarget is the link's destination at open time. Open follows it
	// rather than the field, which the user may have edited meanwhile.
	oldTarget string
	// inserting is true when the range held no link: Apply then inserts and
	// an empty target is a no-op, so Apply stays disabled until one is typed.
	inserting bool
	// choosing is true while the arrow keys are on a suggestion of the open
	// list, so that Enter picks it instead of applying the typed address.
	choosing bool

	notice *inputs.Notice
	text   *inputs.TextInput
	target *inputs.ComboBox
	remove *inputs.Button
	open   *inputs.Button
	cancel *inputs.Button
	apply  *inputs.Button
}

// NewLinkDialog builds an empty link dialog. Hosts use OpenLinkDialog, which
// binds it to the editor's selection and fills the fields.
func NewLinkDialog(id string) *LinkDialog {
	d := &LinkDialog{Dialog: dialogs.NewDialog(id)}
	d.Title = "Insert link"
	d.Build()
	d.wire()
	return d
}

// OpenForShot opens the dialog for a picture tool at the resting open
// frame. It delegates to the embedded Dialog's Show, the same call live
// code uses.
func (d *LinkDialog) OpenForShot(screenW, screenH int) {
	d.Dialog.Show(screenW, screenH)
}

var _ catalog.ShotOpener = (*LinkDialog)(nil)

// wire resolves the controls Build declared and connects them to the editor.
// Kept out of Build so the glimmer file stays a pure tree declaration, and
// done by id so a rewritten Build can't silently leave a control unwired.
func (d *LinkDialog) wire() {
	d.notice = d.child(".notice").(*inputs.Notice)
	d.text = d.child(".text").(*inputs.TextInput)
	d.target = d.child(".target").(*inputs.ComboBox)
	d.remove = d.child(".remove").(*inputs.Button)
	d.open = d.child(".open").(*inputs.Button)
	d.cancel = d.child(".cancel").(*inputs.Button)
	d.apply = d.child(".apply").(*inputs.Button)
	d.apply.SubscribeClicked(d.applyLink)
	d.remove.SubscribeClicked(d.removeLink)
	d.open.SubscribeClicked(d.openLink)
	d.cancel.SubscribeClicked(d.Close)
	d.text.SubscribeSubmitted(d.apply.TriggerClick)
	// The combo's Changed covers a picked suggestion and the clear button; its
	// field's covers typing, which the combo commits only when it is left.
	d.target.SubscribeChanged(func(inputs.ComboChangeEvent) { d.follow() })
	field := d.target.Trigger()
	field.SubscribeChanged(func(string) { d.follow() })
	// The combo highlights its first match while the user types, and its Enter
	// would swap the typed address for that. Here the typed address comes before
	// the matches: Enter applies it, and the first arrow key goes to the match
	// that is highlighted already.
	key := field.OnKeyDown
	field.OnKeyDown = func(ev *core.KeyEvent) {
		listed := d.target.Expanded()
		arrow := ev.Key == core.KeyArrowDown || ev.Key == core.KeyArrowUp
		switch {
		case ev.Key == core.KeyEnter && !(listed && d.choosing):
			d.target.Collapse()
			d.apply.TriggerClick()
			ev.Handled = true
		case arrow && listed && !d.choosing:
			d.choosing = true
			ev.Handled = true
		default:
			d.choosing = d.choosing || arrow
			key(ev)
			if ev.Key == core.KeyEscape && listed {
				d.follow() // the old address is back, which publishes nothing
			}
		}
	}
}

// follow refreshes the dialog for an address that changed. A closed dialog is
// losing the focus and has nothing left to say.
func (d *LinkDialog) follow() {
	d.choosing = false
	if d.IsOpen() {
		d.refresh()
	}
}

// address is the target as the field shows it, without spaces around it. It is
// not the combo's Value, which follows typing only once the field is left.
func (d *LinkDialog) address() string {
	return strings.TrimSpace(d.target.Trigger().Text())
}

// fill seeds the fields for the range the dialog opened on. A caret inside a
// link edits that span; a caret elsewhere inserts; a selected range edits the
// leaves' shared target, if they have one.
func (d *LinkDialog) fill() {
	e := d.editor
	var text, target string
	editing := false
	if !d.linkRange.IsCollapsed() {
		text, target = selectionLinkFields(e.Doc, d.linkRange)
		editing = target != ""
	} else if span, ok := e.LinkSpanAt(d.linkRange.Focus); ok {
		text, target = span.Text, span.Target
		editing = true
	}
	d.Title = "Insert link"
	if editing {
		d.Title = "Edit link"
	}
	d.oldTarget = target
	d.inserting = !editing
	d.text.SetText(text)
	d.target.SetValue(target)
	for _, b := range []*inputs.Button{d.remove, d.open} {
		b.SetVisible(editing)
		b.SetEnabled(editing)
	}
	d.refresh()
}

// refresh re-derives Apply's enabled state and the notice from the fields.
func (d *LinkDialog) refresh() {
	target := d.address()
	d.apply.SetEnabled(target != "" || !d.inserting)
	// A broken target is a warning, never a block: the riki wiki saves
	// broken links too and only flags them.
	msg := ""
	if d.editor != nil && target != "" {
		if checker, ok := flavorLinkSource(d.editor.Flavor).(LinkChecker); ok {
			msg = checker.CheckLink(target)
		}
	}
	if msg != "" {
		d.notice.SetBody(msg)
	}
	d.notice.SetVisible(msg != "")
}

// applyLink writes the fields as one link edit over the captured range.
func (d *LinkDialog) applyLink() {
	if d.editor == nil {
		d.Close()
		return
	}
	target := d.address()
	if d.editor.SetLink(d.linkRange, d.text.Text(), target) || target == "" {
		d.Close()
	}
}

// removeLink drops the link keeping its text, then closes.
func (d *LinkDialog) removeLink() {
	if d.editor == nil {
		d.Close()
		return
	}
	d.editor.Unlink(d.linkRange.Focus)
	d.Close()
}

// openLink follows the destination the link had when the dialog opened, so
// editing the field first doesn't change where Open goes.
func (d *LinkDialog) openLink() {
	d.Close()
	if d.editor != nil {
		d.editor.activateLink(linkAddress(d.oldTarget))
	}
}

// child returns the dialog's descendant with the id suffix (e.g. ".target"),
// panicking when Build no longer declares it: a missing control is a wiring
// bug, not a state to handle.
func (d *LinkDialog) child(suffix string) core.Widget {
	if w := core.FindByID(d, d.ID()+suffix); w != nil {
		return w
	}
	panic("link dialog: Build declares no child " + d.ID() + suffix)
}

// selectionLinkFields returns the plain text and the shared target of the
// non-collapsed range r, computed with the same helpers SetLink uses so the
// dialog pre-fills exactly what applying it would produce: the target is the
// leaves' shared non-empty linkURL ("" when they differ), and the text is the
// selected runes.
func selectionLinkFields(doc Node, r Range) (text, target string) {
	parent, ia := FindParent(doc, r.Anchor.NodeID)
	_, ib := FindParent(doc, r.Focus.NodeID)
	if parent == nil || ib < 0 {
		return "", ""
	}
	si, ei := ia, ib
	so, eo := r.Anchor.Offset, r.Focus.Offset
	if si > ei || (si == ei && so > eo) {
		si, ei = ei, si
		so, eo = eo, so
	}
	children := parent.Children()
	si, so, ei, eo, ok := prepareLinkRange(children, si, so, ei, eo)
	if !ok {
		return "", ""
	}
	if !sameLinkURL(children, si, ei) {
		return rangePlainText(children, si, so, ei, eo), ""
	}
	url, _ := children[si].Attr("linkURL").(string)
	return rangePlainText(children, si, so, ei, eo), url
}

// sameLinkURL reports whether every leaf between si and ei carries the same
// non-empty linkURL.
func sameLinkURL(children []Node, si, ei int) bool {
	if si < 0 || ei >= len(children) || si > ei {
		return false
	}
	url, _ := children[si].Attr("linkURL").(string)
	if url == "" {
		return false
	}
	for j := si + 1; j <= ei; j++ {
		u, _ := children[j].Attr("linkURL").(string)
		if u != url {
			return false
		}
	}
	return true
}

// OpenLinkDialog opens the link dialog on the current selection, with focus in
// the Link to field. It returns false and opens nothing when the selection
// can't hold a link (a table, an image, inline code, a range across blocks, a
// read-only editor) or the editor has no laid-out size yet to place the modal
// against.
func (e *Editor) OpenLinkDialog() bool {
	if e.linkDialog != nil {
		e.linkDialog.Close()
		e.linkDialog = nil
	}
	if !e.CanLink(e.Selection) {
		return false
	}
	w, h := dialogs.ScreenOf(e)
	if w == 0 || h == 0 {
		return false
	}
	d := NewLinkDialog("link-dialog")
	d.editor = e
	d.linkRange = e.Selection
	d.fill()
	if src := flavorLinkSource(e.Flavor); src != nil {
		d.target.SetQuerySource(&linkSuggestionSource{src: src})
	}
	d.Show(w, h)
	dispatch.SetFocus(d.target.Trigger())
	e.linkDialog = d
	return true
}

// linkSuggestionSource adapts a LinkSource to the target ComboBox's query
// seam. The host answers synchronously from memory, so Query calls done at
// once and offset is ignored: the combo always wants the head of the list.
//
// **invariant:** Query calls done exactly once, synchronously, with at most
// limit items; Changes is a publisher that never fires.
type linkSuggestionSource struct {
	src     LinkSource
	changes core.Publisher[data.Change[string]]
}

// suggestionLimit caps how many targets one query asks for, so a host that
// ignores the limit can't flood the dropdown.
const suggestionLimit = 50

func (s *linkSuggestionSource) Query(filter string, offset, limit int, done func(data.Page[string], error)) {
	n := limit
	if n > suggestionLimit {
		n = suggestionLimit
	}
	suggestions := s.src.SuggestLinks(filter, n)
	items := make([]string, 0, len(suggestions))
	for _, sug := range suggestions {
		items = append(items, sug.Target)
	}
	if n >= 0 && len(items) > n {
		items = items[:n]
	}
	done(data.Page[string]{Items: items, Total: len(items)}, nil)
}

func (s *linkSuggestionSource) Changes() *core.Publisher[data.Change[string]] {
	// The zero Publisher is a working broadcast point that never fires:
	// the host's memory-backed suggestions have no change feed.
	return &s.changes
}
