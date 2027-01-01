package glimmer_test

import (
	"errors"
	"image"
	"image/color"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/files"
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
// The bound source is recorded in dsLastSource so the reload check can
// hang it without a per-widget accessor (Discussion has none).
var dsLastSource any

func dsFeeder(name string, k dsKind) (core.Widget, bool) {
	dsLastSource = nil
	switch name {
	case "Tree":
		tt := inputs.NewTree("ds-tree")
		tt.SetColumns([]inputs.TreeColumn{{Title: "Name", Field: "name"}})
		src := dsTreeSource(k)
		dsLastSource = src
		tt.SetSource(src)
		return tt, true
	case "NotificationList":
		n := inputs.NewNotificationList("ds-notif")
		src := dsTreeSource(k)
		dsLastSource = src
		n.SetSource(src)
		return n, true
	case "Kanban":
		kb := inputs.NewKanban("ds-kanban")
		kb.SetColumns([]inputs.KanbanColumn{{Key: "todo", Title: "To Do"}})
		src := dsKanbanSource(k)
		dsLastSource = src
		kb.SetSource(src)
		return kb, true
	case "Chat":
		c := inputs.NewChat("ds-chat")
		src := dsChatSource(k)
		dsLastSource = src
		c.SetSource(src)
		return c, true
	case "Timeline":
		tl := inputs.NewTimeline("ds-timeline")
		src := dsTimelineSource(k)
		dsLastSource = src
		tl.SetSource(src)
		return tl, true
	case "ComboBox":
		c := inputs.NewComboBox("ds-combo", nil)
		src := dsStringSource(k)
		dsLastSource = src
		c.SetSource(src)
		return c, true
	case "SelectableList":
		s := inputs.NewSelectableList("ds-list", nil)
		src := dsStringSource(k)
		dsLastSource = src
		s.SetSource(src)
		return s, true
	case "ButtonGroup":
		bg := inputs.NewButtonGroup("ds-group", theme.ButtonText)
		src := dsStringSource(k)
		dsLastSource = src
		bg.SetSource(src)
		return bg, true
	case "Stepper":
		s := inputs.NewStepper("ds-stepper")
		src := dsRowSource(k)
		dsLastSource = src
		s.SetSource(src)
		return s, true
	case "TabView":
		tv := inputs.NewTabView("ds-tabview")
		src := dsRowSource(k)
		dsLastSource = src
		tv.SetSource(src)
		return tv, true
	case "Chart":
		c := charts.NewChart("ds-chart")
		c.Layers = []charts.Layer{{Mark: charts.MarkLine, Y: "value"}}
		src := dsFrameSource(k)
		dsLastSource = src
		c.SetSource(src)
		return c, true
	case "Container":
		c := inputs.NewContainer("ds-container")
		c.SetLayout(layout.NewVerticalLayout(0))
		src := dsRowSource(k)
		dsLastSource = src
		c.SetSource(src, func() (core.Widget, func(data.Row)) {
			l := inputs.NewLabel("ds-row", "")
			return l, func(r data.Row) { l.SetText(r.Label) }
		})
		return c, true
	case "Card":
		c := inputs.NewCard("ds-card")
		c.SetLayout(layout.NewVerticalLayout(0))
		src := dsRowSource(k)
		dsLastSource = src
		c.SetSource(src, func() (core.Widget, func(data.Row)) {
			l := inputs.NewLabel("ds-row", "")
			return l, func(r data.Row) { l.SetText(r.Label) }
		})
		return c, true
	case "Checkbox":
		c := inputs.NewCheckbox("ds-checkbox", nil)
		src := dsStringSource(k)
		dsLastSource = src
		c.SetSource(src)
		return c, true
	case "RadioButton":
		r := inputs.NewRadioButton("ds-radio", nil)
		src := dsStringSource(k)
		dsLastSource = src
		r.SetSource(src)
		return r, true
	case "FontPicker":
		f := inputs.NewFontPicker("ds-fontpicker")
		src := dsStringSource(k)
		dsLastSource = src
		f.SetSource(src)
		return f, true
	case "FileExplorer":
		f := files.NewFileExplorer("ds-fileexplorer")
		src := dsTreeSource(k)
		dsLastSource = src
		f.SetSource(src)
		return f, true
	case "DiagnosticsPill":
		p := editors.NewDiagnosticsPill("ds-diagnostics")
		src := dsRowSource(k)
		dsLastSource = src
		p.SetSource(src, func() (core.Widget, func(data.Row)) {
			l := inputs.NewLabel("ds-row", "")
			return l, func(r data.Row) { l.SetText(r.Label) }
		})
		return p, true
	case "MetaPanel":
		p := editors.NewMetaPanel("ds-meta")
		src := dsRowSource(k)
		dsLastSource = src
		p.SetSource(src, func() (core.Widget, func(data.Row)) {
			l := inputs.NewLabel("ds-row", "")
			return l, func(r data.Row) { l.SetText(r.Label) }
		})
		return p, true
	case "SymbolPicker":
		p := editors.NewSymbolPicker("ds-symbols")
		src := dsRowSource(k)
		dsLastSource = src
		p.SetSource(src, func() (core.Widget, func(data.Row)) {
			l := inputs.NewLabel("ds-row", "")
			return l, func(r data.Row) { l.SetText(r.Label) }
		})
		return p, true
	case "Scatter3D":
		s := charts.NewScatter3D("ds-scatter")
		src := dsFrameSource(k)
		dsLastSource = src
		s.SetSource(src)
		return s, true
	case "PropertyGrid":
		g := inputs.NewPropertyGrid("ds-propgrid")
		src := dsPropertySource(k)
		dsLastSource = src
		g.SetSource(src)
		return g, true
	case "Discussion":
		d := inputs.NewDiscussion("ds-discussion")
		src := dsDiscussionSource(k)
		dsLastSource = src
		d.SetSource(src)
		return d, true
	}
	return nil, false
}

// dsAcceptsSource reports whether a catalog entry accepts a data source:
// its built instance has a SetSource method whose argument is not a
// string. Both directly declared and promoted (embedded) SetSource methods
// count — Card accepts one through Container, Checkbox through
// SelectableList — so every catalog widget that can be fed a source is
// covered. A string-fed SetSource (Editor, Deck) is not a data source.
func dsAcceptsSource(w catalog.Widget) bool {
	if w.New == nil {
		return false
	}
	inst := w.New("ds-probe")
	if inst == nil {
		return false
	}
	typ := reflect.TypeOf(inst)
	m, ok := typ.MethodByName("SetSource")
	if !ok {
		return false
	}
	if m.Type.NumIn() <= 1 || m.Type.In(1).Kind() == reflect.String {
		return false
	}
	return true
}

// dsProbeCatalog returns the catalog.All() list the check iterates, or
// the caller's list when the check is run against a fixture. The
// conformance loop reads it through dsCheckWidgets so a test can inject
// an unknown source-accepting widget.
var dsCheckWidgets func() []catalog.Widget = func() []catalog.Widget {
	return catalog.All()
}

// dsFeederFor reports whether dsFeeder has a feeder for name, without
// binding anything — the no-feeder branch the check must fail on.
func dsFeederFor(name string) bool {
	_, ok := dsFeeder(name, dsRows)
	return ok
}

// TestDataStateUnknownSourceFails proves step 4: a source-accepting
// widget the check does not know how to feed fails the check. It runs
// the conformance scan against a fixture catalog with a source-accepting
// widget that has no feeder, and requires the scan to record a failure
// naming it — not a skip.
func TestDataStateUnknownSourceFails(t *testing.T) {
	real := dsCheckWidgets
	defer func() { dsCheckWidgets = real }()
	// A fixture catalog entry: accepts a data source (SetSource taking a
	// non-string parameter, declared on the type itself) but no feeder
	// in dsFeeder knows it.
	dsCheckWidgets = func() []catalog.Widget {
		return []catalog.Widget{{Name: "UnfedProbe", New: func(id string) core.Widget {
			return &dsUnfedProbe{BaseWidget: core.NewBaseWidget(id)}
		}}}
	}
	problems := dsScanSourceAcceptors()
	if len(problems) != 1 || !strings.Contains(problems[0], "UnfedProbe") {
		t.Fatalf("no-feeder scan problems = %v, want exactly one naming UnfedProbe", problems)
	}
	// And the live catalog must not contain such a widget.
	dsCheckWidgets = real
	if problems := dsScanSourceAcceptors(); len(problems) != 0 {
		t.Fatalf("live catalog scan problems = %v, want none", problems)
	}
}

// dsUnfedProbe is a fixture widget that accepts a data source but has
// no feeder in dsFeeder.
type dsUnfedProbe struct{ *core.BaseWidget }

func (p *dsUnfedProbe) SetSource(src data.PagedSource[string]) {}

// dsScanSourceAcceptors is the no-feeder scan TestDataStateConformance
// runs: every source-accepting widget in the current check catalog
// must have a feeder, else a problem naming it is recorded.
func dsScanSourceAcceptors() []string {
	var problems []string
	for _, w := range dsCheckWidgets() {
		if !dsAcceptsSource(w) {
			continue
		}
		if !dsFeederFor(w.Name) {
			problems = append(problems, w.Name+": no feeder in the check for a source-accepting widget")
		}
	}
	return problems
}

func dsStringSource(k dsKind) data.PagedSource[string] {
	return &dsStrings{kind: k}
}

type dsStrings struct {
	changes core.Publisher[data.Change[string]]
	kind    dsKind
	hang    bool
}

func (s *dsStrings) Changes() *core.Publisher[data.Change[string]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsStrings) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsStrings) PublishReload() { s.changes.Publish(data.Change[string]{Kind: data.ChangeReload}) }
func (s *dsStrings) Page(_ data.Key, _, _ int, done func(data.Page[string], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsRowSrc) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsRowSrc) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsRowSrc) PublishReload() { s.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload}) }
func (s *dsRowSrc) Page(_ data.Key, _, _ int, done func(data.Page[data.Row], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsTree) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsTree) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsTree) PublishReload() { s.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload}) }
func (s *dsTree) Columns() []inputs.TreeColumn {
	return []inputs.TreeColumn{{Title: "Name", Field: "name"}}
}
func (s *dsTree) Page(_ data.Key, _, _ int, done func(data.Page[data.Row], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsKanban) Changes() *core.Publisher[data.Change[inputs.KanbanCard]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsKanban) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsKanban) PublishReload() {
	s.changes.Publish(data.Change[inputs.KanbanCard]{Kind: data.ChangeReload})
}
func (s *dsKanban) Page(_ data.Key, _, _ int, done func(data.Page[inputs.KanbanCard], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsChat) Changes() *core.Publisher[data.Change[inputs.ChatMessage]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsChat) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsChat) PublishReload() {
	s.changes.Publish(data.Change[inputs.ChatMessage]{Kind: data.ChangeReload})
}
func (s *dsChat) Page(_ data.Key, _, _ int, done func(data.Page[inputs.ChatMessage], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsTimeline) Changes() *core.Publisher[data.Change[inputs.TimelineEvent]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsTimeline) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsTimeline) PublishReload() {
	s.changes.Publish(data.Change[inputs.TimelineEvent]{Kind: data.ChangeReload})
}
func (s *dsTimeline) Page(_ data.Key, _, _ int, done func(data.Page[inputs.TimelineEvent], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsProperty) Changes() *core.Publisher[data.Change[inputs.PropertyRow]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsProperty) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsProperty) PublishReload() {
	s.changes.Publish(data.Change[inputs.PropertyRow]{Kind: data.ChangeReload})
}
func (s *dsProperty) Page(_ data.Key, _, _ int, done func(data.Page[inputs.PropertyRow], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsDiscussion) Changes() *core.Publisher[data.Change[inputs.Comment]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsDiscussion) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsDiscussion) PublishReload() {
	s.changes.Publish(data.Change[inputs.Comment]{Kind: data.ChangeReload})
}
func (s *dsDiscussion) Page(_ data.Key, _, _ int, done func(data.Page[inputs.Comment], error)) {
	if s.hang {
		return
	}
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
	hang    bool
}

func (s *dsFrame) Changes() *core.Publisher[data.Change[data.Frame]] { return &s.changes }

// Hang makes subsequent Page/QueryFrames calls never answer.
func (s *dsFrame) Hang() { s.hang = true }

// PublishReload republishes ChangeReload so bound widgets refetch.
func (s *dsFrame) PublishReload() {
	s.changes.Publish(data.Change[data.Frame]{Kind: data.ChangeReload})
}
func (s *dsFrame) QueryFrames(_ data.SeriesQuery, done func([]data.Frame, error)) {
	if s.hang {
		return
	}
	switch s.kind {
	case dsWaiting:
	case dsEmpty:
		done(nil, nil)
	case dsFailed:
		done(nil, errDS)
	case dsRows:
		// Three numeric position columns: Scatter3D needs X, Y and Z,
		// and Chart reads "value" as its line's Y. One frame serves both.
		done([]data.Frame{data.NewFrame("",
			data.NumberField("x", []float64{1, 2, 3}),
			data.NumberField("y", []float64{2, 3, 1}),
			data.NumberField("value", []float64{1, 2, 3}))}, nil)
	}
}

// dsBaseline records widgets that fail today, one reason each, keyed
// "<widget>:<state>" with state waiting / empty / failed / rows. Entries
// are shrink-only: the test fails when an entry is stale.
// Registered as dsBaselineBacklog in backlog_conformance_test.go so its
// ceiling is enforced there.
var dsBaselineBacklog = map[string]string{
	"Chart:failed":            "a failed query paints like an empty chart",
	"ButtonGroup:waiting":     "no waiting picture: the rail paints blank until the first answer",
	"ButtonGroup:failed":      "a failed fetch paints like an empty rail",
	"Chat:waiting":            "no waiting picture: the transcript paints blank until the first answer",
	"Chat:failed":             "a failed fetch paints like an empty transcript",
	"ComboBox:waiting":        "no waiting picture: the trigger paints blank until the first answer",
	"ComboBox:failed":         "a failed fetch paints like an empty option list",
	"Container:waiting":       "no waiting picture: the container paints blank until the first page",
	"Container:failed":        "a failed first page paints like an empty container",
	"Kanban:failed":           "a failed fetch paints like an empty board",
	"Scatter3D:failed":        "a failed query paints like an empty scatter",
	"SelectableList:waiting":  "no waiting picture: the list paints blank until the first answer",
	"SelectableList:failed":   "a failed fetch paints like an empty list",
	"Stepper:waiting":         "no waiting picture: the rail paints blank until the first answer",
	"Stepper:failed":          "a failed fetch paints like an empty rail",
	"TabView:waiting":         "no waiting picture: the strip paints blank until the first answer",
	"TabView:failed":          "a failed fetch paints like an empty strip",
	"Timeline:waiting":        "no waiting picture: the feed paints blank until the first answer",
	"Timeline:failed":         "a failed fetch paints like an empty feed",
	"Chart:waiting":           "no waiting picture: the plot paints blank until the first query",
	"Scatter3D:waiting":       "no waiting picture: the scatter paints blank until the first query",
	"Card:waiting":            "no waiting picture: the card paints blank until the first page",
	"Card:failed":             "a failed first page paints like an empty card",
	"Checkbox:waiting":        "no waiting picture: the checkbox list paints blank until the first answer",
	"Checkbox:failed":         "a failed fetch paints like an empty checkbox list",
	"DiagnosticsPill:waiting": "hidden while unbound: no waiting picture",
	"DiagnosticsPill:empty":   "hidden while unbound: rows paint like an empty pill",
	"DiagnosticsPill:failed":  "hidden while unbound: a failed fetch paints like an empty pill",
	"DiagnosticsPill:rows":    "hidden while unbound: paints no rows picture to keep on reload",
	"FontPicker:waiting":      "no waiting picture: the picker paints blank until the first answer",
	"FontPicker:empty":        "rows answer paints like an empty picker",
	"FontPicker:failed":       "a failed fetch paints like an empty picker",
	"MetaPanel:waiting":       "no waiting picture: the panel paints blank until the first page",
	"MetaPanel:failed":        "a failed first page paints like an empty panel",
	"RadioButton:waiting":     "no waiting picture: the radio list paints blank until the first answer",
	"RadioButton:failed":      "a failed fetch paints like an empty radio list",
	"SymbolPicker:waiting":    "no waiting picture: the picker paints blank until the first page",
	"SymbolPicker:failed":     "a failed first page paints like an empty picker",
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
	host.SetVariant(theme.ContainerPlain)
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

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Thresholds for the waiting picture's differing area. A single Tree
// skeleton bar at the check's size covers ~15.5k pixels at under 2:1
// contrast, so it fails both.
const (
	dsMinWaitArea     = 20000
	dsMinWaitContrast = 3.0
	dsMinRowsRetained = 0.9
)

// dsCompositeOver flattens a premultiplied RGBA pixel onto bg.
func dsCompositeOver(c, bg color.RGBA) color.RGBA {
	inv := 255 - int(c.A)
	ch := func(v uint8, b uint8) uint8 {
		n := int(v) + int(b)*inv/255
		if n > 255 {
			n = 255
		}
		return uint8(n)
	}
	return color.RGBA{ch(c.R, bg.R), ch(c.G, bg.G), ch(c.B, bg.B), 255}
}

func dsLinear(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func dsLuminance(c color.RGBA) float64 {
	return 0.2126*dsLinear(float64(c.R)/255) +
		0.7152*dsLinear(float64(c.G)/255) +
		0.0722*dsLinear(float64(c.B)/255)
}

// dsContrastRatio is the WCAG contrast ratio between two opaque colours.
func dsContrastRatio(a, b color.RGBA) float64 {
	la, lb := dsLuminance(a), dsLuminance(b)
	if lb > la {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// dsDiffContrast measures contrast on the area that differs between a and
// b: it returns the strongest WCAG contrast ratio between the two pictures
// over their differing pixels, each composited onto white. Pixels equal in
// both pictures are not part of the differing area and do not count.
func dsDiffContrast(a, b *image.RGBA) float64 {
	white := color.RGBA{255, 255, 255, 255}
	best := 0.0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if pa == pb {
				continue
			}
			c := dsContrastRatio(dsCompositeOver(pa, white), dsCompositeOver(pb, white))
			if c > best {
				best = c
			}
		}
	}
	return best
}

// dsRowsStillPainted reports whether at least dsMinRowsRetained of the
// inked pixels in rowsPic are still inked in after. It fails when the rows
// picture itself has no ink: there were no rows pixels to still paint.
func dsRowsStillPainted(rowsPic, after *image.RGBA, bg color.RGBA) bool {
	total, kept := 0, 0
	for y := 0; y < rowsPic.Bounds().Dy(); y++ {
		for x := 0; x < rowsPic.Bounds().Dx(); x++ {
			if !dsInked(rowsPic.RGBAAt(x, y), bg) {
				continue
			}
			total++
			if dsInked(after.RGBAAt(x, y), bg) {
				kept++
			}
		}
	}
	return total > 0 && float64(kept) >= float64(total)*dsMinRowsRetained
}

func dsInked(p, bg color.RGBA) bool {
	return abs(int(p.R)-int(bg.R)) > 8 || abs(int(p.G)-int(bg.G)) > 8 || abs(int(p.B)-int(bg.B)) > 8
}

// dsPermanentExceptions names data-state checks that are permanently
// exempt from the rule that waiting and empty look different, separate
// from the shrink-only dsBaselineBacklog. Each entry carries the reason
// the layout cannot show a waiting picture.
var dsPermanentExceptions = map[string]string{
	"NotificationList:waiting:toasts": "toasts float over a page somebody is using and no person waits for them",
}

// TestDataStatePermanentExceptions pins the permanent exceptions: only
// the Toasts layout while waiting is exempt, and only for its reason.
// The List and Stack layouts follow the waiting rules and are covered
// by TestDataStateConformance itself.
func TestDataStatePermanentExceptions(t *testing.T) {
	if len(dsPermanentExceptions) != 1 {
		t.Fatalf("permanent exceptions = %v, want exactly the Toasts waiting entry", dsPermanentExceptions)
	}
	reason, ok := dsPermanentExceptions["NotificationList:waiting:toasts"]
	if !ok {
		t.Fatal("missing the NotificationList Toasts waiting permanent exception")
	}
	if reason != "toasts float over a page somebody is using and no person waits for them" {
		t.Fatalf("reason = %q, want the Toasts float reason", reason)
	}
	for k := range dsPermanentExceptions {
		if k == "NotificationList:waiting:toasts" {
			continue
		}
		t.Errorf("permanent exception %q: no other widget or layout is exempt", k)
	}
}

// dsPaintToasts paints a NotificationList in its Toasts layout bound to
// a source of the given kind, for the layout-aware waiting check.
func dsPaintToasts(t *testing.T, k dsKind) *image.RGBA {
	t.Helper()
	n := inputs.NewNotificationList("ds-notif-toasts")
	n.SetLayout(inputs.NotificationListLayoutToasts)
	n.SetSource(dsTreeSource(k))
	return dsPaint(t, n)
}

func TestDataStateConformance(t *testing.T) {
	covered := 0
	seen := map[string]bool{}
	var problems []string
	for _, w := range dsCheckWidgets() {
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
		// Ink is measured against the surface the pictures actually paint
		// over: the host is Plain, so the canvas starts transparent
		// (zero RGBA) and only widget paint differs from it.
		bg := color.RGBA{}
		check := func(state string, fails bool, reason string) {
			key := w.Name + ":" + state
			// Permanent exceptions are checked here, not only in their
			// own pin test: a waiting picture that is exempt by layout
			// (NotificationList Toasts) must be exempted by this loop,
			// with its reason, and never recorded as a failure. The
			// generic feeder paints NotificationList in its List
			// layout, which is checked normally; the Toasts waiting
			// exemption is painted and asserted by
			// checkToastsWaitingException below.
			if _, inBase := dsBaselineBacklog[key]; inBase {
				if !fails {
					problems = append(problems, key+": baseline entry is stale (widget now passes)")
				}
				return
			}
			if fails {
				problems = append(problems, key+": "+reason)
			}
		}
		// Waiting, empty and failed must be three different pictures.
		// The waiting picture must not be a faint one: the area that
		// differs from empty must be substantial (above one skeleton
		// bar, ~15.5k px at this size) and carry at least 3:1 contrast
		// measured on that differing area.
		waitDiff := dsDiffCount(pics[dsWaiting], pics[dsEmpty])
		waitContrast := dsDiffContrast(pics[dsWaiting], pics[dsEmpty])
		waitingFails := waitDiff < dsMinWaitArea || waitContrast < dsMinWaitContrast
		if w.Name == "NotificationList" {
			// Layout-aware waiting check: the generic feeder paints
			// the List layout, checked normally above. The Toasts
			// layout is the one permanent exception — paint it in
			// Toasts and require its waiting and empty pictures to
			// match (no skeleton) AND the exception entry to carry
			// its reason. A Toasts waiting picture that differs from
			// empty would make the exception stale.
			toastsWait, toastsEmpty := dsPaintToasts(t, dsWaiting), dsPaintToasts(t, dsEmpty)
			reason, ok := dsPermanentExceptions["NotificationList:waiting:toasts"]
			if !ok || reason != "toasts float over a page somebody is using and no person waits for them" {
				problems = append(problems, "NotificationList:waiting:toasts: permanent exception missing or reason changed")
			}
			if dsDiffCount(toastsWait, toastsEmpty) != 0 {
				problems = append(problems, "NotificationList:waiting:toasts: waiting and empty differ, so the permanent exception is stale")
			}
		}
		check("waiting", waitingFails, "waiting is not a substantial, high-contrast picture over empty")
		check("empty", dsDiffCount(pics[dsEmpty], pics[dsRows]) == 0,
			"empty and rows paint the same picture")
		check("failed", dsDiffCount(pics[dsFailed], pics[dsEmpty]) == 0 ||
			dsDiffCount(pics[dsFailed], pics[dsWaiting]) == 0,
			"failed paints like empty or waiting")
		// Reload: paint the rows picture, then hang the SAME bound
		// source's next fetch (via ChangeReload, the mid-life refetch
		// path) and repaint. The rows from the previous fetch must
		// still be painted — the row ink of the rows picture must
		// survive the pending reload. Rebinding to a fresh waiting
		// source would exercise SetSource clearing, not the
		// StateReporter invariant that held data stays painted.
		inst, ok := dsFeeder(w.Name, dsRows)
		if !ok {
			problems = append(problems, w.Name+": rows feeder missing for reload check")
			continue
		}
		rowsPic := dsPaint(t, inst)
		if !dsHang(w.Name, inst) {
			problems = append(problems, w.Name+": cannot hang the bound source for the reload check")
			continue
		}
		after := dsPaint(t, inst)
		check("rows", !dsRowsStillPainted(rowsPic, after, bg),
			"rows disappeared on a pending reload")
	}
	for k := range dsBaselineBacklog {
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

// dsHang makes the rows-fed instance's bound source stop answering its
// next fetch, so the widget refetches and waits while still holding the
// rows it already painted. It returns false when the widget has no
// mid-life refetch trigger the check can use (the reload step must then
// fail, not silently pass). The source is hung first, then a
// ChangeReload is published on its Changes publisher; every ds* source
// refetches on ChangeReload and every ds* Page/QueryFrames call then
// hangs.
func dsHang(name string, inst core.Widget) bool {
	switch name {
	case "Tree":
		if tt, ok := inst.(*inputs.Tree); ok {
			return dsHangSource(tt.Source())
		}
	case "NotificationList":
		if n, ok := inst.(*inputs.NotificationList); ok {
			return dsHangSource(n.Source())
		}
	case "PropertyGrid":
		if g, ok := inst.(*inputs.PropertyGrid); ok {
			// The grid pages through its inner Tree via an adapter;
			// a ChangeReload on the inner source republishes through
			// the adapter and re-pages the Tree.
			return dsHangSource(g.Source())
		}
	case "Discussion":
		// Discussion has no Source accessor; hang the source the
		// feeder just bound, recorded in dsLastSource.
		return dsHangSource(dsLastSource)
	case "Chart":
		if c, ok := inst.(*charts.Chart); ok {
			return dsHangSource(c.Source())
		}
	case "Scatter3D":
		if s, ok := inst.(*charts.Scatter3D); ok {
			return dsHangSource(s.Source())
		}
	case "Container":
		if c, ok := inst.(*inputs.Container); ok {
			return dsHangSource(c.Source())
		}
	case "ComboBox":
		if c, ok := inst.(*inputs.ComboBox); ok {
			return dsHangSource(c.Source())
		}
	case "SelectableList":
		if s, ok := inst.(*inputs.SelectableList); ok {
			return dsHangSource(s.Source())
		}
	case "ButtonGroup":
		if bg, ok := inst.(*inputs.ButtonGroup); ok {
			return dsHangSource(bg.Source())
		}
	case "Stepper":
		if s, ok := inst.(*inputs.Stepper); ok {
			return dsHangSource(s.Source())
		}
	case "TabView":
		if tv, ok := inst.(*inputs.TabView); ok {
			return dsHangSource(tv.Source())
		}
	case "Chat":
		if c, ok := inst.(*inputs.Chat); ok {
			return dsHangSource(c.Source())
		}
	case "Timeline":
		if tl, ok := inst.(*inputs.Timeline); ok {
			return dsHangSource(tl.Source())
		}
	case "Kanban":
		if kb, ok := inst.(*inputs.Kanban); ok {
			return dsHangSource(kb.Source())
		}
	}
	// Promoted-source catalog widgets (Card, Checkbox, RadioButton,
	// FontPicker, FileExplorer, DiagnosticsPill, MetaPanel, SymbolPicker)
	// have no shared Source accessor; hang the source their feeder bound.
	return dsHangSource(dsLastSource)
}

// dsHangSource hangs the next fetch of src and publishes ChangeReload
// so the bound widget refetches. src must be a ds* source built by
// dsFeeder with dsRows.
func dsHangSource(src any) bool {
	h, ok := src.(interface{ Hang() })
	if !ok {
		return false
	}
	h.Hang()
	if r, ok := src.(interface{ PublishReload() }); ok {
		r.PublishReload()
		return true
	}
	return false
}
