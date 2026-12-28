package treeshots

import (
	"errors"
	"fmt"
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
)

type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.Tree
	Desc   string
	Expect string
	// Top pins the subject to the top inset; for shots that open a popup
	// downwards.
	Top bool
}

func labelCell(n *inputs.TreeNode, col int) core.Widget {
	if col != 0 {
		return nil
	}
	return inputs.NewLabel(n.Label+"_l", n.Label)
}

func tabularCell(tt *inputs.Tree, extras map[inputs.RowKey][]string) func(*inputs.TreeNode, int) core.Widget {
	return func(n *inputs.TreeNode, col int) core.Widget {
		if col == 0 {
			return inputs.NewLabel(n.Label+"_l", n.Label)
		}
		row := extras[tt.RowKeyOf(n)]
		if col-1 < 0 || col-1 >= len(row) {
			return nil
		}
		return inputs.NewLabel(n.Label+"_c"+colSuffix(col), row[col-1])
	}
}

// rowsSource builds a flat label-keyed source over rows: the shared
// one-liner behind every converted shot fixture.
func rowsSource(rows []inputs.Row) *inputs.SliceSource[inputs.Row] {
	return &inputs.SliceSource[inputs.Row]{
		Items: rows,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	}
}

// selectLabels selects visible rows by label — the source-mode spelling
// of selecting fixture nodes for a pre-selected shot.
func selectLabels(tt *inputs.Tree, labels ...string) {
	want := map[string]bool{}
	for _, l := range labels {
		want[l] = true
	}
	for _, n := range tt.VisibleNodes() {
		if want[n.Label] {
			tt.Select(n)
		}
	}
}

func colSuffix(c int) string {
	switch c {
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	}
	return "n"
}

func All() []Shot {
	return []Shot{

		shotEmpty(),
		shotThreeFlat(),
		shotThreeNested(),
		shotDeepNested(),
		shotManyRowsScrolled(),
		shotOverflowAuto(),
		shotColumnsScrolledX(),
		shotWrappedRowsAndHeaderFloor(),

		shotSelectionSingle(),
		shotSelectionMulti(),
		shotSelectionNone(),

		shotTableMode(),
		shotEmbeddedMode(),
		shotColorFieldCells(),
		shotListMode(),
		shotMenuMode(),

		shotOneCol(),
		shotThreeCol(),
		shotThreeColSortedAsc(),
		shotThreeColResizable(),
		shotDatagridFilterActive(),
		shotDatagridNarrowCols(),
		shotColumnMenu(),
		shotColumnMenuClamped(),
		shotColumnMenuCellType(),
		shotAddColumnCellFill(),

		shotStickyHeader(),
		shotCustomRowHeight(),

		shotWithAddRow(),
		shotDeletable(),
		shotDeletableHover(),
		shotActionsRevealHover(),
		shotActionsRevealIdle(),
		shotActionsRevealAnchor(),
		shotDeletableActionsAlways(),
		shotWithRowMenu(),

		shotSubheader(),
		shotUnloadedChildren(),

		shotDropGap(),
		shotDropGapLabeled(),

		shotSourceLoaded(),

		shotSelectionCheckbox(),
		shotSelectionCheckboxDisabled(),
		shotSelectionCheckboxIndeterminate(),
		shotSelectionCheckboxHoverRest(),
		shotSelectionCheckboxHoverRow(),
		shotSelectionCheckboxHoverMulti(),
		shotHeaderSelectAllUnchecked(),
		shotHeaderSelectAllIndeterminate(),
		shotHeaderSelectAllChecked(),
		shotCheckboxShiftRange(),
		shotKeyboardCursorRing(),
		shotDisabledRow(),
		shotRowWithIcon(),
		shotRowIconTone(),
		shotRowWithButton(),
		shotRowWithChip(),
		shotRowWithLink(),
		shotRowWithDropdown(),

		shotRowWithAvatar(),
		shotRowWithProgress(),
		shotRowWithSwitch(),
		shotRowWithTextInput(),
		shotRowWithTextInputFocused(),
		shotRowWithIconButton(),
		shotRowMixed(),

		shotFilterPopup(),
		shotFilterPopupSet(),
		shotFilterPopupOr(),
		shotBulkActions(),
		shotBulkEditPopup(),
		shotBulkEditPopupNoCommon(),
		shotFilterOrLogic(),
		shotCellTypes(),
		shotValueIcons(),
		shotStatusColumn(),
		shotStatusColumnDropdown(),
		shotFilterPopupStatusChips(),
		shotTextPartsInbox(),
		shotTextPartsSeparator(),
		shotTotals(),
		shotTotalsRightAligned(),
		shotGridEdit(),

		shotSavedIdle(),
		shotSavedEdited(),
		shotSavedMenu(),
		shotSavedMenuError(),
		shotSavedSave(),
		shotSavedShared(),
		shotSavedSaveShared(),
		shotRowAccess(),
	}
}

const shotInset = 8

func layoutLikeHarness(tt *inputs.Tree, w, h int) {
	natural := tt.Measure(render.Constraints{MaxW: w - 2*shotInset, MaxH: h - 2*shotInset})
	rw, rh := natural.W, natural.H
	if rw > w-2*shotInset {
		rw = w - 2*shotInset
	}
	if rh > h-2*shotInset {
		rh = h - 2*shotInset
	}
	tt.Layout(render.Rect{X: (w - rw) / 2, Y: (h - rh) / 2, W: rw, H: rh})
}

// layoutTopLeft is layoutLikeHarness pinned to the canvas's top-left corner
// instead of centred: a popup that opens beneath the Tree (filter editor,
// bulk edit panel, saved-filter menu) then has the room below and to the
// right of the Tree instead of running off the canvas edge.
func layoutTopLeft(tt *inputs.Tree, w, h int) {
	natural := tt.Measure(render.Constraints{MaxW: w - 2*shotInset, MaxH: h - 2*shotInset})
	rw, rh := natural.W, natural.H
	if rw > w-2*shotInset {
		rw = w - 2*shotInset
	}
	if rh > h-2*shotInset {
		rh = h - 2*shotInset
	}
	tt.Layout(render.Rect{X: shotInset, Y: shotInset, W: rw, H: rh})
}

func shotEmpty() Shot {
	return Shot{
		Name: "tree-empty", W: 660, H: 420,
		Desc:   "Tree with no rows; just header strip.",
		Expect: "1 header strip with column title 'Name'; body is empty Surface; outer border visible.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-empty")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

// init registers tree-empty-state with the scenes registry directly, the
// same way register.go registers All(). It stays out of All() until
// TestTreeVariants (inputs/tree_variants_test.go) gains a state check for it:
// that test fails on any All() shot its switch does not name.
func init() {
	s := shotEmptyState()
	scenes.Register(s.Name, s.W, s.H, func() core.Widget { return savedOverlayTree{s.Make()} })
}

// shotEmptyState is the mock's issue table with no rows: the Empty* fields
// fill the body with the Tree's owned EmptyState. Content-sized, so the body
// is exactly the block's height.
func shotEmptyState() Shot {
	return Shot{
		Name: "tree-empty-state", W: 660, H: 420,
		Desc:   "Table 'Issue | Owner | Status' over an empty SliceSource with EmptyTitle \"No issues yet\", EmptyHint \"Issues you create will show up here\" and EmptyAction \"Create issue\" (EmptyIcon the default inbox). The source's root level is complete and empty, no rule is active and no draft is open, so the EmptyState fills the body.",
		Expect: "Header strip 'Issue | Owner | Status'. Below it, centred in the body: the inbox glyph, bold 'No issues yet', the muted 'Issues you create will show up here' and a Filled 'Create issue' button with a leading plus; the space between the header and the icon equals the space between the button and the table's bottom edge.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTable("tree-empty-state")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Issue", Sizing: inputs.ColumnFixed, Width: 240},
				{Title: "Owner", Sizing: inputs.ColumnFixed, Width: 140},
				{Title: "Status", Sizing: inputs.ColumnFixed, Width: 140},
			})
			tt.EmptyTitle = "No issues yet"
			tt.EmptyHint = "Issues you create will show up here"
			tt.EmptyAction = "Create issue"
			tt.SetSource(rowsSource(nil))
			return tt
		},
	}
}

func shotThreeFlat() Shot {
	return Shot{
		Name: "tree-3rows-flat", W: 660, H: 420,
		Desc:   "3 flat rows under hidden root, no nesting, default chrome.",
		Expect: "Header 'Name'; 3 rows: 'Apple', 'Banana', 'Cherry' with zebra stripe on row 2 (Banana).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-3rows-flat")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotThreeNested() Shot {
	return Shot{
		Name: "tree-3rows-nested", W: 660, H: 420,
		Desc:   "3 rows under hidden root; middle row 'Banana' expanded with 2 children (Cavendish, Plantain).",
		Expect: "5 visible row bands: Apple, Banana (caret ▼), >Cavendish indented, >Plantain indented, Cherry.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-3rows-nested")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttKids := map[inputs.RowKey][]inputs.Row{"Banana": []inputs.Row{inputs.Row{Key: "Cavendish", Label: "Cavendish"}, inputs.Row{Key: "Plantain", Label: "Plantain"}}}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", HasKids: true, Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}, Kids: func(r inputs.Row) []inputs.Row {
				return ttKids[r.Key]
			}}
			tt.SetSource(ttSrc)
			for _, key := range []inputs.RowKey{"Banana"} {
				for _, n := range tt.VisibleNodes() {
					if tt.RowKeyOf(n) == key && !n.Expanded {
						tt.ToggleExpand(n)
						break
					}
				}
			}

			return tt
		},
	}
}

func shotDeepNested() Shot {
	return Shot{
		Name: "tree-deep-nested", W: 660, H: 420,
		Desc:   "3 levels deep, all expanded; tests indent stacking on column 0.",
		Expect: "6 visible bands: A, >B, >>C, >>>D, >>>E, F. Each level indented 16px more than its parent.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-deep-nested")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Path"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttKids := map[inputs.RowKey][]inputs.Row{"B": []inputs.Row{inputs.Row{Key: "C", HasKids: true, Label: "C"}}, "C": []inputs.Row{inputs.Row{Key: "D", HasKids: true, Label: "D"}}, "D": []inputs.Row{inputs.Row{Key: "E", Label: "E"}}}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "A", Label: "A"}, inputs.Row{Key: "B", HasKids: true, Label: "B"}, inputs.Row{Key: "F", Label: "F"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}, Kids: func(r inputs.Row) []inputs.Row {
				return ttKids[r.Key]
			}}
			tt.SetSource(ttSrc)
			for _, key := range []inputs.RowKey{"B", "C", "D"} {
				for _, n := range tt.VisibleNodes() {
					if tt.RowKeyOf(n) == key && !n.Expanded {
						tt.ToggleExpand(n)
						break
					}
				}
			}

			return tt
		},
	}
}

func shotManyRowsScrolled() Shot {
	return Shot{
		Name: "tree-many-rows-scrolled", W: 660, H: 420,
		Desc:   "30 rows with ScrollY=120 (3 rows scrolled off the top).",
		Expect: "Header 'Item'; first visible body row reads 'Item 03' (rows 0–2 scrolled off); rows continue past viewport bottom.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-many-rows-scrolled")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Item"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			rows := make([]inputs.Row, 30)
			for i := range rows {
				rows[i] = inputs.Row{Key: inputs.RowKey(leftPadIdx("Item", i)), Label: leftPadIdx("Item", i)}
			}
			tt.SetSource(rowsSource(rows))
			tt.OverflowY = inputs.OverflowVisible // shot drives ScrollY by hand
			tt.ScrollY = 120
			return tt
		},
	}
}

func shotOverflowAuto() Shot {
	return Shot{
		Name: "tree-overflow-auto", W: 660, H: 420,
		Desc: "30 rows with OverflowY=OverflowAuto and a fixed 160px height — the Tree " +
			"scrolls itself instead of growing and making its container scroll.",
		Expect: "A 160px-tall table, not a 30-row one: header 'Item' pinned, rows clipped at " +
			"the band's bottom edge, and a scrollbar gutter down the right inside the frame " +
			"with the thumb parked at the top. The last column stops short of the gutter.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-overflow-auto")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Item"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.OverflowY = inputs.OverflowAuto
			tt.SetFixedSize(0, 160)
			rows := make([]inputs.Row, 30)
			for i := range rows {
				rows[i] = inputs.Row{Key: inputs.RowKey(leftPadIdx("Item", i)), Label: leftPadIdx("Item", i)}
			}
			tt.SetSource(rowsSource(rows))
			return tt
		},
	}
}

func shotColumnsScrolledX() Shot {
	return Shot{
		Name: "tree-columns-scrolled-x", W: 660, H: 420,
		Desc: "Four pinned 160px columns in a 320px viewport with ScrollX=240 " +
			"(columns overflow rather than being crushed; the host scrolls).",
		Expect: "Leftmost 80px is the empty tail of 'Second' (its title and 'beta' cells " +
			"scrolled off); then 'Third'/'gamma' in full and 'Fourth'/'delta' clipped at the " +
			"right edge. Dividers line up with the cells; nothing paints outside the frame.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-columns-scrolled-x")
			cols := []string{"First", "Second", "Third", "Fourth"}
			tc := make([]inputs.TreeColumn, len(cols))
			for i, name := range cols {
				tc[i] = inputs.TreeColumn{Title: name, Sizing: inputs.ColumnFixed, Width: 160}
			}
			tt.SetColumns(tc)
			tt.ColumnDividers = true
			tt.HideRoot = true
			rows := make([]inputs.Row, 4)
			for i := range rows {
				name := leftPadIdx("Row", i)
				rows[i] = inputs.Row{
					Key: inputs.RowKey(name), Label: name,
					Texts: []string{name, "beta", "gamma", "delta"},
				}
			}
			tt.SetSource(rowsSource(rows))
			tt.OverflowX = inputs.OverflowVisible // shot drives ScrollX by hand
			tt.ScrollX = 240

			tt.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 420})
			return tt
		},
	}
}

func shotWrappedRowsAndHeaderFloor() Shot {
	return Shot{
		Name: "tree-wrapped-rows-header-floor", W: 660, H: 420,
		Desc: "Long wrapping descriptions beside a narrow-valued 'Severity' column — " +
			"the two clipping regressions in one frame.",
		Expect: "Every header reads in full ('Severity' is NOT cut to 'Severit'); every " +
			"wrapped line of both the name and the description is fully visible, including " +
			"the last one — no line is sliced by the row below or by the row's own bottom edge.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-wrapped-rows-header-floor")
			tt.SetColumns([]inputs.TreeColumn{

				{Title: "Name", MinWidth: 130},
				{Title: "Description"},
				{Title: "Severity"},
			})
			tt.HideRoot = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "conformance: raw-color at pages/wiki.glimmer.go:40", Label: "conformance: raw-color at pages/wiki.glimmer.go:40", Texts: []string{"conformance: raw-color at pages/wiki.glimmer.go:40", "The conformance rule `raw-color` reports a violation:\n\npages/wiki.glimmer.go:40 — raw color literal, pull from theme tokens.", "blocking"}}, inputs.Row{Key: "conformance: hand-drawing at widgets/colorramp.go:644", Label: "conformance: hand-drawing at widgets/colorramp.go:644", Texts: []string{"conformance: hand-drawing at widgets/colorramp.go:644", "garnish must not draw: render.DrawElevationShadowRounded — compose glimmer widgets instead.", "blocking"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotSelectionSingle() Shot {
	return Shot{
		Name: "tree-selection-single", W: 660, H: 420,
		Desc:   "Single-select mode; row 'Banana' selected.",
		Expect: "Header 'Name'; 3 rows; 'Banana' has the M3 pressed-state overlay (slight tint over Surface).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-selection-single")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana"},
				{Key: "Cherry", Label: "Cherry"},
			}))
			tt.Selection = inputs.SelectionSingle
			selectLabels(tt, "Banana")
			return tt
		},
	}
}

func shotSelectionMulti() Shot {
	return Shot{
		Name: "tree-selection-multi", W: 660, H: 420,
		Desc:   "Multi-select mode; rows 'Apple' and 'Cherry' selected (non-contiguous).",
		Expect: "Header 'Name'; 3 rows; both 'Apple' and 'Cherry' have the selected state overlay; 'Banana' between them is unselected.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-selection-multi")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana"},
				{Key: "Cherry", Label: "Cherry"},
			}))
			tt.Selection = inputs.SelectionMulti
			selectLabels(tt, "Apple", "Cherry")
			return tt
		},
	}
}

func shotSelectionNone() Shot {
	return Shot{
		Name: "tree-selection-none", W: 660, H: 420,
		Desc:   "Selection disabled; clicks do not produce a selection overlay.",
		Expect: "Header 'Name'; 3 rows; no overlay on any row (display-only Tree).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-selection-none")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.Selection = inputs.SelectionNone
			return tt
		},
	}
}

func shotTableMode() Shot {
	return Shot{
		Name: "tree-table-mode", W: 660, H: 420,
		Desc:   "SuppressHierarchy=true + HideRoot=true (Table preset). 3 rows, 2 columns.",
		Expect: "Header 'Name | Size'; 3 rows; no caret column, no indent reservation; cells start at the column edge.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-table-mode")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "Size", Sizing: inputs.ColumnFixed, Width: 80}})
			extras := map[inputs.RowKey][]string{
				"doc.pdf":   {"24 KB"},
				"img.png":   {"180 KB"},
				"video.mp4": {"4.2 MB"},
			}
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = tabularCell(tt, extras)
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "doc.pdf", Label: "doc.pdf"},
				{Key: "img.png", Label: "img.png"},
				{Key: "video.mp4", Label: "video.mp4"},
			}))
			return tt
		},
	}
}

func shotEmbeddedMode() Shot {
	return Shot{
		Name: "tree-embedded", W: 660, H: 420,
		Desc:   "TreeEmbedded variant — flat header + Soft (rounded) container, for a table embedded in editor prose.",
		Expect: "No filled header band (title row + bottom rule only); rounded outer corners; hairline row dividers; 3 rows, 3 columns.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-embedded")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Role"}, {Title: "Token"}, {Title: "Hex", Sizing: inputs.ColumnFixed, Width: 90}})
			extras := map[inputs.RowKey][]string{
				"Edit paper": {"Surface Highest", "#FEF7FF"},
				"Doc bar":    {"Surface", "#F3EDF7"},
				"Toolbar":    {"SurfaceHigh", "#ECE6F0"},
			}
			tt.SetVariant(inputs.TreeEmbedded)
			tt.CellFor = tabularCell(tt, extras)
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Edit paper", Label: "Edit paper"},
				{Key: "Doc bar", Label: "Doc bar"},
				{Key: "Toolbar", Label: "Toolbar"},
			}))
			return tt
		},
	}
}

func shotColorFieldCells() Shot {
	return Shot{
		Name: "tree-colorfield-cells", W: 660, H: 420,
		Desc:   "ColorField value cells in a tree — the inspector's Style table. Fields auto-bare inside the grid.",
		Expect: "Each value cell shows swatch + '#' + full 8-digit hex on ONE baseline, no outline box around the field; taller rows keep the swatch vertically centred with the hex.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-colorfield-cells")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Style", Sizing: inputs.ColumnFixed, Width: 110}, {Title: "Value", Sizing: inputs.ColumnContent}})
			tt.SetVariant(inputs.TreeEmbedded)
			tt.RowPadV = 5
			seed := map[string]color.RGBA{
				"Background":   {R: 0xf8, G: 0xf8, B: 0xf8, A: 0xff},
				"Text color":   {R: 0x00, G: 0x00, B: 0x00, A: 0xff},
				"Border color": {R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
			}
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				cf := inputs.NewColorField(n.Label + "_cf")
				cf.SetColor(seed[n.Label])
				return cf
			}
			// HideRoot arrives via the TreeEmbedded variant below, so the
			// styles sit at the root level directly — no synthetic root row.
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Background", Label: "Background"},
				{Key: "Text color", Label: "Text color"},
				{Key: "Border color", Label: "Border color"},
			}))
			return tt
		},
	}
}

func shotListMode() Shot {
	return Shot{
		Name: "tree-list-mode", W: 660, H: 420,
		Desc:   "HideRoot+SuppressHeader+SuppressHierarchy (List preset). Single-column flat list.",
		Expect: "No header strip; 4 rows fill from the top edge; alternating zebra stripe; outer border framing the whole widget.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-list-mode")
			tt.SetColumns([]inputs.TreeColumn{{Title: ""}})
			tt.HideRoot = true
			tt.SuppressHeader = true
			tt.SuppressHierarchy = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Inbox", Label: "Inbox"}, inputs.Row{Key: "Sent", Label: "Sent"}, inputs.Row{Key: "Drafts", Label: "Drafts"}, inputs.Row{Key: "Trash", Label: "Trash"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotMenuMode() Shot {
	return Shot{

		Name: "tree-menu-mode", W: 660, H: 420,
		Desc:   "MinimalChrome=true (Menu preset) with dense rows (32px). No zebra stripe, no row dividers.",
		Expect: "4 rows fill the widget top-to-bottom with no slack below 'Delete'; all rows the same Surface color (no zebra); no horizontal divider between rows; outer border present; cells pad horizontally by at least the InsetMd role whatever the dense RowPadV.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-menu-mode")
			tt.SetColumns([]inputs.TreeColumn{{Title: ""}})
			tt.HideRoot = true
			tt.SuppressHeader = true
			tt.SuppressHierarchy = true
			tt.MinimalChrome = true
			tt.RowPadV = 1
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Cut", Label: "Cut"}, inputs.Row{Key: "Copy", Label: "Copy"}, inputs.Row{Key: "Paste", Label: "Paste"}, inputs.Row{Key: "Delete", Label: "Delete"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotOneCol() Shot {
	return Shot{
		Name: "tree-1col", W: 660, H: 420,
		Desc:   "Single stretch column with 3 rows (HideRoot).",
		Expect: "Header 'Title' spans full width; 3 rows fill the column.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-1col")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Title"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Alpha", Label: "Alpha"}, inputs.Row{Key: "Beta", Label: "Beta"}, inputs.Row{Key: "Gamma", Label: "Gamma"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotThreeCol() Shot {
	return Shot{
		Name: "tree-3col", W: 660, H: 420,
		Desc:   "3 columns Name/Size/Modified, all marked Sortable (header clickable).",
		Expect: "3 column headers separated by vertical dividers; no sort caret (no active sort column).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-3col")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name", Sortable: true},
				{Title: "Size", Sizing: inputs.ColumnFixed, Width: 80, Sortable: true},
				{Title: "Modified", Sizing: inputs.ColumnFixed, Width: 140, Sortable: true},
			})
			extras := map[inputs.RowKey][]string{
				"doc.pdf":   {"24 KB", "Apr 2"},
				"img.png":   {"180 KB", "Apr 5"},
				"video.mp4": {"4.2 MB", "Apr 7"},
			}
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = tabularCell(tt, extras)
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "doc.pdf", Label: "doc.pdf"},
				{Key: "img.png", Label: "img.png"},
				{Key: "video.mp4", Label: "video.mp4"},
			}))
			return tt
		},
	}
}

func shotThreeColSortedAsc() Shot {
	return Shot{
		Name: "tree-3col-sorted-asc", W: 660, H: 420,
		Desc:   "Same as tree-3col but SortColumn=1, SortDir=SortAsc (▲ caret on Size).",
		Expect: "'Size' header shows ' ▲' caret immediately after the title text; other headers unadorned.",
		Make: func() *inputs.Tree {
			s := shotThreeCol()
			tt := s.Make()
			tt.SortColumn = 1
			tt.SortDir = inputs.SortAsc
			return tt
		},
	}
}

func shotThreeColResizable() Shot {
	return Shot{
		Name: "tree-3col-resizable", W: 660, H: 420,
		Desc:   "First two columns marked Resizable (drag-to-resize on right edge).",
		Expect: "3 column headers; vertical dividers between cols 0–1 and 1–2 are interactive (no special chrome — looks identical to tree-3col).",
		Make: func() *inputs.Tree {
			s := shotThreeCol()
			tt := s.Make()
			cols := tt.Columns()
			cols[0].Resizable = true
			cols[1].Resizable = true
			tt.SetColumns(cols)
			return tt
		},
	}
}

func shotDatagridFilterActive() Shot {
	return Shot{
		Name: "tree-datagrid-filter-active", W: 660, H: 420,
		Desc:   "Datagrid with ShowFilter; the Size column has an active Contains=\"KB\" filter.",
		Expect: "Only the Size column shows a funnel, Primary-tinted (active filter); Name and Modified have none. Only the 2 KB-sized rows show — the MB row is filtered out.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-datagrid-filter-active")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Size", Sizing: inputs.ColumnFixed, Width: 110},
				{Title: "Modified", Sizing: inputs.ColumnFixed, Width: 140},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			tt.ShowSort = true
			tt.ShowColumnAlign = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "doc.pdf", Label: "doc.pdf", Texts: []string{"", "24 KB", "Apr 2"}}, inputs.Row{Key: "img.png", Label: "img.png", Texts: []string{"", "180 KB", "Apr 5"}}, inputs.Row{Key: "video.mp4", Label: "video.mp4", Texts: []string{"", "4.2 MB", "Apr 7"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "KB"})
			return tt
		},
	}
}

func shotDatagridNarrowCols() Shot {
	return Shot{
		Name: "tree-datagrid-narrow-cols", W: 660, H: 420,
		Desc:   "Datagrid: wide stretch column + two fixed 80px columns, every column filtered, + Add column + Deletable reservations active.",
		Expect: "Every header shows a Primary-tinted funnel, right-aligned one slot in from the column edge (the hover-gated ⋮ slot); the two 80px columns included; titles are clipped before the funnel.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-datagrid-narrow-cols")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Column 2", Sizing: inputs.ColumnFixed, Width: 80},
				{Title: "Column 3", Sizing: inputs.ColumnFixed, Width: 80},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			tt.ShowSort = true
			tt.Deletable = true
			tt.SubscribeAddColumn(func() {})
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "alpha", Label: "alpha", Texts: []string{"", "a2", "a3"}}, inputs.Row{Key: "beta", Label: "beta", Texts: []string{"", "b2", "b3"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "a"})
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "2"})
			tt.SetColumnFilter(2, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "3"})
			return tt
		},
	}
}

func shotStickyHeader() Shot {
	return Shot{
		Name: "tree-sticky-header", W: 660, H: 420,
		Desc:   "StickyHeader=true with ScrollY=80 (header stays pinned over scrolled rows).",
		Expect: "Header 'Item' pinned at the top edge; first visible body row reads 'Item 02'; rows below the header NOT bleeding under it.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-sticky-header")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Item"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			rows := make([]inputs.Row, 20)
			for i := range rows {
				name := leftPadIdx("Item", i)
				rows[i] = inputs.Row{Key: inputs.RowKey(name), Label: name}
			}
			tt.SetSource(rowsSource(rows))
			tt.StickyHeader = true
			tt.OverflowY = inputs.OverflowVisible // shot drives ScrollY by hand
			tt.ScrollY = 80
			return tt
		},
	}
}

func shotCustomRowHeight() Shot {
	return Shot{

		Name: "tree-custom-rowheight", W: 660, H: 420,
		Desc:   "RowH=80 (2× default), HeaderH=64 (almost 2×), Indent=32 (2×).",
		Expect: "Header noticeably taller than default 36px; rows ~80px tall (significantly bigger than the 40px in other shots); child 'Two-A' indented 32px under its parent.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-custom-rowheight")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Group"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttKids := map[inputs.RowKey][]inputs.Row{"Two": []inputs.Row{inputs.Row{Key: "Two-A", Label: "Two-A"}}}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "One", Label: "One"}, inputs.Row{Key: "Two", HasKids: true, Label: "Two"}, inputs.Row{Key: "Three", Label: "Three"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}, Kids: func(r inputs.Row) []inputs.Row {
				return ttKids[r.Key]
			}}
			tt.SetSource(ttSrc)
			for _, key := range []inputs.RowKey{"Two"} {
				for _, n := range tt.VisibleNodes() {
					if tt.RowKeyOf(n) == key && !n.Expanded {
						tt.ToggleExpand(n)
						break
					}
				}
			}

			tt.RowPadV = 8
			tt.Indent = 8
			return tt
		},
	}
}

func shotWithAddRow() Shot {
	return Shot{
		Name: "tree-with-add-row", W: 660, H: 420,
		Desc:   "Designer.OnAdd set — 'Add row' button in the top band, right-aligned.",
		Expect: "3 rows; above the header, a band with an 'Add row' text button (leading '+') right-aligned against the inner edge. Nothing below the last row: the bottom corners round with the container and the border runs unbroken all the way around.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-with-add-row")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SubscribeAddRow(func() {})
			return tt
		},
	}
}

func shotDeletable() Shot {
	return Shot{
		Name: "tree-deletable", W: 660, H: 420,
		Desc:   "Deletable=true. The hot-row '✕' affordance is hover-triggered — this shot does NOT force hover, so the ✕ is not visible.",
		Expect: "3 rows; no trailing ✕ visible (hover state required for that to render). State assertion verifies tt.Deletable==true. See tree-deletable-hover for the hover state.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-deletable")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.Deletable = true
			return tt
		},
	}
}

func shotDropGap() Shot {
	const w, h = 320, 220
	return Shot{
		Name: "tree-drop-gap", W: 660, H: 420,
		Desc:   "A foreign field-drag hovering the top half of 'Banana': the inline drop-gap preview is open between Apple and Banana (rows parted, unlabeled Primary-tinted slot; the cursor ghost — not rendered here — carries the label).",
		Expect: "Rows physically part between Apple and Banana; the opened band is a rounded Primary-tinted slot with a Primary outline; Banana and Cherry sit one row lower than their resting position.",
		Make: func() *inputs.Tree {
			tt := dropGapTree("tree-drop-gap")
			tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
			y, _ := tt.RowCenterY(1)
			tt.OnDragOver(&core.DragEvent{
				PayloadType: "application/x-shot-field", Payload: "field",
				Pos: render.Point{X: 40, Y: y - 4},
			})
			return tt
		},
	}
}

func shotDropGapLabeled() Shot {
	const w, h = 320, 220
	return Shot{
		Name: "tree-drop-gap-labeled", W: 660, H: 420,
		Desc:   "An intra-tree row drag ('Cherry') hovering the top half of 'Banana': the slot between Apple and Banana carries the dragged row's label.",
		Expect: "Rows part between Apple and Banana; the tinted slot shows the text 'Cherry'; the cursor ghost would be suppressed (the labeled slot is the single affordance).",
		Make: func() *inputs.Tree {
			tt := dropGapTree("tree-drop-gap-labeled")
			tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
			y, _ := tt.RowCenterY(1)
			var cherry *inputs.TreeNode
			for _, n := range tt.VisibleNodes() {
				if n.Label == "Cherry" {
					cherry = n
				}
			}
			tt.OnDragOver(&core.DragEvent{
				PayloadType: inputs.TreeRowPayloadType,
				Payload:     inputs.TreeRowDrag{Source: tt, Nodes: []*inputs.TreeNode{cherry}},
				Pos:         render.Point{X: 40, Y: y - 4},
			})
			return tt
		},
	}
}

func dropGapTree(id string) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SetMinSize(304, 204)
	tt.SetVariant(inputs.TreeList)
	tt.RowReorder = inputs.RowReorderFlat
	tt.RowDragAlways = true
	tt.AcceptedRowTypes = []string{"application/x-shot-field"}
	tt.SubscribeRowDrop(func(ev *inputs.RowDropEvent) { ev.Accepted = true })
	ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}}
	tt.SetSource(ttSrc)

	return tt
}

func shotDeletableHover() Shot {
	return Shot{
		Name: "tree-deletable-hover", W: 660, H: 420,
		Desc:   "Deletable=true with the middle row ('Banana') hot-state forced via SetHot — drives the trailing '✕' IconButton visible on hover.",
		Expect: "3 rows; 'Banana' shows the hover state-layer overlay AND a trailing ✕ icon-button on its right edge. Other rows have no ✕.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-deletable-hover")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana"},
				{Key: "Cherry", Label: "Cherry"},
			}))
			tt.Deletable = true
			for _, n := range tt.VisibleNodes() {
				if n.Label == "Banana" {
					tt.SetHot(n)
				}
			}
			return tt
		},
	}
}

// revealIssues are the five rows of the row-actions reveal scenes: long issue
// titles beside owner, status and updated columns.
var revealIssues = []struct{ key, issue, owner, status, updated string }{
	{"ISS-101", "Checkout page times out when the cart holds more than fifty items", "Priya Nair", "Open", "Nov 27"},
	{"ISS-102", "Password reset email arrives twice for accounts with SSO enabled", "Marcus Lee", "In review", "Nov 26"},
	{"ISS-103", "Dashboard charts render blank after switching the workspace theme", "Ana Souza", "Open", "Nov 25"},
	{"ISS-104", "CSV export drops the last column when a field contains a newline", "Tom Becker", "Blocked", "Nov 21"},
	{"ISS-105", "Search suggestions lag behind typing on slow mobile connections", "Lena Park", "Done", "Nov 18"},
}

// revealAction is one icon-button action column of the reveal scenes.
type revealAction struct{ title, icon string }

// revealShotTree builds the reveal scenes' Table: Issue / Owner / Status /
// Updated over revealIssues, one line per row, then one action column per entry of actions, each
// cell an icon Button firing RowAction for its column, its title hidden.
func revealShotTree(id string, actions []revealAction) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	// One line per row, the inbox pattern these actions come from: a long
	// title ends in an ellipsis rather than growing the row.
	tt.CellTruncate = inputs.TruncateEllipsis
	cols := []inputs.TreeColumn{
		{Title: "Issue", Field: "issue"},
		{Title: "Owner", Field: "owner", Sizing: inputs.ColumnContent},
		{Title: "Status", Field: "status", Sizing: inputs.ColumnContent},
		{Title: "Updated", Field: "updated", Sizing: inputs.ColumnContent},
	}
	first := len(cols)
	for _, a := range actions {
		cols = append(cols, inputs.TreeColumn{Title: a.title, HideTitle: true, CellType: "action", Sizing: inputs.ColumnContent})
	}
	tt.SetColumns(cols)
	tt.Designer.CellFromType = func(n *inputs.TreeNode, col int, typeName string) core.Widget {
		if col < first || col-first >= len(actions) {
			return nil
		}
		ib := inputs.NewButton(fmt.Sprintf("%s-%s-a%d", id, tt.RowKeyOf(n), col), "")
		ib.SetVariant(theme.ButtonIcon)
		ib.SetStartIcon(actions[col-first].icon)
		ib.SubscribeClicked(func() { tt.FireRowAction(col, n) })
		return ib
	}
	rows := make([]inputs.Row, len(revealIssues))
	for i, r := range revealIssues {
		rows[i] = inputs.Row{
			Key:    inputs.RowKey(r.key),
			Label:  r.issue,
			Texts:  []string{r.issue, r.owner, r.status, r.updated},
			Record: map[string]any{"issue": r.issue, "owner": r.owner, "status": r.status, "updated": r.updated},
		}
	}
	tt.SetSource(rowsSource(rows))
	return tt
}

// threeRevealActions are the edit / archive / delete action columns.
var threeRevealActions = []revealAction{{"Edit", theme.IconEdit}, {"Archive", "archive"}, {"Delete", theme.IconDelete}}

// hotRow makes the row at visible index i hot, as a hovering pointer would.
func hotRow(tt *inputs.Tree, i int) {
	if nodes := tt.VisibleNodes(); i < len(nodes) {
		tt.SetHot(nodes[i])
	}
}

func shotActionsRevealHover() Shot {
	return Shot{
		Name: "tree-actions-reveal-hover", W: 660, H: 420,
		Desc:   "ActionsReveal = On hover with three icon-button action columns (edit, archive, delete; titles hidden) and the second row hot. The action columns take no width; the hot row's actions float over its trailing cells.",
		Expect: "Header 'Issue | Owner | Status | Updated' with no action titles and no empty action columns; Issue is wide. Only row 2 ('Password reset email…') shows the edit / archive / delete icons, at the row's right edge over the Updated cell, on a scrim in the row's hover wash with a short fade to its left; no seam between the scrim and the rest of the row. Rows 1, 3, 4, 5 show no icons.",
		Make: func() *inputs.Tree {
			tt := revealShotTree("tree-actions-reveal-hover", threeRevealActions)
			tt.ActionsReveal = inputs.ActionsRevealOnHover
			hotRow(tt, 1)
			return tt
		},
	}
}

func shotActionsRevealIdle() Shot {
	return Shot{
		Name: "tree-actions-reveal-idle", W: 660, H: 420,
		Desc:   "ActionsReveal = On hover, nothing hot and no keyboard cursor: the same Table as tree-actions-reveal-hover at rest.",
		Expect: "Five rows, no action icon on any row; the action columns take no width, so the Issue column takes the freed width (the long titles show more text than under Always) and Updated sits at the grid's right edge.",
		Make: func() *inputs.Tree {
			tt := revealShotTree("tree-actions-reveal-idle", threeRevealActions)
			tt.ActionsReveal = inputs.ActionsRevealOnHover
			return tt
		},
	}
}

func shotActionsRevealAnchor() Shot {
	return Shot{
		Name: "tree-actions-reveal-anchor", W: 660, H: 420,
		Desc:   "ActionsReveal = On hover with ActionsAnchor on Status and the second row hot: the hot row's actions replace its Status cell (the status is swapped for the actions).",
		Expect: "Row 2 shows the edit / archive / delete icons right-aligned in the Status column on the row's hover wash, with no \"In review\" there; the group is wider than the Status column, so it runs left over the end of the Owner cell on the same fade and scrim. Row 2's date \"Nov 26\" stays visible in Updated, right of the icons. Every other row shows its status and date and no icons.",
		Make: func() *inputs.Tree {
			tt := revealShotTree("tree-actions-reveal-anchor", threeRevealActions)
			cols := tt.Columns()
			cols[2].ActionsAnchor = true
			tt.SetColumns(cols)
			tt.ActionsReveal = inputs.ActionsRevealOnHover
			hotRow(tt, 1)
			return tt
		},
	}
}

func shotDeletableActionsAlways() Shot {
	return Shot{
		Name: "tree-deletable-actions-always", W: 660, H: 420,
		Desc:   "ActionsReveal = Always (the default), Deletable, with one action column last holding a pair of icon buttons (edit, archive) and the second row hot: the trash slot is reserved outside the columns, so the action column's body cells keep their header width.",
		Expect: "Every row shows both the edit and the archive icon whole in the last column, its body edges matching its header; row 2 also shows the trash in its own slot right of that column. No icon is cut.",
		Make: func() *inputs.Tree {
			tt := revealShotTree("tree-deletable-actions-always", nil)
			cols := tt.Columns()
			// Pinned at the pair's width (two 36px icon buttons) plus the cell
			// padding on both sides.
			cols = append(cols, inputs.TreeColumn{Title: "Actions", HideTitle: true, CellType: "action", Sizing: inputs.ColumnFixed, Width: 96})
			tt.SetColumns(cols)
			last := len(cols) - 1
			tt.Designer.CellFromType = func(n *inputs.TreeNode, col int, typeName string) core.Widget {
				if col != last {
					return nil
				}
				g := inputs.NewButtonGroup(fmt.Sprintf("tree-deletable-actions-always-%s", tt.RowKeyOf(n)), theme.ButtonText)
				for i, icon := range []string{theme.IconEdit, "archive"} {
					b := g.AddActionButton(fmt.Sprintf("tree-deletable-actions-always-%s-%d", tt.RowKeyOf(n), i), "", func() { tt.FireRowAction(col, n) })
					g.SetButtonVariant(b, theme.ButtonIcon)
					b.SetStartIcon(icon)
				}
				return g
			}
			tt.Deletable = true
			hotRow(tt, 1)
			return tt
		},
	}
}

func shotWithRowMenu() Shot {
	return Shot{
		Name: "tree-with-row-menu", W: 660, H: 420,
		Desc:   "Designer.OnRowMenu set — right-click fires a row context menu. No visible affordance; this is a state-only check.",
		Expect: "Identical to tree-3rows-flat visually. State assertion verifies tt.Designer.OnRowMenu != nil.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-with-row-menu")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "Cherry", Label: "Cherry"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SubscribeDesignerRowMenu(func(inputs.DesignerRowMenuEvent) {})
			return tt
		},
	}
}

func shotSubheader() Shot {
	return Shot{
		Name: "tree-subheader", W: 660, H: 420,
		Desc:   "Two IsSubheader rows: 'FRUIT' at the top and 'STONE FRUIT' midway. Both styled identically; the run of content rows under each one starts on the same zebra phase.",
		Expect: "6 rows: [FRUIT subheader], Apple, Banana, [STONE FRUIT subheader], Cherry, Date. Subheader rows have the same darker fill + label color; zebra alternates within each group starting on even (no stripe on first row of each group).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-subheader")
			tt.SetColumns([]inputs.TreeColumn{{Title: ""}})
			tt.HideRoot = true
			tt.SuppressHeader = true
			tt.SuppressHierarchy = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "FRUIT", Label: "FRUIT", Subheader: true}, inputs.Row{Key: "Apple", Label: "Apple"}, inputs.Row{Key: "Banana", Label: "Banana"}, inputs.Row{Key: "STONE FRUIT", Label: "STONE FRUIT", Subheader: true}, inputs.Row{Key: "Cherry", Label: "Cherry"}, inputs.Row{Key: "Date", Label: "Date"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotUnloadedChildren() Shot {
	return Shot{
		Name: "tree-unloaded-children", W: 660, H: 420,
		Desc:   "Row 'Folder' has HasUnloadedChildren=true (caret renders even with empty Children).",
		Expect: "3 rows. 'Folder' row shows a caret (►) despite no visible children — proves the lazy-load affordance.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-unloaded-children")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "File A", Label: "File A"}, inputs.Row{Key: "Folder", HasKids: true, Label: "Folder"}, inputs.Row{Key: "File B", Label: "File B"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

type sourceItem struct {
	id    inputs.RowKey
	label string
	size  string
}

func shotSourceLoaded() Shot {
	return Shot{
		Name: "tree-source-loaded", W: 660, H: 420,
		Desc:   "Source mode (SliceSource) with 5 synchronously-resolved rows; columns supplied by the source.",
		Expect: "Header 'Name | Size' (from source); 5 rows: A through E with their size strings; identical chrome to a Table.",
		Make: func() *inputs.Tree {
			items := []sourceItem{
				{id: "a", label: "Alpha", size: "1.0 KB"},
				{id: "b", label: "Bravo", size: "2.4 KB"},
				{id: "c", label: "Charlie", size: "8.1 KB"},
				{id: "d", label: "Delta", size: "16 KB"},
				{id: "e", label: "Echo", size: "120 KB"},
			}
			src := &inputs.SliceSource[sourceItem]{
				Items: items,
				Cols: []inputs.TreeColumn{
					{Title: "Name"},
					{Title: "Size", Sizing: inputs.ColumnFixed, Width: 80},
				},
				Key: func(it sourceItem) inputs.RowKey { return it.id },
				Row: func(it sourceItem) inputs.Row {
					return inputs.Row{
						Key:   it.id,
						Label: it.label,
						Cells: []core.Widget{
							inputs.NewLabel(string(it.id)+"_l", it.label),
							inputs.NewLabel(string(it.id)+"_s", it.size),
						},
					}
				},
			}
			tt := inputs.NewTree("tree-source-loaded")
			tt.SuppressHierarchy = true
			tt.SetSource(src)
			return tt
		},
	}
}

func shotSelectionCheckbox() Shot {
	return Shot{
		Name: "tree-selection-checkbox", W: 660, H: 420,
		Desc:   "Multi-select with SelectionStyle=SelectionCheckbox; rows 'Apple' and 'Cherry' selected. The header carries the select-all box (indeterminate here).",
		Expect: "Header 'Name' with an indeterminate header box, title starting past it; 3 rows; each row has a leading ☐/☑ glyph. Apple and Cherry show ☑ AND the tonal selection fill; Banana shows ☐ and no fill.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-selection-checkbox")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana"},
				{Key: "Cherry", Label: "Cherry"},
			}))
			tt.Selection = inputs.SelectionMulti
			tt.SelectionStyle = inputs.SelectionCheckbox
			selectLabels(tt, "Apple", "Cherry")
			return tt
		},
	}
}

func shotSelectionCheckboxDisabled() Shot {
	return Shot{
		Name: "tree-selection-checkbox-disabled", W: 660, H: 420,
		Desc:   "Multi-select checkbox with one row Disabled. Disabled row paints at reduced opacity and click-toggle is suppressed; the header box reads indeterminate.",
		Expect: "Header 'Name' with an indeterminate header box; 3 rows; Apple selected (☑); Banana DISABLED (☐ at ~38% opacity); Cherry interactive (☐).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-selection-checkbox-disabled")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana", Disabled: true},
				{Key: "Cherry", Label: "Cherry"},
			}))
			tt.Selection = inputs.SelectionMulti
			tt.SelectionStyle = inputs.SelectionCheckbox
			selectLabels(tt, "Apple")
			return tt
		},
	}
}

func shotSelectionCheckboxIndeterminate() Shot {
	return Shot{
		Name: "tree-selection-checkbox-indeterminate", W: 660, H: 420,
		Desc:   "Parent row 'Fruit' shows indeterminate (tri-state) because one of its two children (Apple) is selected but the other (Banana) isn't. The header box reads indeterminate too.",
		Expect: "Header 'Name' with an indeterminate header box; 3 visible rows; 'Fruit' (parent) shows ☑ with the indeterminate partial-fill, not the regular check; Apple shows ☑; Banana shows ☐.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-selection-checkbox-indeterminate")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			ttKids := map[inputs.RowKey][]inputs.Row{"Fruit": []inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana"},
			}}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{
				{Key: "Fruit", Label: "Fruit", HasKids: true},
			}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}, Kids: func(r inputs.Row) []inputs.Row {
				return ttKids[r.Key]
			}}
			tt.SetSource(ttSrc)
			tt.Selection = inputs.SelectionMulti
			tt.SelectionStyle = inputs.SelectionCheckbox
			for _, n := range tt.VisibleNodes() {
				if !n.Expanded && tt.RowKeyOf(n) == "Fruit" {
					tt.ToggleExpand(n)
					break
				}
			}
			selectLabels(tt, "Apple")
			return tt
		},
	}
}

// checkboxShotBase builds the six-row Multi + SelectionCheckbox table the
// header-select-all and shift-range shots share.
func checkboxShotBase(id string) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.CellFor = labelCell
	tt.SetSource(rowsSource([]inputs.Row{
		{Key: "Apple", Label: "Apple"},
		{Key: "Banana", Label: "Banana"},
		{Key: "Cherry", Label: "Cherry"},
		{Key: "Delta", Label: "Delta"},
		{Key: "Echo", Label: "Echo"},
		{Key: "Foxtrot", Label: "Foxtrot"},
	}))
	tt.Selection = inputs.SelectionMulti
	tt.SelectionStyle = inputs.SelectionCheckbox
	return tt
}

func shotHeaderSelectAllUnchecked() Shot {
	return Shot{
		Name: "tree-header-select-all-unchecked", W: 660, H: 420,
		Desc:   "Multi-select checkbox table with nothing selected; the header carries the select-all box.",
		Expect: "Header 'Name' with an unchecked ☐ select-all box aligned with the row boxes below it; 6 rows each with ☐ and no selection fill.",
		Make: func() *inputs.Tree {
			return checkboxShotBase("tree-header-select-all-unchecked")
		},
	}
}

func shotHeaderSelectAllIndeterminate() Shot {
	return Shot{
		Name: "tree-header-select-all-indeterminate", W: 660, H: 420,
		Desc:   "Multi-select checkbox table with two of six rows selected; the header box reads indeterminate.",
		Expect: "Header box shows the indeterminate partial-fill (not a check); Apple and Cherry show ☑ AND the tonal selection fill; the other four rows show ☐ and no fill.",
		Make: func() *inputs.Tree {
			tt := checkboxShotBase("tree-header-select-all-indeterminate")
			selectLabels(tt, "Apple", "Cherry")
			return tt
		},
	}
}

func shotHeaderSelectAllChecked() Shot {
	return Shot{
		Name: "tree-header-select-all-checked", W: 660, H: 420,
		Desc:   "Multi-select checkbox table with every row selected; the header box reads checked.",
		Expect: "Header box shows ☑; all 6 rows show ☑ AND the tonal selection fill.",
		Make: func() *inputs.Tree {
			tt := checkboxShotBase("tree-header-select-all-checked")
			selectLabels(tt, "Apple", "Banana", "Cherry", "Delta", "Echo", "Foxtrot")
			return tt
		},
	}
}

func shotCheckboxShiftRange() Shot {
	return Shot{
		Name: "tree-checkbox-shift-range", W: 660, H: 420,
		Desc:   "A Shift+click on Delta's row checkbox with Apple as the anchor: every selectable row in the anchor range takes the clicked box's new state (Gmail), rows outside the range are untouched.",
		Expect: "Apple through Delta show ☑ AND the tonal selection fill; Echo and Foxtrot show ☐ and no fill — the range stopped at the clicked row.",
		Make: func() *inputs.Tree {
			tt := checkboxShotBase("tree-checkbox-shift-range")
			tt.Layout(render.Rect{X: 0, Y: 0, W: 660, H: 420})
			var anchor *inputs.TreeNode
			for _, n := range tt.VisibleNodes() {
				if n.Label == "Apple" {
					anchor = n
				}
			}
			tt.SetSelected(anchor, true)
			// Press Delta's row checkbox with Shift held: the tree's
			// Gmail-style range rule, not the box's own single toggle.
			for _, ch := range tt.Children() {
				cb, ok := ch.(*inputs.Checkbox)
				if !ok || strings.HasSuffix(cb.Base().ID(), "-sel-all") {
					continue
				}
				b := cb.Bounds()
				centre := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				if row := tt.RowAt(centre); row < 0 || tt.VisibleNodes()[row].Label != "Delta" {
					continue
				}
				cb.Base().OnMouseDown(&core.MouseEvent{
					Button:    core.MouseButtonLeft,
					Pos:       render.Point{X: b.W / 2, Y: b.H / 2},
					Modifiers: core.ModShift,
				})
			}
			return tt
		},
	}
}

func shotKeyboardCursorRing() Shot {
	return Shot{
		Name: "tree-keyboard-cursor-ring", W: 660, H: 420,
		Desc:   "Home then Shift+End from the keyboard with the tree focused: the whole list is selected and the keyboard cursor sits on the last row, drawn as the focus ring.",
		Expect: "All 6 rows show ☑ AND the tonal selection fill; the last row ('Foxtrot') carries the Primary focus ring (a 2dp rounded outline inset in the row) marking the keyboard cursor.",
		Make: func() *inputs.Tree {
			tt := checkboxShotBase("tree-keyboard-cursor-ring")
			tt.OnFocus(&core.FocusEvent{Gained: true})
			tt.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
			tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd, Modifiers: core.ModShift})
			return tt
		},
	}
}

func shotDisabledRow() Shot {
	return Shot{
		Name: "tree-disabled-row", W: 660, H: 420,
		Desc:   "Standard fill-selection tree with one Disabled row ('Banana'). Single-select; Apple is currently selected.",
		Expect: "Header 'Name'; 3 rows; Apple shows the tonal SecondaryContainer selection fill; Banana paints at reduced opacity and does not respond to clicks (asserted via state tests); Cherry is normal.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-disabled-row")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
			tt.HideRoot = true
			tt.CellFor = labelCell
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Apple", Label: "Apple"},
				{Key: "Banana", Label: "Banana", Disabled: true},
				{Key: "Cherry", Label: "Cherry"},
			}))
			tt.Selection = inputs.SelectionSingle
			selectLabels(tt, "Apple")
			return tt
		},
	}
}

func shotRowWithIcon() Shot {
	return Shot{
		Name: "tree-row-with-icon", W: 660, H: 420,
		Desc:   "Rows where each cell is a Label with a leading icon resolved via theme.Active().Icons.",
		Expect: "3 rows; each row has a 24dp icon to the left of the text label (folder, document, mail).",
		Make: func() *inputs.Tree {
			rows := []struct {
				label string
				icon  string
			}{
				{"Inbox", theme.IconHome},
				{"Documents", theme.IconFile},
				{"Settings", theme.IconSettings},
			}
			items := make([]inputs.Row, len(rows))
			for i, r := range rows {
				items[i] = inputs.Row{Key: inputs.RowKey(r.label), Label: r.label}
			}
			tt := inputs.NewTree("tree-row-with-icon")
			tt.SetColumns([]inputs.TreeColumn{{Title: ""}})
			tt.HideRoot = true
			tt.SuppressHeader = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col != 0 {
					return nil
				}
				for _, r := range rows {
					if r.label == n.Label {
						l := inputs.NewLabel(n.Label+"_l", n.Label)
						l.IconName = r.icon
						l.IconTint = true
						return l
					}
				}
				return inputs.NewLabel(n.Label+"_l", n.Label)
			}
			tt.SetSource(rowsSource(items))
			return tt
		},
	}
}

func shotRowWithButton() Shot {
	return Shot{
		Name: "tree-row-with-button", W: 660, H: 420,
		Desc:   "Each row carries a trailing action Button in a second column.",
		Expect: "Header 'Name | Action'; 3 rows; each row's right column contains a filled Button ('Open') mounted Small and inset from the row dividers.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-with-button")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Action", Sizing: inputs.ColumnFixed, Width: 140, Align: inputs.ColumnAlignCenter},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true

			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				switch col {
				case 0:
					return inputs.NewLabel(n.Label+"_l", n.Label)
				case 1:
					b := inputs.NewButton(n.Label+"_b", "Open")
					b.SetVariant(theme.ButtonFilled)
					return b
				}
				return nil
			}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Project A", Label: "Project A"}, inputs.Row{Key: "Project B", Label: "Project B"}, inputs.Row{Key: "Project C", Label: "Project C"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotRowWithChip() Shot {
	return Shot{
		Name: "tree-row-with-chip", W: 660, H: 420,
		Desc:   "Each row carries a different small Chip variant in a trailing column: a closable (deletable) chip, an outlined chip, and a Primary-tinted filled chip. Chips in tables/trees use the Small size.",
		Expect: "Header 'Task | Status'; 3 rows — row 1 a small neutral chip with a trailing ✕ (closable); row 2 a small outlined chip (border, transparent fill); row 3 a small Primary-coloured filled chip.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-with-chip")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Task"},
				{Title: "Status", Sizing: inputs.ColumnFixed, Width: 160, Align: inputs.ColumnAlignCenter},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				switch n.Label {
				case "Spec design":
					c := inputs.NewChip(n.Label+"_chip", "Draft")
					c.ChipSize = inputs.ChipSizeSmall
					c.Deletable = true
					return c
				case "Wire framing":
					c := inputs.NewChip(n.Label+"_chip", "Review")
					c.ChipSize = inputs.ChipSizeSmall
					c.ChipVariant = inputs.ChipOutlined
					return c
				case "QA pass":
					c := inputs.NewChip(n.Label+"_chip", "Shipped")
					c.ChipSize = inputs.ChipSizeSmall
					c.Color = inputs.WidgetColorPrimary
					return c
				}
				return nil
			}
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Spec design", Label: "Spec design"},
				{Key: "Wire framing", Label: "Wire framing"},
				{Key: "QA pass", Label: "QA pass"},
			}))
			return tt
		},
	}
}

func shotRowWithLink() Shot {
	return Shot{
		Name: "tree-row-with-link", W: 660, H: 420,
		Desc:   "Each row carries a link-styled Label (Primary color + underline) in a trailing column.",
		Expect: "Header 'Doc | Link'; 3 rows; each row's right column has 'View →' rendered in the theme's Primary color with an underline.",
		Make: func() *inputs.Tree {

			tt := inputs.NewTree("tree-row-with-link")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Doc"}, {Title: "Link", Sizing: inputs.ColumnFixed, Width: 120}})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				l := inputs.NewLabel(n.Label+"_lk", "View →")
				primary := theme.Active().Tokens.Primary
				l.TextAttr = &render.TextAttr{Underline: true}
				l.SetStyle(&render.Style{TextColor: &primary})
				return l
			}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Design.md", Label: "Design.md"}, inputs.Row{Key: "API.md", Label: "API.md"}, inputs.Row{Key: "Changelog.md", Label: "Changelog.md"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotRowWithDropdown() Shot {
	return Shot{
		Name: "tree-row-with-dropdown", W: 660, H: 420,
		Desc:   "Each row carries a borderless (spreadsheet-style) ComboBox in a trailing column — the trigger's TextInput is set to the Bare variant so it shows no chrome at idle.",
		Expect: "Header 'Item | Priority'; 3 rows; each row's right column shows the current value (Low / Medium / High) with a trailing caret and NO field outline — it reads as inline cell text until interacted with.",
		Make: func() *inputs.Tree {
			seeded := map[string]int{"Task A": 0, "Task B": 1, "Task C": 2}
			tt := inputs.NewTree("tree-row-with-dropdown")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Item"},
				{Title: "Priority", Sizing: inputs.ColumnFixed, Width: 160},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				if idx, ok := seeded[n.Label]; ok {
					cb := inputs.NewComboBox(n.Label+"_cb", []string{"Low", "Medium", "High"})
					cb.Selected = idx

					cb.Trigger().SetVariant(theme.TextInputBare)
					return cb
				}
				return nil
			}
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Task A", Label: "Task A"},
				{Key: "Task B", Label: "Task B"},
				{Key: "Task C", Label: "Task C"},
			}))
			return tt
		},
	}
}

func shotRowWithAvatar() Shot {
	type person struct{ initials, name, email string }
	people := []person{
		{"AB", "Ada Byron", "ada@analytical.engine"},
		{"GH", "Grace Hopper", "grace@navy.mil"},
		{"AT", "Alan Turing", "alan@bletchley.uk"},
	}
	return Shot{
		Name: "tree-row-with-avatar", W: 660, H: 420,
		Desc:   "Contacts grid: column 0 is a 28dp Avatar (initials), columns 1–2 are name + email Labels.",
		Expect: "3 columns (blank | Name | Email); 3 rows; each row's first column shows a circular 28dp Avatar with initials, vertically centred on the row; auto-derived background tints differ per person.",
		Make: func() *inputs.Tree {
			rows := make([]inputs.Row, len(people))
			for i, p := range people {
				rows[i] = inputs.Row{Key: inputs.RowKey(p.name), Label: p.name}
			}
			tt := inputs.NewTree("tree-row-with-avatar")

			tt.SetColumns([]inputs.TreeColumn{
				{Title: "", Sizing: inputs.ColumnFixed, Width: 64},
				{Title: "Name", Sizing: inputs.ColumnFixed, Width: 160},
				{Title: "Email"},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				for _, p := range people {
					if p.name != n.Label {
						continue
					}
					switch col {
					case 0:
						a := inputs.NewAvatar(n.Label+"_av", p.initials)
						a.Size = 28
						return a
					case 1:
						return inputs.NewLabel(n.Label+"_nm", p.name)
					case 2:
						return inputs.NewLabel(n.Label+"_em", p.email)
					}
				}
				return nil
			}
			tt.SetSource(rowsSource(rows))
			return tt
		},
	}
}

func shotRowWithProgress() Shot {
	values := map[string]float64{"Upload": 0.3, "Indexing": 0.7, "Backup": 1.0}
	return Shot{
		Name: "tree-row-with-progress", W: 660, H: 420,
		Desc:   "Each row carries a determinate ProgressBar in a trailing column (MUI DataGrid's canonical progress cell).",
		Expect: "Header 'Job | Progress'; 3 rows; each row's right column has a full-width thin track with a Primary fill at 30% / 70% / 100%, vertically centred.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-with-progress")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Job"},
				{Title: "Progress", Sizing: inputs.ColumnFixed, Width: 200},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				if v, ok := values[n.Label]; ok {
					pb := inputs.NewProgressBar(n.Label + "_pb")
					pb.Value = v
					return pb
				}
				return nil
			}
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Upload", Label: "Upload"},
				{Key: "Indexing", Label: "Indexing"},
				{Key: "Backup", Label: "Backup"},
			}))
			return tt
		},
	}
}

func shotRowWithSwitch() Shot {
	checked := map[string]bool{"Wi-Fi": true, "Bluetooth": false, "Airplane mode": false}
	return Shot{
		Name: "tree-row-with-switch", W: 660, H: 420,
		Desc:   "Each row carries a small Off/On switch group in a trailing column for a per-row toggle.",
		Expect: "Header 'Setting | On'; 3 rows; each row's right column has an Off/On switch group — Wi-Fi with On checked, Bluetooth and Airplane mode with Off checked; centred.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-with-switch")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Setting"},
				{Title: "On", Sizing: inputs.ColumnFixed, Width: 200},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				if on, ok := checked[n.Label]; ok {
					sw := inputs.NewSwitchGroup(n.Label+"_sw", "Off", "On")
					sw.SetSwitchOn(on)
					return sw
				}
				return nil
			}
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "Wi-Fi", Label: "Wi-Fi"},
				{Key: "Bluetooth", Label: "Bluetooth"},
				{Key: "Airplane mode", Label: "Airplane mode"},
			}))
			return tt
		},
	}
}

func bareTextInputTree(id string, focusRow int) *inputs.Tree {
	rows := []inputs.Row{{Key: "First name", Label: "First name"}, {Key: "Last name", Label: "Last name"}, {Key: "City", Label: "City"}}
	values := map[string]string{"First name": "Ada", "Last name": "Lovelace", "City": "London"}
	focusLabels := map[int]string{0: "First name", 1: "Last name", 2: "City"}
	tt := inputs.NewTree(id)
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "Field", Sizing: inputs.ColumnFixed, Width: 140},
		{Title: "Value"},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
		if col == 0 {
			return inputs.NewLabel(n.Label+"_l", n.Label)
		}
		if val, ok := values[n.Label]; ok {
			ti := inputs.NewTextInput(n.Label + "_ti")
			ti.SetText(val)
			ti.SetVariant(theme.TextInputBare)
			if n.Label == focusLabels[focusRow] {
				ti.SetFocused(true)
			}
			return ti
		}
		return nil
	}
	tt.SetSource(rowsSource(rows))
	return tt
}

func shotRowWithTextInput() Shot {
	return Shot{
		Name: "tree-row-with-textinput", W: 660, H: 420,
		Desc:   "Editable cells using the Bare TextInput variant (the grid-cell default) — no field outline at idle, so each cell reads as plain inline text.",
		Expect: "Header 'Field | Value'; 3 rows; each row's right column shows the value as plain text with no field box — indistinguishable from a Label cell until interacted with.",
		Make:   func() *inputs.Tree { return bareTextInputTree("tree-row-with-textinput", -1) },
	}
}

func shotRowWithTextInputFocused() Shot {
	return Shot{
		Name: "tree-row-with-textinput-focused", W: 660, H: 420,
		Desc:   "Bare editable cells with the 'Last name' row's TextInput focused (active). The Bare variant shows its rectangular outline + text caret only while being edited.",
		Expect: "Header 'Field | Value'; 3 rows; the 'Last name' value cell shows a full rectangular outline and a text caret; the other two value cells stay borderless.",
		Make:   func() *inputs.Tree { return bareTextInputTree("tree-row-with-textinput-focused", 1) },
	}
}

func shotRowWithIconButton() Shot {
	return Shot{
		Name: "tree-row-with-iconbutton", W: 660, H: 420,
		Desc:   "Each row carries an IconButton (edit glyph) in a trailing action column. The icon glyph is sized just slightly above the body font so it reads as a compact inline action.",
		Expect: "Header 'File | Edit'; 3 rows; each row's right column has a small 'edit' pencil glyph (≈16dp — a touch larger than the row text), centred on the row.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-with-iconbutton")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "File"},
				{Title: "Edit", Sizing: inputs.ColumnFixed, Width: 100, Align: inputs.ColumnAlignCenter},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				if col == 0 {
					return inputs.NewLabel(n.Label+"_l", n.Label)
				}
				ib := inputs.NewButton(n.Label+"_ib", "")
				ib.SetVariant(theme.ButtonIcon)
				ib.SetStartIcon(theme.IconEdit)

				ib.SetIconSize(16)
				return ib
			}
			tt.SetSource(rowsSource([]inputs.Row{
				{Key: "report.pdf", Label: "report.pdf"},
				{Key: "notes.txt", Label: "notes.txt"},
				{Key: "photo.jpg", Label: "photo.jpg"},
			}))
			return tt
		},
	}
}

func shotRowMixed() Shot {
	type rowData struct {
		initials, name string
		progress       float64
	}
	data := []rowData{
		{"NM", "Nova Mission", 0.85},
		{"OR", "Orbit Relay", 0.40},
		{"PX", "Pulsar X", 0.65},
	}
	return Shot{
		Name: "tree-row-mixed", W: 660, H: 420,
		Desc:   "Mixed row: Avatar, name Label, and ProgressBar across 3 columns at RowH=56.",
		Expect: "Header ' | Project | Progress'; 3 tall (56px) rows; each row shows a 36dp Avatar, a name, and a progress bar — all vertically centred on the row midline.",
		Make: func() *inputs.Tree {
			rows := make([]inputs.Row, len(data))
			for i, d := range data {
				rows[i] = inputs.Row{Key: inputs.RowKey(d.name), Label: d.name}
			}
			tt := inputs.NewTree("tree-row-mixed")

			tt.SetColumns([]inputs.TreeColumn{
				{Title: "", Sizing: inputs.ColumnFixed, Width: 72},
				{Title: "Project", Sizing: inputs.ColumnFixed, Width: 180},
				{Title: "Progress"},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true

			tt.RowPadV = 2
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				for _, d := range data {
					if d.name != n.Label {
						continue
					}
					switch col {
					case 0:
						a := inputs.NewAvatar(n.Label+"_av", d.initials)
						a.Size = 36
						return a
					case 1:
						return inputs.NewLabel(n.Label+"_nm", d.name)
					case 2:
						pb := inputs.NewProgressBar(n.Label + "_pb")
						pb.Value = d.progress
						return pb
					}
				}
				return nil
			}
			tt.SetSource(rowsSource(rows))
			return tt
		},
	}
}

const columnMenuW, columnMenuH = 440, 420

func newColumnMenuTree(id string) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "Name", Sizing: inputs.ColumnFixed, Width: 200, Sortable: true},
		{Title: "Size", Sizing: inputs.ColumnFixed, Width: 104, Sortable: true},
		{Title: "Modified", Sizing: inputs.ColumnFixed, Width: 120, Sortable: true},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowSort = true
	tt.ShowColumnAlign = true
	tt.ShowColumnType = true
	tt.SetColumnTypeOptions([]string{"Text", "Number", "Chip", "Checkbox", "Date"})
	rows := []struct{ name, size, mod string }{
		{"main.go", "4.2 KB", "Apr 2"},
		{"server.go", "8.1 KB", "Apr 3"},
		{"router.go", "2.0 KB", "Apr 3"},
		{"models.go", "12 KB", "Apr 5"},
		{"store.go", "6.4 KB", "Apr 6"},
		{"cache.go", "3.1 KB", "Apr 6"},
		{"config.go", "1.8 KB", "Apr 7"},
		{"logger.go", "2.6 KB", "Apr 8"},
	}
	items := make([]inputs.Row, 0, len(rows))
	for _, r := range rows {
		items = append(items, inputs.Row{
			Key: inputs.RowKey(r.name), Label: r.name,
			Texts: []string{"", r.size, r.mod},
		})
	}
	tt.SetSource(rowsSource(items))
	return tt
}

func clickMenuItem(cm *inputs.Menu, label string) {
	for _, it := range cm.Items {
		if it.Label == label && it.OnClick != nil {
			it.OnClick()
			// The real widget hides the menu after running the item
			// (Menu.activate runs OnClick then Hide), so the harness
			// does the same — otherwise the parent menu stays open
			// over the submenu it just chained.
			cm.Hide()
			return
		}
	}
}

func shotColumnMenu() Shot {
	const w, h = columnMenuW, columnMenuH
	return Shot{
		Name: "tree-column-menu", W: 660, H: 420,
		Desc:   "Datagrid with ShowSort + ShowColumnAlign + ShowColumnType; the Name column's ⋮ menu is open.",
		Expect: "A menu drops below the Name header: Sort ascending / Sort descending, divider, Align left (✓) / Align center / Align right, divider, Cell type…. Every label shares one left edge; the menu surface has rounded corners and a soft drop-shadow.",
		Make: func() *inputs.Tree {
			tt := newColumnMenuTree("tree-column-menu")
			layoutLikeHarness(tt, w, h)

			b := tt.Bounds()
			tt.OnMouseDown(&core.MouseEvent{
				Button: core.MouseButtonLeft,
				Pos:    render.Point{X: b.X + tt.Columns()[0].Width - 10, Y: tt.HeaderTop() + 18},
			})
			return tt
		},
	}
}

func shotColumnMenuClamped() Shot {
	const w, h = columnMenuW, columnMenuH
	return Shot{
		Name: "tree-column-menu-clamped", W: 660, H: 420,
		Desc:   "Right-click on the Modified header 12px from the canvas's right edge — the at-cursor column menu would overflow the viewport.",
		Expect: "The column menu opens but is clamped: its right edge sits flush inside the canvas's right edge instead of being painted half off-screen. Same item set as tree-column-menu.",
		Make: func() *inputs.Tree {
			tt := newColumnMenuTree("tree-column-menu-clamped")
			layoutLikeHarness(tt, w, h)
			b := tt.Bounds()
			tt.OnContextMenu(&core.MouseEvent{
				Button: core.MouseButtonRight,
				Pos:    render.Point{X: b.X + b.W - 12, Y: tt.HeaderTop() + 18},
			})
			return tt
		},
	}
}

func shotColumnMenuCellType() Shot {
	const w, h = columnMenuW, columnMenuH
	return Shot{
		Name: "tree-column-menu-celltype", W: 660, H: 420,
		Desc:   "The column menu's 'Cell type…' item opens the chained type submenu (Text / Number / Chip / Checkbox / Date); the Name column's type is 'Chip'.",
		Expect: "A single menu of the five cell types, dropped below the Name header where the column menu was; 'Chip' carries a leading check, the rest are blank but every label shares one left edge.",
		Make: func() *inputs.Tree {
			tt := newColumnMenuTree("tree-column-menu-celltype")
			cols := tt.Columns()
			cols[0].CellType = "Chip"
			tt.SetColumns(cols)

			disp := dispatch.NewDispatcher()
			prev := dispatch.SetActiveDispatcher(disp)
			defer dispatch.SetActiveDispatcher(prev)

			layoutLikeHarness(tt, w, h)
			b := tt.Bounds()
			tt.OnMouseDown(&core.MouseEvent{
				Button: core.MouseButtonLeft,
				Pos:    render.Point{X: b.X + tt.Columns()[0].Width - 10, Y: tt.HeaderTop() + 18},
			})

			if cm := tt.ColumnMenu(); cm != nil {
				clickMenuItem(cm, "Cell type…")
				cm.Hide()
			}
			return tt
		},
	}
}

func shotAddColumnCellFill() Shot {
	const w, h = 480, 200
	return Shot{
		Name: "tree-add-column-cell-fill", W: 660, H: 420,
		Desc:   "Designer datagrid (OnAddColumn + OnAdd wired); column 0 holds a ComboBox cell, the last column an outlined TextInput cell.",
		Expect: "The header's last column stops short of the '+' add-column affordance, but the last column's TextInput cell extends all the way to the grid's right edge — no empty strip between the field and the border.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-add-column-cell-fill")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Column 1", Sizing: inputs.ColumnFixed, Width: 220},
				{Title: "Column 2"},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.SubscribeAddColumn(func() {})
			tt.SubscribeAddRow(func() {})
			tt.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
				switch col {
				case 0:
					return inputs.NewComboBox(n.Label+"_cb", []string{"One", "Two", "Three"})
				case 1:
					return inputs.NewTextInput(n.Label + "_ti")
				}
				return nil
			}
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "row", Label: "row"}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotFilterPopup() Shot {
	const w, h = 300, 340
	return Shot{
		Name: "tree-filter-popup", W: 660, H: 420,
		Desc:   "Filter popup open on the Size column (pre-filled: Contains='KB'); no other active filter so the AND/OR toggle is absent.",
		Expect: "Below the Size column header: a bordered panel with a ComboBox reading 'Contains', a text field showing 'KB', and a row of two small buttons — 'Clear' (text) on the left and 'Apply' (filled) on the right.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-filter-popup")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Size", Sizing: inputs.ColumnFixed, Width: 120, FilterKind: inputs.FilterKindText},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			tt.ShowSort = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "doc.pdf", Label: "doc.pdf", Texts: []string{"", "24 KB"}}, inputs.Row{Key: "img.png", Label: "img.png", Texts: []string{"", "180 KB"}}, inputs.Row{Key: "video.mp4", Label: "video.mp4", Texts: []string{"", "4.2 MB"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "KB"})
			layoutTopLeft(tt, w, h)
			tt.OpenFilterPopup(1)
			return tt
		},
	}
}

func shotFilterPopupSet() Shot {
	const w, h = 300, 400
	return Shot{
		Name: "tree-filter-popup-set", W: 660, H: 420,
		Desc:   "Filter popup on the Status column with the 'Is one of' operator selected and two values picked (Paid, Refunded).",
		Expect: "Below the Status header: a panel whose operator list has 'Is one of' selected, and a single value field carrying two chip pills — 'Paid' and 'Refunded' — instead of the one-value combo; Clear / Apply below.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-filter-popup-set")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Order"},
				{Title: "Status", Sizing: inputs.ColumnFixed, Width: 140},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "#1001", Label: "#1001", Texts: []string{"", "Paid"}}, inputs.Row{Key: "#1002", Label: "#1002", Texts: []string{"", "Pending"}}, inputs.Row{Key: "#1003", Label: "#1003", Texts: []string{"", "Refunded"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SetColumnFilter(1, inputs.ColumnFilter{
				Op:     inputs.FilterIsOneOf,
				Values: []string{"Paid", "Refunded"},
			})
			layoutTopLeft(tt, w, h)
			tt.OpenFilterPopup(1)
			return tt
		},
	}
}

func shotFilterPopupOr() Shot {
	const w, h = 300, 380
	return Shot{
		Name: "tree-filter-popup-or", W: 660, H: 420,
		Desc:   "Filter popup for the Name column when another column (Size) also has an active filter; the popup opens with a segmented AND / OR choice and a caption above the editor.",
		Expect: "A segmented AND / OR choice with the caption 'Combine with other filters' above the editor; below: operator ComboBox, value field, Clear/Apply buttons.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-filter-popup-or")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name", FilterKind: inputs.FilterKindText},
				{Title: "Size", Sizing: inputs.ColumnFixed, Width: 120, FilterKind: inputs.FilterKindText},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			tt.ShowSort = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "apple", Label: "apple", Texts: []string{"", "24 KB"}}, inputs.Row{Key: "banana", Label: "banana", Texts: []string{"", "120 KB"}}, inputs.Row{Key: "cherry", Label: "cherry", Texts: []string{"", "4.2 MB"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterStartsWith, Value: "a"})
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "KB"})
			layoutTopLeft(tt, w, h)
			tt.OpenFilterPopup(0)
			return tt
		},
	}
}

func shotFilterOrLogic() Shot {
	return Shot{
		Name: "tree-filter-or-logic", W: 660, H: 420,
		Desc:   "FilterLogicOr: Name starts-with 'a' OR Size contains 'MB'; both matching rows pass, the non-matching row is hidden.",
		Expect: "2 rows visible: 'apple / 24 KB' (name match) and 'video.mp4 / 4.2 MB' (size match); 'banana / 120 KB' is filtered out. Both the Name and Size column headers show lit funnels.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-filter-or-logic")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Size", Sizing: inputs.ColumnFixed, Width: 120},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "apple", Label: "apple", Texts: []string{"", "24 KB"}}, inputs.Row{Key: "banana", Label: "banana", Texts: []string{"", "120 KB"}}, inputs.Row{Key: "video.mp4", Label: "video.mp4", Texts: []string{"", "4.2 MB"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			tt.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterStartsWith, Value: "a"})
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "MB"})
			tt.SetFilterLogic(inputs.FilterLogicOr)
			return tt
		},
	}
}

func shotCellTypes() Shot {
	return Shot{
		Name: "tree-celltypes", W: 660, H: 420,
		Desc:   "Read-only table with CellType number / boolean / date columns; default formatCellText applies — no CellFor override.",
		Expect: "Qty column right-aligned, header 'Qty' included: '42', '7.50', '100' share a right edge. Active column: 'Yes', 'No', 'Yes'. Created column: 'Jan 15, 2024', 'Mar 1, 2024', 'Dec 25, 2024'.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-celltypes")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Qty", Sizing: inputs.ColumnFixed, Width: 70, CellType: "number"},
				{Title: "Active", Sizing: inputs.ColumnFixed, Width: 80, CellType: "boolean"},
				{Title: "Created", Sizing: inputs.ColumnFixed, Width: 130, CellType: "date"},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Alice", Label: "Alice", Texts: []string{"", "42", "true", "2024-01-15"}}, inputs.Row{Key: "Bob", Label: "Bob", Texts: []string{"", "7.5", "false", "2024-03-01"}}, inputs.Row{Key: "Carol", Label: "Carol", Texts: []string{"", "100", "true", "2024-12-25"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

func shotStatusColumn() Shot {
	return Shot{
		Name: "tree-status-column", W: 660, H: 420,
		Desc:   "Flat table whose Status column is in chip style: each value is a small Soft status chip in its tone with its icon; an unmapped value is a neutral chip of the raw text; an empty value draws nothing.",
		Expect: "Header 'Title | Status'; 6 rows: Open (neutral), In review (info), Blocked (error), Done (success) chips with icons, 'escalated' as a neutral icon-less chip, and an empty Status cell.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-status-column")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Title", Field: "title"},
				{Title: "Status", Field: "status", Sizing: inputs.ColumnFixed, Width: 160, ValueStyle: inputs.ValueStyleChip, ValueIcons: []inputs.ValueIcon{
					{Value: "open", Icon: "radio_button_unchecked", Label: "Open", Tone: inputs.ToneNeutral},
					{Value: "in_review", Icon: "visibility", Label: "In review", Tone: inputs.ToneInfo},
					{Value: "blocked", Icon: "block", Label: "Blocked", Tone: inputs.ToneError},
					{Value: "done", Icon: "check_circle", Label: "Done", Tone: inputs.ToneSuccess},
				}},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			rec := func(title, status string) inputs.Row {
				return inputs.Row{Key: inputs.RowKey(title), Label: title, Record: map[string]any{"title": title, "status": status}}
			}
			tt.SetSource(rowsSource([]inputs.Row{
				rec("Write spec", "open"),
				rec("Review patch", "in_review"),
				rec("Fix build", "blocked"),
				rec("Ship it", "done"),
				rec("Page oncall", "escalated"),
				rec("Triage", ""),
			}))
			return tt
		},
	}
}

// statusChipColumn is the Status column the chip-option scenes share: chip
// style with four mapped entries and a Choice editor offering one more value.
func statusChipColumn() inputs.TreeColumn {
	return inputs.TreeColumn{Title: "Status", Field: "status", Sizing: inputs.ColumnFixed, Width: 160,
		ValueStyle: inputs.ValueStyleChip,
		ValueIcons: []inputs.ValueIcon{
			{Value: "open", Icon: "radio_button_unchecked", Label: "Open", Tone: inputs.ToneNeutral},
			{Value: "in_review", Icon: "visibility", Label: "In review", Tone: inputs.ToneInfo},
			{Value: "blocked", Icon: "block", Label: "Blocked", Tone: inputs.ToneError},
			{Value: "done", Icon: "check_circle", Label: "Done", Tone: inputs.ToneSuccess},
		},
		Editor: inputs.CellEditor{Kind: inputs.EditChoice, Options: []string{"open", "in_review", "blocked", "done", "escalated"}},
	}
}

// shotNoopMutator accepts every commit so a Choice cell renders as a live
// dropdown rather than a read-only label.
type shotNoopMutator struct{}

func (shotNoopMutator) InsertRow(_ []string, done func(ok bool)) {
	if done != nil {
		done(true)
	}
}
func (shotNoopMutator) UpdateCell(*inputs.TreeNode, int, string) {}
func (shotNoopMutator) DeleteRow(*inputs.TreeNode)               {}

func statusChipRows() []inputs.Row {
	rec := func(title, status string) inputs.Row {
		return inputs.Row{Key: inputs.RowKey(title), Label: title, Record: map[string]any{"title": title, "status": status}}
	}
	return []inputs.Row{
		rec("Write spec", "open"),
		rec("Review patch", "in_review"),
		rec("Fix build", "blocked"),
		rec("Ship it", "done"),
		rec("Page oncall", "escalated"),
	}
}

func shotStatusColumnDropdown() Shot {
	return Shot{
		Name: "tree-status-column-dropdown", W: 660, H: 420,
		Desc:   "The Status column of tree-status-column with a Choice editor: the second row's dropdown is open and lists every option as the same status chip the cell draws.",
		Expect: "Row 'Review patch' shows its In review chip in the trigger; below it an open list of five chip rows in Options order: Open, In review, Blocked, Done, escalated (neutral, no icon).",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-status-column-dropdown")
			tt.Mutator = shotNoopMutator{}
			tt.SetColumns([]inputs.TreeColumn{{Title: "Title", Field: "title"}, statusChipColumn()})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.SetSource(rowsSource(statusChipRows()))
			layoutTopLeft(tt, 660, 420)
			var combos []*inputs.ComboBox
			for _, w := range tt.Children() {
				if cb, ok := w.(*inputs.ComboBox); ok {
					combos = append(combos, cb)
				}
			}
			if len(combos) > 1 {
				combos[1].Open()
			}
			return tt
		},
	}
}

func shotFilterPopupStatusChips() Shot {
	const w, h = 300, 420
	return Shot{
		Name: "tree-filter-popup-chips", W: 800, H: 420,
		Desc:   "Filter popup on the chip-style Status column with 'Is one of' selected and In review and Blocked picked: the values are the same status chips the cells draw.",
		Expect: "Below the Status header: a panel with 'Is one of' selected and a value field holding two chips, In review (info) and Blocked (error); Clear / Apply below.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-filter-popup-chips")
			tt.SetColumns([]inputs.TreeColumn{{Title: "Title", Field: "title"}, statusChipColumn()})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.ShowFilter = true
			tt.SetSource(rowsSource(statusChipRows()))
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterIsOneOf, Values: []string{"in_review", "blocked"}})
			layoutTopLeft(tt, w, h)
			tt.OpenFilterPopup(1)
			return tt
		},
	}
}

func shotValueIcons() Shot {
	return Shot{
		Name: "tree-value-icons", W: 660, H: 420,
		Desc:   "Flat table with value-icon columns: a Kind icon column with no header word maps page/widget/card to icons in the theme Primary, Connected maps true/false to Success/Error icons, one Kind row has no icon.",
		Expect: "Header with a blank first column, then 'Name | Connected'; 4 rows: Kind shows 'description', 'widgets' and 'label' icons in Primary for 'page', 'widget' and 'card' but the text 'embed' for the row with no entry; Connected shows 'check_circle' in Success for true rows and 'remove' in Error for false rows.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-value-icons")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Kind", HideTitle: true, Field: "kind", Sizing: inputs.ColumnFixed, Width: 64, ValueIcons: []inputs.ValueIcon{
					{Value: "page", Icon: "description", Color: theme.TokenColor(theme.ColorPrimary)},
					{Value: "widget", Icon: "widgets", Color: theme.TokenColor(theme.ColorPrimary)},
					{Value: "card", Icon: "label", Color: theme.TokenColor(theme.ColorPrimary)},
				}},
				{Title: "Name"},
				{Title: "Connected", Sizing: inputs.ColumnFixed, Width: 110, ValueIcons: []inputs.ValueIcon{
					{Value: "true", Icon: "check_circle", Color: theme.TokenColor(theme.ColorSuccess)},
					{Value: "false", Icon: "remove", Color: theme.TokenColor(theme.ColorError)},
				}},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{
				inputs.Row{Key: "README", Label: "README", Texts: []string{"", "README", "true"}, Record: map[string]any{"kind": "page"}},
				inputs.Row{Key: "engine", Label: "engine", Texts: []string{"", "engine", "false"}, Record: map[string]any{"kind": "widget"}},
				inputs.Row{Key: "header", Label: "header", Texts: []string{"", "header", "true"}, Record: map[string]any{"kind": "card"}},
				inputs.Row{Key: "notes", Label: "notes", Texts: []string{"", "notes", "false"}, Record: map[string]any{"kind": "embed"}},
			}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			return tt
		},
	}
}

// recordRows is a flat, record-keyed source: each row's Key and Label come
// from its record's labelField, the rest of the record feeds Field-bound
// columns.
func recordRows(labelField string, recs ...map[string]any) *inputs.SliceSource[inputs.Row] {
	rows := make([]inputs.Row, len(recs))
	for i, rec := range recs {
		label, _ := rec[labelField].(string)
		rows[i] = inputs.Row{Key: inputs.RowKey(label), Label: label, Record: rec}
	}
	return rowsSource(rows)
}

func shotTextPartsInbox() Shot {
	return Shot{
		Name: "tree-textparts-inbox", W: 660, H: 420,
		Desc:   "Inbox table: a fixed From column and a Message column whose TextParts show a Strong subject then a Muted snippet on one line, Space(2) apart; the second row's snippet is too long for the column.",
		Expect: "Header 'From | Message'; 3 rows: 'Dana Whitfield' / bold 'Quarterly report' then a muted 'Hi team, attached is the Q3 summary.'; 'Sam Ortiz' / bold 'Design review moved' then a muted snippet that ends in '…' at the column's right edge; 'Priya Natarajan' / bold 'Lunch?' then a muted 'Trying the new place on 5th.'. Subjects are darker than snippets; nothing paints past the table's right edge.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-textparts-inbox")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "From", Field: "from", Sizing: inputs.ColumnFixed, Width: 150},
				{Title: "Message", Field: "subject", TextParts: []inputs.TextPart{
					{Field: "subject", Style: inputs.TextPartStrong},
					{Field: "snippet", Style: inputs.TextPartMuted},
				}},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.SetSource(recordRows("from",
				map[string]any{"from": "Dana Whitfield", "subject": "Quarterly report", "snippet": "Hi team, attached is the Q3 summary."},
				map[string]any{"from": "Sam Ortiz", "subject": "Design review moved", "snippet": "We are shifting Thursday's review to Friday at 10 so the platform team can join; the agenda and the updated deck are linked below."},
				map[string]any{"from": "Priya Natarajan", "subject": "Lunch?", "snippet": "Trying the new place on 5th."},
			))
			return tt
		},
	}
}

func shotTextPartsSeparator() Shot {
	return Shot{
		Name: "tree-textparts-separator", W: 660, H: 420,
		Desc:   "A Person column whose TextParts show a Body name then a Caption email after the separator ' · ' (Space(1) either side); the row with no email drops the email run and its separator.",
		Expect: "Header 'Person'; 2 rows: 'Ada Lovelace · ada@example.com' with the dot and the email smaller and muted, sharing the name's baseline; 'Grace Hopper' alone with no dangling dot.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-textparts-separator")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Person", Field: "name", TextParts: []inputs.TextPart{
					{Field: "name", Style: inputs.TextPartBody},
					{Field: "email", Style: inputs.TextPartCaption, Separator: " · "},
				}},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.SetSource(recordRows("name",
				map[string]any{"name": "Ada Lovelace", "email": "ada@example.com"},
				map[string]any{"name": "Grace Hopper"},
			))
			return tt
		},
	}
}

// totalsShotTree builds the totals scenes' Table: Item / Qty / Amount over
// three order lines, Qty and Amount summed in the totals row and the "Total"
// caption in Item. align places the Qty and Amount columns.
func totalsShotTree(id string, align inputs.ColumnAlign) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "Item", Field: "item"},
		{Title: "Qty", Field: "qty", Sizing: inputs.ColumnContent, Align: align, Aggregate: inputs.AggregateSum},
		{Title: "Amount", Field: "amount", Sizing: inputs.ColumnContent, Align: align, Aggregate: inputs.AggregateSum},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowTotals = true
	tt.SetSource(recordRows("item",
		map[string]any{"item": "Office chair", "qty": 2, "amount": "480.00"},
		map[string]any{"item": "Standing desk", "qty": 5, "amount": "600.00"},
		map[string]any{"item": "Monitor arm", "qty": 1, "amount": "160.00"},
	))
	return tt
}

func shotTotals() Shot {
	return Shot{
		Name: "tree-totals", W: 660, H: 420,
		Desc:   "Order table with ShowTotals: Qty and Amount declare AggregateSum, so a totals row sits under the body (SurfaceLow fill, 1px OutlineVariant top rule) with each sum in its column and the bold 'Total' caption in Item, the first column without an aggregate.",
		Expect: "Header 'Item | Qty | Amount'; 3 rows: 'Office chair 2 480.00', 'Standing desk 5 600.00', 'Monitor arm 1 160.00'; under them a slightly darker band with a thin rule on top reading bold 'Total' under Item, bold '8' under Qty and bold '1240.00' under Amount, each value starting at its column's left text edge like the body cells above it.",
		Make: func() *inputs.Tree {
			return totalsShotTree("tree-totals", inputs.ColumnAlignLeft)
		},
	}
}

func shotTotalsRightAligned() Shot {
	return Shot{
		Name: "tree-totals-right-aligned", W: 660, H: 420,
		Desc:   "The order table with its numeric columns right-aligned (ColumnAlignRight): the totals row's sums follow each column's Align, flush with the body's right-aligned numbers.",
		Expect: "Header 'Item | Qty | Amount' with Qty and Amount titles right-aligned; 3 rows with right-aligned quantities and amounts; under them the totals band with bold 'Total' under Item, bold '8' flush right under the quantities and bold '1240.00' flush right under the amounts, their right edges lined up with the numbers above.",
		Make: func() *inputs.Tree {
			return totalsShotTree("tree-totals-right-aligned", inputs.ColumnAlignRight)
		},
	}
}

func shotGridEdit() Shot {
	const w, h = 480, 220
	return Shot{
		Name: "tree-grid-edit", W: 660, H: 420,
		Desc:   "GridEdit=true; cursor at row 1 col 0 ('Banana'). Arrow keys / Enter / Tab move the cursor; Ctrl+C copies the cell.",
		Expect: "Table with 3 rows; the 'Banana' cell in the Name column has a Primary-color border cursor ring; all other cells have no ring.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-grid-edit")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Color", Sizing: inputs.ColumnFixed, Width: 120},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			tt.GridEdit = true
			ttSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Apple", Label: "Apple", Texts: []string{"", "red"}}, inputs.Row{Key: "Banana", Label: "Banana", Texts: []string{"", "yellow"}}, inputs.Row{Key: "Cherry", Label: "Cherry", Texts: []string{"", "dark red"}}}, Key: func(r inputs.Row) inputs.RowKey {
				return r.Key
			}, Row: func(r inputs.Row) inputs.Row {
				return r
			}}
			tt.SetSource(ttSrc)

			layoutLikeHarness(tt, w, h)
			tt.SetCellCursor(1, 0)
			return tt
		},
	}
}

func leftPadIdx(name string, i int) string {
	if i < 10 {
		return name + " 0" + string(rune('0'+i))
	}
	tens := i / 10
	ones := i % 10
	return name + " " + string(rune('0'+tens)) + string(rune('0'+ones))
}

// bulkEditTree is a checkbox multi-select table with host dropdowns on Owner and
// State. State's options depend on the row's state, as a workflow's moves do.
func bulkEditTree(w, h int, moves map[string][]inputs.ComboOption, states ...string) *inputs.Tree {
	tt := inputs.NewTree("bulk")
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "Owner"}, {Title: "State"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowFilter = true
	tt.Deletable = true
	tt.Selection = inputs.SelectionMulti
	tt.SelectionStyle = inputs.SelectionCheckbox
	root := &inputs.TreeNode{Expanded: true}
	people := []inputs.ComboOption{{Value: "u1", Label: "Rick Smith"}, {Value: "u2", Label: "MCI Plugin"}}
	owners := map[*inputs.TreeNode]string{}
	stateOf := map[*inputs.TreeNode]string{}
	for i, st := range states {
		owner := "u1"
		if i%2 == 1 {
			owner = "u2"
		}
		n := &inputs.TreeNode{Label: "Ticket " + string(rune('A'+i)), Texts: []string{"", "", st}}
		owners[n], stateOf[n] = owner, st
		root.Children = append(root.Children, n)
	}
	tt.SetRoot(root)
	tt.Designer.CellDropdownFor = func(n *inputs.TreeNode, col int) *inputs.CellDropdown {
		switch col {
		case 1:
			return &inputs.CellDropdown{Options: people, Value: owners[n]}
		case 2:
			return &inputs.CellDropdown{Options: moves[stateOf[n]], Value: stateOf[n], Display: stateOf[n], BulkPrompt: "Choose a move\u2026", BulkNone: "No common move"}
		}
		return nil
	}
	tt.Refresh()
	layoutLikeHarness(tt, w, h)
	for _, n := range root.Children[:len(root.Children)-1] {
		tt.Select(n)
	}
	layoutLikeHarness(tt, w, h)
	return tt
}

func shotBulkActions() Shot {
	const w, h = 600, 240
	return Shot{
		Name: "tree-bulk-actions", W: 660, H: 420,
		Desc:   "Multi-select table with three rows checked: selection actions in the top band.",
		Expect: "Right side of the top band, in order: '3 selected', Edit (3), red Delete (3), an X icon, a hairline, then Add row. The filter icon stays on the left and the header does not move.",
		Make: func() *inputs.Tree {
			tt := bulkEditTree(w, h, map[string][]inputs.ComboOption{
				"Proposed": {{Value: "s1", Label: "Verify"}}, "Detected": {{Value: "s2", Label: "Verify"}}, "Applied": {{Value: "s3", Label: "Verify"}},
			}, "Proposed", "Detected", "Applied", "Proposed")
			tt.SubscribeAddRow(func() {})
			layoutLikeHarness(tt, w, h)
			return tt
		},
	}
}

func shotBulkEditPopup() Shot {
	const w, h = 320, 180
	return Shot{
		Name: "tree-bulk-edit-popup", W: 660, H: 420,
		Desc:   "Bulk edit panel over three selected rows that share two moves.",
		Expect: "Panel under Edit (3): title 'Edit 3 selected', Owner field reading Mixed, State field reading 'Choose a move...', and Cancel in the footer. Apply stays hidden until a pick.",
		Make: func() *inputs.Tree {
			tt := bulkEditTree(w, h, map[string][]inputs.ComboOption{
				"Proposed": {{Value: "s1", Label: "Verify"}, {Value: "s9", Label: "Dismiss"}},
				"Detected": {{Value: "s2", Label: "Verify"}, {Value: "s9", Label: "Dismiss"}},
				"Applied":  {{Value: "s3", Label: "Verify"}, {Value: "s9", Label: "Dismiss"}},
			}, "Proposed", "Detected", "Applied", "Proposed")
			layoutTopLeft(tt, w, h)
			tt.OpenBulkEdit()
			return tt
		},
	}
}

func shotBulkEditPopupNoCommon() Shot {
	const w, h = 320, 180
	return Shot{
		Name: "tree-bulk-edit-popup-no-common", W: 660, H: 420,
		Desc:   "Bulk edit panel when the selected rows share no State move.",
		Expect: "State row reads 'No common move' in muted italics with no dropdown; Owner still offers its dropdown.",
		Make: func() *inputs.Tree {
			tt := bulkEditTree(w, h, map[string][]inputs.ComboOption{
				"Proposed": {{Value: "s1", Label: "Verify"}},
				"Detected": {{Value: "s9", Label: "Dismiss"}},
				"Applied":  {{Value: "s4", Label: "Retry"}},
			}, "Proposed", "Detected", "Applied", "Proposed")
			layoutTopLeft(tt, w, h)
			tt.OpenBulkEdit()
			return tt
		},
	}
}

// savedFilterShotTree builds the table behind the saved-filter shots: a
// memory store offering two audiences over a small fixed bug list. The
// viewer owns "My open bugs" (private, their default) and "Blocked across
// team" (shared with Sales); two other authors share "Stale > 30d" with
// Sales (read-only) and "Triage queue" with Support (editable). Dates are
// fixed in a past year so the shots never depend on the wall clock.
func savedFilterShotTree(id string) *inputs.Tree {
	mem := inputs.NewMemorySavedFilterStore()
	return savedFilterShotTreeWith(id, mem, mem)
}

// errShotStore is a memory store whose writes fail once fail is set, so a shot
// can show the store-error line over an otherwise populated menu. It mirrors
// the tests' errSavedStore (test code is not importable here).
type errShotStore struct {
	*inputs.MemorySavedFilterStore
	fail bool
	err  error
}

func (s *errShotStore) Save(f inputs.SavedFilter, done func(inputs.SavedFilter, error)) {
	if s.fail {
		done(inputs.SavedFilter{}, s.err)
		return
	}
	s.MemorySavedFilterStore.Save(f, done)
}

// savedFilterShotTreeWith builds the saved-filter shot scene: mem is seeded
// and tt is wired to store, which is mem or a wrapper around it.
func savedFilterShotTreeWith(id string, mem *inputs.MemorySavedFilterStore, store inputs.SavedFilterStore) *inputs.Tree {
	tt := savedFilterShotTable(id)
	mem.SetAudiences([]inputs.SavedFilterAudience{
		{ID: "aud-sales", Label: "Sales"},
		{ID: "aud-support", Label: "Support"},
	})
	tt.SetSavedFilters(store)
	tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Open"})
	_ = tt.SaveNewFilter("My open bugs", "", true)
	open := tt.Query()
	tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Blocked"})
	_ = tt.SaveNewFilter("Blocked across team", "aud-sales", false)
	blocked := tt.Query()
	mem.Seed(inputs.SavedFilter{Name: "Stale > 30d", Query: blocked, Audience: "aud-sales", Author: "Alex", ReadOnly: true})
	mem.Seed(inputs.SavedFilter{Name: "Triage queue", Query: open, Audience: "aud-support", Author: "Priya"})
	applySavedShotFilter(tt, "My open bugs")
	return tt
}

// savedFilterShotTreeOneView builds the saved-filter table over a store
// holding one private, non-default view and applies none, so the picker's menu
// is short enough to show whole above an error line. tt is wired to store.
func savedFilterShotTreeOneView(id string, store inputs.SavedFilterStore) *inputs.Tree {
	tt := savedFilterShotTable(id)
	tt.SetSavedFilters(store)
	tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Open"})
	_ = tt.SaveNewFilter("My open bugs", "", false)
	tt.ClearSavedFilter()
	return tt
}

// savedFilterShotTable is the bug list every saved-filter shot sits over.
func savedFilterShotTable(id string) *inputs.Tree {
	tt := inputs.NewTable(id)
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "Title", MinWidth: 220},
		{Title: "Status", Sizing: inputs.ColumnFixed, Width: 120},
		{Title: "Created", Sizing: inputs.ColumnFixed, Width: 130},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowFilter = true
	tt.SetRoot(&inputs.TreeNode{Label: "root", Expanded: true, Children: []*inputs.TreeNode{
		{Label: "Crash on launch", Texts: []string{"", "Open", "2025-11-02"}},
		{Label: "Slow sync", Texts: []string{"", "Blocked", "2025-10-18"}},
		{Label: "Typo in dialog", Texts: []string{"", "Open", "2025-09-30"}},
	}})
	return tt
}

// applySavedShotFilter applies the shot tree's saved filter called name.
func applySavedShotFilter(tt *inputs.Tree, name string) {
	for _, f := range tt.SavedFilters() {
		if f.Name == name {
			_ = tt.ApplySavedFilter(f.ID)
		}
	}
}

func shotSavedIdle() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-idle", W: 660, H: 420,
		Desc:   "Saved-filter picker idle: the 'My open bugs' view is active over a bug list.",
		Expect: "Top band opens with a bookmarked 'My open bugs' button with a dropdown arrow, then the filter icon and a 'Status is Open' chip; only the two Open rows show.",
		Make: func() *inputs.Tree {
			tt := savedFilterShotTree("tree-saved-idle")
			layoutLikeHarness(tt, w, h)
			return tt
		},
	}
}

func shotSavedEdited() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-edited", W: 660, H: 420,
		Desc:   "Saved-filter picker edited: the active view's chip was changed to Blocked.",
		Expect: "Picker button reads 'My open bugs •' with a dot, followed by muted 'Edited' plus Save and Revert buttons; the filter icon comes next and the chip after it reads 'Status is Blocked'; only the Blocked row shows.",
		Make: func() *inputs.Tree {
			tt := savedFilterShotTree("tree-saved-edited")
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Blocked"})
			layoutLikeHarness(tt, w, h)
			return tt
		},
	}
}

func shotSavedMenu() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-menu", W: 660, H: 420,
		Desc:   "Saved-filter picker menu open beneath the picker button, with private and shared filters.",
		Expect: "Menu below the picker: checked 'My open bugs' (second line 'default'), a divider, the Sales section — 'Blocked across team' ('Sales') and 'Stale > 30d' ('Sales · Alex') — a divider, the Support section — 'Triage queue' ('Support · Priya') — a divider, 'All rows (no filter)', a divider, then 'Save as new…', 'Edit…', 'Stop using as my default' and 'Delete \"My open bugs\"' — no Save changes / Revert while unedited.",
		Make: func() *inputs.Tree {
			tt := savedFilterShotTree("tree-saved-menu")
			layoutTopLeft(tt, w, h)
			tt.OpenSavedFilterMenu()
			return tt
		},
	}
}

func shotSavedMenuError() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-menu-error", W: 660, H: 420, Top: true,
		Desc:   "Saved-filter picker menu, with one private filter and none active, open after a failed store write, with the error as a wrapped line beneath the rows.",
		Expect: "All five menu rows without a scrollbar — 'My open bugs', a divider, 'All rows (no filter)', a divider, 'Save as new…' — followed beneath the last row by a red error icon and a wrapped red caption carrying the whole GraphQL error across several lines, with no hover wash and no dimmed row for the error; the paper ends clear of the canvas bottom.",
		Make: func() *inputs.Tree {
			mem := inputs.NewMemorySavedFilterStore()
			store := &errShotStore{
				MemorySavedFilterStore: mem,
				err:                    errors.New(`graphql: mutation saveFilter failed: [{"message":"Variable $input of type SavedFilterInput! was provided invalid value for query.filters.0.value (Expected type String, found null)","extensions":{"code":"BAD_USER_INPUT"}}]`),
			}
			tt := savedFilterShotTreeOneView("tree-saved-menu-error", store)
			store.fail = true
			_ = tt.SaveNewFilter("Doomed", "", false)
			layoutLikeHarness(tt, w, h)
			tt.OpenSavedFilterMenu()
			return tt
		},
	}
}

func shotSavedSave() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-save", W: 660, H: 420,
		Desc:   "Save filter popover open over an edited query with a Created sort.",
		Expect: "Popover under the picker titled 'Save filter': a Name field, a 'Visible to' select reading 'Only me', a 'Make my default' checkbox, a 'Saves: 1 filter, sort Created ↓' line, and Cancel / Save buttons.",
		Make: func() *inputs.Tree {
			tt := savedFilterShotTree("tree-saved-save")
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Blocked"})
			q := tt.Query()
			q.Sort = inputs.QuerySort{Field: "Created", Dir: inputs.SortDesc}
			_ = tt.SetQuery(q)
			layoutTopLeft(tt, w, h)
			tt.OpenSavedFilterSave()
			return tt
		},
	}
}

func shotSavedShared() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-shared", W: 660, H: 420,
		Desc:   "Another author's read-only shared filter is active and edited.",
		Expect: "Picker button reads 'Stale > 30d •' with a dot, followed by muted 'Edited' and a Revert button only — no inline Save, the filter is read-only; the chip reads 'Status is Open' and the two Open rows show.",
		Make: func() *inputs.Tree {
			tt := savedFilterShotTree("tree-saved-shared")
			applySavedShotFilter(tt, "Stale > 30d")
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Open"})
			layoutLikeHarness(tt, w, h)
			return tt
		},
	}
}

func shotSavedSaveShared() Shot {
	const w, h = 620, 360
	return Shot{
		Name: "tree-saved-save-shared", W: 660, H: 420,
		Desc:   "Save filter popover with its Visible to dropdown open inside it.",
		Expect: "Popover under the picker titled 'Save filter': the Name field, then the 'Visible to' select with its dropdown open above the popover listing 'Only me', 'Sales', 'Support' in that order; the checkbox, summary and buttons stay in the popover beneath.",
		Make: func() *inputs.Tree {
			tt := savedFilterShotTree("tree-saved-save-shared")
			tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "Blocked"})
			layoutLikeHarness(tt, w, h)
			tt.OpenSavedFilterSave()
			tt.OpenSavedFilterVisibleTo()
			return tt
		},
	}
}

func shotRowAccess() Shot {
	return Shot{
		Name: "tree-row-access", W: 660, H: 420,
		Desc:   "One editable column, three rows: the same column writable, read-only and hidden by field access.",
		Expect: "First row shows the editable text cell, second row shows the same value as plain text, third row shows only a lock icon in muted colour with no value.",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-access")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Name"},
				{Title: "Owner", Field: "owner", Editor: inputs.CellEditor{Kind: inputs.EditText}},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			rows := []inputs.Row{
				{Key: "a", Label: "Alpha", Texts: []string{"Alpha", "Ada"}, Record: map[string]any{"owner": "Ada"}},
				{Key: "b", Label: "Beta", Texts: []string{"Beta", "Grace"}, Record: map[string]any{"owner": "Grace"},
					FieldAccess: map[string]core.Access{"owner": core.AccessRead}},
				{Key: "c", Label: "Gamma", Texts: []string{"Gamma", "Linus"}, Record: map[string]any{"owner": "Linus"},
					FieldAccess: map[string]core.Access{"owner": core.AccessHidden}},
			}
			tt.SetSource(&inputs.SliceSource[inputs.Row]{Items: rows, Key: func(r inputs.Row) inputs.RowKey { return r.Key }, Row: func(r inputs.Row) inputs.Row { return r }})
			return tt
		},
	}
}

func shotRowIconTone() Shot {
	return Shot{
		Name: "tree-row-icon-tone", W: 660, H: 420,
		Desc:   "List with Order and Status columns; Status has RowIcon: true with paid/pending/overdue ValueIcons (success/warning/error tones). Four rows SO-1042..SO-1045.",
		Expect: "Four rows: each Order cell leads with a toned icon (check_circle success for Paid, schedule warning for Pending, error error for Overdue), and the Status column reads as text ('Paid', 'Pending', 'Overdue').",
		Make: func() *inputs.Tree {
			tt := inputs.NewTree("tree-row-icon-tone")
			tt.SetColumns([]inputs.TreeColumn{
				{Title: "Order"},
				{Title: "Status", Field: "status", RowIcon: true,
					ValueIcons: []inputs.ValueIcon{
						{Value: "Paid", Icon: "check_circle", Tone: inputs.ToneSuccess},
						{Value: "Pending", Icon: "schedule", Tone: inputs.ToneWarning},
						{Value: "Overdue", Icon: "error", Tone: inputs.ToneError},
					}},
			})
			tt.HideRoot = true
			tt.SuppressHierarchy = true
			rows := []inputs.Row{
				{Key: "SO-1042", Label: "SO-1042", Record: map[string]any{"status": "Paid"}},
				{Key: "SO-1043", Label: "SO-1043", Record: map[string]any{"status": "Pending"}},
				{Key: "SO-1044", Label: "SO-1044", Record: map[string]any{"status": "Overdue"}},
				{Key: "SO-1045", Label: "SO-1045", Record: map[string]any{"status": "Paid"}},
			}
			tt.SetSource(&inputs.SliceSource[inputs.Row]{Items: rows, Key: func(r inputs.Row) inputs.RowKey { return r.Key }, Row: func(r inputs.Row) inputs.Row { return r }})
			return tt
		},
	}
}
