package inputs

import (
	"fmt"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TreeColumn describes one column of a Tree: its title text plus sizing.
//
// Sizing selects how the width is derived — see ColumnSizing. The zero value
// (ColumnAuto) fits the column to its content and then shares any leftover
// space with the other growing columns, so a bare TreeColumn{Title: "Name"}
// does the right thing. Width is the pinned basis only when Sizing is
// ColumnFixed; MinWidth / MaxWidth clamp every mode, and Flex weights the
// leftover split among growers.
//
// CellType is a host hint naming the widget type for the column's
// default cells (e.g. "Label", "Button", "ColorField"). Glimmer's
// Tree does not read it — it lives on the struct so hosts can
// round-trip the choice through Go-source persistence (Columns =
// []glimmer.TreeColumn{...}). Consumers like a host catalog read it
// to construct the right cell widget when CellFor is unset. Empty =
// "Label" by convention.
//
// Sortable, when true, marks the column header as clickable and renders
// a sort-direction caret (▲ / ▼) when this column is the active sort
// column. Resizable enables drag-to-resize on the column's right edge;
// a completed drag pins the column (Sizing = ColumnFixed, Width = the
// dragged-to width) so the next columnWidths() call sees the user's choice
// rather than re-deriving a width they just overrode.
//
// ValueIcons optionally maps a cell's display text to an icon drawn in its
// place, with the value kept as the hover text so sorting, filtering and
// copying still read the value. TextParts optionally shows several row fields
// on one line, each in its own text role, with the same display-only
// contract.
type TreeColumn struct {
	Title string

	// Sizing selects the width policy: ColumnAuto (fit content, then share
	// leftover — the zero value), ColumnContent (fit content, never grow),
	// ColumnFixed (pinned to Width), or ColumnStretch (ignore content, split
	// space by Flex weight).
	Sizing ColumnSizing

	// Width is the pinned width, read only when Sizing is ColumnFixed. It is
	// also where a drag-resize and AutoFitColumn write their result.
	Width int

	// Flex weights this column's share of leftover space against the other
	// growing columns (ColumnAuto / ColumnStretch). Zero reads as 1, so
	// leftover splits evenly by default; set 2 to claim twice the slack of a
	// weight-1 peer. Ignored by ColumnFixed / ColumnContent, which never grow.
	Flex int

	// MinWidth is a hard floor. The column never resolves narrower, even when
	// the grid overflows its bounds — the effective floor is the larger of
	// this and the cell widget's own intrinsic min.
	MinWidth int

	// MaxWidth caps the column; 0 leaves it unbounded. A grower that hits its
	// cap freezes there and its unclaimed space redistributes to the others.
	MaxWidth int

	CellType string

	// CellTemplate, when set, declares the widget every cell of the column
	// renders — a catalog widget plus a prop → row-field mapping — so a designed
	// file can say "a ProgressBar bound to row.pct" without Go in its sibling.
	// An authored Tree.CellFor still wins; see CellTemplate.
	CellTemplate *CellTemplate

	// Field binds this column to a data.Row.Record key (mirrored onto
	// TreeNode.Record). When set on a source-mode Tree, the default cell and
	// the CellFromType hook read the value from node.Record[Field] rather
	// than the position-indexed node.Texts[col] — so a consumer can author
	// any subset / ordering of columns over the same field-keyed rows. Empty
	// (the default) keeps the positional behaviour, so existing columns are
	// unaffected. See TreeNode.Record and Tree.CellRawValue.
	//
	// An empty Field paired with a CellType is the sanctioned "action column":
	// the column binds no data and renders whatever CellFromType builds for it
	// (typically a Button that calls FireRowAction). Such a column carries no
	// row value and is skipped by the data-driven paths (write-back, filtering).
	Field string

	// ValueKind declares the type of the value behind Field — "bool",
	// "string", "number", "enum", … — as design-time schema for tooling
	// (a binding wizard offers only cell renderers valid for the kind).
	// Free-form: consumers define the vocabulary. glimmer reads "number" and
	// "currency" for default alignment (see EffectiveAlign) and attaches no
	// other behaviour to it. Empty means undeclared (tooling applies no
	// constraint).
	ValueKind string

	Sortable  bool
	Resizable bool

	// FilterKind classifies this column for filtering — which operators its
	// filter offers (text: contains/equals/starts-with plus is-one-of /
	// is-not-one-of; enum: equals plus the same two; number/date: equals plus
	// greater/less; flag: equals) and whether the value is typed or picked.
	// The zero value (Auto) lets the Tree derive it from ValueKind/CellType +
	// the column's value set; a host sets it explicitly to force a kind on a
	// column whose cells aren't the built-in widget. See Tree.ColumnFilterKind.
	FilterKind FilterKind

	// NoFilter suppresses the column's filter affordance even when the Tree's
	// ShowFilter is on: no funnel badge paints and a FilterBar omits the column
	// from both its chips and its "Add filter" picker. A data binding sets this
	// on a column whose field is already pinned by a fixed (constant) filter —
	// the SQL-view case — so the user can't add a redundant, no-op filter over a
	// value the query hard-codes. See Tree.ColumnFilterable / SetColumnNoFilter.
	NoFilter bool

	// Align controls horizontal alignment of both the header title and
	// the per-row cell content within this column. The zero value,
	// ColumnAlignAuto, right-aligns number columns and left-aligns the rest
	// (see EffectiveAlign), as M3 and MUI tables do; an explicit Left,
	// Center or Right always wins. Use Center for narrow action columns
	// (Button/Chip/ComboBox); header and content honour the same effective
	// value so they never drift apart.
	Align ColumnAlign

	// HideTitle leaves this column's header cell blank while Title keeps
	// naming the column everywhere else (the filter bar and its Add filter
	// picker, bulk edit, the insert row's placeholder, the actions
	// overflow, column-value queries), so a column of icons can drop its
	// header word and stay filterable. An empty Title is not the same: a
	// column with no Title is left out of the filter bar. A hidden title
	// has no sort target (no sort caret paints, even when the Tree is
	// sorted by this column from code) and a header double-click does not
	// rename it.
	HideTitle bool

	// ValueIcons maps cell values to icons. A cell whose display text equals
	// an entry's Value draws that entry's Icon alone, with the text as its
	// tooltip. A value with no entry, an entry with no Icon, and an icon name
	// the theme does not know all draw the value as text. Sorting, filtering
	// and copying keep reading the value. Empty leaves the column as it is.
	ValueIcons []ValueIcon

	// RowIcon, when true, means this column's ValueIcons mark the row: the
	// column's own cells draw as plain text, and the first matching ValueIcons
	// entry supplies the row's column-0 leading icon inked by the entry's Tone.
	RowIcon bool

	// ValueStyle picks how ValueIcons draw: ValueStyleIcon (the zero value)
	// as above, or ValueStyleChip, where every non-empty value is a status
	// chip with the entry's Icon (optional), Tone and Label, and a value with
	// no entry is a neutral chip of the raw text. Sorting, filtering and
	// copying keep reading the raw value. A column with an Editor keeps the
	// editor's cell.
	ValueStyle ValueStyle

	// Editor declares how this column edits. EditNone (the zero value) makes
	// the column read-only; any other Kind makes it editable, whatever
	// Tree.Editable says (Editable only edits the row label of a tree with
	// no declared columns). A static option list belongs here as EditChoice;
	// Designer.CellDropdownFor is only for options that come from a host at
	// run time. See CellEditor.
	Editor CellEditor

	// TextParts shows several row fields on one line in this column, each
	// run in its own text role (a bold subject, then a muted snippet). Runs
	// sit one gap apart, or around a run's Separator; every run before the
	// last keeps its natural width and the last ellipsizes into what is
	// left. A part whose value is empty is skipped with its separator.
	// Parts are display only: sorting, filtering and copying keep reading
	// Field, so set Field to the first part's field. A CellFor or a
	// CellTemplate still wins over the parts, and a column with parts never
	// consults ValueIcons. Empty leaves the column as it is.
	TextParts []TextPart

	// ActionsAnchor places the row actions in this column under
	// ActionsRevealOnHover: on the shown row the actions replace this column's
	// cell (the date swapped for the actions), right-aligned in the column, and
	// run left over the neighbouring cells on the same fade and scrim when the
	// column is narrower than they are. The first column with ActionsAnchor
	// wins; an action column cannot anchor. With no anchor the actions sit at
	// the row's trailing edge. Ignored under ActionsRevealAlways. On the last
	// data column the anchor's right edge is the row's trailing edge, so the
	// placement matches the unanchored one and only the replaced cell differs,
	// which shows only when the group is narrower than the column.
	ActionsAnchor bool

	// Aggregate is the reduction this column's cell in the totals row shows
	// when the Tree's ShowTotals is on: AggregateSum, AggregateCount,
	// AggregateAverage, AggregateMin or AggregateMax over every top-level row
	// the table lists under its current rules, never a loaded page of them.
	// The value is formatted through the column's own formatter and aligned
	// by Align. AggregateNone (the zero value) leaves the column's totals
	// cell empty; the first such column carries the Tree's TotalsLabel. See
	// tree_totals.go.
	Aggregate ColumnAggregate
}

// TextPart is one run of a column's one-line text: a row field and the text
// role it paints in.
type TextPart struct {
	Field     string        // row record key (dotted paths allowed, as CellTemplate props)
	Style     TextPartStyle // the run's text role
	Separator string        // text drawn before this run when an earlier run showed; "" = a gap
}

// TextPartStyle is the text role one TextPart paints in:
//
//   - TextPartBody: the column's normal cell text, in the Tree's text tone.
//   - TextPartStrong: body size, bold (render.WeightBold), in the cell text tone.
//   - TextPartMuted: body size, regular, in OnSurfaceVariant.
//   - TextPartCaption: the Caption role (theme.UITextStyleCaption), in
//     OnSurfaceVariant, on the Body baseline.
type TextPartStyle int

const (
	TextPartBody    TextPartStyle = iota // the column's normal cell text
	TextPartStrong                       // body size, bold (render.WeightBold), cell text tone
	TextPartMuted                        // body size, regular, OnSurfaceVariant
	TextPartCaption                      // UITextStyleCaption, OnSurfaceVariant
)

// ValueStyle picks how a column with ValueIcons draws its values.
//
// **invariant:** the zero value (ValueStyleIcon) is today's behaviour, so a
// column that never sets ValueStyle is unchanged; the style only changes what
// is drawn, never what sort, filter and copy read (the raw value).
type ValueStyle int

const (
	// ValueStyleIcon draws a matched value as its Icon alone; anything else is
	// text. It is the zero value.
	ValueStyleIcon ValueStyle = iota
	// ValueStyleChip draws every non-empty value as a status chip
	// (NewStatusChip): a matched entry's Icon, Tone and Label, a neutral
	// icon-less chip of the raw text for an unmapped value. An empty value
	// draws the ordinary empty text cell.
	ValueStyleChip
)

// ValueIcon pairs one cell value with the icon a column draws in its place.
type ValueIcon struct {
	Value string // compared with the cell's display text, ignoring case
	Icon  string // an icon name from the active theme's IconProvider; "" draws the value as text

	// Tone is the value's status tone: the chip's soft pair in a chip column
	// (ValueStyleChip), and the icon's ink in an icon column when Color is
	// zero; ToneNeutral, the zero value, keeps the column's text tone.
	Tone Tone

	// Label is the words shown for the value: the chip text in a chip column,
	// the hover text in an icon column; empty uses the value.
	Label string

	// Color tints the icon. It is ignored in chip style (ValueStyleChip),
	// where Tone is the colour. Zero draws it in the column's text tone
	// (today's behaviour); a theme token follows theme changes, a literal
	// does not.
	Color theme.ColorValue
}

// ColumnAlign selects horizontal alignment for a column's header title
// and cell content. Both honour the same value so the header and the
// rendered cells can never drift out of alignment.
type ColumnAlign int

const (
	// ColumnAlignAuto is the zero value: Auto right-aligns number columns
	// and left-aligns the rest. TreeColumn.EffectiveAlign resolves it.
	ColumnAlignAuto ColumnAlign = iota
	ColumnAlignLeft
	ColumnAlignCenter
	ColumnAlignRight
)

// EffectiveAlign resolves the column's alignment, never returning
// ColumnAlignAuto. An explicit Align wins. Auto resolves to Left for a
// column whose cells are a template, value icons or text parts; to Right
// for a "number" / "NumberInput" CellType; to Right for a plain ("" or
// "Label") CellType whose ValueKind is "number" or "currency" or whose
// Editor edits numbers; otherwise to Left.
//
// **invariant:** every reader of a column's alignment (body cells, header
// title, sort caret and its hit rect, totals, column menu) goes through
// EffectiveAlign, so they agree.
func (c TreeColumn) EffectiveAlign() ColumnAlign {
	if c.Align != ColumnAlignAuto {
		return c.Align
	}
	if c.CellTemplate != nil || len(c.ValueIcons) > 0 || len(c.TextParts) > 0 {
		return ColumnAlignLeft
	}
	switch c.CellType {
	case "number", "NumberInput":
		return ColumnAlignRight
	case "", "Label":
		if c.ValueKind == "number" || c.ValueKind == "currency" || c.Editor.Kind == EditNumber {
			return ColumnAlignRight
		}
	}
	return ColumnAlignLeft
}

// SortDir is the active sort direction for a Tree column.
type SortDir int

const (
	SortNone SortDir = iota
	SortAsc
	SortDesc
)

// RowSeparator selects how rows are visually separated. Material 3 data tables
// separate rows with a 1dp divider — not the alternating "zebra" fill of
// older/spreadsheet tables — so RowDividers is the default. Column dividers
// (vertical gridlines) are independent and opt-in via Tree.ColumnDividers
// (off by default, matching Material 3 data tables); RowDividers + ColumnDividers
// gives a full spreadsheet grid.
//
// MinimalChrome overrides this to RowNone (Menu / flat-List look).
type RowSeparator int

const (
	RowDividers RowSeparator = iota // 1dp OutlineVariant divider per row (Material 3 default)
	RowZebra                        // alternating Surface fill, no divider
	RowNone                         // neither — rely on hover/selection state layers
)

// rowSeparator returns the effective row-separation style: MinimalChrome
// forces RowNone (legacy Menu / flat-List callers), otherwise RowSeparator.
func (tt *Tree) rowSeparator() RowSeparator {
	if tt.MinimalChrome {
		return RowNone
	}
	return tt.RowSeparator
}

// columnDividerHotZone is the half-width on either side of the column
// divider in which a press starts a resize drag.
const columnDividerHotZone = 4

// columnReorderThreshold is the pointer travel (px) past which a header
// press is treated as a column-reorder drag rather than a sort click.
const columnReorderThreshold = 5

// emptyTreeMinNaturalW() is the width Tree.Measure reports when the Tree
// has no columns at all. With columns present the natural width is the
// sum of each column's intrinsic width (header text + caret reservation
// + cell padding for stretch columns, Width for pinned columns) so a
// Tree placed in a shrink-to-fit parent collapses to a compact, header-
// legible size. This floor only catches the zero-column edge case so a
// freshly-built empty Tree is still visible.
const emptyTreeMinNaturalWMult = 40

// Tree pairs a hierarchical tree (rows expand and collapse) with a
// grid of arbitrary widget cells. It is the base implementation used by
// Table (flat) and List (single-column); use Tree
// directly when you need both hierarchy and multi-column content.
//
// Caret rendering is fixed to column 0 so the visual hierarchy stays
// readable regardless of cell types.
//
// Cells are constructed lazily by CellFor and cached per (node, col)
// so the cells aren't rebuilt every frame. The cache invalidates on
// SetRoot, Refresh, or column-count changes; explicit cell churn (e.g.
// the user editing a Label inside a cell) is preserved across redraws.
//
// Tree also supports an optional Source-driven mode: call SetSource
// with a DataSource and Tree pages rows in via the adapter, paints
// skeleton placeholders for in-flight rows, and re-renders on row-level
// Change deltas. Static callers that drive Root directly are
// unaffected — Source == nil keeps every old code path intact.
//
// **invariant:** in static mode Selected only contains *TreeNode
// pointers reachable from Root. Pointers stay valid across expand /
// collapse since rows aren't re-allocated; SetRoot clears the map.
// **invariant:** in Source mode the adapter keeps one *TreeNode per
// RowKey across refetches so Selected, the cell cache, and Expanded
// state survive paging. ChangeRemove (and SetSource) are the only
// sanctioned mid-life node departures; Tree drops the departing node
// from Selected in the same step.
// **invariant:** a Tree inside a paper that draws a frame (a Card, an
// Outlined or visibly Filled Container) draws no fill or border of its own.
type Tree struct {
	*core.BaseWidget
	// columns and root are method-backed (see Columns / SetColumns /
	// AddColumn / InsertColumn / RemoveColumn for the column slice, and
	// Root / SetRoot for the root). Direct write would skip cell-cache
	// invalidation (columns) or stale selection/affordance cleanup
	// (root); the warning at the AddColumn doc comment is now enforced
	// by the type system.
	columns []TreeColumn
	root    *TreeNode

	// source, when set, drives Tree's rows via the DataSource adapter
	// instead of the eager Root/Children layout. Written only by SetSource
	// (which also wires the Changes subscription and Columns adoption);
	// read through Source.
	source DataSource
	fetch  data.FetchState
	// dataTick advances once per Update while the root page is still
	// unanswered, so the waiting skeleton bars shimmer with the Skeleton
	// widget's pulse. Frozen once the first answer lands.
	dataTick int
	// dataErrLabel / dataErrBtn are the owned failed-page row's text and
	// "Try again" button (see tree_data_states.go), built on first use and
	// parented to the Tree without AddChild, like the empty state.
	dataErrLabel *Label
	dataErrBtn   *Button

	// PageLimit overrides the per-Children page size requested in Source
	// mode. Zero falls back to defaultPageLimit.
	PageLimit int

	// Pagination selects the footer paging chrome (see tree_pagination.go).
	// PaginationOff (the default) keeps the current auto-window-on-scroll
	// behaviour; PaginationFooter reserves a sticky band with Previous /
	// Next and a "Showing X–Y of N" label over the root window. Set via
	// SetPagination; do not assign directly (it clamps the page offset).
	Pagination PaginationMode

	// pageOffset is the root-window start index when paginating, always a
	// multiple of pageLim(). Reset by SetSource and root reloads.
	pageOffset int

	// Source-mode bookkeeping. All nil/empty in static mode.
	unsubChanges func()
	srcKids      map[RowKey]*windowedKids
	srcVisMeta   []srcRowMeta
	srcNodeKey   map[*TreeNode]srcNodeRef

	// srcPendingFetch collects subtree keys whose first page must be
	// requested AFTER the current flatten completes. Fetching mid-flatten
	// (via ensureKids) re-enters refresh through a synchronous source's
	// page callback and appends the rest of the walk twice. Non-nil only
	// for the duration of refreshSource.
	srcPendingFetch map[RowKey]bool

	// colPerm is the composed column permutation display-order rows are
	// materialised in (nil = record order). Set by moveColumn in source
	// mode; the adapter applies it to freshly paged rows so a reload
	// can't un-move the display. Static mode mutates its model instead
	// and never sets this.
	colPerm []int

	// CellFor builds the widget for one cell. Called once per visible
	// (node, col) pair; results are cached. Return nil to render an
	// empty cell.
	CellFor func(node *TreeNode, col int) core.Widget

	// RowPadV is the cell content padding, as a whole SpacingBase multiple
	// applied to ALL FOUR sides of a cell's content: a row is
	// contentHeight + 2*Space(RowPadV) tall, and cellPad() insets content by
	// Space(RowPadV) left and right — so text has uniform margins all around
	// from this one value. Rows FIT their content (a wrapping cell grows the
	// row; see CellTruncate) and this is the space added on top. It governs the
	// header identically, so header and single-line rows always match. There is
	// no absolute row/header HEIGHT field: a caller needing an exact pixel height
	// overrides rowH()/headerH() in a subclass. A widget STYLE slot: variants set
	// it and the host surfaces it in the Style section as a whole-number
	// multiple.
	RowPadV int
	// SeparatorPadV is the vertical padding, as a whole SpacingBase
	// multiple, above and below a separator row's 1px rule: a separator
	// row is 2*Space(SeparatorPadV)+1 tall regardless of RowPadV or
	// RowHeightFn. Defaults to theme.GapUnitDefault.
	SeparatorPadV int
	// CellPad overrides the per-side horizontal cell content inset (pixels). Zero
	// falls back to the row's vertical pad (Space(RowPadV), 12dp by default) via
	// cellPad(). A code-only knob (not host-exposed): a dense, spreadsheet-
	// style grid sets a smaller value so cell text sits closer to the column edge.
	CellPad int
	// RowHeightFn, when set, returns the desired height for a given node
	// instead of using the fixed RowH. Called once per visible row at
	// Layout time and cached for the rest of the frame; the result is
	// min-clamped to 1 so a buggy callback can't collapse a row.
	// Mirrors the "auto row height" affordance in MUI DataGrid — needed
	// when a cell editor wraps to multiple lines (e.g. a chip composite
	// that flows onto a second row) and the row would otherwise clip
	// the wrapped content.
	RowHeightFn func(*TreeNode) int
	// Indent is the horizontal step per tree depth, applied to column 0 only, a
	// whole SpacingBase multiple. Zero resolves to Space(theme.IndentUnitDefault)
	// (16dp) via indentStep() / IndentStepPx(). A Space-multiple style slot.
	Indent int

	// IndentGuides draws a subtle 1px vertical rule per ancestor level in
	// column 0 so deep nesting stays scannable. Off by default (data
	// tables keep their guide-free look); real tree views like
	// FileExplorer opt in.
	IndentGuides bool

	// SuppressHierarchy hides caret + indent reservation in column 0.
	// Table sets this so flat tables don't reserve space for a
	// caret column they'd never paint.
	SuppressHierarchy bool

	// SuppressCaret hides the expand/collapse carets and releases their
	// slot, while keeping the per-depth nesting indent. Rule groups never
	// collapse, so their rows keep the indent but reserve no caret slot.
	// SuppressHierarchy hides both; set that for flat tables instead.
	SuppressCaret bool

	// SuppressHeader skips the header strip render and makes headerH()
	// return 0. List sets this so a single-column list doesn't
	// show a column header.
	SuppressHeader bool

	// CellTruncate is how a default cell handles text wider than its column.
	// TruncateWrap (the data-table default, set by NewTree) wraps to multiple
	// lines and the row grows to fit the tallest wrapped cell — a value is never
	// silently cut. Single-line surfaces opt out: menus / dropdowns / the file
	// tree set TruncateEllipsis ("Configure lo…"), and TruncateNone hard-clips.
	// Only affects the built-in label cell; an authored CellFor owns its own
	// overflow.
	CellTruncate TruncationMode

	// WrapHeader wraps a column title that is wider than its column at its
	// spaces, and the header grows with it, so a column needs room only for its
	// title's longest word. Off, a title is one line and its column is never
	// narrower than that. The Embedded variant sets it.
	WrapHeader bool
	headerWrap headerWrapMemo

	// FitColumns, when set, decides the column widths in place of each column's
	// Sizing: given the width the columns share, the least width of each (its
	// title and its cell widgets) and the width that shows its title on one
	// line, it returns one width per column. A column never gets less than its
	// least width. Widths that add up to more than total overflow the grid as
	// any others do (see OverflowX). It is asked again when the width, the
	// columns or the cells change.
	FitColumns func(total int, least, titles []int) []int

	// HideRoot hides the Root node itself from the flattened visible
	// list — only its Children are rendered. List and Table
	// set this so callers see N rows for N items rather than N+1
	// (root + N items). Real tree views (FileExplorer) leave it false
	// so the root folder shows up as the first row.
	HideRoot bool

	// RowOffset reserves pixels above the first row, in addition to
	// headerH(). Useful for embedding a sticky toolbar / breadcrumb
	// strip drawn by a parent widget; rows render starting at
	// Bounds().Y + headerH() + RowOffset, hit-tests in this strip
	// return -1 from RowAt.
	RowOffset int

	// ScrollY shifts the row block upward by this many pixels. The
	// caller is responsible for clamping to [0, TotalRowsHeight -
	// viewport]. Designed for parents that own their own scrollbar
	// (e.g. FileExplorer with a sticky toolbar).
	ScrollY int

	// ScrollX shifts the column block left by this many pixels — the
	// horizontal peer of ScrollY. On an axis that scrolls itself
	// (OverflowX Auto/Scroll, or Default resolving to Auto) the Tree
	// drives this field; on an OverflowVisible axis the caller clamps
	// to [0, max(0, TotalColumnsWidth - viewport)] and owns the
	// scrollbar. The axes are independent: a Visible X axis leaves
	// ScrollX to its owner while Y still scrolls, and vice versa.
	//
	// Columns [0, FrozenCols) are exempt: they pin to the left edge and
	// never scroll (the Gantt timeline pattern — frozen task grid beside a
	// scrolling date area). Zero (the default) scrolls every column, which
	// is the historical behaviour.
	//
	// It only has anything to reveal when the columns can't be squeezed into
	// the Tree's bounds — resolveColumnWidths shrinks toward the viewport
	// first and overflows only once every column sits on its floor. Both
	// affordances anchored to the right edge (the header "+ Add column" slot
	// and the per-row delete "✕") stay pinned there rather than scrolling
	// away, so they remain reachable at any offset.
	ScrollX int

	// FrozenCols pins the first N columns to the Tree's left edge so
	// horizontal scrolling reveals only the remaining columns. Set via
	// SetFrozenCols, which clamps to [0, len(columns)]; do not assign a
	// negative value directly. The frozen block must fit the viewport on
	// its own — a frozen block wider than the viewport clips, it never
	// scrolls.
	FrozenCols int

	// TimelineCol selects the column that renders the Gantt timeline
	// instead of a plain header title: when >= 0 and TimelineScale is set,
	// the header paints the dual-tier date header for that column and
	// GanttCellFor-built bars position against the same scale. Negative
	// (the default, set by NewTree) disables the timeline treatment.
	TimelineCol int

	// TimelineScale is the shared date→x mapping the timeline column's
	// header and every GanttBar cell read. Nil (the default) means no
	// timeline behaviour even when TimelineCol names a column.
	TimelineScale *GanttTimescale

	// GanttOverlay, when non-nil, paints the cross-row timeline chrome
	// after the rows: dependency arrows, the today line, and the project
	// boundary lines. Per-cell widgets clip to their column and cannot
	// span rows, so this pass owns everything that crosses a row edge.
	GanttOverlay *GanttOverlayConfig

	// TimelineFit, when set, makes the timeline span [Start, End] across the
	// timeline column at whatever width the Tree is granted: every Layout
	// refits the scale's Origin and PixelsPerDay, so the chart never scrolls
	// sideways and the Tree takes the width it is offered. The scale's other
	// options (SubDay, Tick, TickFormat, Exclude) are kept. Nil (the default)
	// leaves the scale as the caller built it.
	TimelineFit *GanttFit

	// RowPointer, when set, is asked about the row under the pointer, and the
	// pointer cursor shows over a row it accepts: for a figure whose rows
	// follow a link when clicked. Nil leaves the cursor alone.
	RowPointer func(key RowKey) bool

	// ReadOnly makes the Tree a figure: it cannot be edited, sorted, filtered,
	// selected, reordered, resized or driven from the keyboard, and it carries
	// no control that would. Set it through SetReadOnly.
	ReadOnly bool

	// lastAccess is the effective access (core.EffectiveAccess) the Tree last
	// laid out or painted at; accessInit is false until the first syncAccess.
	// A change in either direction invalidates the cell cache and, toward
	// read, cancels open editors — see syncAccess in tree_access.go.
	lastAccess core.Access
	accessInit bool

	// OverflowX / OverflowY make the Tree scroll ITSELF rather than growing to
	// its content and making an ancestor scroll. OverflowY defaults to
	// OverflowDefault (NewTree), resolved by EffectiveOverflowY: OverflowAuto
	// when the author bounded the height — a vertical stretch weight above
	// zero, or a max height hint above zero (a fixed height counts) — and
	// OverflowVisible otherwise, so a content-sized Tree still measures to its
	// full content and whoever contains it deals with the overflow.
	// OverflowX also defaults to OverflowDefault (NewTree), resolved by
	// EffectiveOverflowX: OverflowAuto for a derived axis — columns
	// shrink to their minimums first, and the Tree scrolls sideways only
	// when they still do not fit. Unlike an explicit Auto or Scroll, a
	// derived X axis reserves no room for the horizontal bar until the
	// bar actually shows (and absorbs overflow into the granted width).
	// The axes are independent: either may be Visible while the other
	// scrolls, and a scrolling axis never writes the other axis's field.
	//
	// Set an axis to OverflowAuto for the common case — a table that keeps its
	// granted height/width, scrolls internally under a pinned header, and
	// shows a scrollbar only when the content actually overflows. The Tree then owns
	// the wheel, the thumb drag, and the clamping that ScrollY/ScrollX otherwise
	// leave to the caller; it drives those same two fields, so every geometry
	// path (bodyTop, hit-testing, row reorder, drop indicators) is shared and
	// the two models can't disagree.
	//
	// A scrolling axis needs a bounded height to scroll WITHIN: it reports the
	// clamped size from Measure, so give the Tree a stretch weight, a fixed
	// size, or a max hint. Without one there is nothing to overflow and the
	// Tree still measures to its content.
	//
	// These are mutually exclusive with driving ScrollY/ScrollX yourself — that
	// remains the OverflowVisible contract, so an owner that drives ScrollY
	// or ScrollX (FileExplorer, the dropdown list) sets the corresponding
	// axis to OverflowVisible explicitly.
	OverflowX, OverflowY Overflow

	// expandPub and collapsePub fire after the matching state change.
	// Subscribe via SubscribeExpand / SubscribeCollapse.
	expandPub   core.Publisher[*TreeNode]
	collapsePub core.Publisher[*TreeNode]

	// Row activation (Enter, double-click, or single-click in
	// activateOnClick mode) publishes to activatedPub. Useful for "open
	// the file under the cursor" semantics in a List. Subscribe via
	// SubscribeActivated and read ev.Node.

	// activateOnClick makes a single left-click commit the row (fire
	// OnNodeActivate), not merely select it — the menu / list-of-actions
	// behaviour a dropdown's content wants, distinct from a data grid where
	// single-click selects and double-click activates. Subheaders and
	// disabled rows never activate. Internal composition knob (set by the
	// dropdown family in this package), not a property panel-editable property.
	activateOnClick bool

	// ClickTogglesRow makes a plain left-click toggle the clicked row's
	// selection membership (no Ctrl needed) — the checkbox-list / multi-select
	// dropdown behaviour, for a Tree whose rows are choices: with Selection
	// Multi a click beside a checkbox otherwise drops every other choice. Off by
	// default so data-grid Tables keep click-to-select; keyboard nav is
	// unaffected (arrows still move the highlight via selectNode).
	ClickTogglesRow bool

	// Loader populates a node's Children on its first expand when
	// HasUnloadedChildren is true. Synchronous; long-running loaders
	// should kick off async work and call Repaint when results arrive.
	Loader func(*TreeNode) ([]*TreeNode, error)

	// Selection model. Selected is keyed by *TreeNode so selection
	// survives expand/collapse reordering. anchor + hot are mouse/
	// keyboard cursor state for shift-range and hover overlays.
	Selection SelectionMode
	// selected is method-backed (see Select / Deselect / IsSelected /
	// SelectedNodes / ClearSelection / SubscribeSelectionChanged). Direct
	// external writes would skip the selection-changed publisher and
	// leave subscribers (toolbars, action panes) stale; the type system
	// enforces that callers go through the helpers.
	selected       map[*TreeNode]bool
	selectionPub   core.Publisher[*TreeNode]
	SelectionStyle SelectionStyle
	// Selection changes publish to selectionPub (on true transitions).
	// Subscribe via SubscribeSelectionChanged.
	deleteErrorPub core.Publisher[string]
	// templateErrorPub carries CellTemplate problems; see SubscribeTemplateError.
	templateErrorPub core.Publisher[string]
	rowsChangedPub   core.Publisher[RowsChanged]

	// activatedPub broadcasts the typed Activated signal on row activation
	// (double-click, Enter, or single-click in activateOnClick mode). It is
	// the connection-tab / master-detail counterpart to selectionPub: a
	// consumer wires it to open a detail dialog, and a record binding reads
	// lastActivatedKey via ActivatedRowKey. Publish routes through activate.
	activatedPub     core.Publisher[RowActivated]
	lastActivatedKey RowKey
	// lastActivatedNode shadows the key with the node itself, so field
	// reads work where keys are absent (static trees). Validated on read
	// by keyedNode - a refetch may have replaced the nodes.
	lastActivatedNode *TreeNode

	// actionPub broadcasts a RowActionEvent when a row's action-column button
	// is clicked (FireRowAction). It is the control-flow counterpart to
	// activatedPub for buttons a consumer places in an unbound "action" column:
	// a wire opens a dialog or invokes a method, and a record binding reads the
	// row's key via ActionRowKey. Symmetric to the activatedRow trio.
	actionPub     core.Publisher[RowActionEvent]
	lastActionKey RowKey
	// lastActionNode shadows the key with the node itself, like
	// lastActivatedNode above.
	lastActionNode *TreeNode

	// rowClickedPub broadcasts the typed RowClicked signal on every primary-
	// button click that lands on a row AS a row — after the header, drag-handle,
	// caret and interactive-cell guards, and after selection has been applied,
	// so a handler observes the click's own selection. Unlike selectionPub it
	// re-fires on a click of the already-selected row, and unlike activatedPub
	// it never fires from the keyboard — it is the pointer gesture itself, the
	// single-click half of a click/double-click handler pair.
	rowClickedPub core.Publisher[RowActivated]

	hot    *TreeNode
	anchor *TreeNode

	// focused tracks keyboard focus (set by handleTreeFocus). The
	// keyboard cursor ring paints only while focused — focus-visible —
	// so mouse use shows no ring.
	focused bool

	// keyCursor is the keyboard cursor: the row keyboard navigation acts
	// on, distinct from the selection. A mouse click puts it on the clicked
	// row; the arrow / Home / End / PageUp / PageDown keys move it. Nil
	// until the first click or keyboard move.
	keyCursor *TreeNode
	// cursorByKeyboard is true once the cursor moved by keyboard (the
	// focus-visible condition): the cursor ring in Draw shows only then, so
	// mouse use shows no ring. Cleared by any mouse click on a row.
	cursorByKeyboard bool
	// selectAllPending tracks a select-all whose source levels are still
	// loading: the selection applies once every listed level holds its full
	// row set, so a select-all never lands as a partial first page.
	selectAllPending bool

	// Designer surfaces an "Add row" button in the top band when OnAdd is set,
	// plus right-click row events when OnRowMenu is set. Empty by default —
	// production renders are unchanged.
	//
	// That button is shared with Insertable, not a second affordance beside it:
	// see addRowEnabled. OnAdd wins when both are set.
	Designer TreeDesignerHooks

	// Deletable, when true, lets the user remove rows: Delete/Backspace
	// drops the selected row(s), and a trailing "✕" affordance appears
	// on the hovered row. Deleting a node detaches it from its parent's
	// Children, clears it from Selected, refreshes, and fires OnDelete.
	// The Root node itself is never deletable. Off by default so
	// read-only trees are unaffected.
	Deletable bool

	// Editable edits the row label in place on a tree with no declared
	// columns (a list or outline whose only cell is the row label):
	// double-click the label to edit it. On a table with declared columns
	// it has no effect — each column edits through its own Editor, and
	// EditNone (the zero value) is read-only. InDesigner and GridEdit keep
	// their own rules. Off by default.
	Editable bool

	// Insertable, when true, lets the user add rows inline: the "Add row" button
	// in the top band opens a pinned editable draft row below the rows, and
	// committing it inserts through the active Mutator (a static append, or a
	// source-backed create). The draft's cells are editable regardless of
	// Editable. Off by default.
	//
	// The draft band exists only while a draft is open, and the button is the
	// same one an add subscriber drives - an Insertable tree at rest carries no
	// bottom chrome and offers exactly one add affordance.
	Insertable bool

	// RowKinds, when non-empty, names each nesting depth for row-kind chips
	// ("Class", "Domain", "Strata"): rows at a named depth paint a small
	// kind chip leading the label, and the insert draft's name cell offers
	// "Add {kind}…" for the level being added to. Depth counts rendered
	// rows, so top-level rows are depth 0 whether or not the root is
	// hidden; the (usually hidden) root itself never takes a chip, and
	// rows deeper than names show none. Empty falls back to the bound
	// source's level names (a ChainedSource names each depth); a source with
	// none disables both.
	RowKinds []string

	// OnDelete fires after a row is removed (keyboard, "✕", or
	// DeleteNode), once per removed node, with the detached node. The
	// node is already gone from the tree; use this to drop the matching
	// row from any backing store. In Source mode the node is not detached
	// (the source owns the rows) — OnDelete is where the consumer issues
	// the backend delete; the source then reports the row's removal.
	//
	// Row removals publish to rowsChangedPub as RowsDeleted. Subscribe
	// via SubscribeRowsChanged and handle RowsDeleted.

	// descendantRules retains the variant Descendants list delivered
	// through SetDescendantRules (catalog.DescendantStyler). The Tree's
	// static children keep walk-applied styles without retention, but the
	// virtual "cell" kind maps to the Tree itself — every re-application
	// must find the rules, so they are kept here.
	descendantRules []catalog.DescendantRule

	// reloadPub is what Reload() publishes to instead of the default source
	// reload when subscribers exist. A data binding subscribes so a wired
	// reload re-evaluates the binding's filter (from the current operand
	// widgets) before re-fetching, rather than re-running the last filter.
	// Subscribe via SubscribeReload.
	reloadPub core.Publisher[struct{}]

	// updatePub is published once per frame from Update (after the source's
	// own Poll). A data-binding rows-sink subscribes (SubscribeUpdate) so the
	// binding's debounce window is flushed on the UI goroutine — the Tree is
	// the per-frame poll owner for its own filter the way a Label is for a
	// value-sink. No subscribers is a no-op. Row changes are announced by
	// SubscribeRowsChanged; a binding that needs a per-frame poll should
	// drive its own Poller.
	updatePub core.Publisher[struct{}]

	// createPub is what Create() publishes to — the data-binding counterpart
	// to reloadPub, for inserts. A binding subscribes to read the authored
	// create-form widgets, run the insert, then reload. A connector wires a
	// Button's Clicked signal to Create() the way it wires Reload().
	// Subscribe via SubscribeCreate. The inserted row is announced by
	// SubscribeRowsChanged (RowsInserted).
	createPub core.Publisher[struct{}]

	// StickyHeader, when true, paints the header strip above the rows
	// at the top of the widget's bounds regardless of ScrollY. Without
	// this, ScrollY shifts every row including the header (the
	// non-sticky default). Mirrors MUI Table's `stickyHeader` prop.
	StickyHeader bool

	// MinimalChrome suppresses row separation entirely (== RowSeparator
	// RowNone, but kept as its own flag for the many Menu / flat-List
	// callers that already set it). Lists embedded as context-menu popups,
	// navigation panes, or quick-pickers set this so the rows read as a flat
	// list. When true it overrides RowSeparator.
	MinimalChrome bool

	// flatSurface skips painting the Tree's own background fill + outer border.
	// Set by dropdownList for List-as-content dropdowns/menus, where the host
	// Popover paper already supplies the surface, border, radius, and
	// shadow — painting our own box there leaves a redundant inner rectangle
	// and a colour band in the paper's padding. Unexported (set only within
	// this package) so it stays out of the property panel widget schema.
	flatSurface bool

	// alignLeadingIcons, when set, makes the column-0 default cell of a node
	// with no icon reserve the width of the leading icon its siblings use, so
	// labels in a mixed icon / no-icon list share one left edge. Set by the
	// Menu body; zero for every other Tree. This field exists only so the cell
	// builder knows to ask for the slot; it carries no behaviour of its own.
	alignLeadingIcons bool

	// popupPaperRadius, popupPaperY, popupPaperH and popupPaperPad describe
	// the Popover paper this Tree is popup content in: its corner radius, top
	// edge, height and top/bottom pad. Set by Popover.Draw before the
	// content draws; zero outside a popup, where row washes stay square.
	popupPaperRadius, popupPaperY, popupPaperH, popupPaperPad int

	// variant selects the Tree family's variant shape — the one widget that was
	// formerly split into the Tree / Table / List types. It is exposed through
	// the Variant() / SetVariant() pair (not a public field) so the property panel
	// round-trips it via SetVariant, which applies the hierarchy + chrome config
	// for the chosen mode rather than writing the field raw. See TreeVariant.
	variant TreeVariant
	// dense is the compact-row-height flag (SetDense / IsDense), folded here
	// from the former List type. RowH carries the resolved height.
	dense bool

	// RowSeparator selects the row-separation style (Material 3 dividers by default,
	// opt-in zebra, or none). Ignored when MinimalChrome is set. See
	// RowSeparator. Column dividers are drawn independently for multi-column
	// tables, so RowDividers yields a full grid.
	RowSeparator RowSeparator

	// FlatHeader drops the header's filled background band, leaving the
	// column titles on the surface with only the 1dp bottom rule. The
	// borderless-header look modern data tables use (the reference dashboard
	// pattern) instead of Material 3's tonal header strip. The underline still draws
	// so the header stays visually separated from the rows.
	FlatHeader bool

	// ColumnDividers draws the vertical gridlines between columns. Material 3 data
	// tables separate rows (RowDividers) but NOT columns, so this is off by
	// default — a plain multi-column Tree reads as an Material 3 data table. Turn it
	// on together with RowDividers for a full spreadsheet grid. The in-place
	// cell editor draws its own column rules regardless, so editing always
	// reads as distinct columns.
	ColumnDividers bool

	// CellBorder selects the per-cell border treatment: none (the default —
	// cells are separated by the row/column rules above, if any), a solid
	// hairline, or a dashed hairline. The border paints as a rounded chip
	// around each body cell (see CellGap), behind the cell widget — a
	// host-visible uniform option. Per-cell VALUES (which cells fill,
	// which glyphs they wear) are code: CellStyleFor / CellGlyphFor. See
	// tree_cellchrome.go.
	CellBorder TreeCellBorder

	// CellBorderColor is the per-cell border ink, zero for the derived
	// default (the Outline container tone). A widget STYLE slot: variants
	// set it and the host surfaces it in the Style section.
	CellBorderColor theme.ColorValue

	// CellGap is the breathing room between adjacent cell chips, as a whole
	// SpacingBase multiple. Zero (the default) leaves cells flush — the
	// grid-table look. Non-zero insets each cell's chrome rect so the chips
	// separate into discrete pills — the matrix look. A Space-multiple
	// style slot.
	CellGap int

	// Frameless skips the Tree's own outer background fill and border, so
	// the page surface shows straight through and the cells (via
	// CellStyleFor fills) carry the visual weight. A frameless matrix still
	// measures and lays out exactly like a framed one. A Tree inside a paper
	// that draws a frame (a Card, an Outlined or visibly Filled Container)
	// draws no fill or border of its own. Frameless=true forces the frame off;
	// Frameless=false means automatic.
	Frameless bool

	// SuppressHeaderRule skips the header's 1dp bottom rule. FlatHeader
	// drops the header band but keeps the rule; set both for a header that
	// is pure titles on the surface.
	SuppressHeaderRule bool

	// paintedFrameless is the frameless() value the cached self layer was
	// last painted with, so a change in framing repaints the chrome.
	paintedFrameless bool

	// CellStyleFor is the conditional-formatting hook: per-cell chrome
	// resolved at paint time from the row's own values. Prefer declarative
	// CondRules (SetCondRules / variant ChildRules) for anything expressible
	// as text predicates and selected/hovered/disabled states — rules are
	// host-visible, theme-cascading data, while this hook is invisible
	// code. Keep the hook for predicates too complex for triples (banding
	// off control-driven thresholds, multi-column logic): it overlays the
	// rules per slot, so the two compose rather than compete. Nil (the
	// default) leaves every cell on the uniform CellBorder/CellGap
	// treatment — plus any CondRules match. Set it in code — it is
	// deliberately NOT host-editable (a func cannot round-trip through
	// props) and NOT a variant slot (variants cover uniform chrome; values
	// belong to the data layer). See TreeCellStyle for the documented
	// strata-matrix example.
	CellStyleFor func(node *TreeNode, col int) TreeCellStyle

	// condRules is the declarative conditional-format set, evaluated before
	// CellStyleFor with first match winning per cell. Set via SetCondRules
	// (which precompiles the predicates for the paint loop and drops empty
	// rules); do not assign directly. Nil (the default) formats nothing.
	condRules []CondRule
	// condCompiled is the paint-ready form of condRules, rebuilt by every
	// SetCondRules. Rules are matched against cellDisplayText — the same
	// text the funnel filters on — so a rule preview never disagrees with
	// its funnel twin.
	condCompiled []compiledCondRule

	// RowFill, RowTextColor and RowVisible are the per-row fields (catalog
	// PerRow): one value for every row unless conditions choose another for
	// a row (SetRowConditionals). RowFill paints under the row's selection and
	// hover washes; RowTextColor tints the Tree's own default cells (authored
	// cells keep their styling); RowVisible false drops the row like a filter.
	// Zero colours keep the derived look; RowVisible defaults to true.
	RowFill      theme.ColorValue
	RowTextColor theme.ColorValue
	RowVisible   bool
	// rowConds holds each per-row field's compiled conditions, by field name.
	rowConds map[string]rowConditional

	// CellGlyphFor is the per-cell leading-glyph hook for DEFAULT label
	// cells: the returned string prefixes the cell's text ("▼ 1", "○ —").
	// Nil (the default) prefixes nothing. Cells a host authors itself
	// (node.Cells, CellFor, CellFromType) compose their own glyphs — this
	// hook never touches them. Code-level like CellStyleFor, for the same
	// reason: per-cell values live in code, uniform chrome in variants.
	// Pick glyphs the UI face covers: the Geometric Shapes block (▼
	// U+25BC, ○ U+25CB) renders; further-afield symbols (∅ U+2205) come
	// out as tofu.
	CellGlyphFor func(node *TreeNode, col int) string

	// SortColumn is the column index currently driving the sort caret in
	// the header, or -1 for none. SortDir indicates ascending or
	// descending order. Sort changes publish to sortChangedPub when the user
	// clicks a Sortable column header (SubscribeSortChanged). Static trees
	// and fully loaded source levels re-sort in memory; paginated or lazy
	// source levels keep source order so a partial window never poses as a
	// global order — the host re-queries with ORDER BY + Reload for those.
	SortColumn     int
	SortDir        SortDir
	sortChangedPub core.Publisher[SortChangedEvent]

	// Datagrid affordance switches. Each, when true, surfaces an in-grid
	// way to change a column property without the property panel — mirrors
	// MUI DataGrid's per-feature enables. All default false (opt-in).
	//
	//   - ShowSort       — header-title click sorts; the column menu
	//     gains Sort ascending / descending items.
	//   - ShowColumnAlign — the column menu gains Align left/center/right.
	//   - ShowColumnType  — the column menu gains a Cell type picker,
	//     drawn from ColumnTypeOptions.
	//
	// ShowFilter is NOT in that list: it mounts the chip [FilterBar] in the top
	// band and puts an edit funnel on each already-filtered header, but adds
	// nothing to the column menu.
	//
	// When any of these (or Designer.ExtraColumnMenuItems) is active a
	// hover-revealed "⋮" button appears on each header cell and opens
	// the built-in column menu.
	ShowSort        bool
	ShowColumnAlign bool
	ShowColumnType  bool
	ShowFilter      bool

	// ReorderableColumns lets the user drag a column header onto another
	// position to reorder columns. The drag moves the TreeColumn together
	// with every row's matching cell data; a columns-reordered publish
	// fires on drop so a host can persist the new order. Default false.
	ReorderableColumns bool

	// ResizableColumns is the host-facing master switch for
	// drag-to-resize: when true, every column divider is draggable
	// regardless of the per-column TreeColumn.Resizable flag. Per-column
	// Resizable stays the code-level seam for granular control; the
	// host sets this one bool so all columns go one way or the other
	// (or per-row conditions vary it). Default false.
	ResizableColumns bool

	// columnTypeOptions is the cell-type vocabulary the column menu's
	// Cell type picker offers. Empty leaves the picker out even when
	// ShowColumnType is set — Tree can't invent type names, the host
	// supplies them via SetColumnTypeOptions (the host fills it from its
	// widget catalog). Unexported so the generated widget-schema doesn't
	// treat it as a host-editable property.
	columnTypeOptions []string

	// filters holds the active per-column ColumnFilter, keyed by column
	// index. A column with no entry is unfiltered. Mutated only through
	// SetColumnFilter / ClearColumnFilter so the visible list and the
	// OnFilterChanged hook stay in sync.
	filters map[int]ColumnFilter

	// compiledRules holds the paint-ready per-column predicate programs,
	// rebuilt by every filter mutation (Set/ClearColumnFilter,
	// Set/ClearColumnRule). passesFilters evaluates these instead of
	// re-deriving predicates per row per frame; a nil entry means the
	// column's rule failed to compile and the legacy matcher applies.
	compiledRules map[int]*predicate.Program

	// filterMatch caches the per-refresh filter verdict for every held
	// node of a static (in-memory) tree while rules are active: whether
	// the node matches the rules itself and whether its held subtree
	// contains a match. Rebuilt in one post-order pass per refresh (see
	// tree_filter_ancestors.go); nil with no active rules or a bound
	// source. flatten reads the cache instead of re-evaluating the
	// predicate per row, so filtering stays linear.
	//
	// **invariant:** non-nil exactly while the static refresh holds
	// active rules; every node reachable from root has an entry.
	filterMatch map[*TreeNode]filterVerdict
	// filterMatchCount is the number of listed (visible) rows that match
	// the active rules themselves — the footer match count, excluding
	// context rows. Counted during the flatten walk; see FilteredCount.
	filterMatchCount int
	// filterCollapsed records context rows the user collapsed while rules
	// are active: the reveal draws a collapsed row hiding matches as
	// expanded, and a caret-toggle on such a row lands here instead of
	// flipping Expanded. Keyed by node so the user's own expansion state
	// is never written; discarded whenever the rule set changes and when
	// the last rule clears (see syncStaticFilterState).
	filterCollapsed map[*TreeNode]bool
	// filterRulesKey canonically encodes the rule set the reveal override
	// was recorded under; a mismatch in refresh discards the override.
	filterRulesKey string
	// filterEvals counts passesFilters evaluations (incremented there);
	// tests assert one evaluation per held node per refresh, pinning the
	// linear single-pass contract.
	filterEvals int

	// ActionsOverflow decides whether action columns (CellType "action", or a
	// Button CellTemplate) stay one button per action or fold into one trailing
	// "⋮" column whose menu lists them by label. ActionsOverflowNever (default) leaves
	// them alone; ActionsOverflowNarrow folds when the granted width cannot fit the data
	// columns' minimums beside the actions' natural widths, re-decided on every
	// Layout; ActionsOverflowAlways is the dense preset. Set it through
	// SetActionsOverflow once the Tree is live. See tree_actions_overflow.go.
	ActionsOverflow ActionsOverflowMode
	// ActionsReveal decides where row actions show: ActionsRevealAlways
	// (default) gives action columns their width on every row and reserves the
	// Deletable trash slot; ActionsRevealOnHover gives them no width and floats
	// the row's actions over the trailing cells (or the ActionsAnchor column) of
	// the hovered, keyboard-cursor, focused-action or menu-open row. Choose
	// Always where there is no hover (touch). Set it through SetActionsReveal
	// once the Tree is live. See ActionsRevealMode.
	ActionsReveal ActionsRevealMode
	// ShowTotals adds the totals row: a one-row band directly under the body
	// (above the pagination and insert-draft bands) whose cells show each
	// column's TreeColumn.Aggregate over every top-level row the table lists
	// under its current rules. The band is reserved only while some column
	// aggregates. A source-backed Tree reduces through an AggregatingSource
	// when it can, otherwise only once it holds the complete root level, and
	// shows a placeholder until then — never a number from a partial set.
	// See tree_totals.go.
	ShowTotals bool
	// TotalsLabel is the caption the totals row shows in its first column
	// without an Aggregate ("Total" by default, set by NewTree). Empty shows
	// none; so does a Tree whose every column aggregates.
	TotalsLabel string
	// EmptyIcon, EmptyTitle, EmptyHint and EmptyAction configure the
	// EmptyState the Tree shows in place of an empty body: its icon name
	// ("inbox" by default, set by NewTree; empty hides the icon), bold
	// title, muted hint (empty hides it) and Filled action label (empty
	// hides the button; its icon is theme.IconAdd). Data, like any other
	// label. Nothing shows while EmptyTitle is empty. When set, the empty
	// state fills the body only while the Tree lists zero rows, loading is
	// finished, no column rule is active (a filter matching nothing is not
	// empty data) and no insert draft is open; see tree_empty.go. Clicking
	// its action publishes EmptyAction (SubscribeEmptyAction).
	EmptyIcon   string
	EmptyTitle  string
	EmptyHint   string
	EmptyAction string
	// empty is the owned empty-state slot, built on first use (emptyStateFor)
	// and parented to the Tree; its publisher re-publishes the action.
	empty emptySlot
	// totals is the totals row's reduced values, delegated-request state and
	// cell widgets; see tree_totals.go.
	totals      totalsState
	actionsFold actionsFoldState
	// kebabProbe is a throwaway "⋮" button measured once for the kebab slot's
	// width, so the folded column is sized before any row's kebab exists.
	kebabProbe *Button

	// srcQuery records what a source-backed Tree has delegated to its
	// source (rules, sort) and what it evaluates in memory over complete
	// levels. Recomputed by syncSourceQuery on every source refresh; see
	// the bound-filter contract in tree_query.go.
	srcQuery srcQueryState
	// srcPendingComplete collects, during one flatten walk, the levels
	// whose remaining pages must be fetched because a rule or the sort is
	// evaluated in memory. Flushed after the walk, like srcPendingFetch.
	srcPendingComplete []*windowedKids
	// srcRootFiltered is the root level's row count after in-memory rules,
	// or -1 when no rule filters the root in memory or the root is still
	// loading. Footer pagination pages this count, not the source total.
	srcRootFiltered int
	// applyingFilters is set while applyFilters refreshes, so a delegation
	// change found during that refresh is not announced twice (applyFilters
	// publishes the filter set itself).
	applyingFilters bool

	filterPub   core.Publisher[map[int]ColumnFilter]
	filterLogic FilterLogic

	// queryPub publishes after any change to Query — funnel, chip bar,
	// rule editor, header-click sort, SetFilterLogic or SetQuery — once
	// per user action, and not when nothing changed. lastQuery is the
	// last published value, compared via TreeQuery.Equal.
	queryPub  core.Publisher[TreeQuery]
	lastQuery TreeQuery

	// nodeTogglePub publishes after every expand or collapse, regardless of
	// the source (mouse, keyboard, ToggleExpand), with the node and its new
	// Expanded state. SubscribeExpand / SubscribeCollapse remain available
	// for callers that only care about one direction. Mirrors MUI
	// TreeView's onNodeToggle. Subscribe via SubscribeNodeToggle.
	nodeTogglePub core.Publisher[NodeToggleEvent]

	// GridEdit turns on spreadsheet-style cell editing: a (row,col) cell
	// cursor moved by the arrow keys, Tab/Enter navigation, and type-to-
	// edit. Off by default — read-only and host trees are unaffected.
	GridEdit bool
	// Mutator commits row edits (insert / cell update / delete) for the active
	// data mode. nil leaves the Tree on its default: a static (SetRoot) tree
	// mutates its own root.Children; a source-backed tree has no editing until
	// a host installs one. See RowMutator.
	Mutator RowMutator
	// gridExitPub publishes when a cursor move would leave the grid through
	// the named edge; the host places its own caret outside the table.
	// Subscribe via SubscribeGridExit.
	gridExitPub core.Publisher[GridEdge]
	// Structural grid mutations (cell commit, row append, cell clear)
	// publish to rowsChangedPub (RowsInserted, RowsUpdated, RowsDeleted).
	// Subscribe via SubscribeRowsChanged and snapshot the new state there.
	// cursorRow / cursorCol are the cell cursor; -1 when unset. Rows index
	// the flattened visible list, cols index Columns.
	cursorRow int
	cursorCol int

	// draftNode is the pinned editable "+ new row" appended to the visible
	// list when Insertable is set. Its cells are always editable; committing it
	// (Enter / focus-out) inserts through the active Mutator. nil when
	// Insertable is off. pendingRows holds optimistic rows awaiting a source
	// insert's result so they can be rolled back on failure.
	draftNode   *TreeNode
	pendingRows []*TreeNode
	// draftBlurPending is set when a draft cell loses focus; checkDraftBlur
	// (run from Update) commits the draft next frame unless focus landed on
	// another draft cell.
	draftBlurPending bool
	// drafting is true between "Add row" opening the insert draft and focus
	// leaving it. The sticky footer band is reserved only while it holds, so an
	// Insertable tree at rest shows no bottom chrome at all - the single "Add
	// row" button in the top band is the only affordance either path offers.
	drafting bool
	// lastDraftKind caches the kind refreshDraftPlaceholders last wrote, so
	// the per-frame Update hook only touches draft cells when the add target
	// actually moved.
	lastDraftKind string

	// cellMessage is the single composed validation message the Tree lays
	// out under the editing cell while that cell's Label reports one (or
	// under the draft cell a refused draft check stopped on). Caption role
	// on an ErrorContainer fill, routed through Children after the cells
	// and drawn after them. Nil until first needed; hidden when no message
	// is reported.
	cellMessage *Label
	// cellMsgLive is the fast path for the message scan: set whenever a
	// message change (or draft refusal) may show the box, cleared by
	// layoutCellMessage when nothing reports one, so Children and Draw skip
	// the cache walk on every frame without a message.
	cellMsgLive bool
	// draftErrCol is the draft column a refused Editor check stopped the
	// draft commit on (-1 when the draft carries no refusal), and
	// draftErrMsg is the message shown under that draft cell. Cleared by a
	// successful commit.
	draftErrCol int
	draftErrMsg string

	// cellMetrics caches each column's widest measured cell and its cell's
	// declared min width, recomputed lazily after a refresh. Measuring is O(visible rows), and columnWidths runs
	// from Draw, Layout and hit-testing — measuring per call re-walked the
	// whole tree several times a frame.
	//
	// One cache per action-fold state (index 1 = folded): cellFor answers
	// differently for a folded action column, and under ActionsOverflowNarrow every
	// Measure reads the unfolded widths while Layout reads the folded ones, so
	// a single cache was dropped and rebuilt twice a frame.
	cellMetrics [2]columnMetrics

	// bgChrome and frameChrome cache the anti-aliased chrome Draw paints
	// under and over the rows: the outer background with the header band, and
	// the rounded frame ring. themedDef memoises the default style themedStyle
	// resolves against (keyed on the tokens it reads), so ResolveStyle's
	// pointer-keyed cache holds across frames.
	bgChrome     core.SurfaceCache[treeChromeKey]
	frameChrome  core.SurfaceCache[treeFrameKey]
	themedDef    *render.Style
	themedDefKey [3]color.RGBA

	visible  []*TreeNode             // flattened on each refresh
	cells    map[cellKey]core.Widget // (node*, col) -> widget
	colCount int                     // last seen len(Columns); cells invalidate on change

	// cellOrder is the cell cache in Children order — the cellRows walk,
	// column by column — rebuilt only when cellOrderKey no longer matches.
	// Every write to cells, every reflatten (pruneCellCache) and every draft
	// row change bumps cellOrderGen (staleChildOrder); the fold state is part
	// of the key because a folded action column maps onto the kebab cell.
	// childBuf is the slice Children fills and returns, reused across calls
	// so the per-frame dispatcher walk allocates nothing.
	cellOrder    []core.Widget
	cellOrderGen uint64
	cellOrderKey cellOrderKey
	childBuf     []core.Widget

	// colWidths memoises columnWidths under colWidthsKey; colGen is the
	// column-metrics generation the key carries (see staleColumnWidths).
	colWidths    []int
	colWidthsKey columnWidthsKey
	colGen       uint64
	// probeVBar asks columnWidths to resolve with the vertical gutter
	// forced in, without touching showVBar. Set only while
	// derivedXBarShows predicts the vertical bar at the measured width.
	probeVBar bool
	// authoredMinW / publishedMinW track the caller's own Hints.Min.W
	// and the value publishMinWidth last published, the way
	// Container's authoredMin / publishedMin do, so an external write
	// is detected by Hints.Min.W having moved since the last publish.
	authoredMinW, publishedMinW int

	// rowYs caches cumulative row tops in body-local coordinates (relative
	// to bodyTop()). len(rowYs) == len(visible)+1; rowYs[i] is the top of
	// row i, rowYs[len(visible)] is the total body height.
	rowYs []int

	// rowYsWidths is the column-width vector rowYs was measured against. A
	// wrapping cell's height depends on the width it wraps inside, so a cache
	// keyed only on row count goes stale the moment a column resizes: the rows
	// keep their old single-line height while the text wraps to two, and the
	// overflow is clipped. ensureRowYs compares this and rebuilds on a change.
	rowYsWidths []int

	// delBtns holds the per-row "✕" icon button, lazily built when
	// Deletable is set. Keyed by node so it survives expand/collapse.
	// Only the hovered row's button is laid out / drawn / hit-tested.
	delBtns map[*TreeNode]*Button

	// addColBtn is the "+" icon button in the header's trailing slot when
	// a add-column subscriber exists. Lazily built; drawn and hit-tested
	// the same way as delBtns, but pinned to the header rather than a row.
	addColBtn *Button

	// trailingGroup is the top band's right-aligned action group, laid out
	// on the same horizon as the chip FilterBar. It owns the "Add row"
	// affordance (when addRowEnabled) and the bulk "Delete (N)" action
	// (when a multi-select delete is available), so a second command needs
	// no new layout code — it joins the group. Hidden actions take no
	// space (the group skips invisible entries); the band reserves nothing
	// when the group is empty. trailingAddBtn / trailingDelBtn are the two
	// managed entries, kept so state sync can retarget them without a
	// lookup. trailingGroupNat is intentionally absent: the group is
	// measured live because its visible set changes with selection.
	trailingGroup    *ButtonGroup
	trailingAddBtn   *Button
	trailingDelBtn   *Button
	trailingEditBtn  *Button
	trailingClearBtn *Button
	// trailingCount is the "N selected" label left of the group. It is a
	// sibling, not a group entry, because a ButtonGroup holds only buttons.
	// The Tree draws it directly; it takes no input, so Children omits it.
	trailingCount *Label

	// scroll is the embedded two-axis scroll mechanism driving OverflowX /
	// OverflowY (offset, thumb drag, wheel, chrome) — the same one Container
	// embeds. showVBar / showHBar are its per-axis bar visibility, decided once
	// per Layout in updateScrollMetrics and read back by gutterW / gutterH.
	//
	// They are cached rather than derived on demand because the derivation is
	// circular: whether a bar shows depends on the content extent, the content
	// extent depends on the resolved column widths, and those depend on the
	// gutter the bar reserves.
	scroll             ScrollState
	showVBar, showHBar bool
	// hBarWasShown is the horizontal bar's visibility as of the previous
	// updateScrollMetrics pass, so a derived X axis can tell a fresh flip on
	// from a steady bar and ask for the re-measure pass only once.
	hBarWasShown bool

	// selBoxes holds the per-row leading selection Checkbox, lazily built
	// while the selection slot is reserved (selectionSlot:
	// SelectionCheckbox or SelectionCheckboxOnHover). Keyed by node so the
	// widget's hover state survives reflattens. Every visible row's
	// checkbox is laid out and synced in both styles; it is drawn and
	// hit-tested only while rowSelectBoxShown — always for
	// SelectionCheckbox, on reveal for SelectionCheckboxOnHover.
	selBoxes map[*TreeNode]*Checkbox

	// headerSelBox is the header's select-all Checkbox, lazily built when
	// the selection slot is reserved with SelectionMulti and a visible
	// header (headerSelectAllVisible); drawn and hit-tested only while
	// headerSelectBoxShown. Composed (not hand-drawn) so the tri-state indeterminate,
	// state layer and theme reactivity come free. A click selects every
	// listed row unless all are selected, then clears — see selectAllRows.
	headerSelBox *Checkbox

	// selCbW caches the measured width of a leading selection checkbox.
	// Every row uses the same small checkbox, so it is probed once.
	selCbW int

	// colMinH memoizes the per-column row-height floor imposed by a
	// homogeneous (source / CellFor / default) TEXT column's cell widget —
	// its Hints.Min.H. Cells in such a column share a type, so one probe of
	// the first visible cell represents every row (mirrors
	// columnContentMinWidth on the vertical axis). nil until first built;
	// invalidated wherever the cell cache resets, with its control twin
	// below (see dropColumnFloors). Per-node Cells (the heterogeneous case)
	// are probed directly in rowCellFloorH instead of through this cache.
	colMinH []int

	// colCtrlH memoizes the same floor for homogeneous CONTROL columns
	// (anything but a *Label), imposed with no added padding because the
	// control already carries its own. colIsText records which side each
	// column fell on. Rebuilt and invalidated in lockstep with colMinH.
	colCtrlH  []int
	colIsText []bool

	// resizingCol is -1 when no column drag is in progress; otherwise
	// the column being resized. resizeStartX is the mouse X at drag
	// start; resizeStartW is Columns[resizingCol].Width at drag start.
	resizingCol  int
	resizeStartX int
	resizeStartW int

	// reorderCol is -1 when no column-reorder drag is pending; otherwise
	// the column the press landed on. reorderActive flips true once the
	// pointer travels past columnReorderThreshold — before that a release
	// is still a plain header click (sort). reorderCurX tracks the live
	// pointer X so Draw can paint the drop indicator.
	reorderCol    int
	reorderActive bool
	reorderStartX int
	reorderCurX   int

	// ── Row drag-and-drop (tree_rowreorder.go + tree_dnd.go) ─────────────
	// RowReorder gates row dragging: Off (default) disables it; Flat allows
	// sibling reorder; Hierarchical also allows reparenting a row onto
	// another. The handle and drop target are inert unless this is non-zero
	// and (for a source-backed tree) the Source can persist a move — see
	// rowsReorderable.
	RowReorder RowReorderMode

	// RowDragAlways makes row dragging discoverable: the drag-handle grip is
	// painted on *every* draggable row (not just the hover-hot one), and a press
	// anywhere on a row's body arms the drag (not only the narrow leading handle
	// gutter). Opt-in — the default is the quieter hover-revealed, handle-only
	// affordance, so existing Trees (file explorers, etc.) are unchanged. Set it
	// on Trees whose whole purpose is a visible drag-to-arrange list (a column
	// builder, a playlist). Composes with RowReorder / RowPayload / OnRowDrop;
	// a press on an interactive cell widget (a TextInput) still edits that cell,
	// because the cell — not the Tree — is the drag press target.
	RowDragAlways bool

	// RowPayload, when set, supplies the drag-out payload for a row drag
	// (cross-widget, MIME-based); it receives the resolved drag set (the
	// full selection when the grabbed row is selected, else just that row).
	// When nil, a drag emits the built-in TreeRowPayloadType so intra-tree
	// and Tree↔Tree moves still work.
	RowPayload func(nodes []*TreeNode) *dnd.Payload

	// AcceptedRowTypes are foreign payload MIME types this Tree accepts as a
	// drop-in, delivered to SubscribeRowDrop subscribers. Only advertised
	// with a subscriber present.
	AcceptedRowTypes []string

	// Foreign (non-TreeRowPayloadType) drops landing on a row publish to
	// rowDropPub; no subscribers hides the drop-in affordance. Subscribe
	// via SubscribeRowDrop and set ev.Accepted to consume.
	rowDropPub core.Publisher[*RowDropEvent]

	// Designer affordance events publish here (the TreeDesignerHooks
	// struct keeps only the InDesigner flag and the cell/menu factory
	// hooks). Subscribe via the SubscribeDesigner* methods.
	designerAddPub           core.Publisher[struct{}]
	designerRowMenuPub       core.Publisher[DesignerRowMenuEvent]
	designerAddColumnPub     core.Publisher[struct{}]
	designerColumnRenamePub  core.Publisher[DesignerColumnRenameEvent]
	designerCellEditedPub    core.Publisher[DesignerCellEditedEvent]
	designerColumnResizedPub core.Publisher[DesignerColumnResizedEvent]
	designerRowMovedPub      core.Publisher[DesignerRowMovedEvent]

	// dndDelegate, when non-nil, fully replaces the Tree's built-in row
	// drag-and-drop: StartDrag / AcceptedTypes / OnDrag* / OnDrop all forward
	// to it and RowReorder / RowPayload / OnRowDrop are bypassed. It exists for
	// a widget that embeds *Tree and thereby shares its BaseWidget
	// (FileExplorer): the dnd layer resolves drag sources and drop targets by
	// walking parent pointers and type-asserting, and a row cell's parent is
	// the *Tree — so the dispatcher only ever finds the embedded Tree, never
	// the outer widget. The outer widget registers itself via SetDnDDelegate so
	// its own StartDrag / OnDrop semantics actually run. Set through the setter,
	// not directly, so the intent is greppable.
	dndDelegate TreeDnDDelegate

	// pressHandleNode is the row whose drag handle the current press landed
	// on, stashed by OnMouseDown (which sees a localized position) and read
	// by StartDrag. Nil when no handle press is pending.
	pressHandleNode *TreeNode

	// dropTargetRow is the visible row a live row-drop hovers, or -1;
	// dropZone is the band within it. Draw paints the insertion indicator
	// from these.
	dropTargetRow int
	dropZone      RowDropZone

	// dropGapRow is the visible index where a live flat-insert drop will
	// land: rows at or below it shift down by dropGapH (built into the
	// rowYs cache, so painting, hit-testing, and live cell widgets all
	// move together) and the opened band renders as a tinted slot — the
	// design canvas's inline-preview pattern. -1 when no gap is open.
	// dropPreviewLabel is the dragged row's label for the slot (known for
	// the built-in tree-rows payload); "" leaves the slot unlabeled and
	// keeps the cursor ghost as the "what" cue.
	dropGapRow       int
	dropGapH         int
	dropPreviewLabel string

	// Column-header rename state. editCol is -1 when not editing;
	// otherwise the column index whose title is being typed into editBuf
	// (editCursor = rune index where the caret sits). Enabled by setting
	// a column-rename subscriber + double-clicking a header. Mirrors the
	// editable mode on Label but lives in Tree because the
	// column title isn't a separate widget — it's drawn by Tree.
	// selectAll, set by BeginColumnRename, treats the whole title as
	// selected so the first printable keystroke (or Backspace / Delete)
	// replaces everything — matches the "double-click to rename, type
	// to replace" pattern.
	editCol    int
	editBuf    []rune
	editCursor int
	selectAll  bool

	// hotHeaderCol is the header column index under the pointer, or -1.
	// Drives the hover-revealed "⋮" column-menu button.
	hotHeaderCol int

	// hotHeader is true while the pointer is over the header strip,
	// including the parts of it outside every column (where hotHeaderCol
	// is -1). Drives SelectionCheckboxOnHover's header select-all reveal
	// (see headerSelectBoxShown).
	hotHeader bool

	// colMenu is the reused built-in column menu; its Items are rebuilt
	// on each open. typeMenu is the chained second menu for the Cell
	// type picker. filterPopup is the active filter editor content, and
	// filterPop the Popover hosting it on the popup layer — both nil when
	// none is open.
	colMenu     *Menu
	colMenuAt   headerAnchor // under the column's "⋮"
	filterAt    headerAnchor // under the column's funnel
	typeMenu    *Menu
	filterPopup *columnFilterPopup
	filterPop   *Popover
	// bulkEdit is the open bulk edit panel's content and bulkEditPop the
	// Popover hosting it on the popup layer; both nil when none is open.
	bulkEdit    *treeBulkEditPopup
	bulkEditPop *Popover

	// templateWarned records the CellTemplate problems already logged, so a bad
	// template logs once per Tree instead of once per cell per frame.
	templateWarned map[string]struct{}

	// filterBar is the Tree's own chip FilterBar, laid out in a band above the
	// header whenever ShowFilter is on (the filter is part of the table, not a
	// sibling widget a layout can push to the side). Created lazily via
	// ensureFilterBar; nil until first needed and on trees that never filter.
	filterBar *FilterBar

	// saved owns the saved-filter bookkeeping for this Tree's named
	// filters: the store, the list and audience cache, the active filter,
	// the edited flag, and every UI read of them. See
	// saved_filter_session.go. It reaches the Tree only through the live
	// query, SetQuery and Repaint.
	saved savedFilterSession
}

type cellKey struct {
	node *TreeNode
	col  int
}

// cellInsetEditor is implemented by editor widgets (TextInput, ComboBox,
// Autocomplete) that can fill a Tree cell edge-to-edge — so a focused
// outline frames the whole cell, spreadsheet-style. layoutCellEditor in
// inputs/tree_layout.go is the single place that decides the geometry: it
// lays a Bare editor's box out around its text, grown outward from the cell
// padding by a content inset, and lays every other editor inside the padded
// region with a zero inset, so the value still aligns with plain
// (non-editor) cells. Editors expose SetContentInsetX so the layout can
// carry that inset.
type cellInsetEditor interface {
	core.Widget
	SetContentInsetX(px int)
}

// NewTree returns an empty Tree with a single default "Column 1" so a
// freshly-constructed Tree renders a visible header strip and a usable
// column-0 slot for row labels. The default column is Sortable +
// Resizable so users don't have to wire those affordances by hand for
// the common case; callers that want a different column shape overwrite
// Columns directly (the existing one-column default is discarded). Set
// Root, then call Refresh (or use SetRoot which refreshes for you).
// At AccessRead the Tree shows but no cell edits, no row insert or
// delete, and no reorder or reparent drag; sorting, filtering,
// selection, expanding, column resizing and copying keep working.
func NewTree(id string) *Tree {
	tt := &Tree{
		BaseWidget:    core.NewBaseWidget(id),
		columns:       []TreeColumn{{Title: "Column 1", Sortable: true, Resizable: true}},
		Selection:     SelectionSingle,
		RowPadV:       rowPadDefault,
		SeparatorPadV: theme.GapUnitDefault,
		CellTruncate:  TruncateWrap,
		RowVisible:    true,
		selected:      map[*TreeNode]bool{},
		cells:         map[cellKey]core.Widget{},
		delBtns:       map[*TreeNode]*Button{},
		selBoxes:      map[*TreeNode]*Checkbox{},
		filters:       map[int]ColumnFilter{},
		OverflowX:     OverflowDefault,
		OverflowY:     OverflowDefault,
		SortColumn:    -1,
		resizingCol:   -1,
		reorderCol:    -1,
		dropTargetRow: -1,
		dropGapRow:    -1,
		editCol:       -1,
		hotHeaderCol:  -1,
		cursorRow:     -1,
		cursorCol:     -1,
		draftErrCol:   -1,
		TimelineCol:   -1,
		TotalsLabel:   "Total",
		EmptyIcon:     treeEmptyIconDefault,
	}
	tt.Focusable = true
	// Wheel over a self-scrolling Tree scrolls the ROWS, and is consumed only
	// when the offset actually moved — at either end of the range it bubbles so
	// an outer scroll takes over, which is what keeps a table nested in a
	// scrolling page from trapping the wheel.
	tt.OnWheel = tt.handleWheel
	tt.OnMouseMove = tt.handleMouseMove
	tt.OnHover = tt.handleHover
	tt.OnMouseUp = tt.handleMouseUp
	tt.OnMouseDown = tt.handleMouseDown
	tt.OnDoubleClick = tt.handleDoubleClick
	tt.OnKeyDown = tt.handleKey
	tt.OnTextInput = tt.gridHandleTextInput
	tt.OnFocus = tt.handleTreeFocus
	tt.OnContextMenu = tt.handleTreeContextMenu
	// Internal fan-out for the query value: any sort publication (header
	// toggle in tree_sort.go, menu sort in tree_columnmenu.go) refreshes
	// the cached query. Direct publishQueryChangedIfNeeded calls already
	// cover the in-surface paths; the subscription catches the menu path
	// without touching out-of-surface files. Second fires are no-ops via
	// TreeQuery.Equal.
	tt.sortChangedPub.Subscribe(func(SortChangedEvent) { tt.publishQueryChangedIfNeeded() })
	// Saved-filter sync rides the same query publication every filter and
	// sort path already emits (applyFilters, applyQuery and the sort fan-out
	// above all publish queryPub): one subscription keeps the edited flag
	// and the saved snapshot current without touching those files.
	tt.saved.host = tt
	tt.queryPub.Subscribe(func(TreeQuery) { tt.saved.syncAfterQuery() })
	// The ActionsRevealOnHover reveal follows focus into a row's actions and
	// the actions menu closing, neither of which reaches the Tree as an event:
	// the once-a-frame update publication checks both (syncActionsReveal).
	tt.updatePub.Subscribe(func(struct{}) { tt.syncActionsReveal() })
	return tt
}

// rowPadDefault is the default RowPadV multiple: a single-line row reads at
// one Body line + 2*Space(3), the header and section headings at one Title
// line + 2*Space(3). rowPadDenseV is the compact value SetDense selects.
const (
	rowPadDefault = theme.InsetUnitMd
	rowPadDenseV  = theme.InsetUnitSm
)

// savedSession returns the Tree's saved-filter session, bound to the Tree.
func (tt *Tree) savedSession() *savedFilterSession {
	if tt.saved.host == nil {
		tt.saved.host = tt
	}
	return &tt.saved
}

// SetSavedFilters installs the host's storage for this Tree's named
// filters, listing them at once; nil removes the store and clears the
// list, the audiences, the active filter, the error and Busy; replacing it
// clears Busy too. On the first successful List the viewer's Default
// applies — whoever authored it — but only while the live query is still
// the empty (pristine) query, so an edited query is never replaced.
//
// **invariant:** replacing the store drops every stale callback: each
// enqueued result carries its install generation and older ones are
// ignored once a newer store is in.
// **invariant:** the store's Changes subscriber only enqueues; the List a
// broadcast leads to is issued from the UI goroutine during a drain.
func (tt *Tree) SetSavedFilters(store SavedFilterStore) {
	if tt == nil {
		return
	}
	tt.savedSession().install(store)
}

// HasSavedFilterStore reports whether a SavedFilterStore is installed.
// The picker exists only while this is true (and the bar is visible).
func (tt *Tree) HasSavedFilterStore() bool {
	return tt != nil && tt.savedSession().hasStore()
}

// SavedFilters returns the cached saved filters in store order. The copy
// is safe to retain; mutating it does not affect the Tree.
func (tt *Tree) SavedFilters() []SavedFilter {
	if tt == nil {
		return nil
	}
	return tt.savedSession().cached()
}

// SavedFilterAudiences returns the audiences from the last successful
// listing — who the viewer may share a filter with — in offer order. Empty
// means the host offers no sharing. The copy is safe to retain.
func (tt *Tree) SavedFilterAudiences() []SavedFilterAudience {
	if tt == nil {
		return nil
	}
	return tt.savedSession().audienceList()
}

// ActiveSavedFilter returns the applied saved filter. False means none
// is active ("All rows").
func (tt *Tree) ActiveSavedFilter() (SavedFilter, bool) {
	if tt == nil {
		return SavedFilter{}, false
	}
	return tt.savedSession().active()
}

// SavedFilterEdited is true when an active filter exists and the live
// query no longer equals it.
func (tt *Tree) SavedFilterEdited() bool {
	if tt == nil {
		return false
	}
	return tt.savedSession().edited()
}

// SavedFilterError carries the last store or apply error for the picker
// ("…" as a supporting line); "" means none. A later success clears it.
func (tt *Tree) SavedFilterError() string {
	if tt == nil {
		return ""
	}
	return tt.savedSession().loadError()
}

// SavedFilterBusy reports whether a Save, SetDefault or Delete is in
// flight: true from the call that hands it to the store until its result
// (and, after a success, the SetDefault a save leads to and the re-list)
// has been applied. Never true after a call to a
// synchronous store returns.
func (tt *Tree) SavedFilterBusy() bool {
	if tt == nil {
		return false
	}
	return tt.savedSession().isBusy()
}

// SubscribeSavedFilterChanged registers fn to fire after any change to
// the list, the audiences, the active filter, the edited flag or the busy
// flag. It uses the Tree's
// existing pub/sub, never a callback field.
func (tt *Tree) SubscribeSavedFilterChanged(fn func(SavedFilterState)) func() {
	if tt == nil {
		return func() {}
	}
	return tt.savedSession().subscribe(fn)
}

// ApplySavedFilter replaces the query with the saved filter's, like a
// host restoring a named view. If SetQuery errors (a column was renamed)
// the active filter does not change and the error is kept for the
// picker; nothing is applied half-way.
func (tt *Tree) ApplySavedFilter(id string) error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().apply(id)
}

// ClearSavedFilter clears the query and the active filter ("All rows").
// Never fails: clearing is the empty query over the current logic.
func (tt *Tree) ClearSavedFilter() {
	if tt == nil {
		return
	}
	tt.savedSession().clear()
}

// SaveNewFilter stores the live query under name, shared with audience
// ("" keeps it private to the viewer), and makes it active. makeDefault
// then makes it the viewer's default through the store's SetDefault, once
// the save succeeded; Busy covers both writes. The name is required,
// trimmed and unique among the viewer's own filters, and audience must be
// "" or one the listing offered; violations return an error and call no
// store. Store errors arrive through SavedFilterError and the change
// subscription instead — nothing is applied half-way.
func (tt *Tree) SaveNewFilter(name, audience string, makeDefault bool) error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().saveNew(name, audience, makeDefault)
}

// EditSavedFilter renames the stored filter, re-shares it with audience
// ("" makes it private), or both, keeping its stored query; the filter
// becomes active on success. Keeping its own name and audience is allowed.
// makeDefault true makes it the viewer's default after the save; false
// clears the default when it was this filter. Busy covers the sequence. A
// read-only filter, an unknown id, a blank or taken name, or an audience
// the listing does not offer (other than the filter's current one) returns
// an error and calls no store.
func (tt *Tree) EditSavedFilter(id, name, audience string, makeDefault bool) error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().rename(id, name, audience, makeDefault)
}

// SetDefaultSavedFilter makes the listed filter with id the viewer's
// default for this Tree through the store's SetDefault; "" clears it. It
// works on a read-only filter — the default belongs to the viewer, not to
// the filter. An unknown id returns an error and calls no store; store
// errors arrive through SavedFilterError.
func (tt *Tree) SetDefaultSavedFilter(id string) error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().setDefault(id)
}

// DeleteSavedFilter removes the stored filter. Deleting the active one
// keeps the live query and clears the active filter. A read-only or
// unknown filter returns an error and calls no store.
func (tt *Tree) DeleteSavedFilter(id string) error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().remove(id)
}

// SaveActiveFilterChanges overwrites the active filter with the live
// query ("Save changes"), keeping its name and audience. Without an active
// filter, or with a read-only one, it errors and calls no store.
func (tt *Tree) SaveActiveFilterChanges() error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().saveActiveChanges()
}

// RevertActiveFilter restores the active filter's query, clearing the
// edited flag. It is ApplySavedFilter for the active id.
func (tt *Tree) RevertActiveFilter() error {
	if tt == nil {
		return fmt.Errorf("saved filter: nil tree")
	}
	return tt.savedSession().revertActive()
}

// OpenSavedFilterMenu opens the saved-filter picker's menu. It is the
// exported equivalent of the picker's openMenu, exposed for testing and
// the widget-shots tooling. No-op when no store is installed.
func (tt *Tree) OpenSavedFilterMenu() {
	if tt == nil {
		return
	}
	tt.ensureFilterBar().openSavedMenu()
}

// OpenSavedFilterSave opens the save popover for a new filter. It is the
// exported equivalent of the picker's save flow, exposed for testing and
// the widget-shots tooling. No-op when no store is installed.
func (tt *Tree) OpenSavedFilterSave() {
	if tt == nil {
		return
	}
	tt.ensureFilterBar().openSavedSave()
}

// OpenSavedFilterVisibleTo opens the save popover's "Visible to" dropdown.
// It is the exported equivalent of a click on that select, exposed for
// testing and the widget-shots tooling. No-op while the save popover is
// closed or the listing offers no audiences.
func (tt *Tree) OpenSavedFilterVisibleTo() {
	if tt == nil || tt.filterBar == nil || tt.filterBar.savedPicker == nil {
		return
	}
	if panel := tt.filterBar.savedPicker.savePanel; panel != nil && panel.visibleTo != nil {
		panel.visibleTo.Open()
	}
}

// DrawSavedFilterOverlay paints the saved-filter picker's floating UI —
// the open menu, the save popover and its open "Visible to" dropdown, the
// delete confirmation. In a live app
// the popup layer paints these, so this method exists only for the
// dispatcher-less render paths (notably cmd/widget-shots) where an
// open-picker screenshot would otherwise miss them. Each Draw is a no-op
// while closed, so calling this unconditionally never double-paints.
func (tt *Tree) DrawSavedFilterOverlay(s canvas.Surface) {
	if tt == nil || tt.filterBar == nil || tt.filterBar.savedPicker == nil {
		return
	}
	p := tt.filterBar.savedPicker
	if p.menu != nil {
		p.menu.DrawOverlay(s)
	}
	if p.savePop != nil {
		p.savePop.Draw(s)
		// The dropdown is stacked above the popover, so it paints after.
		if p.savePanel != nil && p.savePanel.visibleTo != nil {
			p.savePanel.visibleTo.DrawOverlay(s)
		}
	}
	if p.deletePop != nil {
		p.deletePop.Draw(s)
	}
}
