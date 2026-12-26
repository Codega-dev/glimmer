package inputs

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"
	"image/color"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// rowColAt resolves a screen point to (rowIdx, colIdx). Returns
// (-1, -1) when the point is in the header / RowOffset strip or outside
// the body.
func (tt *Tree) rowColAt(p render.Point) (int, int) {
	b := tt.coreBounds() // exclude the filter band; a band point isn't a row
	if !b.ContainsPoint(p) {
		return -1, -1
	}
	bodyStart := b.Y + tt.headerH() + tt.RowOffset
	if p.Y < bodyStart {
		return -1, -1
	}
	row := tt.rowAtBodyY(p.Y - tt.bodyTop())
	if row < 0 || row >= len(tt.visible) {
		return -1, -1
	}
	widths := tt.columnWidths()
	for i, w := range widths {
		x := tt.columnLeftW(widths, i)
		if p.X >= x && p.X < x+w {
			return row, i
		}
	}
	return row, -1
}

// cellFor returns the cached cell widget for (node, col). Resolves in
// order: a non-nil entry in node.Cells[col] (pre-populated cell widget),
// then the CellFor callback (lazy construction), then a default text
// cell sourced from node.Label (col 0) / node.Texts[col] (cols > 0). The
// default is editable when Designer.InDesigner is set so hosts get in-place cell editing for free; outside the host it
// renders as a plain label.
// usesNodeCell reports whether (node, col) renders the host-supplied widget in
// node.Cells rather than one the Tree builds. A cellEditable tree declines a
// supplied cell — a source hands over a read-only display Label the Tree can't
// edit, so it builds its own editable one over the row's Texts/Label instead —
// except on the draft row, whose TextInput cells are the point.
//
// It is a named predicate because two callers must agree on it: cellFor, which
// decides what to draw, and rowCellHeights, which decides how tall the row must
// be. When they disagreed, an Editable tree with supplied cells measured a
// compact control that was never drawn and painted a wrapping Label that was
// never measured — the row came out one control tall and clipped the text.
func (tt *Tree) usesNodeCell(node *TreeNode, col int) bool {
	if col < 0 || col >= len(node.Cells) || node.Cells[col] == nil {
		return false
	}
	// A column template is the column's own declaration, so it outranks the
	// source's default text projection in node.Cells (a source fills Cells with
	// read-only Labels it would otherwise leave nil); only CellFor outranks it.
	if tt.templateOwnsCell(node, col) {
		return false
	}
	// A column's text parts are its own declaration too, like a template, so
	// they outrank the source's cell; a value icon does as well.
	if tt.textPartsOwnsCell(node, col) {
		return false
	}
	if tt.valueIconOwnsCell(node, col) {
		return false
	}
	return !(tt.cellEditableFor(node, col) && node != tt.draftNode)
}

func (tt *Tree) cellFor(node *TreeNode, col int) core.Widget {
	if tt.cellFolded(col) {
		return tt.foldedCell(node, col)
	}
	return tt.realCellFor(node, col)
}

// realCellFor is the cell a column builds for itself, cached per (node, col).
// cellFor routes here for every column except a folded action column, whose
// cell is the kebab; rowActions comes back here for the button the kebab's menu
// stands in for.
func (tt *Tree) realCellFor(node *TreeNode, col int) core.Widget {
	key := cellKey{node: node, col: col}
	if w, ok := tt.cells[key]; ok {
		return w
	}
	// A hidden field shows only the lock icon, whatever the cell
	// source would have built.
	if tt.cellHidden(node, col) {
		w := tt.lockCell(node, col)
		w.SetParent(tt)
		tt.cells[key] = w
		tt.staleChildOrder()
		return w
	}
	var w core.Widget
	// An Editable tree builds its own editable cell over the row's Texts/Label
	// instead of using a source-supplied display Cell (a read-only Label the
	// Tree can't edit). The draft row keeps its TextInput cells either way.
	if tt.usesNodeCell(node, col) {
		w = node.Cells[col]
	} else if tt.CellFor != nil && node != tt.draftNode {
		w = tt.CellFor(node, col)
	} else {
		w = tt.defaultCellFor(node, col)
	}
	if w != nil {
		// A field embedded in a cell wears its compact, outline-less chrome: a
		// standalone-form outline around every cell fights the grid's own row
		// lines and wastes vertical space. Any cell widget that has such a
		// variant opts in via TreeCellVariant, so the Tree bares it here rather
		// than each host (the host's property panel, the Data tab, …) remembering to.
		//
		// Bared before it is parented: the variant change repaints, and a
		// repaint from an attached cell bubbles to the window root. Cells are
		// built lazily from Measure while rows page in, so that was a
		// whole-window re-raster per new cell for a cell nobody has drawn yet.
		//
		// Action-column cells are exempt: they are row affordances (the reveal
		// group, the folded kebab), not data cells. The Tree's own trash and
		// kebab mount Small by construction, and a host's action buttons keep
		// the size the host chose.
		if cv, ok := w.(TreeCellVariant); ok && !tt.isActionColumn(col) {
			cv.UseCellVariant()
		}
		w.SetParent(tt)
	}
	tt.cells[key] = w
	tt.staleChildOrder()
	return w
}

// disabledContentColor resolves the Material 3 disabled-content emphasis
// against tok: OnSurface at DisabledContentOpacity (38%), derived through
// the existing helper — no new colour literal, no new constant.
func disabledContentColor(tok theme.Tokens) theme.ColorValue {
	return theme.ColorValueForColor(render.DisabledContent(tok.OnSurface))
}

// dimDisabledLabel gives a Tree-owned label the disabled read. A Label never
// reads IsEnabled, so SetEnabled alone cannot dim one — the dim is an
// explicit text colour, mirroring tintDefaultCell's field+style pairing (the
// explicit style wins over the field at paint time, so both are set).
func dimDisabledLabel(lbl *Label, dim theme.ColorValue) {
	if lbl.TextColor == dim {
		return
	}
	lbl.TextColor = dim
	c := dim.Resolve(theme.Active().Tokens)
	lbl.SetStyle(&render.Style{TextColor: &c})
	lbl.Repaint()
}

// syncDisabledCell dims the cached cell widgets of a Disabled node through
// the disabled-content emphasis, restoring them when the node is enabled
// again. Called every paint beside tintDefaultCell, so a Disabled flip with
// no cache invalidation still reaches the screen on the next frame, and the
// colour re-resolves against the active theme instead of going stale in the
// cache (cached cells are not rebuilt on a theme change).
//
//   - The Tree's own default Labels (and the read-only dropdown Label, which
//     shares their id) take the disabled text colour. Their enabled tone is
//     restored by tintDefaultCell, which runs just before this, so there is
//     nothing to undo here. A value-icon cell keeps its entry's colour
//     contract and is skipped, the same exclusion tintDefaultCell makes.
//   - The Tree's own text-parts cell dims every run and separator, and
//     restores each to its built tone when the row is enabled again (see
//     syncTextPartsDisabled).
//   - The Tree's own detail cell dims its headline and supporting labels and
//     restores each to its built tone when the row is enabled again (the
//     host text tone, else none, for the headline; OnSurfaceVariant for the
//     supporting line). Only the Tree's two suffixed labels are touched, so
//     any other container reusing the cell id keeps its own styling.
//   - The Tree's own bool Checkbox flips Enabled with the row, recomputed
//     from the same editability the build used, so a read-only tree's box
//     stays inert when the row is enabled again.
//   - Any other widget (node.Cells, CellFor, template, dropdown editor) dims
//     itself through SetEnabled(false). Only the disable direction is forced:
//     re-enabling is the host's (a rebuild restores the built state), so a
//     repaint never force-enables a widget the host disabled itself.
func (tt *Tree) syncDisabledCell(cell core.Widget, node *TreeNode, col int, tok theme.Tokens) {
	if cell == nil || node == nil {
		return
	}
	id := tt.cellID(node, col)
	if lbl, ok := cell.(*Label); ok && lbl.ID() == id && !tt.valueIconOwnsCell(node, col) {
		if node.Disabled {
			dimDisabledLabel(lbl, disabledContentColor(tok))
		}
		return
	}
	if cb, ok := cell.(*Checkbox); ok && cb.ID() == id && tt.boolCellOwnsCell(node, col) {
		editable := !tt.accessRead() && (tt.cellEditableFor(node, col) || tt.Designer.InDesigner || tt.GridEdit)
		if want := editable && !node.Disabled; cb.Enabled != want {
			cb.Enabled = want
			cb.RepaintSelf()
		}
		return
	}
	if pc, ok := cell.(*textPartsCellWidget); ok && pc.ID() == id {
		tt.syncTextPartsDisabled(pc, node.Disabled, tok)
		return
	}
	if cell.ID() == id {
		owned := false
		for _, ch := range cell.Children() {
			lbl, ok := ch.(*Label)
			if !ok {
				continue
			}
			switch lbl.ID() {
			case id + "-head":
				owned = true
				if node.Disabled {
					dimDisabledLabel(lbl, disabledContentColor(tok))
				} else if !lbl.TextColor.IsZero() {
					// Leftover dim from when the row was disabled: back to
					// the built tone (the host text tone, else none) — the
					// same assignment detailCell makes at build.
					lbl.TextColor = theme.ColorValue{}
					if st := tt.themedStyle(); st != nil && st.TextColor != nil {
						c := *st.TextColor
						lbl.SetStyle(&render.Style{TextColor: &c})
					} else {
						lbl.SetStyle(nil)
					}
				}
			case id + "-detail":
				owned = true
				if node.Disabled {
					dimDisabledLabel(lbl, disabledContentColor(tok))
				} else if !lbl.TextColor.IsZero() {
					// Leftover dim: back to the built muted supporting tone.
					lbl.TextColor = theme.ColorValue{}
					lbl.SetTextColor(tok.OnSurfaceVariant)
				}
			}
		}
		// The Tree's own detail cell is handled: any other container
		// reusing the cell id falls through to the authored path below.
		if owned {
			return
		}
	}
	if node.Disabled {
		// An authored widget (node.Cells, CellFor, template, dropdown
		// editor) dims itself through SetEnabled — virtual dispatch, so a
		// Button dims and stops clicks through its own override while a
		// Label inherits the base flag it ignores at paint time. Only the
		// disable direction is forced: re-enabling is the host's (a rebuild
		// restores the built state), so a repaint never force-enables a
		// widget the host disabled itself.
		if se, ok := cell.(interface{ SetEnabled(bool) }); ok {
			se.SetEnabled(false)
		} else {
			cell.Base().SetEnabled(false)
		}
	}
}

// boolCellOwnsCell reports whether (node, col) renders the Tree's own derived
// bool Checkbox rather than an authored, templated, or dropdown cell. It
// mirrors defaultCellFor's branch order: the bool derivation is the
// fallback reached only when no earlier hook claimed the cell.
func (tt *Tree) boolCellOwnsCell(node *TreeNode, col int) bool {
	if node == nil || node == tt.draftNode {
		return false
	}
	if tt.usesNodeCell(node, col) || tt.templateOwnsCell(node, col) || tt.textPartsOwnsCell(node, col) || tt.valueIconOwnsCell(node, col) {
		return false
	}
	if col >= 0 && col < len(tt.columns) {
		if typeName := tt.columns[col].CellType; typeName != "" && tt.Designer.CellFromType != nil {
			return false
		}
	}
	// The dropdown owns the cell wherever cellDropdown answers — a declared
	// Choice Editor or the host hook. Resolved per cell (like
	// defaultCellFor), so a hook that answers only some columns leaves the
	// bool derivation for the rest.
	if tt.cellDropdown(node, col) != nil {
		return false
	}
	_, ok := tt.CellRawValue(node, col).(bool)
	return ok && tt.CellFor == nil
}

// TreeCellVariant is implemented by a widget that has a compact, outline-less
// variant suited to sitting inside a tree/table cell (ColorField, TextInput,
// ComboBox — the fields that otherwise draw a standalone-form outline). The Tree
// calls UseCellVariant on every data cell it mounts so embedded fields sit flush
// in the grid by default; a widget without the variant simply doesn't implement
// it. Action-column cells are exempt — they are row affordances, not data cells.
//
// A control in a table cell renders Small unless its author chose Small or
// Large, and sits at least Space(cellBoxGapUnits) from the row dividers.
//
// **invariant:** UseCellVariant is idempotent — the Tree may call it once per
// cell (cells are cached), and calling it again leaves the variant unchanged.
type TreeCellVariant interface {
	UseCellVariant()
}

// subheaderAttr is the resolved text style for header and section-heading text.
// headingLineH measures the header and heading rows from it, so a heading row
// is exactly one line of this face plus RowPadV, whatever the theme sets.
func subheaderAttr() *render.TextAttr {
	return UITextAttr(theme.UITextStyleTitle)
}

// measureSubheaderText is the width of s as the header actually paints it. It
// must resolve through the same attr as the draw: measuring the regular face
// while painting a heavier one under-reports the width, which mis-centres an
// aligned title and leaves the rename caret short of the glyphs.
func measureSubheaderText(s string) int {
	if a := subheaderAttr(); a != nil {
		return render.MeasureRichText(s, render.EnsureAttrDefaults(*a))
	}
	return render.MeasureUITextWidthBold(s)
}

// subheaderBaseline is the baseline that vertically centres header text in box,
// derived from the resolved face's own metrics.
func subheaderBaseline(box render.Rect) int {
	if a := subheaderAttr(); a != nil {
		h, asc := render.RichTextMetrics(render.EnsureAttrDefaults(*a))
		return box.Y + (box.H-h)/2 + asc
	}
	return box.Y + (box.H+render.UITextHeight)/2
}

// subheaderTextBox is the vertical span the header's glyphs occupy inside box —
// what a select-all highlight fills and a rename caret spans. Derived from the
// resolved face so it tracks the token instead of assuming the default line
// height.
func subheaderTextBox(box render.Rect) (top, height int) {
	if a := subheaderAttr(); a != nil {
		h, _ := render.RichTextMetrics(render.EnsureAttrDefaults(*a))
		return box.Y + (box.H-h)/2, h
	}
	return box.Y + (box.H-render.UITextHeight)/2, render.UITextHeight
}

// fitSubheaderText truncates s with an ellipsis to maxW in the header's own face.
func fitSubheaderText(s string, maxW int) string {
	if a := subheaderAttr(); a != nil {
		return render.FitRichTextWithEllipsis(s, maxW, render.EnsureAttrDefaults(*a))
	}
	return render.FitUITextWithEllipsis(s, maxW)
}

// drawSubheaderText paints s left-aligned at x, centred in box.
func drawSubheaderText(dst canvas.Surface, s string, x int, box render.Rect, col color.Color) {
	y := subheaderBaseline(box)
	if a := subheaderAttr(); a != nil {
		render.DrawRichStyledText(dst, s, x, y, col, render.EnsureAttrDefaults(*a))
		return
	}
	render.DrawUITextBold(dst, s, x, y, col)
}

// detailCell is the Material 3 two-line list item: the row's headline over its
// supporting text (TreeNode.Detail), stacked and muted. The supporting line
// WRAPS — the whole point of a detail is that it can be read, and the Tree
// sizes each row from its cells, so a long one grows its own row rather than
// ellipsizing. Composed from Labels so it inherits their typography, theming
// and selection behaviour instead of painting text itself.
func (tt *Tree) detailCell(node *TreeNode, col int, text string) core.Widget {
	tk := theme.Active().Tokens
	cell := core.NewBaseWidget(tt.cellID(node, col))
	vl := layout.NewVerticalLayout(tk.Space(0.5))
	cell.SetLayout(vl)

	head := NewLabel(cell.ID()+"-head", text)
	head.SetSelectable(true)
	if col == 0 && node.Icon != "" {
		head.IconName = node.Icon
		head.IconTint = true
		head.IconSize = tk.Space(theme.IconUnitSm)
	}
	if col == 0 && node.Icon == "" && tt.alignLeadingIcons {
		head.iconSlot = tk.Space(theme.IconUnitSm)
	}
	if st := tt.themedStyle(); st != nil && st.TextColor != nil {
		c := *st.TextColor
		head.SetStyle(&render.Style{TextColor: &c})
	}
	cell.AddChild(head)

	sub := NewLabel(cell.ID()+"-detail", node.Detail)
	sub.Typography = theme.UITextStyleCaption
	// The second line starts under the label text, not under the icon: pad it
	// past the headline's leading width plus its gap. Set before SetTextColor
	// so the colour merge keeps the padding.
	if col == 0 {
		if w, _ := head.resolveLeadingIconSize(); w > 0 {
			sub.SetStyle(&render.Style{Padding: render.Box{Left: w + head.iconGap()}})
		} else if head.iconSlot > 0 {
			sub.SetStyle(&render.Style{Padding: render.Box{Left: head.iconSlot + head.iconGap()}})
		}
	}
	sub.SetTextColor(tk.OnSurfaceVariant)
	sub.Wrap = true
	sub.SetStretch(1, 0)
	cell.AddChild(sub)
	return cell
}

// defaultCellFor builds the fallback editable-Label cell for (node, col)
// when neither node.Cells[col] nor Tree.CellFor supplies one. Col 0
// sources its text from node.Label; cols > 0 source from node.Texts[col]
// (treating missing slots as ""). A Choice Editor builds the in-cell
// dropdown, an EditBool column with a bool value builds the derived
// checkbox, and a Text / Number Editor (or the row label of a column-less
// list with Editable set, or any cell in the host) builds an editable
// label whose commit runs the Editor's Check; anything else renders a
// plain read-only label. On commit the node's underlying string is
// updated and a cell-edited publish fires so the host can
// sync its persistence model.
func (tt *Tree) defaultCellFor(node *TreeNode, col int) core.Widget {
	// A hidden field shows only the lock icon: no value, no editor.
	if tt.cellHidden(node, col) {
		return tt.lockCell(node, col)
	}
	// A column's CellTemplate is its declaration of the cell widget, so it is
	// consulted before the CellType hook; an unresolvable template falls
	// through to the plain text cell below.
	if w := tt.templateCell(node, col); w != nil {
		return w
	}
	// A column's text parts come next: they are its declaration of a one-line
	// multi-run cell, ranked under a template and over value icons (a column
	// with parts never consults its ValueIcons).
	if w := tt.textPartsCell(node, col); w != nil {
		return w
	}
	// A matching value icon is the column's declaration too, like a template:
	// it outranks the CellFromType hook, the dropdown hook, the bool
	// derivation and the plain text cell below.
	// However, when the column has RowIcon, cells draw as plain text.
	if !(col >= 0 && col < len(tt.columns) && tt.columns[col].RowIcon) {
		if w := tt.valueCell(node, col); w != nil {
			return w
		}
	}
	// Designer.CellFromType hook is consulted first when the column has
	// a non-empty CellType — this is the path the Data tab uses to
	// render a Tree's cells through the catalog's widget factories
	// (e.g. CellType="Button" → NewButton). Returning nil from
	// the hook falls through to the editable-Label default, so a host
	// that doesn't know about a custom type stays on a safe
	if col >= 0 && col < len(tt.columns) {
		if typeName := tt.columns[col].CellType; typeName != "" && tt.Designer.CellFromType != nil {
			if w := tt.Designer.CellFromType(node, col, typeName); w != nil {
				return w
			}
		}
	}

	// A declared Choice Editor outranks the host hook the way templates and
	// value icons already do — cellDropdown resolves the Editor first, then
	// the hook — and an EditBool column with a bool value renders the
	// derived checkbox. Both sit after CellFromType (an explicit CellType
	// still wins) and before the bool derivation, so a marked column reads
	// as its declaration rather than a checkbox.
	if col >= 0 && col < len(tt.columns) {
		if dd := tt.cellDropdown(node, col); dd != nil {
			return tt.dropdownCell(node, col, dd)
		}
		if tt.columns[col].Editor.Kind == EditBool {
			if b, ok := tt.CellRawValue(node, col).(bool); ok {
				return tt.boolCell(node, col, b)
			}
		}
	}

	// Derive a boolean cell as a Checkbox — the canonical bool renderer.
	// Field-keyed rows carry the value's real Go type in Record, so this fires
	// per row: a mixed-type "value" column shows a checkbox on exactly the rows
	// whose value is a bool and a label elsewhere. Only reached when no explicit
	// CellType routed the cell through the factory above, so an authored type
	// still wins; the empty-CellType default (every column the binding wizard
	// authors now) lands here.
	if b, ok := tt.CellRawValue(node, col).(bool); ok {
		return tt.boolCell(node, col, b)
	}

	raw := tt.cellDisplayText(node, col)
	text := raw
	if col < len(tt.columns) && !tt.Designer.InDesigner {
		text = tt.formatCellDisplay(node, col, text)
	}
	// An editable cell shows the formatted display but edits the raw
	// value: the label's edit value carries the raw text, so BeginEdit
	// seeds from it and an unchanged commit writes it back instead of
	// the display form. Designer cells stay raw throughout — authors
	// there edit the real text — and a value formatting leaves alone
	// keeps the seam unset. Compared before the glyph prefix below,
	// which is chrome rather than a value format.
	formatted := text != raw
	// A per-cell leading glyph (the CellGlyphFor hook) prefixes the default
	// cell's text — see cellGlyph. Authored cells keep their own content.
	text = tt.cellGlyph(text, node, col)
	// A row carrying supporting text renders as an Material 3 two-line list item.
	// Built before the plain-Label path because the detail line is not an
	// editing target — the headline stays the editable value.
	// However, when a RowIcon column is active, the RowIcon logic takes
	// precedence so the leading icon and its tone are applied to detail rows too.
	if col == 0 && node.Detail != "" && tt.rowIconColumn() < 0 {
		return tt.detailCell(node, col, text)
	}
	lbl := NewLabel(tt.cellID(node, col), text)
	if formatted {
		lbl.SetEditValue(raw)
	}
	if tt.CellTruncate == TruncateWrap {
		lbl.Wrap = true
	} else {
		lbl.Truncate = tt.CellTruncate
	}
	// A node's leading icon (Material 3 list-item leading glyph) renders in column 0
	// only — the label column. Label already lays an IconName before
	// the text and reserves the slot, so menus / file rows / icon-prefixed
	// list items get a leading icon without a bespoke cell.
	// However, when a column has RowIcon, the first such column's ValueIcons
	// supply the leading icon for column-0.
	if col == 0 {
		rowIconCol := tt.rowIconColumn()
		if rowIconCol >= 0 {
			displayText := tt.cellDisplayText(node, rowIconCol)
			matchFound := false
			for _, e := range tt.columns[rowIconCol].ValueIcons {
				f := ColumnFilter{Op: FilterEquals, Value: e.Value}
				if !f.matches(strings.TrimSpace(displayText)) {
					continue
				}
				// First matching entry: use its Icon if non-empty,
				// otherwise keep node.Icon via the fall-back below.
				if e.Icon != "" {
					lbl.IconName = e.Icon
					// The entry's Color is ignored here: tones only.
					// Use the shared toneColors helper so timeline and tree rules
					// cannot drift.
					if e.Tone != ToneNeutral {
						_, _, onSoft := toneColors(theme.Active().Tokens, e.Tone)
						lbl.TextColor = theme.LiteralColor(onSoft)
					}
					// ToneNeutral: leave TextColor zero (today's tint)
					lbl.IconTint = true
					lbl.IconSize = theme.Active().Tokens.Space(theme.IconUnitSm)
				}
				if e.Icon != "" {
					matchFound = true
					break
				}
			}
			if !matchFound {
				// Fall back to node.Icon if no matching ValueIcons entry
				// or if the matching entry has an empty Icon.
				if node.Icon != "" {
					lbl.IconName = node.Icon
					lbl.IconTint = true
					lbl.IconSize = theme.Active().Tokens.Space(theme.IconUnitSm)
				}
			}
		} else if node.Icon != "" {
			lbl.IconName = node.Icon
			// The rasterised glyph is a white alpha mask; without IconTint it paints
			// white regardless of the row's text colour. Tint it so a node icon (menu
			// leading glyph, icon-prefixed list item) follows the text.
			lbl.IconTint = true
			// A leading node icon reads as a caption glyph, not a standalone
			// affordance — size it to the row's text scale (matching the tree's own
			// chevron / delete glyphs) rather than the Label's 24dp list-item default.
			lbl.IconSize = theme.Active().Tokens.Space(theme.IconUnitSm)
		}
	}
	// A node with no icon in a list whose siblings carry one reserves the
	// leading width, so every row's label starts at the same left edge.
	if col == 0 && node.Icon == "" && tt.alignLeadingIcons {
		lbl.iconSlot = theme.Active().Tokens.Space(theme.IconUnitSm)
	}
	// Propagate the Tree's resolved Style.TextColor down to the default
	// cell so a host-set text color is visible on row content too —
	// not just on the chrome Tree paints itself. Cells with a user-set
	// CellFor (or pre-populated node.Cells[col]) keep their own styling.
	if st := tt.themedStyle(); st != nil && st.TextColor != nil {
		c := *st.TextColor
		lbl.SetStyle(&render.Style{TextColor: &c})
	}
	switch {
	case tt.Designer.InDesigner && !tt.accessRead(), tt.cellEditableFor(node, col):
		// Double-click a cell to edit it in place; on commit SubscribeEdited
		// routes through the shared commitCell gate (Editor check, then the
		// active mutator: static write-back, or a source UpdateCell to the
		// backend). Editable here means the column's own declaration on a
		// table (any Editor Kind), the row label on a column-less list with
		// Editable set, and every cell in the host. InDesigner cells edit
		// the raw text with no check; a declared Editor installs its Check,
		// staying open on a refusal.
		lbl.SetEditable(true)
		if !tt.Designer.InDesigner && col >= 0 && col < len(tt.columns) {
			if ed := tt.columns[col].Editor; ed.Kind != EditNone {
				ed := ed
				lbl.SetEditCheck(func(text string) (string, bool) { return ed.Check(text) })
				setEditMessageCallback(lbl, tt.noteCellMessage)
			}
		}
	case tt.GridEdit && !tt.accessRead():
		// Grid-edit drives BeginEdit/CommitEdit by forwarding keys; the cell
		// Label stays non-focusable so it never steals focus from the Tree.
		lbl.Editable = true
	default:
		lbl.SetSelectable(true)
		return lbl
	}
	lbl.SubscribeEdited(func(newText string) {
		// One commit gate: the Editor's Check runs again in commitCell, so
		// every cell path (label, checkbox, dropdown, bulk, draft) refuses
		// the same values the same way. The label's own check already
		// passed, so this re-check only guards programmatic commits.
		commit := tt.commitCell
		if tt.Designer.InDesigner {
			commit = tt.writeCell // the label installed no check; edit the raw text
		}
		if !commit(node, col, newText) {
			return
		}
		tt.staleTotals() // the committed value may be counted by the totals row
		// The cell shows the formatted form of the committed value: refresh
		// the display in place (rather than waiting for the next rebuild)
		// and carry the raw commit as the next edit's value. Designer
		// cells stay raw — the commit already left Text as the raw string.
		if tt.Designer.InDesigner || col >= len(tt.columns) {
			return
		}
		if formatted := tt.formatCellDisplay(node, col, newText); formatted != newText {
			lbl.SetEditValue(newText)
			lbl.SetText(formatted)
		} else {
			lbl.ClearEditValue()
			lbl.SetText(newText)
		}
	})
	return lbl
}

// boolCell builds the derived cell for a boolean value: a single-box Checkbox
// showing checked. A column with no Editor renders it disabled — the honest
// read-only affordance, state visible but inert. A declared Editor (any
// Kind) enables it; a toggle then commits "true"/"false" through the shared
// writeCell path (a bool commit is never a text Check), mirroring the Label
// edit path so both cell kinds persist
// the same way.
func (tt *Tree) boolCell(node *TreeNode, col int, checked bool) core.Widget {
	cb := NewCheckbox(tt.cellID(node, col), []string{""})
	cb.SetChecked(checked)
	editable := !tt.accessRead() && (tt.cellEditableFor(node, col) || tt.Designer.InDesigner || tt.GridEdit)
	cb.Enabled = editable
	if editable {
		cb.SubscribeChanged(func(sel []int) {
			on := false
			for _, i := range sel {
				if i == 0 {
					on = true
				}
			}
			if tt.writeCell(node, col, cellValueString(on)) {
				tt.staleTotals() // the committed value may be counted by the totals row
			}
		})
	}
	return cb
}

// CellRawValue returns the raw value backing cell (node, col). When the column
// binds a Field and the node carries a Record, it is the field-keyed value
// node.Record[Field] (any type — a bool, a number, a string, nil for a missing
// key); otherwise it is the positional fallback text (node.Label for col 0,
// node.Texts[col] otherwise). The default cell path calls this to derive a
// typed cell (a bool value renders as a Checkbox); a CellFromType factory calls
// it too, without caring whether the row is field-keyed or positional.
func (tt *Tree) CellRawValue(node *TreeNode, col int) any {
	if node == nil {
		return nil
	}
	if col >= 0 && col < len(tt.columns) && tt.columns[col].Field != "" && node.Record != nil {
		return node.Record[tt.columns[col].Field]
	}
	return cellTextFor(node, col)
}

// cellDisplayText renders CellRawValue to a string for the default label cell:
// positional values are already strings; a field-keyed value stringifies
// through cellValueString (numeric / date prettifying still happens downstream
// in formatCellText, keyed by the column's CellType).
func (tt *Tree) cellDisplayText(node *TreeNode, col int) string {
	if s, ok := tt.CellRawValue(node, col).(string); ok {
		return s
	}
	return cellValueString(tt.CellRawValue(node, col))
}

// cellValueString renders a field-keyed raw value as display text: nil → "",
// bool → "true"/"false", a []string or []any list → its elements (each
// through cellValueString) joined with ", ", everything else via fmt. The list
// join is what lets a row field holding several values — the people on an
// issue — feed a string prop through a CellTemplate (AvatarGroup.Names).
func cellValueString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case []string:
		return strings.Join(t, ", ")
	case []any:
		parts := make([]string, len(t))
		for i, e := range t {
			parts[i] = cellValueString(e)
		}
		return strings.Join(parts, ", ")
	default:
		return fmt.Sprintf("%v", t)
	}
}

// cellTextFor reads the default cell text for (node, col): node.Label
// for col 0, node.Texts[col] for cols > 0 (treating missing slots as "").
func cellTextFor(node *TreeNode, col int) string {
	if col == 0 {
		return node.Label
	}
	if col < len(node.Texts) {
		return node.Texts[col]
	}
	return ""
}

// formatCellDisplay renders a default cell's display text. Editable and
// GridEdit cells format exactly like read-only ones; the raw text rides
// along as the label's edit value (see defaultCellFor), so commits still
// write the raw value back and filtering, sorting and
// distinctColumnValues keep comparing the raw value. Only Designer
// cells skip formatting — authors there edit the real text.
//
//   - No CellType: when the cell's raw value detects as a time, show
//     the Auto form — a garnish table binding `{Field: "createdAt"}`
//     with no CellType reads "Nov 12, 3:04 PM" instead of raw ISO.
//   - CellType "date" shows "Jan 2, 2006" (date only) and "datetime"
//     shows "Jan 2, 2006 3:04 PM", both in local time through the
//     active locale (honouring Clock24); an undetectable value falls
//     back to the raw text.
//   - number / boolean keep the legacy text formatting below.
func (tt *Tree) formatCellDisplay(node *TreeNode, col int, text string) string {
	return tt.formatColumnText(col, tt.CellRawValue(node, col), text)
}

// formatColumnText is formatCellDisplay without the row: column col's
// formatter applied to text, with raw the value behind it (nil when there is
// none, as for a totals-row value). The totals row formats its values here,
// so a total reads exactly like the column's body cells.
func (tt *Tree) formatColumnText(col int, raw any, text string) string {
	cellType := ""
	if col >= 0 && col < len(tt.columns) {
		cellType = tt.columns[col].CellType
	}
	switch cellType {
	case "number", "boolean":
		return formatCellText(text, cellType)
	case "date", "datetime":
		v, ok := detectCellTime(raw, text)
		if !ok {
			return text
		}
		if cellType == "date" {
			return timefmt.FormatDate(v, clock.Now())
		}
		return timefmt.FormatDateTime(v, clock.Now())
	default:
		if v, ok := detectCellTime(raw, text); ok {
			return timefmt.Auto(v, clock.Now())
		}
		return text
	}
}

// detectCellTime recognises a timestamp in a cell's raw value
// (CellRawValue — a time.Time in a field-keyed Record, the RFC 3339 /
// Postgres text a server emits, a date-only string), falling back to
// the already-stringified display text.
func detectCellTime(raw any, text string) (timefmt.Value, bool) {
	if v, ok := timefmt.Detect(raw); ok {
		return v, true
	}
	return timefmt.Detect(text)
}

// formatCellText returns a display-friendly string for a cell's raw
// text based on the column's CellType. Editable cells show this form
// but edit (and commit) the raw text via the label's edit value, so
// formatting never corrupts data. Unknown or empty types pass through
// unchanged.
func formatCellText(text, cellType string) string {
	switch cellType {
	case "number":
		if text == "" {
			return text
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil {
			return text
		}
		if float64(int64(f)) == f && f >= -1e15 && f <= 1e15 {
			return strconv.FormatInt(int64(f), 10)
		}
		return strconv.FormatFloat(f, 'f', 2, 64)
	case "boolean":
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "true", "1", "yes":
			return "Yes"
		case "false", "0", "no", "":
			return "No"
		}
		return text
	case "date":
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return text
		}
		if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
			return t.Format("Jan 2, 2006")
		}
		if t, err := time.Parse("2006-01-02", trimmed); err == nil {
			return t.Format("Jan 2, 2006")
		}
		return text
	case "datetime":
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return text
		}
		if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
			return t.Format("Jan 2, 2006 3:04 PM")
		}
		if t, err := time.Parse("2006-01-02T15:04:05", trimmed); err == nil {
			return t.Format("Jan 2, 2006 3:04 PM")
		}
		return text
	}
	return text
}

// writeCellText writes the commit value back into node.Label (col 0) or
// node.Texts[col] (cols > 0), growing the Texts slice as needed.
func writeCellText(node *TreeNode, col int, text string) {
	if col == 0 {
		node.Label = text
		if len(node.Texts) > 0 {
			node.Texts[0] = text
		}
		return
	}
	for len(node.Texts) <= col {
		node.Texts = append(node.Texts, "")
	}
	node.Texts[col] = text
}

// cellID returns a unique widget ID for the default cell at (node, col).
// Uses the node pointer in the stem so two rows with the same Label (the
// host just dropped "Row 1" / "Row 1" before the user renamed them)
// still produce distinct cell IDs and the dispatcher keeps focus state
// keyed per cell.
func (tt *Tree) cellID(node *TreeNode, col int) string {
	return fmt.Sprintf("%s-cell-%p-%d", tt.ID(), node, col)
}

// Children exposes every cached cell so the dispatcher's hit-tests reach
// interactive cells (e.g. a Button cell), plus each per-row leading
// selection checkbox that is shown (rowSelectBoxShown: every row under
// SelectionCheckbox, the revealed rows under SelectionCheckboxOnHover; a
// hidden box is laid out but neither drawn nor hit-tested), plus the
// hovered row's trash-icon delete button when Deletable. Header is
// non-interactive and not included.
// rowWidgetReachable reports whether a per-row widget (a cell, a selection
// checkbox, the hover delete button) may be handed to the dispatcher.
//
// Layout positions a widget for EVERY visible row, including rows scrolled up
// behind the header, and Draw then clips them to the body. dispatch.HitTest has
// no such clip — it walks Children by bounds — so without this filter a row
// scrolled under a StickyHeader sits on top of the header strip and takes its
// clicks: double-clicking a header to sort instead opened an inline editor on an
// invisible row. Aligning the dispatcher's view with the painter's is the fix,
// and it is the same rule layout.AssertBoundsContainment states for ordinary
// containers.
//
// The test is "entirely at or below the viewport top" rather than "intersects
// the viewport": HitTest matches against a widget's whole rect, so a row
// straddling the chrome boundary would still claim points inside the header.
// That costs the top partially-scrolled row its interactivity — it is half
// hidden under the header anyway — and never lets the body reach past its clip.
func (tt *Tree) rowWidgetReachable(w core.Widget) bool {
	return rowWidgetReachableFrom(w, tt.bodyViewport().Y)
}

// rowWidgetReachableFrom is rowWidgetReachable against a body-viewport top
// the caller already resolved, so Children computes the viewport once per
// call instead of once per widget.
func rowWidgetReachableFrom(w core.Widget, bodyTop int) bool {
	if w == nil {
		return false
	}
	b := w.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return true // unlaid-out widget: nothing to steal with, keep prior behaviour
	}
	return b.Y >= bodyTop
}

// cellRows is the order the cell cache is walked in: the visible rows top to
// bottom, then the draft row when it is not one of them. It mirrors what
// pruneCells keeps, so walking it reaches every cached cell.
func (tt *Tree) cellRows() []*TreeNode {
	rows := tt.visible
	if tt.draftNode == nil {
		return rows
	}
	for _, n := range rows {
		if n == tt.draftNode {
			return rows
		}
	}
	return append(append(make([]*TreeNode, 0, len(rows)+1), rows...), tt.draftNode)
}

// cellOrderKey is what the cached cell order was built against: the
// staleness generation plus the action-fold and reveal state childCell reads.
type cellOrderKey struct {
	gen      uint64
	overflow ActionsOverflowMode
	folded   bool
	reveal   ActionsRevealMode
	valid    bool
}

// staleChildOrder marks the cached cell order stale. Called on every write
// to the cell cache, on every reflatten and on every draft row change.
func (tt *Tree) staleChildOrder() { tt.cellOrderGen++ }

// orderedCells returns the cell cache in Children order, rebuilding it only
// when the cache, the visible rows or the fold state changed since the last
// build.
//
// Cells are emitted row by row, column by column, rather than by ranging
// the cache. Go randomises map iteration, and this list IS the paint order,
// the hit-test order and the focus order — ranging tt.cells handed back a
// different order on every call, so two overlapping cells swapped z-order
// between frames and a click where they overlapped landed on whichever one
// the map happened to yield first. The set is unchanged: pruneCells keeps
// the cache to exactly the visible rows plus the draft row.
// The column bound comes from the cache rather than len(tt.columns): a tree
// with no configured columns still caches a cell per row, and bounding the
// walk by the column list would drop every one of them. Taking a maximum
// over a map is order-independent, so this stays deterministic.
func (tt *Tree) orderedCells() []core.Widget {
	key := cellOrderKey{gen: tt.cellOrderGen, overflow: tt.ActionsOverflow, folded: tt.foldActive(), reveal: tt.ActionsReveal, valid: true}
	if key == tt.cellOrderKey {
		return tt.cellOrder
	}
	maxCol := 0
	for k := range tt.cells {
		if k.col > maxCol {
			maxCol = k.col
		}
	}
	order := tt.cellOrder[:0]
	for _, n := range tt.cellRows() {
		for col := 0; col <= maxCol; col++ {
			if w, ok := tt.childCell(n, col); ok {
				order = append(order, w)
			}
		}
	}
	tt.cellOrder, tt.cellOrderKey = order, key
	return order
}

// dispatchCellWrite hands one accepted cell value to m: by the column's Field
// when it has one and m implements FieldUpdater, else by column index.
func (tt *Tree) dispatchCellWrite(m RowMutator, node *TreeNode, col int, text string) {
	if col >= 0 && col < len(tt.columns) {
		if f := tt.columns[col].Field; f != "" {
			if fu, ok := m.(FieldUpdater); ok {
				fu.UpdateField(node, f, text)
				return
			}
		}
	}
	m.UpdateCell(node, col, text)
}

// rowIconColumn returns the index of the first column with RowIcon set,
// or -1 when none of the columns have it.
func (tt *Tree) rowIconColumn() int {
	for i, col := range tt.columns {
		if col.RowIcon {
			return i
		}
	}
	return -1
}
