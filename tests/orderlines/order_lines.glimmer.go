package orderlines

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. Garnish reads and
// rewrites this method in place — anything else in the file (the struct
// definition, helpers, comments, imports you've added) is preserved.
func (orderLines *OrderLines) Build() {
	orderLines.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_root := inputs.NewContainer(orderLines.ID() + ".root")
	catalog.ApplyVariant(_root, "Container", "Plain")
	_root.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_root.SetStretch(1, 1)
	_title := inputs.NewLabel(orderLines.ID()+".title", "Sales order SO-1042")
	_root.AddChild(_title)
	_customer := inputs.NewTextInput(orderLines.ID() + ".customer")
	_customer.SetRequired(true)
	_customer.SetLabel("Customer")
	_customer.SetPlaceholder("Search customers")
	_customer.SetValidationMessage("Customer is required")
	_root.AddChild(_customer)
	_apply_discount := inputs.NewCheckbox(orderLines.ID()+".apply-discount", []string{"Apply discount"})
	_root.AddChild(_apply_discount)
	_discount_code := inputs.NewTextInput(orderLines.ID() + ".discount-code")
	_discount_code.SetVisible(false)
	_discount_code.SetRequired(true)
	_discount_code.SetHelperText("10% off the subtotal")
	_discount_code.SetLabel("Discount code")
	_root.AddChild(_discount_code)
	_lines_head := inputs.NewLabel(orderLines.ID()+".lines-head", "Order lines")
	_root.AddChild(_lines_head)
	_lines := inputs.NewTree(orderLines.ID() + ".lines")
	_lines.SetColumns([]inputs.TreeColumn{inputs.TreeColumn{Title: "Product", Sizing: inputs.ColumnStretch, MinWidth: 150, Field: "product", Editor: inputs.CellEditor{Kind: inputs.EditChoice, Options: []string{"Widget A", "Widget B", "Gadget Pro", "Service hr"}}}, inputs.TreeColumn{Title: "Qty", Sizing: inputs.ColumnFixed, Width: 64, Field: "qty", Align: inputs.ColumnAlignRight, Editor: inputs.CellEditor{Kind: inputs.EditNumber, Min: 1, HasMin: true, Step: 1}}, inputs.TreeColumn{Title: "Price", Sizing: inputs.ColumnFixed, Width: 90, Field: "price", Align: inputs.ColumnAlignRight}, inputs.TreeColumn{Title: "Total", Sizing: inputs.ColumnFixed, Width: 96, Field: "total", Align: inputs.ColumnAlignRight}})
	_lines.HideRoot = true
	_lines.ColumnDividers = true
	_lines.SetStretch(1, 1)
	_root.AddChild(_lines)
	_footer := inputs.NewContainer(orderLines.ID() + ".footer")
	catalog.ApplyVariant(_footer, "Container", "Plain")
	_footer.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_subtotal := inputs.NewLabel(orderLines.ID()+".subtotal", "")
	_footer.AddChild(_subtotal)
	_footer_spacer := inputs.NewSpacer(orderLines.ID() + ".footer-spacer")
	_footer.AddChild(_footer_spacer)
	_cancel := inputs.NewButton(orderLines.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(_cancel, "Button", "Text")
	_footer.AddChild(_cancel)
	_save := inputs.NewButton(orderLines.ID()+".save", "Save")
	catalog.ApplyVariant(_save, "Button", "Filled")
	_footer.AddChild(_save)
	_root.AddChild(_footer)
	orderLines.AddChild(_root)

	// Wires
	_save.SubscribeClicked(func() { orderLines.save() })

	orderLines.bindData()
	orderLines.bindConditions()
}
