package orderlines

import (
	"fmt"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/conditions"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
)

//go:generate go run github.com/ricochet2200/glimmer/cmd/genfieldcodec -type line -out line_fields_gen.go

// line is one order line. The computed Total is not stored: lineRow
// derives it, so the data source owns the computed value.
type line struct {
	id      string
	product string
	qty     int
	price   float64
}

// OrderLines is the designed sales-order page. All per-widget facts live
// in Build (order_lines.glimmer.go); this file holds only the data source,
// its field condition and the save action.
type OrderLines struct {
	*core.BaseWidget

	customer      *inputs.TextInput
	applyDiscount *inputs.Checkbox
	discountCode  *inputs.TextInput
	lines         *inputs.Tree
	subtotal      *inputs.Label

	source     *inputs.SliceSource[line]
	fieldConds *conditions.Field
	saved      []line
}

// NewOrderLines builds the sales-order page for the sample lines.
func NewOrderLines() *OrderLines {
	o := &OrderLines{
		BaseWidget: core.NewBaseWidget("order-lines"),
	}
	o.Build()
	o.customer, _ = core.FindByID(o, o.ID()+".customer").(*inputs.TextInput)
	o.applyDiscount, _ = core.FindByID(o, o.ID()+".apply-discount").(*inputs.Checkbox)
	o.discountCode, _ = core.FindByID(o, o.ID()+".discount-code").(*inputs.TextInput)
	o.lines, _ = core.FindByID(o, o.ID()+".lines").(*inputs.Tree)
	o.subtotal, _ = core.FindByID(o, o.ID()+".subtotal").(*inputs.Label)
	return o
}

// lineRow builds a row's payload: the raw field values in Record (the
// field-keyed write path reads them) and the line Total as a computed
// money text.
func lineRow(it line) inputs.Row {
	total := fmt.Sprintf("$%.2f", float64(it.qty)*it.price)
	return data.Row{
		Key:   inputs.RowKey(it.id),
		Label: it.product,
		Record: map[string]any{
			"product": it.product,
			"qty":     it.qty,
			"price":   fmt.Sprintf("$%.2f", it.price),
			"total":   total,
		},
	}
}

// bindData attaches the data source behind the lines Tree: a
// SliceSource[line] that writes its own items through the generated codec,
// and the subtotal recomputed on every row-level change.
func (o *OrderLines) bindData() {
	o.lines = core.FindByID(o, o.ID()+".lines").(*inputs.Tree)
	o.subtotal = core.FindByID(o, o.ID()+".subtotal").(*inputs.Label)
	src := &inputs.SliceSource[line]{
		Items: []line{
			{id: "L1", product: "Widget A", qty: 5, price: 9.99},
			{id: "L2", product: "Gadget Pro", qty: 10, price: 12.50},
			{id: "L3", product: "Service hr", qty: 3, price: 75.00},
		},
		Key:      func(it line) inputs.RowKey { return inputs.RowKey(it.id) },
		Row:      lineRow,
		SetField: lineSetField,
	}
	o.source = src
	o.lines.SetSource(src)
	src.Changes().Subscribe(func(c inputs.Change) { o.recomputeSubtotal() })
	o.recomputeSubtotal()
}

// bindConditions wires the one field condition of this page: the
// discount-code field is visible exactly when apply-discount is ticked.
func (o *OrderLines) bindConditions() {
	o.discountCode = core.FindByID(o, o.ID()+".discount-code").(*inputs.TextInput)
	o.applyDiscount = core.FindByID(o, o.ID()+".apply-discount").(*inputs.Checkbox)
	f, err := conditions.Bind(o.discountCode, "TextInput", "Visible", []catalog.Conditional{{
		When:  `v2:{"op":"eq","ref":"apply-discount.checked","val":"true"}`,
		Value: "true",
	}})
	if err != nil {
		panic(err)
	}
	o.fieldConds = f
	resolve := func(ref string) any {
		if ref == "apply-discount.checked" {
			return o.applyDiscount.Checked()
		}
		return nil
	}
	f.Eval(resolve)
	o.applyDiscount.SubscribeChanged(func([]int) { f.Eval(resolve) })
}

// recomputeSubtotal paints the sum of the lines' totals.
func (o *OrderLines) recomputeSubtotal() {
	sum := 0.0
	for _, it := range o.source.Items {
		sum += float64(it.qty) * it.price
	}
	o.subtotal.SetText(fmt.Sprintf("Subtotal: $%.2f", sum))
}

// save validates the page and, only when it passes, records the saved
// lines.
func (o *OrderLines) save() {
	if !inputs.ValidateAll(o) {
		return
	}
	o.saved = append([]line(nil), o.source.Items...)
}
