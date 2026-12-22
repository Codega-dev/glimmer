package catalog

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestRegisterConcurrent runs registrations against concurrent readers, then
// pins the collision contract: two concurrent Register calls for the same
// widget name or the same child kind name yield exactly one success and one
// panic with the existing message.
func TestRegisterConcurrent(t *testing.T) {
	reset()
	t.Cleanup(reset)

	const writers = 24
	const readers = 8

	done := make(chan struct{})
	var readerWG sync.WaitGroup
	readerWG.Add(readers)
	for r := 0; r < readers; r++ {
		go func(r int) {
			defer readerWG.Done()
			for {
				select {
				case <-done:
					return
				default:
				}
				_ = All()
				_, _ = Get(fmt.Sprintf("Concurrent%02d", r))
				_, _ = Get("ConcurrentMissing")
			}
		}(r)
	}

	var writerWG sync.WaitGroup
	writerWG.Add(writers)
	for i := 0; i < writers; i++ {
		go func(i int) {
			defer writerWG.Done()
			Register(Widget{
				Name:     fmt.Sprintf("Concurrent%02d", i),
				Category: "concurrent-test",
				New:      newFake,
				Fields: []FieldSpec{{
					Name:    "Label",
					Type:    FieldString,
					Default: "",
					Options: []FieldOption{{Value: "", Label: "Empty"}},
					Get:     func(core.Widget) any { return "" },
					Set:     func(core.Widget, any) {},
				}},
			})
		}(i)
	}
	writerWG.Wait()
	close(done)
	readerWG.Wait()

	for i := 0; i < writers; i++ {
		if _, ok := Get(fmt.Sprintf("Concurrent%02d", i)); !ok {
			t.Fatalf("Concurrent%02d missing after concurrent registration", i)
		}
	}

	// Same widget name: exactly one registration succeeds, one panics.
	registerPair(t, "collides with existing entry",
		Widget{Name: "ConcurrentDup", New: newFake},
		Widget{Name: "ConcurrentDup", New: newFake},
	)

	// Same child kind name: exactly one registration succeeds, one panics.
	const sharedKind = "ConcurrentSharedKind"
	kindSpecs := func() []FieldSpec {
		return []FieldSpec{{
			Name:    "Tone",
			Type:    FieldInt,
			Default: 0,
			Get:     func(core.Widget) any { return 0 },
			Set:     func(core.Widget, any) {},
		}}
	}
	registerPair(t, "already declared",
		Widget{Name: "ConcurrentKindOwnerA", New: newFake, ChildKinds: []ChildKind{{Name: sharedKind, Specs: kindSpecs()}}},
		Widget{Name: "ConcurrentKindOwnerB", New: newFake, ChildKinds: []ChildKind{{Name: sharedKind, Specs: kindSpecs()}}},
	)
}

// registerPair starts two goroutines that Register a and b at the same
// instant. Exactly one must succeed; the other must panic with a message
// containing wantSubstr.
func registerPair(t *testing.T, wantSubstr string, a, b Widget) {
	t.Helper()
	results := make(chan any, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, w := range []Widget{a, b} {
		wg.Add(1)
		go func(w Widget) {
			defer wg.Done()
			<-start
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				Register(w)
			}()
			results <- recovered
		}(w)
	}
	close(start)
	wg.Wait()
	close(results)

	panics := 0
	var msg string
	for recovered := range results {
		if recovered != nil {
			panics++
			msg = fmt.Sprint(recovered)
		}
	}
	if panics != 1 {
		t.Fatalf("two colliding concurrent Register calls: %d panics, want exactly 1", panics)
	}
	if !strings.Contains(msg, wantSubstr) {
		t.Errorf("panic message = %q, want it to contain %q", msg, wantSubstr)
	}
}

// TestGetReturnsIndependentCopy mutates every slice reachable from a Get
// result, an All element and the arguments Register was called with; a later
// Get must still return the original values.
func TestGetReturnsIndependentCopy(t *testing.T) {
	reset()
	t.Cleanup(reset)

	fields := []FieldSpec{{
		Name: "Title", Type: FieldEnum, Default: 0,
		Options: []FieldOption{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}},
		Get:     func(core.Widget) any { return 0 },
		Set:     func(core.Widget, any) {},
	}}
	features := []FieldSpec{{
		Name: "Visibleish", Type: FieldBool, Default: false,
		Get: func(core.Widget) any { return false },
		Set: func(core.Widget, any) {},
	}}
	style := []FieldSpec{{
		Name: "Tone", Type: FieldEnum, Default: 0,
		Options: []FieldOption{{Value: 0, Label: "Neutral"}},
		Get:     func(core.Widget) any { return 0 },
		Set:     func(core.Widget, any) {},
	}}
	displayTypes := []string{"string"}
	signals := []SignalEntry{{
		Name:       "Changed",
		ParamTypes: []string{"string"},
		Case:       &SignalCase{Field: "F", Param: "P", ParamType: "string"},
		Fields:     []SignalField{{Name: "Value", Type: "string"}},
	}}
	methods := []MethodEntry{{Name: "Do", ParamTypes: []string{"int"}}}
	outputs := []BindOutput{{Field: "value", Type: "string", Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "string"}}
	inputs := []BindInput{{Field: "text", Type: "string", Setter: "SetText", Property: "Title"}}
	childRoles := []ChildRole{{Name: "probe-role", Summary: "role"}}
	childKinds := []ChildKind{{
		Name:    "CopyProbeKind",
		Summary: "kind",
		Specs: []FieldSpec{{
			Name: "Border", Type: FieldEnum, Default: 0,
			Options: []FieldOption{{Value: 0, Label: "None"}},
			Get:     func(core.Widget) any { return 0 },
			Set:     func(core.Widget, any) {},
		}},
	}}

	Register(Widget{
		Name:         "CopyProbe",
		Summary:      "copy probe",
		Category:     "copy-test",
		Fields:       fields,
		Features:     features,
		Style:        style,
		DisplayTypes: displayTypes,
		Signals:      signals,
		Methods:      methods,
		Outputs:      outputs,
		Inputs:       inputs,
		ChildRoles:   childRoles,
		ChildKinds:   childKinds,
		New:          newFake,
	})

	checkUnchanged := func(t *testing.T, stage string, w Widget) {
		t.Helper()
		if w.Name != "CopyProbe" {
			t.Fatalf("%s: Name = %q", stage, w.Name)
		}
		if len(w.Fields) != 1 || w.Fields[0].Name != "Title" || len(w.Fields[0].Options) != 2 ||
			w.Fields[0].Options[0].Label != "Zero" || w.Fields[0].Options[1].Label != "One" {
			t.Errorf("%s: Fields mutated: %+v", stage, w.Fields)
		}
		if len(w.Features) != 1 || w.Features[0].Name != "Visibleish" {
			t.Errorf("%s: Features mutated: %+v", stage, w.Features)
		}
		if len(w.Style) != 1 || w.Style[0].Name != "Tone" || len(w.Style[0].Options) != 1 ||
			w.Style[0].Options[0].Label != "Neutral" {
			t.Errorf("%s: Style mutated: %+v", stage, w.Style)
		}
		if len(w.DisplayTypes) != 1 || w.DisplayTypes[0] != "string" {
			t.Errorf("%s: DisplayTypes mutated: %v", stage, w.DisplayTypes)
		}
		if len(w.Signals) != 1 || len(w.Signals[0].ParamTypes) != 1 || w.Signals[0].ParamTypes[0] != "string" ||
			len(w.Signals[0].Fields) != 1 || w.Signals[0].Fields[0].Name != "Value" ||
			w.Signals[0].Case == nil || w.Signals[0].Case.Field != "F" {
			t.Errorf("%s: Signals mutated: %+v", stage, w.Signals)
		}
		if len(w.Methods) != 1 || len(w.Methods[0].ParamTypes) != 1 || w.Methods[0].ParamTypes[0] != "int" {
			t.Errorf("%s: Methods mutated: %+v", stage, w.Methods)
		}
		if len(w.Outputs) != 1 || w.Outputs[0].Field != "value" {
			t.Errorf("%s: Outputs mutated: %+v", stage, w.Outputs)
		}
		if len(w.Inputs) != 1 || w.Inputs[0].Field != "text" {
			t.Errorf("%s: Inputs mutated: %+v", stage, w.Inputs)
		}
		if len(w.ChildRoles) != 1 || w.ChildRoles[0].Name != "probe-role" {
			t.Errorf("%s: ChildRoles mutated: %+v", stage, w.ChildRoles)
		}
		if len(w.ChildKinds) != 1 || w.ChildKinds[0].Name != "CopyProbeKind" ||
			len(w.ChildKinds[0].Specs) != 1 || w.ChildKinds[0].Specs[0].Name != "Border" ||
			len(w.ChildKinds[0].Specs[0].Options) != 1 || w.ChildKinds[0].Specs[0].Options[0].Label != "None" {
			t.Errorf("%s: ChildKinds mutated: %+v", stage, w.ChildKinds)
		}
	}
	getProbe := func(stage string) Widget {
		t.Helper()
		w, ok := Get("CopyProbe")
		if !ok {
			t.Fatalf("%s: Get(CopyProbe) missing", stage)
		}
		return w
	}

	// Mutate every slice passed to Register after Register returned.
	mutateSpecs := func(specs []FieldSpec) {
		for i := range specs {
			specs[i].Name = "Mutated"
			for j := range specs[i].Options {
				specs[i].Options[j].Label = "Mutated"
			}
		}
	}
	mutateSpecs(fields)
	mutateSpecs(features)
	mutateSpecs(style)
	displayTypes[0] = "mutated"
	signals[0].ParamTypes[0] = "mutated"
	signals[0].Fields[0].Name = "Mutated"
	signals[0].Case.Field = "Mutated"
	methods[0].ParamTypes[0] = "mutated"
	outputs[0].Field = "mutated"
	inputs[0].Field = "mutated"
	childRoles[0].Name = "mutated"
	childKinds[0].Name = "Mutated"
	childKinds[0].Specs[0].Name = "Mutated"
	childKinds[0].Specs[0].Options[0].Label = "Mutated"
	checkUnchanged(t, "after mutating Register arguments", getProbe("arguments"))

	// Mutate every slice reachable from a Get result.
	mutateReachable := func(w Widget) {
		for _, list := range [][]FieldSpec{w.Fields, w.Features, w.Style} {
			mutateSpecs(list)
		}
		for i := range w.DisplayTypes {
			w.DisplayTypes[i] = "mutated"
		}
		for i := range w.Signals {
			for j := range w.Signals[i].ParamTypes {
				w.Signals[i].ParamTypes[j] = "mutated"
			}
			for j := range w.Signals[i].Fields {
				w.Signals[i].Fields[j].Name = "Mutated"
			}
			if w.Signals[i].Case != nil {
				w.Signals[i].Case.Field = "Mutated"
			}
		}
		for i := range w.Methods {
			for j := range w.Methods[i].ParamTypes {
				w.Methods[i].ParamTypes[j] = "mutated"
			}
		}
		for i := range w.Outputs {
			w.Outputs[i].Field = "Mutated"
		}
		for i := range w.Inputs {
			w.Inputs[i].Field = "Mutated"
		}
		for i := range w.ChildRoles {
			w.ChildRoles[i].Name = "Mutated"
		}
		for i := range w.ChildKinds {
			w.ChildKinds[i].Name = "Mutated"
			for j := range w.ChildKinds[i].Specs {
				w.ChildKinds[i].Specs[j].Name = "Mutated"
				for k := range w.ChildKinds[i].Specs[j].Options {
					w.ChildKinds[i].Specs[j].Options[k].Label = "Mutated"
				}
			}
		}
	}
	got := getProbe("get")
	mutateReachable(got)
	checkUnchanged(t, "after mutating Get result", getProbe("after Get mutation"))

	// Mutate every slice reachable from an All element.
	all := All()
	found := false
	for i := range all {
		if all[i].Name == "CopyProbe" {
			found = true
			mutateReachable(all[i])
		}
	}
	if !found {
		t.Fatal("All() did not include CopyProbe")
	}
	checkUnchanged(t, "after mutating All element", getProbe("after All mutation"))

	// Child-kind readers hand out copies too.
	_, virtual, ok := VirtualChildSpecs("CopyProbeKind")
	if !ok || len(virtual) != 1 {
		t.Fatalf("VirtualChildSpecs(CopyProbeKind) = %v, %v", virtual, ok)
	}
	virtual[0].Name = "Mutated"
	virtual[0].Options[0].Label = "Mutated"
	_, virtual2, ok := VirtualChildSpecs("CopyProbeKind")
	if !ok || virtual2[0].Name != "Border" || virtual2[0].Options[0].Label != "None" {
		t.Errorf("mutating VirtualChildSpecs result changed later read: %+v", virtual2)
	}
	kindSpecs, ok := ChildKindSpecs("CopyProbe", "CopyProbeKind")
	if !ok || len(kindSpecs) != 1 {
		t.Fatalf("ChildKindSpecs(CopyProbe, CopyProbeKind) = %v, %v", kindSpecs, ok)
	}
	kindSpecs[0].Name = "Mutated"
	kindSpecs[0].Options[0].Label = "Mutated"
	checkUnchanged(t, "after mutating child-kind reader results", getProbe("after kind mutation"))
}
