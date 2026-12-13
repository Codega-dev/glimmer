package inputs

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// CellTemplate declares the widget a Tree column renders in every cell, by
// catalog name, so a designed file can say "this column is a ProgressBar bound
// to row.pct" without Go in its sibling file. Widget is a catalog widget name
// (ProgressBar, Chip, Badge, Avatar, Button, …); Props maps one of that
// widget's registered fields to a row field: {"Value": "pct"} sets the
// ProgressBar's Value from node.Record["pct"] for each row.
//
// The Tree builds the cell through the catalog (the entry's constructor, then
// each mapped prop through its FieldSpec.Set after decoding the row value to the
// field's type) and caches it per (row, column) like any other cell. A widget
// that publishes a signal the Tree knows how to surface — a Button's Clicked, a
// ButtonGroup Switch's Changed, a Checkbox's Changed — publishes RowAction with
// the column's index, so the existing wire grammar covers it.
//
// The template is the column's default cell: an authored Tree.CellFor still
// wins, and a Widget the catalog does not know renders the plain text cell
// (and logs once per Tree), so a stale template never blanks a column.
// Variant and Set add a fixed look and fixed data values to the template.
type CellTemplate struct {
	Widget string
	// Variant, when set, is a catalog variant of Widget applied to every cell before any value is set: the column's look (a Close button, a small outlined chip). A name the catalog does not register is skipped and published once through SubscribeTemplateError.
	Variant string
	// Set gives fixed values for Widget's data Fields, the same for every row: {"IconName": "close", "Tooltip": "Remove"}. Values are decoded like Props. A name that is not one of the widget's Fields (a feature or a style, which belong to Variant) is skipped and published once. A name in both Set and Props takes the row's value.
	Set map[string]string

	Props map[string]string
}

// cellTemplateFor resolves column col's template against the catalog. ok is
// false when the column has none or when it names a widget the catalog does not
// register — the latter logs once per Tree and name.
func (tt *Tree) cellTemplateFor(col int) (t *CellTemplate, entry catalog.Widget, ok bool) {
	if col < 0 || col >= len(tt.columns) {
		return nil, catalog.Widget{}, false
	}
	t = tt.columns[col].CellTemplate
	if t == nil || t.Widget == "" {
		return nil, catalog.Widget{}, false
	}
	entry, found := catalog.Get(t.Widget)
	if !found {
		tt.warnTemplateOnce("widget:"+t.Widget,
			"glimmer: Tree %q column %d: cell template widget %q is not in the catalog; rendering the plain text cell",
			tt.ID(), col, t.Widget)
		return nil, catalog.Widget{}, false
	}
	return t, entry, true
}

// templateOwnsCell reports whether (node, col) renders from its column's
// CellTemplate: the column has a resolvable one, no CellFor overrides it, and
// the node is not the insert draft (whose editor cells are the point of it).
// cellFor, usesNodeCell and the row-height probe all consult it so what is
// measured is what is drawn.
func (tt *Tree) templateOwnsCell(node *TreeNode, col int) bool {
	if tt.CellFor != nil || node == nil || node == tt.draftNode {
		return false
	}
	_, _, ok := tt.cellTemplateFor(col)
	return ok
}

// templateCell builds the cell widget for a templated column, or nil when the
// column is not templated (the caller then falls through to the plain cell).
func (tt *Tree) templateCell(node *TreeNode, col int) core.Widget {
	if !tt.templateOwnsCell(node, col) {
		return nil
	}
	t, entry, _ := tt.cellTemplateFor(col)
	w := entry.New(tt.cellID(node, col))
	if t.Variant != "" {
		if err := catalog.ApplyVariant(w, entry.Name, t.Variant); err != nil {
			tt.warnTemplateOnce("variant:"+entry.Name+"."+t.Variant, "glimmer: Tree %q column %d: cell template variant %s/%s: %v; variant skipped", tt.ID(), col, entry.Name, t.Variant, err)
		}
	}

	tt.applyTemplateFixed(w, entry, t, col)
	tt.applyTemplateProps(w, entry, t, node, col)
	tt.surfaceTemplateSignal(w, node, col)
	return w
}

// applyTemplateFixed sets the fixed values from t.Set on w. Order of application
// overall: variant (looks), then fixed values (Set), then row values (Props).
// A name present in both Set and Props is skipped here so the row value wins.
func (tt *Tree) applyTemplateFixed(w core.Widget, entry catalog.Widget, t *CellTemplate, col int) {
	if len(t.Set) == 0 {
		return
	}
	keys := make([]string, 0, len(t.Set))
	for k := range t.Set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, name := range keys {
		if _, inProps := t.Props[name]; inProps {
			continue
		}
		var spec catalog.FieldSpec
		found := false
		for _, f := range entry.Fields {
			if f.Name == name {
				spec = f
				found = true
				break
			}
		}
		if !found {
			tt.warnTemplateOnce("fixed:"+entry.Name+"."+name, "glimmer: Tree %q column %d: cell template %s has no data field %q (features and style come from Variant); value skipped", tt.ID(), col, entry.Name, name)
			continue
		}
		if spec.Set == nil {
			continue
		}
		v, err := catalog.DecodeFieldValue(spec, t.Set[name])
		if err != nil {
			tt.warnTemplateOnce("fixedvalue:"+entry.Name+"."+name, "glimmer: Tree %q column %d: cell template %s.%s cannot take value %v (%v); value skipped", tt.ID(), col, entry.Name, name, t.Set[name], err)
			continue
		}
		spec.Set(w, v)
	}
}

// applyTemplateProps sets each mapped prop on w from the row's record. Props
// apply in name order so a build is deterministic; a prop the widget does not
// register, or a row value that will not decode to the prop's type, is skipped
// (logged once) and leaves the widget's default — one bad mapping must not
// blank the column.
func (tt *Tree) applyTemplateProps(w core.Widget, entry catalog.Widget, t *CellTemplate, node *TreeNode, col int) {
	props := make([]string, 0, len(t.Props))
	for p := range t.Props {
		props = append(props, p)
	}
	sort.Strings(props)
	for _, prop := range props {
		spec, ok := catalog.FieldSpecFor(entry.Name, prop)
		if !ok || spec.Set == nil {
			tt.warnTemplateOnce("prop:"+entry.Name+"."+prop,
				"glimmer: Tree %q column %d: cell template widget %q has no field %q; mapping skipped",
				tt.ID(), col, entry.Name, prop)
			continue
		}
		raw, present := recordPathValue(node.Record, t.Props[prop])
		if !present {
			continue
		}
		v, err := catalog.DecodeFieldValue(spec, cellValueString(raw))
		if err != nil {
			tt.warnTemplateOnce("value:"+entry.Name+"."+prop,
				"glimmer: Tree %q column %d: cell template %s.%s cannot take row value %v (%v); mapping skipped",
				tt.ID(), col, entry.Name, prop, raw, err)
			continue
		}
		spec.Set(w, v)
	}
}

// surfaceTemplateSignal publishes RowAction{Col, Cell} when a templated
// widget's own signal fires — the event carries the templated widget as Cell,
// the anchor for a popover the action opens — for the signals every
// template-capable widget shares: a Clicked publisher (Button, Chip, Link,
// Card), a ButtonGroup's Changed (the Switch variant), and a Checkbox's
// Changed. It is typed closures rather than a catalog-driven Subscribe<Name>
// lookup because glimmer does not reflect at runtime; a widget outside this
// set renders its value and publishes nothing.
func (tt *Tree) surfaceTemplateSignal(w core.Widget, node *TreeNode, col int) {
	fire := func() { tt.fireRowAction(col, node, w) }
	switch s := w.(type) {
	case interface{ SubscribeClicked(func()) func() }:
		s.SubscribeClicked(fire)
	case *ButtonGroup:
		s.SubscribeChanged(func(int) { fire() })
	case *Checkbox:
		s.SubscribeChanged(func([]int) { fire() })
	}
}

// warnTemplateOnce publishes a template problem to SubscribeTemplateError the
// first time key is seen on this Tree: a bad template repeats on every row and
// every frame, and a message per cell would bury the one that matters.
func (tt *Tree) warnTemplateOnce(key, format string, args ...any) {
	if _, seen := tt.templateWarned[key]; seen {
		return
	}
	if tt.templateWarned == nil {
		tt.templateWarned = map[string]struct{}{}
	}
	tt.templateWarned[key] = struct{}{}
	tt.templateErrorPub.Publish(fmt.Sprintf(format, args...))
}

// SubscribeTemplateError registers fn to receive a message when a column's
// CellTemplate cannot be honoured (unknown widget, unknown or mistyped prop).
// Each distinct problem is published once per Tree. The library never logs;
// the host decides whether to log, show a banner, or ignore. Returns an
// unsubscribe handle.
func (tt *Tree) SubscribeTemplateError(fn func(string)) func() {
	return tt.templateErrorPub.Subscribe(fn)
}

// recordPathValue reads a possibly dotted field path ("group.name") from a row
// record. A key that itself contains dots wins over the nested reading, so a
// flat record keyed "a.b" still resolves. present is false for a missing path.
func recordPathValue(rec map[string]any, path string) (any, bool) {
	if rec == nil || path == "" {
		return nil, false
	}
	if v, ok := rec[path]; ok {
		return v, true
	}
	head, rest, nested := strings.Cut(path, ".")
	if !nested {
		return nil, false
	}
	sub, ok := rec[head].(map[string]any)
	if !ok {
		return nil, false
	}
	return recordPathValue(sub, rest)
}
