// configtable-mock renders a single static PNG mockup of a "Configure table"
// tool built out of real glimmer widgets. It is a throwaway design scaffold:
// one CPU surface, one root widget, one PNG (cgo-free). The one deliberately-fake piece
// is the magenta vertical "STEPPER" placeholder — glimmer has no Stepper
// widget, so the magenta block flags the gap.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const (
	canvasW = 1360
	canvasH = 1180
	outPath = `C:\Users\ricoc\AppData\Local\Temp\claude\c--Users-ricoc-Documents-src-glimmer\b5d7e3c8-5363-4171-8812-579a61badc19\scratchpad\glimmer-mock.png`
)

// tok is a convenience accessor for the active theme tokens.
func tok() theme.Tokens { return theme.Active().Tokens }

// panelStyle returns a Style for a rounded surface panel at the given token
// background, with padding and an optional outline.
func panelStyle(bg color.RGBA, pad int, border bool) *render.Style {
	b := bg
	s := &render.Style{
		BackgroundColor: &b,
		Padding:         render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad},
	}
	if border {
		oc := tok().OutlineVariant
		s.BorderWidth = 1
		s.BorderColor = &oc
	}
	return s
}

func label(id, text string) *inputs.Label { return inputs.NewLabel(id, text) }

// mutedLabel is a Label tinted OnSurfaceVariant for secondary text.
func mutedLabel(id, text string) *inputs.Label {
	l := inputs.NewLabel(id, text)
	c := tok().OnSurfaceVariant
	l.SetStyle(&render.Style{TextColor: &c})
	return l
}

// iconBtn builds an M3 standard icon button (transparent circular ButtonIcon
// variant) carrying the named Material icon.
func iconBtn(id, icon string) *inputs.Button {
	b := inputs.NewButton(id, "")
	b.SetVariant(theme.ButtonIcon)
	b.SetStartIcon(icon)
	return b
}

// hbox / vbox build horizontally / vertically laid-out inputs.
func hbox(id string, spacing int) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetLayout(layout.NewHorizontalLayout(spacing))
	return c
}

func vbox(id string, spacing int) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetLayout(layout.NewVerticalLayout(spacing))
	return c
}

// spacer is a zero-content container that stretches horizontally to push its
// siblings apart (used to right-align trailing controls in a row).
func spacer(id string) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetStretch(1, 0)
	return c
}

func make() core.Widget {
	t := tok()

	root := vbox("root", 28)

	// 1. Title.
	title := label("title", "Configure table — glimmer widget study")
	root.AddChild(title)

	// 2. Two-column body: LEFT dialog (Board A), RIGHT boards B & C.
	cols := hbox("cols", 28)

	cols.AddChild(buildBoardA())

	right := vbox("right", 28)
	right.SetStretch(2, 1)
	right.AddChild(buildBoardB())
	right.AddChild(buildBoardC())
	cols.AddChild(right)

	root.AddChild(cols)

	_ = t
	return root
}

// buildBoardA is the "Configure table" dialog: title row, body (magenta
// stepper + columns stage), footer.
func buildBoardA() core.Widget {
	t := tok()

	dialog := vbox("boardA", 20)
	dialog.SetStyle(panelStyle(t.SurfaceHigh, 20, false))
	dialog.SetStretch(3, 1)

	// Title row.
	titleRow := hbox("a-title", 12)
	titleRow.AddChild(label("a-title-lbl", "Configure table"))
	chip := inputs.NewChip("a-chip", "tickets · 3 columns · Grid")
	chip.ChipVariant = inputs.ChipOutlined
	chip.ChipSize = inputs.ChipSizeSmall
	titleRow.AddChild(chip)
	titleRow.AddChild(spacer("a-title-sp"))
	titleRow.AddChild(iconBtn("a-close", theme.IconClose))
	dialog.AddChild(titleRow)

	// Body row: magenta stepper | columns stage.
	body := hbox("a-body", 0)

	body.AddChild(buildStepper())

	stage := hbox("a-stage", 12)
	stage.AddChild(buildAvailablePane())
	stage.AddChild(buildShownPane())
	stage.SetStretch(1, 1)
	body.AddChild(stage)
	body.SetStretch(1, 1)

	dialog.AddChild(body)

	// Footer.
	footer := hbox("a-footer", 12)
	footer.AddChild(mutedLabel("a-footer-lbl", "Source: Server table · tickets · inline edit on"))
	footer.AddChild(spacer("a-footer-sp"))
	cancel := inputs.NewButton("a-cancel", "Cancel")
	cancel.SetVariant(theme.ButtonText)
	footer.AddChild(cancel)
	done := inputs.NewButton("a-done", "Done")
	done.SetVariant(theme.ButtonFilled)
	footer.AddChild(done)
	dialog.AddChild(footer)

	return dialog
}

// buildStepper is the MAGENTA GAP: glimmer has no vertical Stepper widget, so
// this magenta placeholder stands in for the pipeline rail and flags the gap.
func buildStepper() core.Widget {
	rail := vbox("stepper", 8)
	magenta := color.RGBA{R: 0xE0, G: 0x00, B: 0xE0, A: 0xff}
	rail.SetStyle(&render.Style{
		BackgroundColor: &magenta,
		Padding:         render.Box{Left: 14, Top: 14, Right: 14, Bottom: 14},
	})
	rail.SetFixedSize(190, 0)

	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	whiteLabel := func(id, s string) *inputs.Label {
		l := inputs.NewLabel(id, s)
		w := white
		l.SetStyle(&render.Style{TextColor: &w})
		return l
	}
	rail.AddChild(whiteLabel("st-hdr", "STEPPER (missing)"))
	rail.AddChild(whiteLabel("st-1", "① Source ✓"))
	rail.AddChild(whiteLabel("st-2", "② Columns"))
	rail.AddChild(whiteLabel("st-3", "③ Filter"))
	rail.AddChild(whiteLabel("st-4", "④ Sort"))
	rail.AddChild(whiteLabel("st-5", "⑤ View"))
	return rail
}

// availableRow is one field row in the AVAILABLE pane: a checkbox + a label.
func availableRow(id, field string, checked bool, indent bool) core.Widget {
	row := hbox(id, 8)
	if indent {
		pad := inputs.NewContainer(id + "-indent")
		pad.SetFixedSize(24, 0)
		row.AddChild(pad)
	}
	cb := inputs.NewCheckbox(id+"-cb", []string{""})
	if checked {
		cb.Selected[0] = true
	}
	row.AddChild(cb)
	row.AddChild(label(id+"-lbl", field))
	return row
}

// buildAvailablePane lists the source table's fields with checkboxes; FK child
// rows are indented.
func buildAvailablePane() core.Widget {
	t := tok()
	pane := vbox("avail", 6)
	pane.SetStyle(panelStyle(t.SurfaceLow, 12, true))
	pane.SetStretch(1, 1)

	pane.AddChild(mutedLabel("avail-hdr", "AVAILABLE · tickets"))
	pane.AddChild(availableRow("av-id", "id", false, false))
	pane.AddChild(availableRow("av-title", "title ✓", true, false))
	pane.AddChild(availableRow("av-state", "state ✓", true, false))
	pane.AddChild(availableRow("av-template", "template ▸ FK", false, false))
	pane.AddChild(availableRow("av-owner", "ownerId ▸ FK", false, false))
	pane.AddChild(availableRow("av-owner-name", "→ name → Owner ✓", true, true))
	pane.AddChild(availableRow("av-created", "createdAt", false, false))
	return pane
}

// shownRow is a reorderable "shown column" row: drag handle + name + field +
// edit/delete icon buttons.
func shownRow(id, colName, field string) core.Widget {
	row := hbox(id, 8)
	row.AddChild(inputs.NewDragHandle(id+"-drag", 0, 28))
	row.AddChild(label(id+"-name", colName))
	row.AddChild(mutedLabel(id+"-field", field))
	row.AddChild(spacer(id + "-sp"))
	row.AddChild(iconBtn(id+"-edit", theme.IconEdit))
	row.AddChild(iconBtn(id+"-del", theme.IconDelete))
	return row
}

// buildShownPane lists the shown columns (reorderable) plus the detail card
// for the selected column.
func buildShownPane() core.Widget {
	t := tok()
	pane := vbox("shown", 8)
	pane.SetStyle(panelStyle(t.SurfaceLow, 12, true))
	pane.SetStretch(1, 1)

	pane.AddChild(mutedLabel("shown-hdr", "SHOWN · drag to reorder"))
	pane.AddChild(shownRow("sh-title", "Title", "title"))
	pane.AddChild(shownRow("sh-state", "State", "state"))
	pane.AddChild(shownRow("sh-owner", "Owner", "ownerId→name"))

	// Detail card for the STATE column.
	card := vbox("detail", 10)
	card.SetStyle(panelStyle(t.Surface, 12, false))

	card.AddChild(mutedLabel("detail-hdr", "STATE COLUMN"))

	header := inputs.NewTextInput("detail-header")
	header.SetLabel("Header")
	header.SetText("State")
	card.AddChild(header)

	width := inputs.NewComboBox("detail-width", []string{"Auto", "Fixed"})
	width.SetLabel("Width")
	width.SetSelected(0, true)
	card.AddChild(width)

	cell := inputs.NewComboBox("detail-cell", []string{"Status chip", "Text"})
	cell.SetLabel("Cell")
	cell.SetSelected(0, true)
	card.AddChild(cell)

	editRow := hbox("detail-editable", 8)
	editRow.AddChild(label("detail-editable-lbl", "Editable"))
	editRow.AddChild(spacer("detail-editable-sp"))
	sw := inputs.NewSwitchGroup("detail-switch", "Off", "On")
	sw.SetSwitchOn(true)
	editRow.AddChild(sw)
	card.AddChild(editRow)

	pane.AddChild(card)
	return pane
}

// buildBoardB is the standalone manual-entry table board: a toolbar, a flat
// Tree acting as a spreadsheet grid, an add-row affordance, and a note.
func buildBoardB() core.Widget {
	t := tok()
	board := vbox("boardB", 12)
	board.SetStyle(panelStyle(t.Surface, 16, false))

	// Toolbar.
	toolbar := hbox("b-toolbar", 4)
	toolbar.AddChild(iconBtn("b-bold", theme.IconFormatBold))
	toolbar.AddChild(iconBtn("b-italic", theme.IconFormatItalic))
	highlighted := label("b-table", "▤")
	hc := t.Primary
	highlighted.SetStyle(&render.Style{TextColor: &hc})
	toolbar.AddChild(highlighted)
	toolbar.AddChild(iconBtn("b-list", theme.IconFormatListBulleted))
	toolbar.AddChild(spacer("b-toolbar-sp"))
	board.AddChild(toolbar)

	board.AddChild(mutedLabel("b-hint", "Table ▾ inserts, cursor ready"))

	// Flat manual-entry table via Tree.
	tree := inputs.NewTree("b-tree")
	tree.SuppressHierarchy = true
	tree.FlatHeader = true
	tree.SetColumns([]inputs.TreeColumn{
		{Title: "Column 1", Resizable: true},
		{Title: "Column 2", Resizable: true},
		{Title: "Column 3", Resizable: true},
	})
	tree.SetSource(&inputs.SliceSource[inputs.Row]{Items: []inputs.Row{
		{Key: "r0", Texts: []string{"", "", ""}},
		{Key: "r1", Texts: []string{"", "", ""}},
	}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}})
	tree.Refresh()
	tree.SetMinSize(0, 120)
	board.AddChild(tree)

	board.AddChild(mutedLabel("b-add", "＋ Add row"))
	board.AddChild(mutedLabel("b-note",
		"Standalone — rows live in the doc until you bind a source."))
	return board
}

// buildBoardC is the data-source picker board: a radio-card source selector, an
// active-source picker, and an inline-edit toggle.
func buildBoardC() core.Widget {
	t := tok()
	board := vbox("boardC", 12)
	board.SetStyle(panelStyle(t.Surface, 16, false))

	board.AddChild(mutedLabel("c-hdr", "DATA SOURCE"))

	radio := inputs.NewRadioButton("c-radio",
		[]string{"Server table", "Named query", "Standalone"})
	radio.SetVariant(inputs.RadioCard)
	radio.Descriptions = []string{
		"Live rows from an omni table",
		"Rows from a saved GraphQL query",
		"Rows authored inline in the doc",
	}
	radio.Selected = map[int]bool{0: true}
	radio.SelectedIndex = 0
	board.AddChild(radio)

	src := inputs.NewComboBox("c-src", []string{"tickets", "users", "workflowStates"})
	src.SetLabel("Table")
	src.SetSelected(0, true)
	board.AddChild(src)

	inline := inputs.NewCheckbox("c-inline", []string{"Allow inline add / edit / delete"})
	inline.Selected[0] = true
	board.AddChild(inline)

	return board
}

func renderMock(root core.Widget) {
	surf := canvas.NewCPUSurface(canvasW, canvasH)
	surf.FillRect(image.Rect(0, 0, canvasW, canvasH), theme.Active().Tokens.SurfaceDim)

	root.Measure(render.Constraints{MaxW: canvasW - 16, MaxH: canvasH - 16})
	root.Layout(render.Rect{X: 8, Y: 8, W: canvasW - 16, H: canvasH - 16})
	root.Draw(surf)
	if ov, ok := root.(overlay.Overlay); ok {
		ov.DrawOverlay(surf)
	}

	f, err := os.Create(outPath)
	if err != nil {
		log.Fatalf("create %s: %v", outPath, err)
	}
	if err := png.Encode(f, surf.Image()); err != nil {
		f.Close()
		log.Fatalf("encode: %v", err)
	}
	f.Close()
}

func main() {
	theme.SetTheme(themes.Dark())
	renderMock(make())
	log.Printf("wrote %s", outPath)
}
