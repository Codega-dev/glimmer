package inputs

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var (
	errNoticeNoRow = errors.New("no such notice row")
	errNoticeBoom  = errors.New("boom")
)

// fakeNoticeSource is a NotificationList feed double: a DataSource serving
// field-map rows plus the NotificationWriter seam, with an injectable write
// failure.
type fakeNoticeSource struct {
	items     []map[string]any
	updateErr error
	updated   []RowKey
	changes   core.Publisher[Change]
}

func (s *fakeNoticeSource) Columns() []TreeColumn { return nil }

func (s *fakeNoticeSource) Changes() *core.Publisher[Change] { return &s.changes }

func (s *fakeNoticeSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if done == nil {
		return
	}
	if parent != "" {
		done(Page{Total: 0}, nil)
		return
	}
	rows := make([]Row, 0, len(s.items))
	for _, m := range s.items {
		rows = append(rows, noticeRow(m))
	}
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

func (s *fakeNoticeSource) Reload() {
	s.changes.Publish(Change{Kind: ChangeReload, Parent: ""})
}

func (s *fakeNoticeSource) UpdateNotification(key RowKey, fields map[string]any) error {
	if s.updateErr != nil {
		return s.updateErr
	}
	for _, m := range s.items {
		if RowKey(notificationStr(m["id"])) != key {
			continue
		}
		for f, v := range fields {
			m[f] = v
		}
		s.updated = append(s.updated, key)
		row := noticeRow(m)
		s.changes.Publish(Change{Kind: ChangeUpdate, Key: key, Item: &row})
		return nil
	}
	return errNoticeNoRow
}

// noticeRow maps a field map onto a Tree Row with omni's default keys.
func noticeRow(m map[string]any) Row {
	return Row{
		Key:    RowKey(notificationStr(m["id"])),
		Label:  notificationStr(m["title"]),
		Detail: notificationStr(m["body"]),
		Record: m,
	}
}

func noticeItem(id, title, body, severity string, created time.Time, extra map[string]any) map[string]any {
	m := map[string]any{
		"id":         id,
		"title":      title,
		"body":       body,
		"severity":   severity,
		"created_at": created,
		"scope":      "user",
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// findLabelText walks the widget subtree for a Label showing want.
func findLabelText(w core.Widget, want string) *Label {
	if l, ok := w.(*Label); ok && l.Text == want {
		return l
	}
	for _, ch := range w.Children() {
		if got := findLabelText(ch, want); got != nil {
			return got
		}
	}
	return nil
}

// findChip walks the subtree for a Chip showing want.
func findChip(w core.Widget, want string) *Chip {
	if c, ok := w.(*Chip); ok && c.Text == want {
		return c
	}
	for _, ch := range w.Children() {
		if got := findChip(ch, want); got != nil {
			return got
		}
	}
	return nil
}

// findIconLabel walks the subtree for a Label with the given IconName.
func findIconLabel(w core.Widget, icon string) *Label {
	if l, ok := w.(*Label); ok && l.IconName == icon {
		return l
	}
	for _, ch := range w.Children() {
		if got := findIconLabel(ch, icon); got != nil {
			return got
		}
	}
	return nil
}

func noticeNode(t *testing.T, n *NotificationList, key string) *TreeNode {
	t.Helper()
	for _, node := range n.tree.VisibleNodes() {
		if n.tree.RowKeyOf(node) == RowKey(key) {
			return node
		}
	}
	t.Fatalf("row %q not visible", key)
	return nil
}

func feedFixture(t *testing.T, now time.Time, items ...map[string]any) (*NotificationList, *fakeNoticeSource) {
	t.Helper()
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	src := &fakeNoticeSource{items: items}
	n.SetSource(src)
	n.Update()
	_ = now
	return n, src
}

func TestNotificationList_RendersRowsFromSliceSource(t *testing.T) {
	cellTemplateTheme(t)
	created := time.Now().Add(-3 * time.Minute)
	items := []map[string]any{
		noticeItem("n1", "Server rebooted", "The server came back clean.", "warning", created, map[string]any{
			"action_label": "View",
			"action_url":   "#/feed",
			"scope":        "server",
		}),
		noticeItem("n2", "Build passed", "", "success", created, nil),
	}
	n := NewNotificationList("feed")
	n.SetSource(&SliceSource[map[string]any]{
		Items: items,
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	})
	n.Update()

	if got := len(n.tree.VisibleNodes()); got != 2 {
		t.Fatalf("visible rows = %d, want 2", got)
	}
	node := noticeNode(t, n, "n1")
	body := n.tree.cellFor(node, notificationBodyCol)
	if body == nil {
		t.Fatal("body cell is nil")
	}
	if findLabelText(body, "Server rebooted") == nil {
		t.Error("body cell has no headline label")
	}
	if findLabelText(body, "The server came back clean.") == nil {
		t.Error("body cell has no detail label")
	}
	wantTime := formatRelativeTime(time.Now(), created)
	if findLabelText(body, wantTime) == nil {
		t.Errorf("body cell has no time label %q", wantTime)
	}
	if findIconLabel(body, "warning") == nil {
		t.Error("body cell has no warning severity icon")
	}
	if findLabelText(body, "●") == nil {
		t.Error("unread row has no unread dot")
	}
	if findChip(body, "Server") == nil {
		t.Error("server-scoped row has no scope chip")
	}
	btn, ok := n.tree.cellFor(node, notificationActionCol).(*Button)
	if !ok {
		t.Fatalf("action cell = %T, want *Button", n.tree.cellFor(node, notificationActionCol))
	}
	if btn.Text != "View" {
		t.Errorf("action button text = %q, want View", btn.Text)
	}
}

func TestNotificationList_EmptyActionLabelHidesButton(t *testing.T) {
	n, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "No action", "Nothing to do.", "info", time.Now(), nil))
	node := noticeNode(t, n, "n1")
	if cell := n.tree.cellFor(node, notificationActionCol); cell != nil {
		t.Errorf("action cell = %T, want nil for an empty action label (no disabled button)", cell)
	}
}

func TestNotificationList_MarkReadWritesThroughSliceSource(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	items := []map[string]any{
		noticeItem("n1", "Hello", "World.", "info", time.Now(), nil),
	}
	n.SetSource(&SliceSource[map[string]any]{
		Items: items,
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	})
	n.Update()

	node := noticeNode(t, n, "n1")
	n.MarkRead(n.tree.rowSnapshot(node))
	if _, ok := notificationTime(items[0]["read_at"]); !ok {
		t.Error("SliceSource item has no read_at after MarkRead: write did not go through the source")
	}
	// The source's ChangeUpdate carried the state back; the dot is gone.
	n.Update()
	if dot := findLabelText(n.tree.cellFor(noticeNode(t, n, "n1"), notificationBodyCol), "●"); dot != nil && dot.IsVisible() {
		t.Error("read row still shows the unread dot")
	}
	// Reading twice keeps the row read.
	n.MarkRead(n.tree.rowSnapshot(noticeNode(t, n, "n1")))
	if dot := findLabelText(n.tree.cellFor(noticeNode(t, n, "n1"), notificationBodyCol), "●"); dot != nil && dot.IsVisible() {
		t.Error("read row still shows the unread dot after a second MarkRead")
	}
}

// fakeNoticeHost is a nav.PageHost double with stable page ids.
type fakeNoticeHost struct {
	pages  []core.Widget
	active int
	change core.Publisher[int]
}

func (h *fakeNoticeHost) PageCount() int { return len(h.pages) }
func (h *fakeNoticeHost) PageAt(i int) core.Widget {
	if i < 0 || i >= len(h.pages) {
		return nil
	}
	return h.pages[i]
}
func (h *fakeNoticeHost) Active() int { return h.active }
func (h *fakeNoticeHost) Select(i int) {
	if i < 0 || i >= len(h.pages) || i == h.active {
		return
	}
	h.active = i
	h.change.Publish(i)
}
func (h *fakeNoticeHost) SubscribePageChanged(fn func(int)) func() {
	return h.change.Subscribe(fn)
}

// fakeNoticeHistory records app-URL history pushes for the router.
type fakeNoticeHistory struct {
	pushed []string
}

func (f *fakeNoticeHistory) Current() string                     { return "" }
func (f *fakeNoticeHistory) Push(url string)                     { f.pushed = append(f.pushed, url) }
func (f *fakeNoticeHistory) Replace(url string)                  {}
func (f *fakeNoticeHistory) OnChange(fn func(url string)) func() { return func() {} }

func installNoticeRouter(t *testing.T) (*fakeNoticeHost, *fakeNoticeHistory) {
	t.Helper()
	other := NewLabel("other", "other")
	feed := NewLabel("feed-page", "feed")
	other.SetSelf(other)
	feed.SetSelf(feed)
	h := &fakeNoticeHost{pages: []core.Widget{other, feed}, active: 0}
	h.pages[0].SetParent(nil)
	fh := &fakeNoticeHistory{}
	browser.SetHistory(fh)
	prevD := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	prevR := nav.Default()
	r := nav.New(h)
	nav.SetDefault(r)
	t.Cleanup(func() {
		browser.SetHistory(nil)
		dispatch.SetActiveDispatcher(prevD)
		nav.SetDefault(prevR)
	})
	return h, fh
}

func TestNotificationList_ActionTapPublishesMarksReadAndNavigates(t *testing.T) {
	h, _ := installNoticeRouter(t)
	n, src := feedFixture(t, time.Now(),
		noticeItem("n1", "Deploy done", "All green.", "success", time.Now(), map[string]any{
			"action_label": "View",
			"action_url":   "#/feed-page",
		}))
	node := noticeNode(t, n, "n1")

	var tapped []RowActivated
	n.SubscribeActionTapped(func(ev RowActivated) { tapped = append(tapped, ev) })

	btn, ok := n.tree.cellFor(node, notificationActionCol).(*Button)
	if !ok {
		t.Fatalf("action cell = %T, want *Button", n.tree.cellFor(node, notificationActionCol))
	}
	btn.TriggerClick()

	if len(tapped) != 1 || tapped[0].Node != node {
		t.Fatalf("ActionTapped = %d events, want 1 for the tapped row", len(tapped))
	}
	if len(src.updated) != 1 || src.updated[0] != "n1" {
		t.Errorf("source updates = %v, want [n1]", src.updated)
	}
	if h.Active() != 1 {
		t.Errorf("router did not navigate: active page = %d, want 1", h.Active())
	}
}

func TestNotificationList_ActionTapWithoutRouterStillSignalsAndWrites(t *testing.T) {
	prev := nav.Default()
	nav.SetDefault(nil)
	t.Cleanup(func() { nav.SetDefault(prev) })

	n, src := feedFixture(t, time.Now(),
		noticeItem("n1", "Deploy done", "All green.", "success", time.Now(), map[string]any{
			"action_label": "View",
			"action_url":   "#/feed-page",
		}))
	node := noticeNode(t, n, "n1")
	var tapped int
	n.SubscribeActionTapped(func(RowActivated) { tapped++ })

	n.tree.cellFor(node, notificationActionCol).(*Button).TriggerClick()

	if tapped != 1 {
		t.Errorf("without a router: tapped=%d, want 1 (ErrNoRouter swallowed)", tapped)
	}
	if len(src.updated) != 1 {
		t.Errorf("source updates = %d, want 1 (the write still happens)", len(src.updated))
	}
}

func TestNotificationList_RowClickMarksRead(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	n, src := feedFixture(t, time.Now(),
		noticeItem("n1", "Hello", "World.", "info", time.Now(), nil))
	node := noticeNode(t, n, "n1")

	n.SetBounds(render.Rect{X: 0, Y: 0, W: 480, H: 240})
	n.Layout(n.Bounds())
	body := n.tree.cellFor(node, notificationBodyCol)
	bb := body.Bounds()
	if bb.W <= 0 || bb.H <= 0 {
		t.Fatalf("body cell bounds empty: %+v", bb)
	}
	pt := render.ScreenPoint{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}
	dispatch.ActiveDispatcher().SimulateClick(n, core.MouseButtonLeft, pt, core.Modifiers(0), time.Now())

	if len(src.updated) != 1 {
		t.Errorf("row click source updates = %d, want 1", len(src.updated))
	}
}

func TestNotificationList_DismissWritesThroughAndHides(t *testing.T) {
	n, src := feedFixture(t, time.Now(),
		noticeItem("n1", "Old news", "", "info", time.Now(), nil),
		noticeItem("n2", "Fresh", "", "info", time.Now(), nil))
	node := noticeNode(t, n, "n1")

	var dismissed []RowActivated
	n.SubscribeDismissed(func(ev RowActivated) { dismissed = append(dismissed, ev) })
	n.Dismiss(n.tree.rowSnapshot(node))

	if len(dismissed) != 1 || dismissed[0].Node != node {
		t.Fatalf("Dismissed = %d events, want 1 for the dismissed row", len(dismissed))
	}
	if _, ok := notificationTime(src.items[0]["dismissed_at"]); !ok {
		t.Error("source item has no dismissed_at after Dismiss")
	}
	for _, v := range n.tree.VisibleNodes() {
		if n.tree.RowKeyOf(v) == "n1" {
			t.Fatal("dismissed row is still visible; it hides locally until reload")
		}
	}
	// Reload is the source of truth again: without a hide-dismissed clause
	// the row comes back.
	n.Reload()
	n.Update()
	noticeNode(t, n, "n1")
}

func TestNotificationList_FailedUpdatePublishesNothing(t *testing.T) {
	n, src := feedFixture(t, time.Now(),
		noticeItem("n1", "Hello", "", "info", time.Now(), nil))
	src.updateErr = errNoticeBoom
	node := noticeNode(t, n, "n1")

	var dismissed int
	n.SubscribeDismissed(func(RowActivated) { dismissed++ })
	n.MarkRead(n.tree.rowSnapshot(node))
	n.Dismiss(n.tree.rowSnapshot(node))

	if dismissed != 0 {
		t.Errorf("failed writes published: dismissed=%d, want 0", dismissed)
	}
	if _, ok := src.items[0]["read_at"]; ok {
		t.Error("failed MarkRead left read_at behind")
	}
	if _, ok := src.items[0]["dismissed_at"]; ok {
		t.Error("failed Dismiss left dismissed_at behind")
	}
	noticeNode(t, n, "n1")
}

func TestNotificationList_MarkAllReadTouchesOnlyUnread(t *testing.T) {
	readAt := time.Now().Add(-time.Hour)
	n, src := feedFixture(t, time.Now(),
		noticeItem("n1", "One", "", "info", time.Now(), nil),
		noticeItem("n2", "Two", "", "info", time.Now(), map[string]any{"read_at": readAt}),
		noticeItem("n3", "Three", "", "info", time.Now(), nil))

	n.MarkAllRead()

	if len(src.updated) != 2 {
		t.Fatalf("source updates = %v, want the two unread keys", src.updated)
	}
	for _, k := range src.updated {
		if k == "n2" {
			t.Error("MarkAllRead rewrote the already-read row")
		}
	}
}

func TestNotificationList_MarkedReadPublishesOncePerRow(t *testing.T) {
	n, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "One", "", "info", time.Now(), nil),
		noticeItem("n2", "Two", "", "info", time.Now(), nil))

	var marked []RowActivated
	unsub := n.SubscribeMarkedRead(func(ev RowActivated) { marked = append(marked, ev) })
	defer unsub()

	n.MarkRead(n.tree.rowSnapshot(noticeNode(t, n, "n1")))
	n.Update()
	if len(marked) != 1 || marked[0].Key != "n1" {
		t.Fatalf("MarkRead(n1): MarkedRead = %d events, want 1 for n1", len(marked))
	}

	// Reading an already-read row publishes nothing.
	n.MarkRead(n.tree.rowSnapshot(noticeNode(t, n, "n1")))
	n.Update()
	if len(marked) != 1 {
		t.Fatalf("second MarkRead(n1) published: %d events, want 1", len(marked))
	}

	// MarkAllRead publishes only for the still-unread row.
	n.MarkAllRead()
	n.Update()
	if len(marked) != 2 || marked[1].Key != "n2" {
		t.Fatalf("MarkAllRead: MarkedRead = %+v, want [n1 n2]", marked)
	}
}

func TestNotificationList_EmptyState(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.SetSource(&fakeNoticeSource{})
	n.Update()
	if !n.empty.IsVisible() {
		t.Error("empty feed shows no empty state")
	}
	if got := n.empty.Text; got != "No notifications" {
		t.Errorf("empty text = %q, want No notifications", got)
	}

	n2, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "Hello", "", "info", time.Now(), nil))
	if n2.empty.IsVisible() {
		t.Error("non-empty feed shows the empty state")
	}
}

func TestNotificationList_OverflowFoldingHoldsForTwoActionColumns(t *testing.T) {
	n, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "Hi", "There.", "info", time.Now(), map[string]any{"action_label": "View"}))
	node := noticeNode(t, n, "n1")
	n.tree.SetActionsOverflow(ActionsOverflowNarrow)

	n.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 240})
	n.Layout(n.Bounds())
	if n.tree.ActionsFolded() {
		t.Fatal("a wide list folded its two action buttons; they fit and must stay buttons")
	}
	if btn, ok := n.tree.cellFor(node, notificationActionCol).(*Button); !ok || btn.Text != "View" {
		t.Fatalf("unfolded action cell = %T, want the View button", n.tree.cellFor(node, notificationActionCol))
	}

	n.SetBounds(render.Rect{X: 0, Y: 0, W: 96, H: 240})
	n.Layout(n.Bounds())
	if !n.tree.ActionsFolded() {
		t.Fatal("a narrow list kept both action buttons; they must fold into the kebab")
	}
	actions := n.tree.rowActions(node)
	if len(actions) != 2 {
		t.Fatalf("folded row offers %d actions, want 2 (action + dismiss)", len(actions))
	}
	if actions[0].label != "View" || actions[1].label != "Dismiss" {
		t.Errorf("folded menu labels = %q, want [View Dismiss]", []string{actions[0].label, actions[1].label})
	}
}

func TestNotificationList_RowActionCaseWireReceivesRow(t *testing.T) {
	n, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "Deploy done", "", "success", time.Now(), map[string]any{"action_label": "View"}))
	node := noticeNode(t, n, "n1")

	// The cased-wire spelling: guard on Col, handle Row.
	var got []RowActivated
	n.SubscribeRowAction(func(ev RowActionEvent) {
		if ev.Col == notificationActionCol {
			got = append(got, ev.Row)
		}
	})
	dismissed := 0
	n.SubscribeRowAction(func(ev RowActionEvent) {
		if ev.Col == notificationDismissCol {
			dismissed++
		}
	})
	n.tree.cellFor(node, notificationActionCol).(*Button).TriggerClick()

	if len(got) != 1 || got[0].Node != node || got[0].Key != "n1" {
		t.Fatalf("cased RowAction wire got %+v, want the tapped row", got)
	}
	if dismissed != 0 {
		t.Errorf("action tap leaked into the dismiss case (%d events)", dismissed)
	}
}

func TestNotificationList_CompactHidesDetail(t *testing.T) {
	cellTemplateTheme(t)
	n, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "Hello", "World.", "info", time.Now(), nil))
	node := noticeNode(t, n, "n1")
	if findLabelText(n.tree.cellFor(node, notificationBodyCol), "World.") == nil {
		t.Fatal("Default variant shows no detail line")
	}
	n.SetVariant(NotificationListCompact)
	if findLabelText(n.tree.cellFor(noticeNode(t, n, "n1"), notificationBodyCol), "World.") != nil {
		t.Error("Compact variant still shows the detail line")
	}
	if !n.tree.IsDense() {
		t.Error("Compact variant did not switch the tree to dense rows")
	}
}

func TestNotificationList_CatalogEntry(t *testing.T) {
	w, ok := catalog.Get("NotificationList")
	if !ok {
		t.Fatal("NotificationList is not registered")
	}
	if w.Category != "display" {
		t.Errorf("Category = %q, want display", w.Category)
	}
	if w.Constructor != "NewNotificationList" || w.Qualifier != "inputs" {
		t.Errorf("Constructor/Qualifier = %q/%q, want NewNotificationList/inputs", w.Constructor, w.Qualifier)
	}
	if w.DataShape != catalog.DataShapeNotifications {
		t.Errorf("DataShape = %v, want DataShapeNotifications", w.DataShape)
	}
	inst, ok := w.New("nl").(*NotificationList)
	if !ok {
		t.Fatalf("New returned %T, want *NotificationList", w.New("nl"))
	}
	if inst.ID() != "nl" {
		t.Errorf("id = %q, want nl", inst.ID())
	}
	// The ten field mappings default to omni's column names.
	wantFields := map[string]string{
		"TitleField": "title", "BodyField": "body", "SeverityField": "severity",
		"IconField": "icon", "TimeField": "created_at", "ReadField": "read_at",
		"DismissedField": "dismissed_at", "ActionLabelField": "action_label",
		"ActionURLField": "action_url", "ScopeField": "scope",
	}
	for name, want := range wantFields {
		spec, ok := w.LookupField(name)
		if !ok {
			t.Errorf("no FieldSpec for %q", name)
			continue
		}
		if spec.Default != want {
			t.Errorf("%s default = %v, want %q", name, spec.Default, want)
		}
		if w.Group(name) != "Fields" {
			t.Errorf("%s is in group %q, want Fields (never variant-pinned)", name, w.Group(name))
		}
	}
	// The widget exposes no unread count: no Method or Output may traffic in
	// one. An unread Badge binds a value sink on the same table instead.
	for _, m := range w.Methods {
		if strings.Contains(strings.ToLower(m.Name), "count") || strings.Contains(strings.ToLower(m.Name), "unread") {
			t.Errorf("method %q reads like an unread count, which the list must not offer", m.Name)
		}
	}
	for _, o := range w.Outputs {
		if strings.Contains(strings.ToLower(o.Field), "count") || strings.Contains(strings.ToLower(o.Field), "unread") {
			t.Errorf("output %q reads like an unread count, which the list must not offer", o.Field)
		}
	}
	for _, name := range []string{"ActionTapped", "Dismissed", "MarkedRead", "RowClicked", "Activated", "RowsChanged", "SelectionChanged", "RowAction"} {
		found := false
		for _, s := range w.Signals {
			if s.Name == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no %q signal", name)
		}
	}
	for _, name := range []string{"MarkRead", "Dismiss", "MarkAllRead", "Reload"} {
		found := false
		for _, m := range w.Methods {
			if m.Name == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no %q method", name)
		}
	}
	for _, field := range []string{"selectedRow", "activatedRow", "actionRow"} {
		found := false
		for _, o := range w.Outputs {
			if o.Field == field {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no %q bind output", field)
		}
	}
	// The Variant spec round-trips through SetVariant.
	for _, spec := range w.AllFields() {
		if spec.Name != "Variant" {
			continue
		}
		spec.Set(inst, NotificationListCompact)
		if inst.variant != NotificationListCompact {
			t.Fatal("Variant Set did not switch the widget")
		}
		if spec.Get(inst) != NotificationListCompact {
			t.Fatal("Variant Get did not read back the switch")
		}
		spec.Set(inst, NotificationListDefault)
		return
	}
	t.Fatal("no Variant FieldSpec on NotificationList")
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		in   time.Time
		want string
	}{
		{now.Add(-30 * time.Second), "just now"},
		{now.Add(30 * time.Second), "just now"},
		{now.Add(-3 * time.Minute), "3m"},
		{now.Add(-2 * time.Hour), "2h"},
		{now.Add(-30 * time.Hour), "yesterday"},
		{now.Add(-3 * 24 * time.Hour), "3d"},
		{now.AddDate(0, 0, -20), "Oct 2"},
	}
	for _, c := range cases {
		if got := formatRelativeTime(now, c.in); got != c.want {
			t.Errorf("formatRelativeTime(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestNotificationListStackIsPlain: the .stack container Build declares is a
// Container in the Plain variant, set through the catalog's variant call.
func TestNotificationListStackIsPlain(t *testing.T) {
	n := NewNotificationList("nl")
	stack, ok := core.FindByID(n, "nl.stack").(*Container)
	if !ok {
		t.Fatalf("child nl.stack = %T, want *Container", core.FindByID(n, "nl.stack"))
	}
	if stack.variant != theme.ContainerPlain {
		t.Errorf("stack variant = %v, want ContainerPlain", stack.variant)
	}
}
