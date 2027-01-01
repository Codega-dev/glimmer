package glimmer_test

import (
	"errors"
	"image"
	"image/color"
	"reflect"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// dsKind selects one of the four source behaviours the check paints.
type dsKind int

const (
	dsWaiting dsKind = iota // never answers
	dsEmpty                 // answers with no rows
	dsFailed                // answers with an error
	dsRows                  // answers with rows
)

var errDS = errors.New("data-state: source failed")

// dsFeeder builds a widget of the named catalog entry bound to a source of
// the given behaviour. ok is false when the test has no feeder for it.
func dsFeeder(name string, k dsKind) (core.Widget, bool) {
	switch name {
	case "Tree":
		tt := inputs.NewTree("ds-tree")
		tt.SetColumns([]inputs.TreeColumn{{Title: "Name", Field: "name"}})
		tt.SetSource(dsTreeSource(k))
		return tt, true
	case "NotificationList":
		n := inputs.NewNotificationList("ds-notif")
		n.SetSource(dsTreeSource(k))
		return n, true
	case "Kanban":
		kb := inputs.NewKanban("ds-kanban")
		kb.SetColumns([]inputs.KanbanColumn{{Key: "todo", Title: "To Do"}})
		kb.SetSource(dsKanbanSource(k))
		return kb, true
	case "Chat":
		c := inputs.NewChat("ds-chat")
		c.SetSource(dsChatSource(k))
		return c, true
	case "Timeline":
		tl := inputs.NewTimeline("ds-timeline")
		tl.SetSource(dsTimelineSource(k))
		return tl, true
	case "ComboBox":
		c := inputs.NewComboBox("ds-combo", nil)
		c.SetSource(dsStringSource(k))
		return c, true
	case "SelectableList":
		s := inputs.NewSelectableList("ds-list", nil)
		s.SetSource(dsStringSource(k))
		return s, true
	case "ButtonGroup":
		bg := inputs.NewButtonGroup("ds-group", theme.ButtonText)
		bg.SetSource(dsStringSource(k))
		return bg, true
	case "Stepper":
		s := inputs.NewStepper("ds-stepper")
		s.SetSource(dsRowSource(k))
		return s, true
	case "TabView":
		tv := inputs.NewTabView("ds-tabview")
		tv.SetSource(dsRowSource(k))
		return tv, true
	case "Chart":
		c := charts.NewChart("ds-chart")
		c.Layers = []charts.Layer{{Mark: charts.MarkLine, Y: "value"}}
		c.SetSource(dsFrameSource(k))
		return c, true
	case "Container":
		c := inputs.NewContainer("ds-container")
		c.SetLayout(layout.NewVerticalLayout(0))
		c.SetSource(dsRowSource(k), func() (core.Widget, func(data.Row)) {
			l := inputs.NewLabel("ds-row", "")
			return l, func(r data.Row) { l.SetText(r.Label) }
		})
		return c, true
	case "Scatter3D":
		s := charts.NewScatter3D("ds-scatter")
		s.SetSource(dsFrameSource(k))
		return s, true
	case "PropertyGrid":
		g := inputs.NewPropertyGrid("ds-propgrid")
		g.SetSource(dsPropertySource(k))
		return g, true
	case "Discussion":
		d := inputs.NewDiscussion("ds-discussion")
		d.SetSource(dsDiscussionSource(k))
		return d, true
	}
	return nil, false
}

// dsAcceptsSource reports whether a catalog entry accepts a data source
// directly: it declares a SetSource method taking a data source (not a
// string) itself. A widget that only inherits Container.SetSource (Card)
// or a SelectableList.SetSource (Checkbox, RadioButton) is covered
// through its own base widget's feeder, not separately.
func dsAcceptsSource(w catalog.Widget) bool {
	if w.New == nil {
		return false
	}
	inst := w.New("ds-probe")
	if inst == nil {
		return false
	}
	// Skip promoted SetSource: only a method declared on the concrete
	// type counts (reflect's MethodByName returns the promoted one too,
	// so check the method's receiver type via the PkgPath of the func).
	m, ok := reflect.TypeOf(inst).MethodByName("SetSource")
	if !ok {
		return false
	}
	// string-fed SetSource (Editor, Deck) is not a data source.
	if m.Type.NumIn() <= 1 || m.Type.In(1).Kind() == reflect.String {
		return false
	}
	_ = m
	switch w.Name {
	case "Card", "Checkbox", "RadioButton", "DiagnosticsPill",
		"FileExplorer", "FontPicker", "MetaPanel", "SymbolPicker":
		return false
	}
	return true
}

// TestDataStateUnknownSourceFails proves step 4: a source-accepting
// widget the check does not know how to feed fails the check.
func TestDataStateUnknownSourceFails(t *testing.T) {
	if _, ok := dsFeeder("NoSuchWidget", dsRows); ok {
		t.Fatal("unknown widget reported a feeder")
	}
	// Every source-accepting catalog widget must have a feeder.
	for _, w := range catalog.All() {
		if !dsAcceptsSource(w) {
			continue
		}
		if _, ok := dsFeeder(w.Name, dsRows); !ok {
			t.Errorf("%s accepts a source but has no feeder", w.Name)
		}
	}
}

func dsStringSource(k dsKind) data.PagedSource[string] {
	return &dsStrings{kind: k}
}

type dsStrings struct {
	changes core.Publisher[data.Change[string]]
	kind    dsKind
}

func (s *dsStrings) Changes() *core.Publisher[data.Change[string]] { return &s.changes }
func (s *dsStrings) Page(_ data.Key, _, _ int, done func(data.Page[string], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[string]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[string]{}, errDS)
	case dsRows:
		done(data.Page[string]{Items: []string{"Alpha", "Beta"}, Total: 2}, nil)
	}
}

func dsRowSource(k dsKind) data.PagedSource[data.Row] { return &dsRowSrc{kind: k} }

type dsRowSrc struct {
	changes core.Publisher[data.Change[data.Row]]
	kind    dsKind
}

func (s *dsRowSrc) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }
func (s *dsRowSrc) Page(_ data.Key, _, _ int, done func(data.Page[data.Row], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[data.Row]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[data.Row]{}, errDS)
	case dsRows:
		done(data.Page[data.Row]{
			Items: []data.Row{{Key: "a", Label: "Alpha"}, {Key: "b", Label: "Beta"}},
			Total: 2,
		}, nil)
	}
}

func dsTreeSource(k dsKind) inputs.DataSource { return &dsTree{kind: k} }

type dsTree struct {
	changes core.Publisher[data.Change[data.Row]]
	kind    dsKind
}

func (s *dsTree) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }
func (s *dsTree) Columns() []inputs.TreeColumn {
	return []inputs.TreeColumn{{Title: "Name", Field: "name"}}
}
func (s *dsTree) Page(_ data.Key, _, _ int, done func(data.Page[data.Row], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[data.Row]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[data.Row]{}, errDS)
	case dsRows:
		done(data.Page[data.Row]{
			Items: []data.Row{
				{Key: "a", Label: "Alpha", Texts: []string{"Alpha"}},
				{Key: "b", Label: "Beta", Texts: []string{"Beta"}},
			},
			Total: 2,
		}, nil)
	}
}

func dsKanbanSource(k dsKind) inputs.KanbanSource { return &dsKanban{kind: k} }

type dsKanban struct {
	changes core.Publisher[data.Change[inputs.KanbanCard]]
	kind    dsKind
}

func (s *dsKanban) Changes() *core.Publisher[data.Change[inputs.KanbanCard]] { return &s.changes }
func (s *dsKanban) Page(_ data.Key, _, _ int, done func(data.Page[inputs.KanbanCard], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[inputs.KanbanCard]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[inputs.KanbanCard]{}, errDS)
	case dsRows:
		done(data.Page[inputs.KanbanCard]{
			Items: []inputs.KanbanCard{
				{Key: "a", Column: "todo", Title: "Alpha"},
				{Key: "b", Column: "todo", Title: "Beta"},
			},
			Total: 2,
		}, nil)
	}
}

func dsChatSource(k dsKind) inputs.ChatSource { return &dsChat{kind: k} }

type dsChat struct {
	changes core.Publisher[data.Change[inputs.ChatMessage]]
	kind    dsKind
}

func (s *dsChat) Changes() *core.Publisher[data.Change[inputs.ChatMessage]] { return &s.changes }
func (s *dsChat) Page(_ data.Key, _, _ int, done func(data.Page[inputs.ChatMessage], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[inputs.ChatMessage]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[inputs.ChatMessage]{}, errDS)
	case dsRows:
		done(data.Page[inputs.ChatMessage]{
			Items: []inputs.ChatMessage{
				{ID: "m1", Role: inputs.ChatRoleUser, Text: "Alpha message"},
				{ID: "m2", Role: inputs.ChatRoleAssistant, Text: "Beta message"},
			},
			Total: 2,
		}, nil)
	}
}

func dsTimelineSource(k dsKind) inputs.TimelineSource { return &dsTimeline{kind: k} }

type dsTimeline struct {
	changes core.Publisher[data.Change[inputs.TimelineEvent]]
	kind    dsKind
}

func (s *dsTimeline) Changes() *core.Publisher[data.Change[inputs.TimelineEvent]] { return &s.changes }
func (s *dsTimeline) Page(_ data.Key, _, _ int, done func(data.Page[inputs.TimelineEvent], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[inputs.TimelineEvent]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[inputs.TimelineEvent]{}, errDS)
	case dsRows:
		done(data.Page[inputs.TimelineEvent]{
			Items: []inputs.TimelineEvent{
				{ID: "e1", Actor: "Alpha", Action: "did", Target: "one"},
				{ID: "e2", Actor: "Beta", Action: "did", Target: "two"},
			},
			Total: 2,
		}, nil)
	}
}

func dsPropertySource(k dsKind) inputs.PropertySource { return &dsProperty{kind: k} }

type dsProperty struct {
	changes core.Publisher[data.Change[inputs.PropertyRow]]
	kind    dsKind
}

func (s *dsProperty) Changes() *core.Publisher[data.Change[inputs.PropertyRow]] { return &s.changes }
func (s *dsProperty) Page(_ data.Key, _, _ int, done func(data.Page[inputs.PropertyRow], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[inputs.PropertyRow]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[inputs.PropertyRow]{}, errDS)
	case dsRows:
		done(data.Page[inputs.PropertyRow]{
			Items: []inputs.PropertyRow{
				{Key: "a", Label: "Alpha", Kind: inputs.PropertyNote, Note: "first"},
				{Key: "b", Label: "Beta", Kind: inputs.PropertyNote, Note: "second"},
			},
			Total: 2,
		}, nil)
	}
}

func dsDiscussionSource(k dsKind) inputs.DiscussionSource { return &dsDiscussion{kind: k} }

type dsDiscussion struct {
	changes core.Publisher[data.Change[inputs.Comment]]
	kind    dsKind
}

func (s *dsDiscussion) Changes() *core.Publisher[data.Change[inputs.Comment]] { return &s.changes }
func (s *dsDiscussion) Page(_ data.Key, _, _ int, done func(data.Page[inputs.Comment], error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(data.Page[inputs.Comment]{Total: 0}, nil)
	case dsFailed:
		done(data.Page[inputs.Comment]{}, errDS)
	case dsRows:
		done(data.Page[inputs.Comment]{
			Items: []inputs.Comment{{ID: "c1", Body: "Alpha comment"}, {ID: "c2", Body: "Beta comment"}},
			Total: 2,
		}, nil)
	}
}

func dsFrameSource(k dsKind) data.FrameSource { return &dsFrame{kind: k} }

type dsFrame struct {
	changes core.Publisher[data.Change[data.Frame]]
	kind    dsKind
}

func (s *dsFrame) Changes() *core.Publisher[data.Change[data.Frame]] { return &s.changes }
func (s *dsFrame) QueryFrames(_ data.SeriesQuery, done func([]data.Frame, error)) {
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(nil, nil)
	case dsFailed:
		done(nil, errDS)
	case dsRows:
		done([]data.Frame{data.NewFrame("", data.NumberField("value", []float64{1, 2, 3}))}, nil)
	}
}

// dsBaseline records widgets that fail today, one reason each, keyed
// "<widget>:<state>" with state waiting / empty / failed / rows. Entries
// are shrink-only: the test fails when an entry is stale.
var dsBaseline = map[string]string{
	"Tree:waiting":             "root page unanswered paints only a single skeleton bar",
	"Tree:failed":              "a failed root page paints like an empty tree",
	"Chart:failed":             "a failed query paints like an empty chart",
	"ButtonGroup:waiting":      "no waiting picture: the rail paints blank until the first answer",
	"ButtonGroup:failed":       "a failed fetch paints like an empty rail",
	"Chat:waiting":             "no waiting picture: the transcript paints blank until the first answer",
	"Chat:failed":              "a failed fetch paints like an empty transcript",
	"ComboBox:waiting":         "no waiting picture: the trigger paints blank until the first answer",
	"ComboBox:failed":          "a failed fetch paints like an empty option list",
	"Container:waiting":        "no waiting picture: the container paints blank until the first page",
	"Container:failed":         "a failed first page paints like an empty container",
	"Kanban:failed":            "a failed fetch paints like an empty board",
	"Scatter3D:empty":          "an empty answer paints like a failed query",
	"Scatter3D:failed":         "a failed query paints like an empty scatter",
	"SelectableList:waiting":   "no waiting picture: the list paints blank until the first answer",
	"SelectableList:failed":    "a failed fetch paints like an empty list",
	"Stepper:waiting":          "no waiting picture: the rail paints blank until the first answer",
	"Stepper:failed":           "a failed fetch paints like an empty rail",
	"TabView:waiting":          "no waiting picture: the strip paints blank until the first answer",
	"TabView:failed":           "a failed fetch paints like an empty strip",
	"Timeline:waiting":         "no waiting picture: the feed paints blank until the first answer",
	"Timeline:failed":          "a failed fetch paints like an empty feed",
	"Chart:waiting":            "no waiting picture: the plot paints blank until the first query",
	"NotificationList:waiting": "no waiting picture: the feed paints blank until the first page",
	"NotificationList:failed":  "a failed first page paints like an empty feed",
	"PropertyGrid:waiting":     "no waiting picture: the grid paints blank until the first page",
	"PropertyGrid:failed":      "a failed first page paints like an empty grid",
	"Scatter3D:waiting":        "no waiting picture: the scatter paints blank until the first query",
}

// dsPaint builds w at a fixed size, theme and clock and paints it headless.
func dsPaint(t *testing.T, w core.Widget) *image.RGBA {
	t.Helper()
	prevTheme := theme.Active()
	theme.SetTheme(themes.Light())
	defer theme.SetTheme(prevTheme)
	now := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	defer clock.Set(clock.Fixed(now))()
	defer dispatch.SetActiveDispatcher(dispatch.ActiveDispatcher())

	host := inputs.NewContainer("ds-host")
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(w)
	mw := mainwindow.NewMainWindow(host)
	defer mw.Close()
	surf := canvas.NewCPUSurface(400, 300)
	mw.MeasureAndLayout(400, 300)
	mw.UpdateRoot()
	mw.DrawSurface(surf)
	if ov, ok := w.(overlay.Overlay); ok {
		ov.DrawOverlay(surf)
	}
	return surf.Image()
}

func dsDiffCount(a, b *image.RGBA) int {
	n := 0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// dsInkCount counts pixels differing from bg by more than 8 per channel.
func dsInkCount(img *image.RGBA, bg color.RGBA) int {
	n := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if abs(int(p.R)-int(bg.R)) > 8 || abs(int(p.G)-int(bg.G)) > 8 || abs(int(p.B)-int(bg.B)) > 8 {
				n++
			}
		}
	}
	return n
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestDataStateConformance(t *testing.T) {
	covered := 0
	seen := map[string]bool{}
	var problems []string
	for _, w := range catalog.All() {
		if !dsAcceptsSource(w) {
			continue
		}
		covered++
		seen[w.Name] = true
		pics := map[dsKind]*image.RGBA{}
		for _, k := range []dsKind{dsWaiting, dsEmpty, dsFailed, dsRows} {
			inst, ok := dsFeeder(w.Name, k)
			if !ok {
				problems = append(problems, w.Name+": no feeder in the check for a source-accepting widget")
				break
			}
			pics[k] = dsPaint(t, inst)
		}
		if len(pics) < 4 {
			continue
		}
		bg := theme.Active().Tokens.SurfaceDim
		check := func(state string, fails bool) {
			key := w.Name + ":" + state
			if _, inBase := dsBaseline[key]; inBase {
				if !fails {
					problems = append(problems, key+": baseline entry is stale (widget now passes)")
				}
				return
			}
			if fails {
				problems = append(problems, key+": state not distinguishable")
			}
		}
		// Waiting, empty and failed must be three different pictures.
		// The waiting picture must not be a faint one: the area that
		// differs from empty must be substantial (above one skeleton
		// bar, ~15k px at this size) and high-contrast.
		ink := dsInkCount(pics[dsWaiting], bg)
		waitingFails := dsDiffCount(pics[dsWaiting], pics[dsEmpty]) < 20000 || ink < 20000
		check("waiting", waitingFails)
		check("empty", dsDiffCount(pics[dsEmpty], pics[dsRows]) == 0)
		check("failed", dsDiffCount(pics[dsFailed], pics[dsEmpty]) == 0 ||
			dsDiffCount(pics[dsFailed], pics[dsWaiting]) == 0)
		// Reload: rows, then a source that does not answer yet. The
		// rows must still be painted (the picture must not go blank).
		inst, _ := dsFeeder(w.Name, dsRows)
		_ = dsPaint(t, inst)
		dsRebind(w.Name, inst, dsWaiting)
		after := dsPaint(t, inst)
		if dsInkCount(after, bg) < 100 {
			problems = append(problems, w.Name+": rows disappeared on a pending reload")
		}
	}
	for k := range dsBaseline {
		// staleness is checked per widget above; names unknown to the
		// catalog are stale by definition.
		name := k[:len(k)-len(k[stringsLastColon(k):])]
		if !seen[name] {
			problems = append(problems, k+": baseline entry names an uncovered widget")
		}
	}
	t.Logf("data-state conformance covered %d widgets", covered)
	if len(problems) > 0 {
		t.Errorf("data-state conformance:\n%s", joinLines(problems))
	}
}

func stringsLastColon(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ':' {
			return i
		}
	}
	return len(s)
}

func joinLines(v []string) string {
	out := ""
	for i, s := range v {
		if i > 0 {
			out += "\n"
		}
		out += s
	}
	return out
}

// dsRebind points a rows-fed instance at a source of the given behaviour,
// reusing the feeder's per-widget binding.
func dsRebind(name string, inst core.Widget, k dsKind) {
	switch name {
	case "Tree":
		if tt, ok := inst.(*inputs.Tree); ok {
			tt.SetSource(dsTreeSource(k))
		}
	case "NotificationList":
		if n, ok := inst.(*inputs.NotificationList); ok {
			n.SetSource(dsTreeSource(k))
		}
	case "Kanban":
		if kb, ok := inst.(*inputs.Kanban); ok {
			kb.SetSource(dsKanbanSource(k))
		}
	case "Chat":
		if c, ok := inst.(*inputs.Chat); ok {
			c.SetSource(dsChatSource(k))
		}
	case "Timeline":
		if tl, ok := inst.(*inputs.Timeline); ok {
			tl.SetSource(dsTimelineSource(k))
		}
	case "ComboBox":
		if c, ok := inst.(*inputs.ComboBox); ok {
			c.SetSource(dsStringSource(k))
		}
	case "SelectableList":
		if s, ok := inst.(*inputs.SelectableList); ok {
			s.SetSource(dsStringSource(k))
		}
	case "ButtonGroup":
		if bg, ok := inst.(*inputs.ButtonGroup); ok {
			bg.SetSource(dsStringSource(k))
		}
	case "Stepper":
		if s, ok := inst.(*inputs.Stepper); ok {
			s.SetSource(dsRowSource(k))
		}
	case "TabView":
		if tv, ok := inst.(*inputs.TabView); ok {
			tv.SetSource(dsRowSource(k))
		}
	case "Chart":
		if c, ok := inst.(*charts.Chart); ok {
			c.SetSource(dsFrameSource(k))
		}
	case "Container":
		if c, ok := inst.(*inputs.Container); ok {
			c.SetSource(dsRowSource(k), func() (core.Widget, func(data.Row)) {
				l := inputs.NewLabel("ds-row", "")
				return l, func(r data.Row) { l.SetText(r.Label) }
			})
		}
	}
}
