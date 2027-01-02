package glimmer_test

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"

	// The packages that register catalog widgets, as in
	// catalog_signals_conformance_test.go.
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"
)

// The catalog-save-access rule: a catalog field's Name is the Go name it is
// saved under. For every registered widget and every non-FieldFunc FieldSpec
// in its Fields, Features, Style, ChildKinds[].Specs and catalog.CommonFields():
//
//  1. the save access exists on the type New returns: an exported method
//     Set<Name> with one non-variadic parameter that Default's Go type is
//     assignable to, else an exported (possibly promoted) field <Name> that
//     Default's Go type is assignable to; and
//  2. writing one sample value through Set on a fresh widget and through the
//     save access on another leaves Get deeply equal on both.
//
// See docs/kb/glimmer-files-and-catalog.md#how-a-catalog-field-is-saved.
// The live registry has over 500 such fields; TestCatalogSaveAccess logs the
// exact count and fails below catalogSaveAccessMinFields.

// catalogSaveAccessMinFields is the floor on how many fields the live check
// covers, so a registry that silently empties cannot pass.
const catalogSaveAccessMinFields = 500

// saveAccessField is one field the rule checks, on the widget that lists it.
type saveAccessField struct {
	widget catalog.Widget
	list   string
	spec   catalog.FieldSpec
}

// saveAccessFields lists every field of ws the rule applies to.
func saveAccessFields(ws []catalog.Widget) []saveAccessField {
	var out []saveAccessField
	add := func(w catalog.Widget, list string, specs []catalog.FieldSpec) {
		for _, fs := range specs {
			if fs.Type == catalog.FieldFunc {
				continue
			}
			out = append(out, saveAccessField{widget: w, list: list, spec: fs})
		}
	}
	for _, w := range ws {
		if w.New == nil {
			continue
		}
		add(w, "Fields", w.Fields)
		add(w, "Features", w.Features)
		add(w, "Style", w.Style)
		for _, k := range w.ChildKinds {
			add(w, "Child:"+k.Name, k.Specs)
		}
		add(w, "Common", catalog.CommonFields())
	}
	return out
}

// catalogSaveAccessFindings applies the rule to ws and returns its findings
// keyed "<Widget>.<Name>", and the number of fields checked.
func catalogSaveAccessFindings(ws []catalog.Widget) (map[string]string, int) {
	fields := saveAccessFields(ws)
	findings := map[string]string{}
	for _, f := range fields {
		msg := checkSaveAccess(f)
		if msg == "" {
			continue
		}
		key := f.widget.Name + "." + f.spec.Name
		msg = f.list + ": " + msg
		if prev, ok := findings[key]; ok {
			msg = prev + "; " + msg
		}
		findings[key] = msg
	}
	return findings, len(fields)
}

// protect runs fn and turns a panic into an error.
func protect(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	fn()
	return nil
}

// newWidget builds a fresh widget, reporting a panic as an error.
func newWidget(w catalog.Widget) (core.Widget, error) {
	var out core.Widget
	err := protect(func() { out = w.New("saveaccess") })
	if err == nil && out == nil {
		err = fmt.Errorf("New returned nil")
	}
	return out, err
}

// saveAccess is how a field is written in saved page source.
type saveAccess struct {
	desc  string // "SetX" or "X", for messages
	write func(w core.Widget, v reflect.Value) error
}

// resolveSaveAccess finds part 1 of the rule on typ, or explains why there is none.
func resolveSaveAccess(typ reflect.Type, name string, vt reflect.Type) (saveAccess, string) {
	if m, ok := typ.MethodByName("Set" + name); ok && m.IsExported() {
		mt := m.Type // includes the receiver
		if mt.NumIn() == 2 && !mt.IsVariadic() && vt.AssignableTo(mt.In(1)) {
			return saveAccess{desc: m.Name, write: func(w core.Widget, v reflect.Value) error {
				return protect(func() { reflect.ValueOf(w).MethodByName(m.Name).Call([]reflect.Value{v}) })
			}}, ""
		}
	}
	st := typ
	if st.Kind() == reflect.Pointer {
		st = st.Elem()
	}
	if st.Kind() == reflect.Struct {
		if sf, ok := st.FieldByName(name); ok && sf.IsExported() && vt.AssignableTo(sf.Type) {
			return saveAccess{desc: name, write: func(w core.Widget, v reflect.Value) error {
				rv := reflect.ValueOf(w)
				if rv.Kind() == reflect.Pointer {
					rv = rv.Elem()
				}
				fv, err := rv.FieldByIndexErr(sf.Index)
				if err != nil {
					return err
				}
				if !fv.CanSet() {
					return fmt.Errorf("field %s cannot be set", name)
				}
				return protect(func() { fv.Set(v) })
			}}, ""
		}
	}
	return saveAccess{}, fmt.Sprintf("no save access: %s has no method Set%s(%s) and no exported field %s of a type %s is assignable to",
		typ, name, vt, name, vt)
}

// checkSaveAccess applies both parts of the rule to one field; "" means it passes.
func checkSaveAccess(f saveAccessField) string {
	fs := f.spec
	if fs.Default == nil {
		return "Default has no type (untyped nil)"
	}
	if fs.Get == nil || fs.Set == nil {
		return "Get or Set is nil"
	}
	vt := reflect.TypeOf(fs.Default)
	fresh, err := newWidget(f.widget)
	if err != nil {
		return "New panicked: " + err.Error()
	}
	access, why := resolveSaveAccess(reflect.TypeOf(fresh), fs.Name, vt)
	if why != "" {
		return why
	}
	var current any
	if err := protect(func() { current = fs.Get(fresh) }); err != nil {
		return "Get panicked on a fresh widget: " + err.Error()
	}
	sample, err := saveAccessSample(fs, vt, current)
	if err != nil {
		return err.Error()
	}

	viaSet, err := newWidget(f.widget)
	if err != nil {
		return "New panicked: " + err.Error()
	}
	if err := protect(func() { fs.Set(viaSet, sample.Interface()) }); err != nil {
		return "Set panicked: " + err.Error()
	}
	viaSave, err := newWidget(f.widget)
	if err != nil {
		return "New panicked: " + err.Error()
	}
	if err := access.write(viaSave, sample); err != nil {
		return access.desc + " panicked: " + err.Error()
	}
	var a, b any
	if err := protect(func() { a = fs.Get(viaSet) }); err != nil {
		return "Get panicked after Set: " + err.Error()
	}
	if err := protect(func() { b = fs.Get(viaSave) }); err != nil {
		return "Get panicked after " + access.desc + ": " + err.Error()
	}
	if !reflect.DeepEqual(a, b) {
		return fmt.Sprintf("Set and %s disagree: Get reads different values after each (sample of type %s)", access.desc, vt)
	}
	return ""
}

// saveAccessSample picks the value both paths write: the other bool, another
// Options entry for an enum, else a non-zero value built from vt's shape that
// differs from current where one of a few candidates does.
func saveAccessSample(fs catalog.FieldSpec, vt reflect.Type, current any) (reflect.Value, error) {
	if vt.Kind() == reflect.Bool {
		b, _ := current.(bool)
		return reflect.ValueOf(!b).Convert(vt), nil
	}
	if fs.Type == catalog.FieldEnum && len(fs.Options) > 0 {
		pick := fs.Options[0].Value
		for _, o := range fs.Options {
			if !reflect.DeepEqual(o.Value, current) {
				pick = o.Value
				break
			}
		}
		pv := reflect.ValueOf(pick)
		if !pv.IsValid() || !pv.Type().AssignableTo(vt) {
			return reflect.Value{}, fmt.Errorf("enum option of type %T does not match Default's type %s", pick, vt)
		}
		return pv, nil
	}
	var first reflect.Value
	for seed := 1; seed <= 3; seed++ {
		v, err := sampleOf(vt, seed, 0)
		if err != nil {
			return reflect.Value{}, err
		}
		if seed == 1 {
			first = v
		}
		if !reflect.DeepEqual(v.Interface(), current) {
			return v, nil
		}
	}
	return first, nil
}

// sampleOf builds a non-zero value of t from its shape; seed varies it.
// Inside a struct sample an exported func field is left at its zero value
// (nil) and does not count toward the struct being set: a func cannot be
// written in saved page source as a literal sample, and nil funcs compare as
// deeply equal. A func reached as a whole value — at the top level, or
// through a slice, pointer or array element — still has no sample. A map
// sample holds one entry built from a sampled key and element.
func sampleOf(t reflect.Type, seed, depth int) (reflect.Value, error) {
	if depth > 8 {
		return reflect.Value{}, fmt.Errorf("no sample value for %s: nested too deeply", t)
	}
	v := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(seed + 2))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(uint64(seed + 2))
	case reflect.Float32, reflect.Float64:
		v.SetFloat(float64(seed) + 1.5)
	case reflect.Complex64, reflect.Complex128:
		v.SetComplex(complex(float64(seed)+1.5, 1))
	case reflect.String:
		v.SetString(fmt.Sprintf("sample%d", seed))
	case reflect.Struct:
		if t == reflect.TypeOf(time.Time{}) {
			v.Set(reflect.ValueOf(time.Date(2024, time.March, 14+seed, 10, 30, 0, 0, time.UTC)))
			break
		}
		set := false
		for i := 0; i < t.NumField(); i++ {
			if !t.Field(i).IsExported() {
				continue
			}
			if t.Field(i).Type.Kind() == reflect.Func {
				continue
			}
			fv, err := sampleOf(t.Field(i).Type, seed, depth+1)
			if err != nil {
				return reflect.Value{}, err
			}
			v.Field(i).Set(fv)
			set = true
		}
		if !set {
			return reflect.Value{}, fmt.Errorf("no sample value for %s: struct with no exported fields", t)
		}
	case reflect.Slice:
		ev, err := sampleOf(t.Elem(), seed, depth+1)
		if err != nil {
			return reflect.Value{}, err
		}
		v.Set(reflect.Append(v, ev))
	case reflect.Array:
		for i := 0; i < t.Len(); i++ {
			ev, err := sampleOf(t.Elem(), seed, depth+1)
			if err != nil {
				return reflect.Value{}, err
			}
			v.Index(i).Set(ev)
		}
	case reflect.Map:
		kv, err := sampleOf(t.Key(), seed, depth+1)
		if err != nil {
			return reflect.Value{}, err
		}
		ev, err := sampleOf(t.Elem(), seed, depth+1)
		if err != nil {
			return reflect.Value{}, err
		}
		v.Set(reflect.MakeMapWithSize(t, 1))
		v.SetMapIndex(kv, ev)
	case reflect.Pointer:
		ev, err := sampleOf(t.Elem(), seed, depth+1)
		if err != nil {
			return reflect.Value{}, err
		}
		p := reflect.New(t.Elem())
		p.Elem().Set(ev)
		v.Set(p)
	default:
		return reflect.Value{}, fmt.Errorf("no sample value for %s (a %s)", t, t.Kind())
	}
	return v, nil
}

// catalogSaveAccessProblems lists every finding backlog does not name.
func catalogSaveAccessProblems(findings, backlog map[string]string) []string {
	var out []string
	for key, msg := range findings {
		if _, ok := backlog[key]; !ok {
			out = append(out, key+": "+msg)
		}
	}
	sort.Strings(out)
	return out
}

// catalogSaveAccessStale lists every backlog key that names no checked field,
// or a field that no longer produces a finding, and every entry without a value.
func catalogSaveAccessStale(ws []catalog.Widget, findings, backlog map[string]string) []string {
	known := map[string]bool{}
	for _, f := range saveAccessFields(ws) {
		known[f.widget.Name+"."+f.spec.Name] = true
	}
	var out []string
	for key, msg := range backlog {
		switch {
		case !known[key]:
			out = append(out, key+": names no registered field")
		case findings[key] == "":
			out = append(out, key+": no longer a finding; delete the entry")
		case strings.TrimSpace(msg) == "":
			out = append(out, key+": entry has no finding text")
		}
	}
	sort.Strings(out)
	return out
}

// TestCatalogSaveAccess requires every catalog field to be saved under its
// Name: a Set<Name> method or <Name> field on the widget's type that agrees
// with the spec's Set, unless catalogSaveAccessBacklog lists it.
func TestCatalogSaveAccess(t *testing.T) {
	findings, n := catalogSaveAccessFindings(catalog.All())
	t.Logf("catalog-save-access checked %d fields (%d findings)", n, len(findings))
	if n < catalogSaveAccessMinFields {
		t.Errorf("checked %d fields, want at least %d: is the registry filled?", n, catalogSaveAccessMinFields)
	}
	if problems := catalogSaveAccessProblems(findings, catalogSaveAccessBacklog); len(problems) > 0 {
		t.Errorf("catalog fields with no matching save access (see docs/kb/glimmer-files-and-catalog.md#how-a-catalog-field-is-saved):\n%s",
			strings.Join(problems, "\n"))
	}
}

// TestCatalogSaveAccessBacklogIsLive requires every backlog key to name a
// registered field that still fails the rule.
func TestCatalogSaveAccessBacklogIsLive(t *testing.T) {
	ws := catalog.All()
	findings, _ := catalogSaveAccessFindings(ws)
	if stale := catalogSaveAccessStale(ws, findings, catalogSaveAccessBacklog); len(stale) > 0 {
		t.Errorf("stale catalogSaveAccessBacklog entries:\n%s", strings.Join(stale, "\n"))
	}
}

// Synthetic widgets for TestCatalogSaveAccessFires.

type saveAccessInner struct{ Width float64 }

// saveAccessPair is a struct field sample: one exported func field and one
// exported data field. The sample builder leaves the func nil.
type saveAccessPair struct {
	Skip  func(int) bool
	Count int
}

// saveAccessMapHolder is a struct field sample holding a map field.
type saveAccessMapHolder struct {
	Values map[string]int
}

type saveAccessStub struct {
	*core.BaseWidget
	saveAccessInner
	label  string
	size   int
	pair   saveAccessPair
	holder saveAccessMapHolder
}

func (s *saveAccessStub) SetLabel(v string) { s.label = v }
func (s *saveAccessStub) SetSize(v int)     { s.size = v * 2 }
func (s *saveAccessStub) SetPair(v saveAccessPair) {
	s.pair = v
}
func (s *saveAccessStub) SetHolder(v saveAccessMapHolder) {
	s.holder = v
}

// TestCatalogSaveAccessFires proves the rule bites on a synthetic widget,
// without the live registry. It runs under -short.
func TestCatalogSaveAccessFires(t *testing.T) {
	stub := func(w core.Widget) *saveAccessStub { return w.(*saveAccessStub) }
	w := catalog.Widget{
		Name: "Stub",
		New:  func(id string) core.Widget { return &saveAccessStub{BaseWidget: core.NewBaseWidget(id)} },
		Fields: []catalog.FieldSpec{
			{ // neither setter nor field
				Name: "Missing", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return stub(w).label },
				Set: func(w core.Widget, v any) { stub(w).label = v.(string) },
			},
			{ // setter doubles, Set does not
				Name: "Size", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return stub(w).size },
				Set: func(w core.Widget, v any) { stub(w).size = v.(int) },
			},
			{ // matching setter
				Name: "Label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return stub(w).label },
				Set: func(w core.Widget, v any) { stub(w).SetLabel(v.(string)) },
			},
			{ // promoted field of an embedded struct
				Name: "Width", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return stub(w).Width },
				Set: func(w core.Widget, v any) { stub(w).Width = v.(float64) },
			},
			{ // struct with a func and a data field, met by a matching setter
				Name: "Pair", Type: catalog.FieldString, Default: saveAccessPair{},
				Get: func(w core.Widget) any { return stub(w).pair },
				Set: func(w core.Widget, v any) { stub(w).SetPair(v.(saveAccessPair)) },
			},
			{ // struct holding a map field, met by a matching setter
				Name: "Holder", Type: catalog.FieldString, Default: saveAccessMapHolder{},
				Get: func(w core.Widget) any { return stub(w).holder },
				Set: func(w core.Widget, v any) { stub(w).SetHolder(v.(saveAccessMapHolder)) },
			},
			{ // untyped nil Default
				Name: "Nothing", Type: catalog.FieldString,
				Get: func(w core.Widget) any { return nil },
				Set: func(w core.Widget, v any) {},
			},
			{ // skipped: a callback
				Name: "OnTap", Type: catalog.FieldFunc,
				Get: func(w core.Widget) any { return nil },
				Set: func(w core.Widget, v any) {},
			},
			{ // Set panics
				Name: "Label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return stub(w).label },
				Set: func(w core.Widget, v any) { panic("boom") },
			},
		},
	}
	findings, n := catalogSaveAccessFindings([]catalog.Widget{w})
	// 8 non-func fields plus CommonFields' Visible, which BaseWidget's
	// promoted SetVisible meets.
	if want := 8 + len(catalog.CommonFields()); n != want {
		t.Errorf("checked %d fields, want %d", n, want)
	}
	for key, frag := range map[string]string{
		"Stub.Missing": "no save access",
		"Stub.Size":    "Set and SetSize disagree",
		"Stub.Nothing": "untyped nil",
		"Stub.Label":   "Set panicked",
	} {
		if !strings.Contains(findings[key], frag) {
			t.Errorf("%s: finding %q, want it to contain %q", key, findings[key], frag)
		}
	}
	if strings.Contains(findings["Stub.Label"], "Fields: Set and") {
		t.Errorf("Stub.Label: the matching setter was reported: %q", findings["Stub.Label"])
	}
	for _, key := range []string{"Stub.Width", "Stub.Visible", "Stub.OnTap"} {
		if msg, ok := findings[key]; ok {
			t.Errorf("%s: unexpected finding %q", key, msg)
		}
	}
	if len(findings) != 4 {
		t.Errorf("got %d findings %v, want 4", len(findings), findings)
	}

	// The backlog checks: an unlisted finding is a problem, a listed one is
	// not, and a key naming no field or a passing field is stale.
	backlog := map[string]string{"Stub.Missing": "x", "Stub.Size": "x", "Stub.Nothing": "x"}
	if got := catalogSaveAccessProblems(findings, backlog); len(got) != 1 || !strings.HasPrefix(got[0], "Stub.Label:") {
		t.Errorf("problems = %q, want only Stub.Label", got)
	}
	backlog["Stub.Label"] = "x"
	backlog["Stub.Width"] = "x"
	backlog["Stub.Ghost"] = "x"
	stale := catalogSaveAccessStale([]catalog.Widget{w}, findings, backlog)
	if len(stale) != 2 || !strings.HasPrefix(stale[0], "Stub.Ghost:") || !strings.HasPrefix(stale[1], "Stub.Width:") {
		t.Errorf("stale = %q, want Stub.Ghost and Stub.Width", stale)
	}
}
