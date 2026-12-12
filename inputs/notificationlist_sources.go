package inputs

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// NoticeData is the plain data behind one Notice: everything a caller
// supplies to Post/Set without building a widget.
type NoticeData struct {
	Title       string
	Body        string
	Icon        string
	Severity    NoticeSeverity
	ActionLabel string
	ActionURL   string
	Meta        string
	Unread      bool
	Dismissible bool
}

// noticeKind tags where a synthesized Row came from, stashed under
// noticeKindKey in Row.Record so Stack/Toasts and dismiss routing can tell
// an authored or posted row apart from a bound source row without a
// separate parallel index.
type noticeKind int

const (
	noticeKindBound noticeKind = iota
	noticeKindAuthored
	noticeKindPosted
)

const (
	noticeKindKey   = "__notice_kind"
	noticeWidgetKey = "__notice_widget"
)

// noticeSeverityStr/noticeSeverityFromStr map NoticeSeverity to and from the
// same string vocabulary notificationlist.go's severityIcon/severityToken
// already switch on ("info"/"success"/"warning"/"error"), so authored and
// posted rows render through the List layout's existing cell builders
// unchanged.
func noticeSeverityStr(s NoticeSeverity) string {
	switch s {
	case NoticeSuccess:
		return "success"
	case NoticeWarning:
		return "warning"
	case NoticeError:
		return "error"
	default:
		return "info"
	}
}

func noticeSeverityFromStr(s string) NoticeSeverity {
	switch s {
	case "success":
		return NoticeSuccess
	case "warning":
		return NoticeWarning
	case "error":
		return NoticeError
	default:
		return NoticeInfo
	}
}

// postedNotice is one item posted through Post/Set: plain data plus the
// generated key Post returns.
type postedNotice struct {
	key  string
	data NoticeData
}

// authoredNotice pairs an authored *Notice widget with the id it was added
// under, so RemoveNotice can find it again.
type authoredNotice struct {
	widget *Notice
}

// rowFromData builds a Row from nd under kind, keyed by key, for the
// field names n is configured with. Used for both authored (data read live
// off the widget) and posted items.
func (n *NotificationList) rowFromData(key string, nd NoticeData, kind noticeKind, widget *Notice) Row {
	rec := map[string]any{
		n.TitleField:       nd.Title,
		n.BodyField:        nd.Body,
		n.SeverityField:    noticeSeverityStr(nd.Severity),
		n.IconField:        nd.Icon,
		n.ActionLabelField: nd.ActionLabel,
		n.ActionURLField:   nd.ActionURL,
		n.ScopeField:       "",
		noticeKindKey:      kind,
	}
	if !nd.Unread {
		rec[n.ReadField] = clock.Now()
	}
	if widget != nil {
		rec[noticeWidgetKey] = widget
	}
	return Row{
		Key:    RowKey(key),
		Label:  nd.Title,
		Detail: nd.Body,
		Record: rec,
	}
}

// noticeDataFromRow recovers the NoticeData a Row carries, reading back
// through the same field names — the inverse of rowFromData, used by
// Stack/Toasts to build a *Notice from a bound-source row.
func (n *NotificationList) noticeDataFromRow(row Row) NoticeData {
	rec := row.Record
	return NoticeData{
		Title:       notificationStr(rec[n.TitleField]),
		Body:        notificationStr(rec[n.BodyField]),
		Icon:        notificationStr(rec[n.IconField]),
		Severity:    noticeSeverityFromStr(notificationStr(rec[n.SeverityField])),
		ActionLabel: notificationStr(rec[n.ActionLabelField]),
		ActionURL:   notificationStr(rec[n.ActionURLField]),
		Unread:      n.isUnread(&TreeNode{Record: rec}),
		Dismissible: true,
	}
}

// noticeRowOrigin reports the kind and (for authored rows) the backing
// widget a Row's Record carries.
func noticeRowOrigin(row Row) (noticeKind, *Notice) {
	kind, _ := row.Record[noticeKindKey].(noticeKind)
	widget, _ := row.Record[noticeWidgetKey].(*Notice)
	return kind, widget
}

// listSource is a data.PagedSource[Row] over a live []Row slice rebuilt by
// get on every call — the adapter shape for the authored and posted parts
// of the three-source Concat, each too small to warrant real paging.
type listSource struct {
	get     func() []Row
	changes core.Publisher[Change]
}

func (s *listSource) Changes() *core.Publisher[Change] { return &s.changes }

func (s *listSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if done == nil {
		return
	}
	if parent != "" {
		done(Page{Total: 0}, nil)
		return
	}
	rows := s.get()
	total := len(rows)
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
	done(Page{Items: rows[offset:end], Total: total}, nil)
}

// concatDataSource adapts a *data.Concat[Row] to the inputs.DataSource the
// Tree expects: Columns returns nil (the fixed grid applyColumns installs
// is never replaced by a source's layout).
type concatDataSource struct {
	*data.Concat[Row]
}

func (concatDataSource) Columns() []TreeColumn { return nil }

// Reload forwards to every part that supports it (the bound source's
// NotificationWriter path reaches it through n.feed, which also clears its
// locally-dismissed-hide set on the resulting ChangeReload). Each part
// republishes through the embedded Concat's Changes(), which the Tree is
// already subscribed to via SetSource.
func (s concatDataSource) Reload() {
	for _, p := range s.Concat.Parts {
		if r, ok := p.(interface{ Reload() }); ok {
			r.Reload()
		}
	}
}

// Poll drains every part that is a Poller, so a backgrounded bound source
// still delivers on the UI goroutine through the Tree's per-frame drain.
func (s concatDataSource) Poll() {
	for _, p := range s.Concat.Parts {
		if poller, ok := p.(Poller); ok {
			poller.Poll()
		}
	}
}

// rebuildConcat reconstructs the three-part Concat (authored, posted,
// bound) and re-feeds whichever presentation is active: the List layout's
// Tree, or the Stack/Toasts widget rebuild.
func (n *NotificationList) rebuildConcat() {
	authored := &listSource{get: func() []Row {
		rows := make([]Row, 0, len(n.authoredItems))
		for _, a := range n.authoredItems {
			w := a.widget
			rows = append(rows, n.rowFromData(w.ID(), NoticeData{
				Title: w.Title, Body: w.Body, Icon: w.Icon, Severity: w.Severity,
				ActionLabel: w.ActionLabel, ActionURL: w.ActionURL, Meta: w.Meta,
				Unread: w.Unread, Dismissible: w.Dismissible,
			}, noticeKindAuthored, w))
		}
		return rows
	}}
	posted := &listSource{get: func() []Row {
		rows := make([]Row, 0, len(n.postedItems))
		for _, p := range n.postedItems {
			rows = append(rows, n.rowFromData(p.key, p.data, noticeKindPosted, nil))
		}
		return rows
	}}
	var bound data.PagedSource[Row]
	if n.feed != nil {
		bound = n.feed
	}
	n.concat = data.NewConcat[Row](authored, posted, bound)
	switch n.ListLayout {
	case NotificationListLayoutList:
		if n.tree != nil {
			n.tree.SetSource(concatDataSource{n.concat})
			n.applyColumns()
		}
	default:
		n.rebuildStackChildren()
	}
}

// AddNotice adds an authored *Notice — a host's static item, declared
// in code the way AlertGroup.AddAlert declares a static *Alert. Its
// StyleRole is tagged "Notice" so the list's Descendants rules style it.
func (n *NotificationList) AddNotice(w *Notice) *Notice {
	if w == nil {
		return nil
	}
	w.StyleRole = "Notice"
	n.styleNotice(w)
	n.authoredItems = append(n.authoredItems, authoredNotice{widget: w})
	n.rebuildConcat()
	n.Repaint()
	return w
}

// RemoveNotice detaches an authored *Notice.
func (n *NotificationList) RemoveNotice(w *Notice) {
	for i, a := range n.authoredItems {
		if a.widget == w {
			n.authoredItems = append(n.authoredItems[:i], n.authoredItems[i+1:]...)
			n.rebuildConcat()
			n.Repaint()
			return
		}
	}
}

// Post adds nd as a posted item and returns its generated key. Posted
// items sit after authored children and before the bound source in the
// concatenated order.
func (n *NotificationList) Post(nd NoticeData) string {
	n.postKeySeq++
	key := fmt.Sprintf("post-%d", n.postKeySeq)
	n.postedItems = append(n.postedItems, postedNotice{key: key, data: nd})
	n.rebuildConcat()
	n.Repaint()
	return key
}

// Remove detaches the posted item with key. No-op for an unknown key or a
// key naming an authored/bound row.
func (n *NotificationList) Remove(key string) {
	for i, p := range n.postedItems {
		if p.key == key {
			n.postedItems = append(n.postedItems[:i], n.postedItems[i+1:]...)
			n.rebuildConcat()
			n.Repaint()
			return
		}
	}
}

// Clear detaches every posted item (authored children and the bound source
// are untouched).
func (n *NotificationList) Clear() {
	if len(n.postedItems) == 0 {
		return
	}
	n.postedItems = nil
	n.rebuildConcat()
	n.Repaint()
}

// ── Single-message methods: a lone banner reads like one ────────────────

// Set replaces every posted item with exactly one, so a NotificationList
// used as a single banner always has at most one posted message.
func (n *NotificationList) Set(nd NoticeData) {
	n.postedItems = []postedNotice{{key: "post-single", data: nd}}
	n.rebuildConcat()
	n.Repaint()
}

func (n *NotificationList) showSingle(severity NoticeSeverity, msg string) {
	n.Set(NoticeData{Body: msg, Severity: severity, Dismissible: true})
	n.Show()
}

// ShowInfo/ShowSuccess/ShowWarning/ShowError set the single posted message
// to msg at that severity and open the list.
func (n *NotificationList) ShowInfo(msg string)    { n.showSingle(NoticeInfo, msg) }
func (n *NotificationList) ShowSuccess(msg string) { n.showSingle(NoticeSuccess, msg) }
func (n *NotificationList) ShowWarning(msg string) { n.showSingle(NoticeWarning, msg) }
func (n *NotificationList) ShowError(msg string)   { n.showSingle(NoticeError, msg) }

// singlePosted returns the one posted item Set/ShowX/SetBody/SetTitle/
// SetSeverity maintain, creating it when there is none.
func (n *NotificationList) singlePosted() *postedNotice {
	if len(n.postedItems) == 0 {
		n.postedItems = []postedNotice{{key: "post-single", data: NoticeData{Dismissible: true}}}
	}
	return &n.postedItems[0]
}

// SetBody edits the single posted item's body, creating it when there is
// none.
func (n *NotificationList) SetBody(msg string) {
	n.singlePosted().data.Body = msg
	n.rebuildConcat()
	n.Repaint()
}

// SetTitle edits the single posted item's title, creating it when there is
// none.
func (n *NotificationList) SetTitle(title string) {
	n.singlePosted().data.Title = title
	n.rebuildConcat()
	n.Repaint()
}

// SetSeverity edits the single posted item's severity, creating it when
// there is none.
func (n *NotificationList) SetSeverity(s NoticeSeverity) {
	n.singlePosted().data.Severity = s
	n.rebuildConcat()
	n.Repaint()
}

// BodyText reads the message the list shows: the single posted item's body,
// or, with nothing posted, the first authored Notice's ("" when neither).
func (n *NotificationList) BodyText() string {
	if len(n.postedItems) > 0 {
		return n.postedItems[0].data.Body
	}
	// Nothing posted: the message is the first authored Notice, the form a
	// .glimmer.go file declares a list's designed copy in.
	for _, a := range n.authoredItems {
		if a.widget != nil {
			return a.widget.BodyText()
		}
	}
	return ""
}

// ── Whole-list visibility (Alert's Open/Show/Hide model) ─────────────────

// Show makes the list visible.
func (n *NotificationList) Show() {
	if n.Open {
		return
	}
	n.Open = true
	n.Repaint()
}

// Hide collapses the list to zero size. Mirrors Alert.Hide.
func (n *NotificationList) Hide() {
	if !n.Open {
		return
	}
	n.Open = false
	n.Repaint()
}

// SubscribeClosed registers fn for the nullary Closed signal, published
// alongside Dismissed whenever any item (authored, posted, or a bound
// source row) is closed by the person — the signal a single-banner caller
// subscribes to.
func (n *NotificationList) SubscribeClosed(fn func()) func() {
	return n.closedSig.Subscribe(func(struct{}) { fn() })
}

// styleNotice applies the list's retained Descendants rules (role
// "Notice") to w, and its Surface field unless the List layout forces
// NoticeRow.
func (n *NotificationList) styleNotice(w *Notice) {
	w.Surface = n.effectiveNoticeSurface()
	if len(n.descendantRules) > 0 {
		_ = applyNoticeDescendantRules(w, n.descendantRules)
	}
}

// applyNoticeDescendantRules applies every rule matching w's StyleRole
// ("Notice") directly to w, through the Notice catalog entry's FieldSpecs
// — catalog.ApplyDescendantStyles only walks a root's DESCENDANTS, so a
// Notice styling itself (rather than a child it owns) applies the matching
// rules straight to itself via catalog.ApplyFields instead.
func applyNoticeDescendantRules(w *Notice, rules []catalog.DescendantRule) error {
	role := w.StyleRole
	if role == "" {
		return nil
	}
	wdef, ok := catalog.Get("Notice")
	if !ok {
		return nil
	}
	specs := wdef.AllFields()
	for _, r := range rules {
		if r.Role != role || r.Base != "Notice" {
			continue
		}
		if err := catalog.ApplyFields(w, specs, r.Overrides); err != nil {
			return err
		}
	}
	return nil
}

// effectiveNoticeSurface is the Surface the active Layout imposes: List
// always forces the flat Row surface; Stack/Toasts use the field as set.
func (n *NotificationList) effectiveNoticeSurface() NoticeSurface {
	if n.ListLayout == NotificationListLayoutList {
		return NoticeRow
	}
	return n.Surface
}
