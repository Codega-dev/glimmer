package editors

import (
	"fmt"
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// tableGridAttr is the EmbedNode attr key holding a table's durable state —
// a plain-data map (see encodeGrid). All grid mutations write a fresh
// snapshot to this attr so OpSetAttr undo is a one-step whole-grid swap.
const tableGridAttr = "grid"

// Table columns are built as stretch columns (Width 0): inputs.Tree then
// divides the available width evenly between them, so the grid always fits
// inside the editor's content width and never overflows. Resizing a column
// (Resizable is on) pins it to a fixed width; the rest restretch.

// tableEmbedRenderer is the EmbedRenderer for a block-level table embed. It
// owns a *inputs.Tree in grid-edit mode: the table draws and handles input
// itself once Editor.Children exposes it to the dispatcher, so Paint is a
// no-op. Durable state lives in the embed's "grid" attr; the table is a
// process-local reconstruction rebuilt via rebuildFromAttrs.
//
// **invariant:** Widget returns the same *inputs.Tree for the renderer's
// lifetime (the InteractiveEmbed dispatcher-identity guarantee).
// **invariant:** the table is always in GridEdit mode — it is never a
// plain selectable Tree.
type tableEmbedRenderer struct {
	table *inputs.Tree
	exit  func(EmbedEdge)

	// src is the table's row store: one Row per grid row, keyed r0, r1, …
	// positionally (grids have no row identities; appends only grow the
	// tail, so positional keys are stable). Rebuilt wholesale by
	// rebuildFromAttrs; row edits flow through gridRowMutator as precise
	// Changes so GridEdit keeps working sourced.
	src *inputs.SliceSource[inputs.Row]
	// nextRow numbers fresh row keys; monotonic so a deleted-then-added
	// row can never collide with a live key.
	nextRow int

	// maxW is the editor content width the table fills, set each layout pass
	// by Editor.populateLayoutCache. Measure reports this width so the grid
	// spans the editor and its stretch columns divide the full content width;
	// 0 (pre-layout) reports the natural width.
	maxW int

	// OnCommit, when set, is invoked with a fresh "grid" attr snapshot
	// whenever the table's data really changes (cell commit, row append,
	// cell clear); an announcement that leaves the grid data where it was
	// never fires it, so an unchanged edit records no op.
	// Editor.Children wires it to SetEmbedAttr so a commit becomes one
	// OpSetAttr on the doc.
	OnCommit func(grid map[string]any)

	// syncing guards the rows-changed commit hook during rebuildFromAttrs
	// (undo/redo/dataset reload): the wholesale reload publishes too, but
	// it must not commit a snapshot back over the attr being restored.
	syncing bool

	// committed is the grid data the renderer last committed through
	// OnCommit, or rebuilt from. The rows-changed hook compares a fresh
	// snapshot against it, so an unchanged edit records no op and a
	// gesture that announces its edit twice records exactly one.
	committed gridSnapshot

	// sources is the renderer's authority on each cell's durable value:
	// one entry per body row (by RowKey), one source string per column
	// (column 0 included). headerSources holds the header cells' sources
	// by column index. The row store carries only display text — every
	// mutation writes its source here, and snapshot derives the attr
	// from these bytes.
	sources       map[inputs.RowKey][]string
	headerSources []string

	// canEdit reports whether the hosting editor is editable, so the
	// structure menu can gate on it; onRemove deletes this table from the
	// document as one undo step. wireEmbedCallbacks installs both.
	canEdit  func() bool
	onRemove func()

	// structureMenu is the renderer-owned popup opened by right-click or
	// Shift+F10, created on first open and reused with fresh Items.
	structureMenu *inputs.Menu
}

// newTableEmbedRenderer builds a renderer wrapping an empty grid-edit table.
func newTableEmbedRenderer() *tableEmbedRenderer {
	r := &tableEmbedRenderer{
		table:   inputs.NewTable("tbl-" + nextNodeID()),
		sources: map[inputs.RowKey][]string{},
	}
	r.src = &inputs.SliceSource[inputs.Row]{
		Key: func(rw inputs.Row) inputs.RowKey { return rw.Key },
		Row: func(rw inputs.Row) inputs.Row { return rw },
	}
	r.table.SetSource(r.src)
	// GridEdit commits route through the slice-backed mutator below, so
	// cell edits keep working with no static root behind the table.
	r.table.Mutator = &gridRowMutator{r: r}
	// Dress the grid for sitting inside editor prose: flat header + rounded
	// container (see inputs.TreeEmbedded) rather than the data-pane default.
	r.table.SetVariant(inputs.TreeEmbedded)
	r.table.GridEdit = true
	// CellFor gives every cell the editable Label Tree's default cell would
	// build for it, without the machinery embed rows never use: no Record
	// behind CellRawValue, no templates, glyphs, Editors or totals row. The
	// cell takes its text from the renderer's sources, never from the row:
	// it paints the source's display text and edits the source's edit text,
	// so an unchanged commit writes the cell back unchanged instead of
	// stripping its marks. The edit routes straight to the mutator — the one
	// commit path — and the label refreshes from the stored source.
	r.table.CellFor = func(node *inputs.TreeNode, col int) core.Widget {
		key := r.table.RowKeyOf(node)
		src := r.cellSourceAt(key, col)
		lbl := inputs.NewLabel(fmt.Sprintf("%s.%s.c%d", r.table.ID(), key, col),
			formatCellDisplayText(cellDisplayText(src)))
		lbl.SetEditValue(cellEditValue(src))
		lbl.Wrap = true
		on := theme.Active().Tokens.OnSurface
		if st := r.table.ResolveStyle(&render.Style{TextColor: &on}); st != nil && st.TextColor != nil {
			c := *st.TextColor
			lbl.SetStyle(&render.Style{TextColor: &c})
		}
		lbl.Editable = true
		lbl.SubscribeEdited(func(v string) {
			r.table.Mutator.UpdateCell(node, col, v)
			src := r.cellSourceAt(key, col)
			lbl.SetEditValue(cellEditValue(src))
			lbl.SetText(formatCellDisplayText(cellDisplayText(src)))
		})
		return lbl
	}
	// Grid paste and clear write edit text straight into the row and
	// publish DesignerCellEditedEvent; route it through the one commit
	// path so the source — and the attr — follow the grid.
	r.table.SubscribeDesignerCellEdited(func(ev inputs.DesignerCellEditedEvent) {
		r.table.Mutator.UpdateCell(ev.Node, ev.Col, ev.Text)
	})
	// Every grid-data change publishes through SubscribeRowsChanged; turn
	// it into a fresh whole-grid attr snapshot for the host — but only
	// when the data differs from what was last committed or rebuilt.
	// Grid paste and clear announce the same edit twice (the row refresh
	// publishes, then the grid announces the change itself), and an
	// unchanged edit re-announces what is already stored; each gesture
	// must record one op and an unchanged edit none.
	r.table.SubscribeRowsChanged(func(inputs.RowsChanged) {
		if r.syncing {
			return
		}
		snap := r.snapshot()
		if gridEqual(r.committed, snap) {
			return
		}
		if r.OnCommit == nil {
			return
		}
		r.committed = snap
		r.OnCommit(encodeGrid(snap))
	})
	// "+ Add row" / "+ Add column" affordances — the Tree renders them with
	// host subscribers present and publishes on click.
	r.table.SubscribeAddRow(r.appendRow)
	r.table.SubscribeAddColumn(r.appendColumn)
	r.installStructureMenuHandlers()
	return r
}

// appendRow adds a blank body row. The source reports the insert, the
// Tree announces it, and the SubscribeRowsChanged hook below commits.
func (r *tableEmbedRenderer) appendRow() {
	key := r.freshRowKey()
	r.sources[key] = make([]string, len(r.table.Columns()))
	r.src.Append(r.newRow(key))
	r.table.Refresh()
}

// freshRowKey mints the next positional row key. Monotonic: deleted rows
// never donate their key to a later append.
func (r *tableEmbedRenderer) freshRowKey() inputs.RowKey {
	k := inputs.RowKey(fmt.Sprintf("r%d", r.nextRow))
	r.nextRow++
	return k
}

// appendColumn adds a blank trailing column (and the matching empty cell on
// every row) and commits the change.
func (r *tableEmbedRenderer) appendColumn() {
	cols := r.table.Columns()
	n := len(cols)
	title := fmt.Sprintf("Column %d", n+1)
	cols = append(cols, inputs.TreeColumn{
		Title:     title,
		Resizable: true,
		Sortable:  true,
	})
	r.table.SetColumns(cols)
	for i := range r.src.Items {
		for len(r.src.Items[i].Texts) <= n {
			r.src.Items[i].Texts = append(r.src.Items[i].Texts, "")
		}
	}
	for key, entry := range r.sources {
		for len(entry) <= n {
			entry = append(entry, "")
		}
		r.sources[key] = entry
	}
	r.headerSources = append(r.headerSources, encodeCellEdit(title))
	r.src.Reload()
	r.table.Refresh()
}

func (r *tableEmbedRenderer) Kind() string { return "table" }

// Measure reports the table's size. Width fills the editor content width
// (maxW) so the grid spans the editor and its stretch columns divide the full
// width — the table never opens at a cramped natural width. Before the first
// layout (maxW == 0) it falls back to the natural width. Height is the natural
// header + rows extent.
func (r *tableEmbedRenderer) Measure() render.Size {
	sz := r.table.Measure(render.Constraints{MaxW: r.maxW})
	if r.maxW > 0 {
		sz.W = r.maxW
	}
	return sz
}

// Paint is a no-op: the inputs.Tree is a real dispatcher child (exposed via
// Editor.Children) and draws itself. Implemented only to satisfy
// EmbedRenderer.
func (r *tableEmbedRenderer) Paint(canvas.Surface, render.Point) {}

// Widget returns the table widget so the editor can route mouse / focus /
// keys into it.
func (r *tableEmbedRenderer) Widget() core.Widget { return r.table }

// EnterFromEdge places the table's cell cursor as if the document caret
// crossed in through edge — the embed side of the focus-handoff protocol.
func (r *tableEmbedRenderer) EnterFromEdge(edge EmbedEdge) {
	r.table.GridEnter(embedEdgeToGrid(edge))
}

// SetExitHandler installs the callback invoked when the table's cell cursor
// walks off an edge; it is bridged onto the table's OnGridExit.
func (r *tableEmbedRenderer) SetExitHandler(fn func(EmbedEdge)) {
	r.exit = fn
	r.table.SubscribeGridExit(func(g inputs.GridEdge) {
		if r.exit != nil {
			r.exit(gridEdgeToEmbed(g))
		}
	})
}

// rebuildFromAttrs (re)builds the table's columns and rows from a decoded
// "grid" attr. Used at construction and after undo/redo swaps the attr.
// The attr's cell markdown is the durable value: it lands in sources /
// headerSources, while the columns and rows carry the display text.
func (r *tableEmbedRenderer) rebuildFromAttrs(m map[string]any) {
	g := decodeGrid(m)
	cols := len(g.headers)

	columns := make([]inputs.TreeColumn, cols)
	r.headerSources = make([]string, cols)
	for i := range columns {
		columns[i] = inputs.TreeColumn{
			Title:     g.headers[i].plain,
			Resizable: true,
			Sortable:  true,
		}
		if i < len(g.aligns) {
			columns[i].Align = g.aligns[i]
		}
		r.headerSources[i] = g.headers[i].md
	}

	r.syncing = true
	defer func() { r.syncing = false }()

	items := make([]inputs.Row, 0, len(g.rows))
	r.sources = map[inputs.RowKey][]string{}
	for i, row := range g.rows {
		texts := make([]string, len(row))
		src := make([]string, len(row))
		for j, c := range row {
			texts[j] = c.plain
			src[j] = c.md
		}
		var label string
		if len(row) > 0 {
			label = row[0].plain // col 0 always reads from Label
		}
		key := inputs.RowKey(fmt.Sprintf("r%d", i))
		items = append(items, inputs.Row{
			Key:   key,
			Label: label,
			Texts: texts,
		})
		r.sources[key] = src
	}
	r.nextRow = len(items)

	r.table.SetColumns(columns)
	r.src.Items = items
	r.src.Reload()
	// The rebuilt state is the baseline the commit hook compares against:
	// the attr the doc holds now is what the renderer shows.
	r.committed = r.snapshot()
}

// snapshot reads the table's current columns/rows back into a gridSnapshot —
// the inverse of rebuildFromAttrs. Used to build the attr after an edit.
// Body cells come from sources in VisibleNodes order (skipping unpaged
// placeholders), so what the user sees is what persists; header cells come
// from headerSources unless the column Title has been renamed since (a
// Tree-side rename), in which case the new title becomes the source.
func (r *tableEmbedRenderer) snapshot() gridSnapshot {
	var g gridSnapshot
	cols := r.table.Columns()
	for i, col := range cols {
		g.aligns = append(g.aligns, col.Align)
		src := ""
		if i < len(r.headerSources) {
			src = r.headerSources[i]
		}
		if col.Title != cellDisplayText(src) {
			src = encodeCellEdit(col.Title)
		}
		g.headers = append(g.headers, gridCell{plain: cellDisplayText(src), md: src})
	}
	for _, node := range r.table.VisibleNodes() {
		if node.IsPlaceholder {
			continue
		}
		src := r.sources[r.table.RowKeyOf(node)]
		row := make([]gridCell, len(cols))
		for c := range row {
			s := ""
			if c < len(src) {
				s = src[c]
			}
			row[c] = gridCell{plain: cellDisplayText(s), md: s}
		}
		g.rows = append(g.rows, row)
	}
	return g
}

// gridRowMutator maps the Tree's RowMutator onto the renderer's slice
// source, so GridEdit cell commits, row appends, and row deletes keep
// working with no static root behind the table. Every mutation publishes
// a precise Change; the renderer's OnGridChanged hook (fired by the
// caller paths) re-snapshots into the grid attr.
type gridRowMutator struct {
	r *tableEmbedRenderer
}

// rowIndexOf finds a row's position in the store by key.
func rowIndexOf(items []inputs.Row, key inputs.RowKey) int {
	for i := range items {
		if items[i].Key == key {
			return i
		}
	}
	return -1
}

// InsertRow commits a new row from per-column cell text, mirroring the
// static writeCellText layout (col 0 → Label, rest → Texts). The cells are
// edit text; each becomes its source, padded to the column count, and the
// store row carries display text in a fresh Texts slice of its own.
func (m *gridRowMutator) InsertRow(cells []string, done func(ok bool)) {
	key := m.r.freshRowKey()
	src := make([]string, len(m.r.table.Columns()))
	for i := range src {
		if i < len(cells) {
			src[i] = encodeCellEdit(cells[i])
		}
	}
	m.r.sources[key] = src
	m.r.src.Append(m.r.newRow(key))
	m.changed()
	if done != nil {
		done(true)
	}
}

// UpdateCell commits an edit to one cell of an existing row — the one
// commit path: label commits, grid paste and clear all land here. The
// source is the durable value; the row store is derived from it.
func (m *gridRowMutator) UpdateCell(node *inputs.TreeNode, col int, text string) {
	key := m.r.table.RowKeyOf(node)
	src, ok := m.r.sources[key]
	if !ok {
		return
	}
	current := ""
	if col >= 0 && col < len(src) {
		current = src[col]
	}
	if text != cellEditValue(current) {
		m.r.setCellSource(key, col, encodeCellEdit(text))
		return
	}
	// The source already holds this text. A grid paste wrote the edit text
	// straight into the row store; refresh it back to display.
	m.r.refreshRow(key)
}

// DeleteRow removes an existing row. The embed table is not Deletable, so
// this only serves programmatic callers — implemented for interface
// completeness.
func (m *gridRowMutator) DeleteRow(node *inputs.TreeNode) {
	key := m.r.table.RowKeyOf(node)
	m.r.src.Remove(key)
	delete(m.r.sources, key)
	m.changed()
}

// setCellSource writes one cell's source and refreshes the row it belongs
// to, so the row store (display text) stays derived from the source.
func (r *tableEmbedRenderer) setCellSource(key inputs.RowKey, col int, src string) {
	entry := r.sources[key]
	for len(entry) <= col {
		entry = append(entry, "")
	}
	entry[col] = src
	r.sources[key] = entry
	r.refreshRow(key)
}

// newRow builds the store row for a key's sources: a freshly allocated
// Texts slice holding each column's display text, Label the first
// column's. The store never shares a slice with the sources or with a
// caller, and never holds edit text.
func (r *tableEmbedRenderer) newRow(key inputs.RowKey) inputs.Row {
	src := r.sources[key]
	texts := make([]string, len(src))
	for j, s := range src {
		texts[j] = cellDisplayText(s)
	}
	row := inputs.Row{Key: key, Texts: texts}
	if len(texts) > 0 {
		row.Label = texts[0]
	}
	return row
}

// refreshRow rebuilds one row in the store from its sources — fresh Texts,
// display text only — and publishes it, so the grid shows what the source
// says and the commit hook snapshots the result.
func (r *tableEmbedRenderer) refreshRow(key inputs.RowKey) {
	i := rowIndexOf(r.src.Items, key)
	if i < 0 {
		return
	}
	item := r.src.Items[i]
	fresh := r.newRow(key)
	item.Texts = fresh.Texts
	if len(fresh.Texts) > 0 {
		item.Label = fresh.Label
	}
	r.src.Update(key, item)
}

// changed is the row-mutator commit point. The slice mutation above is
// reported through the source, announced as RowsChanged, and committed by
// the SubscribeRowsChanged hook — so there is nothing to do here directly.
func (m *gridRowMutator) changed() {}

// cellSourceAt returns the stored source for a row key and column, or ""
// when the sources do not carry the cell.
func (r *tableEmbedRenderer) cellSourceAt(key inputs.RowKey, col int) string {
	entry := r.sources[key]
	if col < 0 || col >= len(entry) {
		return ""
	}
	return entry[col]
}

// cellTextAt returns the string content of column c of a table row node:
// col 0 from Label, the rest from Texts.
func cellTextAt(node *inputs.TreeNode, c int) string {
	if c == 0 {
		return node.Label
	}
	if c < len(node.Texts) {
		return node.Texts[c]
	}
	return ""
}

// formatCellDisplayText applies the embed table's cell formatting — the
// time auto-detection Tree's default cells apply to a column with no
// CellType — so a CellFor cell reads exactly like the grid's own cells.
func formatCellDisplayText(text string) string {
	if v, ok := timefmt.Detect(text); ok {
		return timefmt.Auto(v, clock.Now())
	}
	return text
}

// embedEdgeToGrid maps the editor-side EmbedEdge onto the lists-side
// GridEdge. The two enums are kept separate so the public FocusableEmbed
// interface carries no lists type.
func embedEdgeToGrid(e EmbedEdge) inputs.GridEdge {
	switch e {
	case EmbedEdgeBottom:
		return inputs.GridEdgeBottom
	case EmbedEdgeLeft:
		return inputs.GridEdgeLeft
	case EmbedEdgeRight:
		return inputs.GridEdgeRight
	default:
		return inputs.GridEdgeTop
	}
}

// gridEdgeToEmbed maps a lists-side GridEdge back onto an EmbedEdge.
func gridEdgeToEmbed(g inputs.GridEdge) EmbedEdge {
	switch g {
	case inputs.GridEdgeBottom:
		return EmbedEdgeBottom
	case inputs.GridEdgeLeft:
		return EmbedEdgeLeft
	case inputs.GridEdgeRight:
		return EmbedEdgeRight
	default:
		return EmbedEdgeTop
	}
}

// gridCell is one table cell. md is the cell's source — the exact bytes
// between the pipes and its durable value — and plain is
// cellDisplayText(md), the display/edit text the grid shows. An edit
// replaces the source with encodeCellEdit of the edit text, so marks,
// code spans and links survive a save: an untouched cell is written
// back byte for byte.
type gridCell struct {
	plain string
	md    string
}

// markdown returns the cell's serialize form: its source.
func (c gridCell) markdown() string {
	return c.md
}

// gridSnapshot is the decoded, typed form of an EmbedNode's "grid" attr.
// cols is implied by len(headers); rows are padded to that width on decode.
type gridSnapshot struct {
	headers []gridCell
	rows    [][]gridCell
	aligns  []inputs.ColumnAlign
}

// encodeGrid builds the plain-data "grid" attr map from a snapshot. Nested
// slices are []any so the map round-trips through serialization unchanged
// (a decoded array is []any, never []string). "headers"/"rows" hold display
// text; "cellMarkdown" holds every cell's source — the durable value — so
// an attr predating cellMarkdown still decodes (its plain text becomes the
// source).
func encodeGrid(g gridSnapshot) map[string]any {
	headers := make([]any, len(g.headers))
	mdHeaders := make([]any, len(g.headers))
	for i, h := range g.headers {
		headers[i] = h.plain
		mdHeaders[i] = h.md
	}
	rows := make([]any, len(g.rows))
	mdRows := make([]any, len(g.rows))
	for i, row := range g.rows {
		cells := make([]any, len(row))
		mds := make([]any, len(row))
		for j, c := range row {
			cells[j] = c.plain
			mds[j] = c.md
		}
		rows[i] = cells
		mdRows[i] = mds
	}
	aligns := make([]any, len(g.aligns))
	for i, a := range g.aligns {
		aligns[i] = alignToWire(a)
	}
	return map[string]any{
		"headers":   headers,
		"rows":      rows,
		"colAligns": aligns,
		"cellMarkdown": map[string]any{
			"headers": mdHeaders,
			"rows":    mdRows,
		},
	}
}

// decodeGrid reads a "grid" attr map into a typed snapshot. Tolerant of
// missing or ragged fields: every row is padded to the column count so
// rebuildFromAttrs never has to guard cell indices. Attrs predating cell
// markdown (bare-string cells, no "cellMarkdown" section) decode with md
// ""; normalizeCell turns each such cell's plain text into its source, so
// every decoded cell carries its source bytes.
func decodeGrid(m map[string]any) gridSnapshot {
	var g gridSnapshot
	plainHeaders := toStringSlice(m["headers"])
	mdHeaders := toStringSlice(nestedSlice(m["cellMarkdown"], "headers"))
	for i, h := range plainHeaders {
		md := ""
		if i < len(mdHeaders) {
			md = mdHeaders[i]
		}
		g.headers = append(g.headers, normalizeCell(gridCell{plain: h, md: md}))
	}
	cols := len(g.headers)
	plainRows := toAnySlice(m["rows"])
	mdRows := toAnySlice(nestedSlice(m["cellMarkdown"], "rows"))
	for i, r := range plainRows {
		var row []gridCell
		plains := toStringSlice(r)
		mds := []string{}
		if i < len(mdRows) {
			mds = toStringSlice(mdRows[i])
		}
		for j, p := range plains {
			md := ""
			if j < len(mds) {
				md = mds[j]
			}
			row = append(row, normalizeCell(gridCell{plain: p, md: md}))
		}
		if len(row) > cols {
			cols = len(row)
		}
		g.rows = append(g.rows, row)
	}
	for len(g.headers) < cols {
		g.headers = append(g.headers, gridCell{})
	}
	for i := range g.rows {
		for len(g.rows[i]) < cols {
			g.rows[i] = append(g.rows[i], gridCell{})
		}
	}
	for _, a := range toAnySlice(m["colAligns"]) {
		ai, _ := a.(int)
		g.aligns = append(g.aligns, alignFromWire(ai))
	}
	return g
}

// alignToWire maps a column alignment to the number the "colAligns" attr
// stores. The numbers predate inputs.ColumnAlignAuto (Left 0, Center 1,
// Right 2), so stored documents keep their meaning; Auto takes 3.
//
// **invariant:** the wire numbers never follow the inputs.ColumnAlign
// ordinals; alignFromWire is the exact inverse.
func alignToWire(a inputs.ColumnAlign) int {
	switch a {
	case inputs.ColumnAlignCenter:
		return 1
	case inputs.ColumnAlignRight:
		return 2
	case inputs.ColumnAlignAuto:
		return 3
	default:
		return 0
	}
}

// alignFromWire inverts alignToWire; an unknown number decodes as Left.
func alignFromWire(n int) inputs.ColumnAlign {
	switch n {
	case 1:
		return inputs.ColumnAlignCenter
	case 2:
		return inputs.ColumnAlignRight
	case 3:
		return inputs.ColumnAlignAuto
	default:
		return inputs.ColumnAlignLeft
	}
}

// toStringSlice coerces an attr value to []string, dropping non-string
// entries (a missing or wrong-typed field reads as empty).
func toStringSlice(v any) []string {
	var out []string
	for _, e := range toAnySlice(v) {
		s, _ := e.(string)
		out = append(out, s)
	}
	return out
}

// nestedSlice reads m[key] out of a nested attr map (e.g. the
// "cellMarkdown" section), returning nil when the section is absent.
func nestedSlice(m any, key string) any {
	sec, _ := m.(map[string]any)
	if sec == nil {
		return nil
	}
	return sec[key]
}

// toAnySlice coerces an attr value to []any, returning nil when it is not a
// slice (a missing or wrong-typed field).
func toAnySlice(v any) []any {
	s, _ := v.([]any)
	return s
}

// gridEqual reports whether two decoded grids hold the same data: each
// cell's source (md) — plain is derived from the source, so it never adds
// a difference — and the column alignments. Explicit slice comparison
// rather than reflect.DeepEqual — glimmer is a TinyGo/wasm candidate and
// avoids runtime reflect (enforced by the conformance suite).
func gridEqual(a, b gridSnapshot) bool {
	eqCell := func(x, y gridCell) bool { return x.md == y.md }
	eqRow := func(x, y []gridCell) bool { return slices.EqualFunc(x, y, eqCell) }
	return slices.EqualFunc(a.headers, b.headers, eqCell) &&
		slices.EqualFunc(a.rows, b.rows, eqRow) &&
		slices.Equal(a.aligns, b.aligns)
}

// tableEmbedOf returns the tableEmbedRenderer when block is a paragraph whose
// sole child is a table embed, else nil.
func tableEmbedOf(block Node) *tableEmbedRenderer {
	kids := block.Children()
	if len(kids) != 1 {
		return nil
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok || eb.Renderer == nil {
		return nil
	}
	ter, _ := eb.Renderer.(*tableEmbedRenderer)
	return ter
}

// syncEmbedRenderers rebuilds any table or fence embed whose process-local
// widget no longer matches its durable attrs ("grid" / "body"), and resyncs an
// image embed whose url or alt moved, dropping its cached picture. That is the
// after-effect of an undo/redo that swapped an attr, or of the image dialog's
// Apply. An embed whose widget already matches (e.g. the op was that embed's
// own commit) is left untouched so its cursor and scroll position survive.
// Called from applyOp / Undo / Redo.
func (e *Editor) syncEmbedRenderers() {
	if e.Doc == nil {
		return
	}
	for _, leaf := range LeavesInOrder(e.Doc) {
		eb, ok := leaf.(*EmbedNode)
		if !ok {
			continue
		}
		switch r := eb.Renderer.(type) {
		case *tableEmbedRenderer:
			attr, ok := eb.Attr(tableGridAttr).(map[string]any)
			if !ok {
				continue
			}
			if gridEqual(decodeGrid(attr), r.snapshot()) {
				continue
			}
			r.rebuildFromAttrs(attr)
		case *fenceEmbedRenderer:
			r.syncFromAttrs(eb)
		case *imageEmbedRenderer:
			// The renderer keeps the url and alt it was built with and
			// resolves once, so an attr change (the image dialog's Apply, or
			// an undo/redo of it) must be pushed in and the cached image
			// dropped, or the old picture stays on screen.
			url, _ := eb.Attr("url").(string)
			alt, _ := eb.Attr("alt").(string)
			if url == r.url && alt == r.alt {
				continue
			}
			r.url, r.alt = url, alt
			r.img = nil
			r.resolved = false
		}
	}
}

// newTableEmbed builds a table-embed leaf: a paragraph-ready EmbedNode whose
// renderer is a tableEmbedRenderer and whose "grid" attr holds the durable
// state. headers/rows/aligns may be ragged; decodeGrid normalises them.
// The strings are edit text (pipes and line breaks unescaped); normalizeCell
// encodes each into the cell's source.
func newTableEmbed(headers []string, rows [][]string, aligns []inputs.ColumnAlign) *EmbedNode {
	cells := func(ss []string) []gridCell {
		out := make([]gridCell, len(ss))
		for i, s := range ss {
			out[i] = normalizeCell(gridCell{plain: s})
		}
		return out
	}
	g := gridSnapshot{aligns: aligns, headers: cells(headers)}
	for _, r := range rows {
		g.rows = append(g.rows, cells(r))
	}
	return newTableEmbedFromSnapshot(g)
}

// newTableEmbedCells builds a table-embed leaf from fully-specified cells,
// normalising each into the codec's canonical pair (md the cell's source,
// plain its display text) so callers may hand in raw marks or plain text.
func newTableEmbedCells(headers []gridCell, rows [][]gridCell, aligns []inputs.ColumnAlign) *EmbedNode {
	for i := range headers {
		headers[i] = normalizeCell(headers[i])
	}
	for _, row := range rows {
		for i := range row {
			row[i] = normalizeCell(row[i])
		}
	}
	return newTableEmbedFromSnapshot(gridSnapshot{headers: headers, rows: rows, aligns: aligns})
}

func newTableEmbedFromSnapshot(g gridSnapshot) *EmbedNode {
	attr := encodeGrid(g)
	r := newTableEmbedRenderer()
	r.rebuildFromAttrs(attr)
	n := NewEmbedNode(r)
	n.SetAttr("kind", "table")
	n.SetAttr(tableGridAttr, attr)
	return n
}
