package editors

import (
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
	d.target.SubscribeChanged(func(inputs.ComboChangeEvent) { d.refresh() })
}

// fill seeds the fields for the range the dialog opened on. A caret inside a
// link edits that span; a caret elsewhere inserts; a selected range edits the
// leaves' shared target, if they have one.
func (d *LinkDialog) fill() {
	e := d.editor
	d.Title = "Insert link"
	d.oldTarget = ""
	if span, ok := e.LinkSpanAt(d.linkRange.Focus); ok && d.linkRange.IsCollapsed() {
		d.Title = "Edit link"
		d.oldTarget = span.Target
		d.text.SetText(span.Text)
		d.target.SetValue(span.Target)
		d.inserting = false
		d.remove.SetVisible(true)
		d.remove.SetEnabled(true)
		d.open.SetVisible(true)
		d.open.SetEnabled(true)
	} else if d.linkRange.IsCollapsed() {
		d.text.SetText("")
		d.target.SetValue("")
		d.inserting = true
		d.remove.SetVisible(false)
		d.remove.SetEnabled(false)
		d.open.SetVisible(false)
		d.open.SetEnabled(false)
	} else {
		text, target := selectionLinkFields(e.Doc, d.linkRange)
		d.Title = "Insert link"
		if target != "" {
			d.Title = "Edit link"
		}
		d.oldTarget = target
		d.text.SetText(text)
		d.target.SetValue(target)
		d.inserting = target == ""
		show := target != ""
		d.remove.SetVisible(show)
		d.remove.SetEnabled(show)
		d.open.SetVisible(show)
		d.open.SetEnabled(show)
	}
	d.refresh()
}

// refresh re-derives Apply's enabled state and the notice from the fields.
func (d *LinkDialog) refresh() {
	target := d.target.Value()
	d.apply.SetEnabled(target != "" || !d.inserting)
	if d.editor == nil {
		d.notice.SetVisible(false)
		return
	}
	// A broken target is a warning, never a block: the riki wiki saves
	// broken links too and only flags them.
	if checker, ok := flavorLinkSource(d.editor.Flavor).(LinkChecker); ok && target != "" {
		if msg := checker.CheckLink(target); msg != "" {
			d.notice.SetSeverity(inputs.NoticeWarning)
			d.notice.SetBody(msg)
			d.notice.SetVisible(true)
			return
		}
	}
	d.notice.SetVisible(false)
}

// applyLink writes the fields as one link edit over the captured range.
func (d *LinkDialog) applyLink() {
	if d.editor == nil {
		d.Close()
		return
	}
	if d.editor.SetLink(d.linkRange, d.text.Text(), d.target.Value()) || d.target.Value() == "" {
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
	// AllChildren, not Children: the fields live in the dialog's Content and
	// its action band, which Children doesn't walk.
	for _, root := range d.Dialog.AllChildren() {
		if w := findWidget(root, d.ID()+suffix); w != nil {
			return w
		}
	}
	panic("link dialog: Build declares no child " + d.ID() + suffix)
}

// findWidget returns the widget whose ID is id in w's subtree, or nil.
func findWidget(w core.Widget, id string) core.Widget {
	if w == nil {
		return nil
	}
	if w.ID() == id {
		return w
	}
	for _, c := range w.Children() {
		if found := findWidget(c, id); found != nil {
			return found
		}
	}
	return nil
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
	if sharedLinkTitle(children, si, ei) == "" && !sameLinkURL(children, si, ei) {
		return rangePlainText(children, si, so, ei, eo), ""
	}
	url, _ := children[si].Attr("linkURL").(string)
	return rangePlainText(children, si, so, ei, eo), url
}

// sameLinkURL reports whether every leaf between si and ei carries the same
// non-empty linkURL. sharedLinkTitle needs a title too, and a link without one
// still pre-fills its target.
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
	w, h := e.rootSize()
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
