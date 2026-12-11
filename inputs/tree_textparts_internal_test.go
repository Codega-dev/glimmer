package inputs

import (
	"image/color"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// textPartsTheme installs a bare theme whose OnSurface and OnSurfaceVariant
// differ, so a muted run's tone is told apart from the Tree's text tone.
func textPartsTheme(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	tok := theme.Tokens{
		Primary:          color.RGBA{R: 0x10, G: 0xa0, B: 0x30, A: 0xff},
		OnPrimary:        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Surface:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SurfaceHighest:   color.RGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff},
		OnSurface:        color.RGBA{A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x60, G: 0x60, B: 0x60, A: 0xff},
		SpacingBase:      4,
		BaseFontSize:     18,
	}
	tok.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20}
	tok.UITextStyles[theme.UITextStyleStrong] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20, Weight: 700}
	tok.UITextStyles[theme.UITextStyleLabel] = theme.TextStyle{Rem: 0.8125, FontSize: 15, LineHeight: 19}
	tok.UITextStyles[theme.UITextStyleCaption] = theme.TextStyle{Rem: 0.75, FontSize: 14, LineHeight: 18}
	theme.SetTheme(&theme.Theme{Tokens: tok})
	t.Cleanup(func() { theme.SetTheme(prev) })
	return theme.Active().Tokens
}

// inboxColumn is the Message column: a Strong subject then a Muted snippet,
// reading the subject as its value.
func inboxColumn(width int) TreeColumn {
	return TreeColumn{Title: "Message", Field: "subject", Sizing: ColumnFixed, Width: width, TextParts: []TextPart{
		{Field: "subject", Style: TextPartStrong},
		{Field: "snippet", Style: TextPartMuted},
	}}
}

// textPartsTree builds a flat, field-keyed source-mode table over recs. Each
// row's Key and Label come from its record's "id".
func textPartsTree(t *testing.T, cols []TreeColumn, recs ...map[string]any) *Tree {
	t.Helper()
	tt := NewTree("tp")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns(cols)
	items := make([]Row, 0, len(recs))
	for i, rec := range recs {
		id, _ := rec["id"].(string)
		if id == "" {
			id = "r" + strconv.Itoa(i)
		}
		items = append(items, Row{Key: RowKey(id), Label: id, Record: rec})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 640, H: 240})
	tt.Layout(tt.Bounds())
	return tt
}

// partsCellOf returns (node, col)'s cell as the Tree's own text-parts cell.
func partsCellOf(t *testing.T, tt *Tree, node *TreeNode, col int) *textPartsCellWidget {
	t.Helper()
	cell := tt.cellFor(node, col)
	pc, ok := cell.(*textPartsCellWidget)
	if !ok {
		t.Fatalf("cell = %T, want the text-parts cell", cell)
	}
	return pc
}

// partLabels returns the cell's children as Labels, failing on anything else.
func partLabels(t *testing.T, pc *textPartsCellWidget) []*Label {
	t.Helper()
	var out []*Label
	for i, ch := range pc.Children() {
		lbl, ok := ch.(*Label)
		if !ok {
			t.Fatalf("child %d = %T, want *Label", i, ch)
		}
		out = append(out, lbl)
	}
	return out
}

// treeTone is the colour the Tree's own default cells paint text in.
func treeTone(tt *Tree, tok theme.Tokens) color.RGBA {
	if st := tt.themedStyle(); st != nil && st.TextColor != nil {
		return *st.TextColor
	}
	return tok.OnSurface
}

func labelWeight(l *Label) int {
	if a := l.effectiveAttr(); a != nil {
		return a.Weight
	}
	return 0
}

func TestTextPartsCellComposesRuns(t *testing.T) {
	tok := textPartsTheme(t)
	tt := textPartsTree(t, []TreeColumn{
		{Title: "From", Field: "from", Sizing: ColumnFixed, Width: 120},
		inboxColumn(400),
	}, map[string]any{"id": "a", "from": "Dana", "subject": "Quarterly report", "snippet": "Hi team, attached is the summary."})
	node := tt.VisibleNodes()[0]
	pc := partsCellOf(t, tt, node, 1)
	if pc.ID() != tt.cellID(node, 1) {
		t.Errorf("cell id = %q, want the Tree's cell id %q", pc.ID(), tt.cellID(node, 1))
	}
	kids := partLabels(t, pc)
	if len(kids) != 2 {
		t.Fatalf("children = %d, want one Label per run (2)", len(kids))
	}
	subject, snippet := kids[0], kids[1]
	if subject.Text != "Quarterly report" || snippet.Text != "Hi team, attached is the summary." {
		t.Errorf("run texts = %q, %q; want the record's subject and snippet", subject.Text, snippet.Text)
	}
	if want := pc.ID() + "-p0"; subject.ID() != want {
		t.Errorf("subject id = %q, want %q", subject.ID(), want)
	}
	if want := pc.ID() + "-p1"; snippet.ID() != want {
		t.Errorf("snippet id = %q, want %q", snippet.ID(), want)
	}
	if w := labelWeight(subject); w != render.WeightBold {
		t.Errorf("Strong run weight = %d, want render.WeightBold (%d)", w, render.WeightBold)
	}
	if got, want := subject.ResolvedTextColor(), treeTone(tt, tok); got != want {
		t.Errorf("Strong run colour = %v, want the Tree's text tone %v", got, want)
	}
	if got := snippet.ResolvedTextColor(); got != tok.OnSurfaceVariant {
		t.Errorf("Muted run colour = %v, want OnSurfaceVariant %v", got, tok.OnSurfaceVariant)
	}
	if w := labelWeight(snippet); w == render.WeightBold {
		t.Error("Muted run must not be bold")
	}
	for i, l := range kids {
		if l.Wrap || l.Truncate == TruncateWrap {
			t.Errorf("run %d wraps; a parts cell is one line", i)
		}
	}

	// A dotted path reads a nested record field, as CellTemplate props do.
	nested := textPartsTree(t, []TreeColumn{{Title: "Owner", Field: "owner.name", TextParts: []TextPart{
		{Field: "owner.name", Style: TextPartBody},
		{Field: "owner.team", Style: TextPartCaption},
	}}}, map[string]any{"id": "n", "owner": map[string]any{"name": "Ada", "team": "Core"}})
	nk := partLabels(t, partsCellOf(t, nested, nested.VisibleNodes()[0], 0))
	if len(nk) != 2 || nk[0].Text != "Ada" || nk[1].Text != "Core" {
		t.Fatalf("dotted-path runs = %v, want [Ada Core]", labelTexts(nk))
	}
	if nk[1].Typography != theme.UITextStyleCaption || nk[1].ResolvedTextColor() != tok.OnSurfaceVariant {
		t.Errorf("Caption run = typography %v colour %v, want Caption in OnSurfaceVariant", nk[1].Typography, nk[1].ResolvedTextColor())
	}
}

func labelTexts(ls []*Label) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.Text
	}
	return out
}

func TestTextPartsGapAndSeparator(t *testing.T) {
	tok := textPartsTheme(t)
	natural := func(l *Label) int { return l.Measure(render.Constraints{}).W }

	// No separator: Space(2) between the runs.
	tt := textPartsTree(t, []TreeColumn{inboxColumn(500)},
		map[string]any{"id": "a", "subject": "Lunch?", "snippet": "Trying the new place."})
	kids := partLabels(t, partsCellOf(t, tt, tt.VisibleNodes()[0], 0))
	if len(kids) != 2 {
		t.Fatalf("children = %d, want 2", len(kids))
	}
	a, b := kids[0].Bounds(), kids[1].Bounds()
	if a.W != natural(kids[0]) {
		t.Errorf("first run width = %d, want its natural %d", a.W, natural(kids[0]))
	}
	if want := a.X + natural(kids[0]) + tok.Space(2); b.X != want {
		t.Errorf("second run x = %d, want first run x %d + natural %d + Space(2) %d = %d", b.X, a.X, natural(kids[0]), tok.Space(2), want)
	}

	// A separator sits Space(1) after run 1, and run 2 Space(1) after it.
	sepCol := TreeColumn{Title: "Person", Field: "name", Sizing: ColumnFixed, Width: 500, TextParts: []TextPart{
		{Field: "name", Style: TextPartBody},
		{Field: "email", Style: TextPartCaption, Separator: " · "},
	}}
	st := textPartsTree(t, []TreeColumn{sepCol}, map[string]any{"id": "ada", "name": "Ada Lovelace", "email": "ada@example.com"})
	spc := partsCellOf(t, st, st.VisibleNodes()[0], 0)
	sk := partLabels(t, spc)
	if len(sk) != 3 {
		t.Fatalf("children = %v, want name, separator, email", labelTexts(sk))
	}
	name, sep, email := sk[0], sk[1], sk[2]
	if sep.Text != " · " || sep.ID() != spc.ID()+"-s1" {
		t.Errorf("separator = %q id %q, want \" · \" id %q", sep.Text, sep.ID(), spc.ID()+"-s1")
	}
	if got := sep.ResolvedTextColor(); got != tok.OnSurfaceVariant {
		t.Errorf("separator colour = %v, want the Muted look (OnSurfaceVariant)", got)
	}
	if want := name.Bounds().X + natural(name) + tok.Space(1); sep.Bounds().X != want {
		t.Errorf("separator x = %d, want %d (Space(1) after the name)", sep.Bounds().X, want)
	}
	if want := sep.Bounds().X + natural(sep) + tok.Space(1); email.Bounds().X != want {
		t.Errorf("email x = %d, want %d (Space(1) after the separator)", email.Bounds().X, want)
	}

	// An empty middle value drops its run and its separator; the next run
	// keeps its own separator. Missing, nil and "" all count as empty.
	three := TreeColumn{Title: "Path", Field: "a", Sizing: ColumnFixed, Width: 500, TextParts: []TextPart{
		{Field: "a", Style: TextPartBody},
		{Field: "b", Style: TextPartMuted, Separator: " · "},
		{Field: "c", Style: TextPartMuted, Separator: " · "},
	}}
	// A separator shows only after an earlier run, so an empty first value
	// leaves no leading separator.
	for _, c := range []struct {
		rec  map[string]any
		want string
	}{
		{map[string]any{"id": "empty", "a": "one", "b": "", "c": "three"}, "-p0,-s2,-p2"},
		{map[string]any{"id": "nil", "a": "one", "b": nil, "c": "three"}, "-p0,-s2,-p2"},
		{map[string]any{"id": "missing", "a": "one", "c": "three"}, "-p0,-s2,-p2"},
		{map[string]any{"id": "first", "a": "", "b": "two", "c": "three"}, "-p1,-s2,-p2"},
	} {
		et := textPartsTree(t, []TreeColumn{three}, c.rec)
		epc := partsCellOf(t, et, et.VisibleNodes()[0], 0)
		ek := partLabels(t, epc)
		var ids []string
		for _, l := range ek {
			ids = append(ids, strings.TrimPrefix(l.ID(), epc.ID()))
		}
		if got := strings.Join(ids, ","); got != c.want {
			t.Errorf("%s: children = %s (%v), want %s", c.rec["id"], got, labelTexts(ek), c.want)
		}
	}
}

func TestTextPartsTruncatesTrailingRun(t *testing.T) {
	tok := textPartsTheme(t)
	long := "We are shifting Thursday's review to Friday at ten so the platform team can join us."
	tt := textPartsTree(t, []TreeColumn{
		{Title: "From", Field: "from"},
		inboxColumn(600),
	}, map[string]any{"id": "s", "from": "Sam", "subject": "Design review moved", "snippet": long})
	node := tt.VisibleNodes()[0]
	pc := partsCellOf(t, tt, node, 1)
	kids := partLabels(t, pc)
	n0 := kids[0].Measure(render.Constraints{}).W
	n1 := kids[1].Measure(render.Constraints{}).W

	// A narrow column: the subject, the gap and a sliver of the snippet.
	cols := tt.Columns()
	cols[1].Width = n0 + tok.Space(2) + 48 + 2*tt.cellPad()
	tt.SetColumns(cols)
	tt.Layout(tt.Bounds())
	pc = partsCellOf(t, tt, tt.VisibleNodes()[0], 1)
	kids = partLabels(t, pc)
	cb := pc.Bounds()
	if cb.W >= n0+tok.Space(2)+n1 {
		t.Fatalf("cell width %d holds every run (%d); the column is not narrow", cb.W, n0+tok.Space(2)+n1)
	}
	if got := kids[0].Bounds().W; got != n0 {
		t.Errorf("leading run width = %d, want its natural %d", got, n0)
	}
	last := kids[1].Bounds()
	if last.X+last.W != cb.X+cb.W {
		t.Errorf("last run ends at %d, want the cell's right edge %d", last.X+last.W, cb.X+cb.W)
	}
	if vis, _ := kids[1].textLayout(); !strings.HasSuffix(vis, "…") {
		t.Errorf("last run draws %q, want it ellipsized", vis)
	}
	if kids[1].Truncate != TruncateEllipsis {
		t.Errorf("last run Truncate = %v, want TruncateEllipsis", kids[1].Truncate)
	}

	// A column narrower than the first run: the first run ellipsizes into
	// the cell and the second gets no width.
	cols[1].Width = n0/2 + 2*tt.cellPad()
	tt.SetColumns(cols)
	tt.Layout(tt.Bounds())
	pc = partsCellOf(t, tt, tt.VisibleNodes()[0], 1)
	kids = partLabels(t, pc)
	cb = pc.Bounds()
	if got := kids[0].Bounds(); got.X+got.W != cb.X+cb.W || got.W >= n0 {
		t.Errorf("crossing first run = %+v, want it to end at the cell edge %d, narrower than %d", got, cb.X+cb.W, n0)
	}
	if vis, _ := kids[0].textLayout(); !strings.HasSuffix(vis, "…") {
		t.Errorf("crossing first run draws %q, want it ellipsized", vis)
	}
	if got := kids[1].Bounds().W; got != 0 {
		t.Errorf("run after the crossing run has width %d, want 0", got)
	}
	// Re-laying the same cell narrower hides a run it showed before.
	pc.Layout(render.Rect{X: cb.X, Y: cb.Y, W: n0 + tok.Space(2) + n1, H: cb.H})
	if kids[1].Bounds().W == 0 {
		t.Fatal("fixture: the wide re-layout shows no second run")
	}
	pc.Layout(render.Rect{X: cb.X, Y: cb.Y, W: n0 / 2, H: cb.H})
	if got := kids[1].Bounds().W; got != 0 {
		t.Errorf("after a narrower re-layout the second run has width %d, want 0", got)
	}
	if min, want := pc.Hints.Min.W, kids[0].textWidth("…"); min != want {
		t.Errorf("cell min width = %d, want the first run's ellipsis %d", min, want)
	}
}

func TestTextPartsPrecedence(t *testing.T) {
	textPartsTheme(t)
	rec := map[string]any{"id": "a", "subject": "page", "snippet": "the readme", "pct": 0.5}

	// TextParts outrank ValueIcons: a matching icon entry is never consulted.
	both := inboxColumn(400)
	both.ValueIcons = []ValueIcon{{Value: "page", Icon: theme.IconFile}}
	tt := textPartsTree(t, []TreeColumn{both}, rec)
	node := tt.VisibleNodes()[0]
	partsCellOf(t, tt, node, 0)
	if tt.valueIconOwnsCell(node, 0) {
		t.Error("valueIconOwnsCell = true on a column with TextParts")
	}
	if tt.valueIconCell(node, 0) != nil {
		t.Error("valueIconCell built an icon cell on a column with TextParts")
	}
	// The row-height probe measures the parts cell, and reads it as text.
	if _, ok := tt.probeColumnCell(0).(*textPartsCellWidget); !ok {
		t.Errorf("probeColumnCell = %T, want the text-parts cell", tt.probeColumnCell(0))
	}
	if !tt.columnCellIsText(0) {
		t.Error("a parts column must size its rows as text")
	}

	// A CellTemplate outranks TextParts, in cell building and in the probe.
	tmpl := inboxColumn(400)
	tmpl.CellTemplate = &CellTemplate{Widget: "ProgressBar", Props: map[string]string{"Value": "pct"}}
	tt = textPartsTree(t, []TreeColumn{tmpl}, rec)
	node = tt.VisibleNodes()[0]
	if _, ok := tt.cellFor(node, 0).(*ProgressBar); !ok {
		t.Errorf("cell = %T, want the template's *ProgressBar", tt.cellFor(node, 0))
	}
	if tt.textPartsOwnsCell(node, 0) {
		t.Error("textPartsOwnsCell = true under an owning CellTemplate")
	}
	if _, ok := tt.probeColumnCell(0).(*ProgressBar); !ok {
		t.Errorf("probeColumnCell = %T, want the template's *ProgressBar", tt.probeColumnCell(0))
	}

	// CellFor outranks everything.
	tt = textPartsTree(t, []TreeColumn{inboxColumn(400)}, rec)
	tt.CellFor = func(n *TreeNode, col int) core.Widget { return NewLabel("authored", "authored") }
	tt.invalidateCellCache()
	node = tt.VisibleNodes()[0]
	if lbl, ok := tt.cellFor(node, 0).(*Label); !ok || lbl.Text != "authored" {
		t.Errorf("cell = %T, want the authored CellFor Label", tt.cellFor(node, 0))
	}
	if tt.textPartsOwnsCell(node, 0) {
		t.Error("textPartsOwnsCell = true with a CellFor set")
	}

	// A source's own cell in node.Cells loses to the column's parts
	// (usesNodeCell says no), as it loses to a template.
	src := NewTree("tpcells")
	src.HideRoot = true
	src.SuppressHierarchy = true
	src.SetColumns([]TreeColumn{inboxColumn(400)})
	src.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "a", Label: "a", Record: rec, Cells: []core.Widget{NewLabel("src", "page")}}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	src.Refresh()
	src.Layout(render.Rect{W: 640, H: 240})
	node = src.VisibleNodes()[0]
	if len(node.Cells) == 0 || node.Cells[0] == nil {
		t.Fatal("fixture: the row ships no source cell")
	}
	if src.usesNodeCell(node, 0) {
		t.Error("usesNodeCell = true on a column with TextParts")
	}
	partsCellOf(t, src, node, 0)
}

func TestTextPartsSortAndFilterReadField(t *testing.T) {
	textPartsTheme(t)
	// The first run's field (tag) orders the rows the other way round from
	// the column's Field (subject): sort and filter must read Field.
	col := TreeColumn{Title: "Message", Field: "subject", Sizing: ColumnFixed, Width: 400, TextParts: []TextPart{
		{Field: "tag", Style: TextPartStrong},
		{Field: "subject", Style: TextPartMuted},
	}}
	recs := []map[string]any{
		{"id": "b", "subject": "bravo", "tag": "yy"},
		{"id": "a", "subject": "alpha", "tag": "zz"},
		{"id": "c", "subject": "charlie", "tag": "xx"},
	}
	ids := func(tt *Tree) string {
		var out []string
		for _, n := range tt.VisibleNodes() {
			out = append(out, n.Label)
		}
		return strings.Join(out, ",")
	}

	tt := textPartsTree(t, []TreeColumn{col}, recs...)
	tt.toggleSort(0)
	if got := ids(tt); got != "a,b,c" {
		t.Errorf("sorted by the parts column = %s, want a,b,c (by Field subject, not the joined text)", got)
	}

	tt = textPartsTree(t, []TreeColumn{col}, recs...)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "bravo"})
	if got := ids(tt); got != "b" {
		t.Errorf("\"is bravo\" filter = %s, want b (Field's value)", got)
	}
	tt = textPartsTree(t, []TreeColumn{col}, recs...)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "yy bravo"})
	if got := ids(tt); got != "" {
		t.Errorf("an \"is\" filter on the joined text matched %s, want nothing", got)
	}

	// Copying reads Field too.
	tt = textPartsTree(t, []TreeColumn{col}, recs...)
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	defer clipboard.SetClipboardAPI(nil)
	tt.Selection = SelectionMulti
	for _, n := range tt.VisibleNodes() {
		tt.Select(n)
	}
	tt.copySelectionToClipboard()
	got, _ := stub.Get()
	if got != "bravo\nalpha\ncharlie" {
		t.Errorf("copied text = %q, want the Field values %q", got, "bravo\nalpha\ncharlie")
	}
}

func TestTextPartsDisabledRowDims(t *testing.T) {
	tok := textPartsTheme(t)
	col := TreeColumn{Title: "Message", Field: "subject", Sizing: ColumnFixed, Width: 500, TextParts: []TextPart{
		{Field: "subject", Style: TextPartStrong},
		{Field: "snippet", Style: TextPartMuted},
		{Field: "when", Style: TextPartCaption, Separator: " · "},
	}}
	tt := textPartsTree(t, []TreeColumn{col},
		map[string]any{"id": "a", "subject": "Quarterly report", "snippet": "Hi team", "when": "9:41"})
	node := tt.VisibleNodes()[0]
	surf := canvas.NewCPUSurface(660, 260)
	tt.Draw(surf)
	kids := partLabels(t, partsCellOf(t, tt, node, 0))
	if len(kids) != 4 {
		t.Fatalf("children = %v, want subject, snippet, separator, time", labelTexts(kids))
	}
	strong, muted, sep, caption := kids[0], kids[1], kids[2], kids[3]

	node.Disabled = true
	tt.Draw(surf)
	dim := disabledContentColor(tok).Resolve(tok)
	for _, l := range kids {
		if got := l.ResolvedTextColor(); got != dim {
			t.Errorf("disabled run %q colour = %v, want the disabled dim %v", l.Text, got, dim)
		}
	}
	if w := labelWeight(strong); w != render.WeightBold {
		t.Errorf("the dim must keep the Strong run bold, weight %d", w)
	}

	node.Disabled = false
	tt.Draw(surf)
	if got, want := strong.ResolvedTextColor(), treeTone(tt, tok); got != want {
		t.Errorf("re-enabled Strong run colour = %v, want the Tree's text tone %v", got, want)
	}
	for _, l := range []*Label{muted, sep, caption} {
		if got := l.ResolvedTextColor(); got != tok.OnSurfaceVariant {
			t.Errorf("re-enabled %q colour = %v, want OnSurfaceVariant %v", l.Text, got, tok.OnSurfaceVariant)
		}
		if !l.TextColor.IsZero() {
			t.Errorf("re-enabled %q keeps a TextColor overlay %v", l.Text, l.TextColor)
		}
	}
}
