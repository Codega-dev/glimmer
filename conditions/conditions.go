package conditions

import (
	"fmt"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"

	"github.com/ricochet2200/glimmer/predicate"
)

// Field is one widget field's compiled conditions.
//
// **invariant:** progs and values are index-aligned, one entry per condition
// that compiled and decoded; a condition that did neither was dropped at Bind
// and reported in its error.
type Field struct {
	w         core.Widget
	spec      catalog.FieldSpec
	progs     []*predicate.Program
	values    []any
	otherwise any
	applied   int // index of the condition last applied; -1 = otherwise, -2 = none yet
}

// Bind compiles rows for base's field on w. The field's current value becomes
// the otherwise value, so Bind belongs after the widget's own setup. A row
// whose condition does not parse or whose value does not decode is dropped and
// named in the returned error; the Field is still usable with the rest.
func Bind(w core.Widget, base, field string, rows []catalog.Conditional) (*Field, error) {
	spec, ok := catalog.FieldSpecFor(base, field)
	if !ok {
		return nil, fmt.Errorf("conditions: %s has no field %q", base, field)
	}
	if !catalog.Conditionable(spec) {
		return nil, fmt.Errorf("conditions: %s.%s cannot take conditions", base, field)
	}
	f := &Field{w: w, spec: spec, otherwise: spec.Get(w), applied: -2}
	var bad []int
	for i, r := range rows {
		n, err := predicate.Decode(r.When)
		if err != nil {
			bad = append(bad, i)
			continue
		}
		prog, err := predicate.CompileIn(n, time.Local)
		if err != nil {
			bad = append(bad, i)
			continue
		}
		v, err := catalog.DecodeFieldValue(spec, r.Value)
		if err != nil {
			bad = append(bad, i)
			continue
		}
		f.progs = append(f.progs, prog)
		f.values = append(f.values, v)
	}
	if len(bad) > 0 {
		return f, fmt.Errorf("conditions: %s.%s dropped condition(s) %v", base, field, bad)
	}
	return f, nil
}

// Eval applies the first matching condition's value, or the otherwise value.
func (f *Field) Eval(resolve predicate.Resolver) {
	if f == nil {
		return
	}
	win := -1
	for i, p := range f.progs {
		if p.Match(resolve) {
			win = i
			break
		}
	}
	if win == f.applied {
		return
	}
	f.applied = win
	if win < 0 {
		f.spec.Set(f.w, f.otherwise)
	} else {
		f.spec.Set(f.w, f.values[win])
	}
	f.w.Base().Repaint()
}

// Set evaluates a group of fields together — one page's conditions — against
// one resolver, so a single upstream change re-evaluates every field that may
// read it.
type Set []*Field

// Eval evaluates every field in the set.
func (s Set) Eval(resolve predicate.Resolver) {
	for _, f := range s {
		f.Eval(resolve)
	}
}
