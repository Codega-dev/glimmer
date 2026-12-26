package catalog

import (
	"fmt"
	"slices"
	"sort"
	"sync"
)

var (
	mu      sync.RWMutex
	entries = map[string]Widget{} // name -> entry
	// kindOwners indexes every declared ChildKind name to its owning widget's
	// Name, so a kind lookup (reached per rule per child from ApplyVariant) is a
	// map hit instead of a copy-and-sort of the whole registry.
	kindOwners = map[string]string{}
)

// kindOwner returns the Name of the widget declaring child kind kind.
func kindOwner(kind string) (string, bool) {
	mu.RLock()
	defer mu.RUnlock()
	owner, ok := kindOwners[kind]
	return owner, ok
}

// Register adds w to the registry. Intended for init() in glimmer widget
// packages and for consumer code that runs before any catalog reader (e.g.
// generated registration files in a downstream project, invoked from
// main()). Panics on:
//   - empty Name or nil New
//   - duplicate Name
//   - duplicate field name across Fields / Features / Style
//   - a ChildKind with an empty Name or Specs, a kind Name colliding with
//     a widget or another kind, or a kind spec duplicating one of the
//     widget's own field names (a kind is a lens over the owner's fields,
//     so shadowing one is always a mistake)
//
// Register is goroutine-safe. Callers that register after All() / Get() have
// run must accept that earlier readers will not observe the new entry.
//
// **invariant:** validating the shared registry state and inserting the entry
// happen in one critical section under mu, so concurrent Registrations that
// collide (the same widget Name or child kind Name) result in exactly one
// success and one panic.
// **invariant:** Register stores its own deep copy of w's slices, so a caller
// that mutates the slices it passed in after Register returns cannot change
// the registry.
func Register(w Widget) {
	if w.Name == "" {
		panic("catalog.Register: empty Name")
	}
	if w.New == nil {
		panic(fmt.Sprintf("catalog.Register %q: nil New", w.Name))
	}
	seen := map[string]string{}
	for group, specs := range map[string][]FieldSpec{
		"Fields": w.Fields, "Features": w.Features, "Style": w.Style,
	} {
		for _, f := range specs {
			if prev, dup := seen[f.Name]; dup {
				panic(fmt.Sprintf("catalog.Register %q: field %q in both %s and %s", w.Name, f.Name, prev, group))
			}
			seen[f.Name] = group
		}
	}
	// Child-kind shape checks are argument-only; the collision checks read
	// shared registry state and run under mu below.
	for _, k := range w.ChildKinds {
		if k.Name == "" {
			panic(fmt.Sprintf("catalog.Register %q: child kind with empty Name", w.Name))
		}
		if len(k.Specs) == 0 {
			panic(fmt.Sprintf("catalog.Register %q: child kind %q carries no specs", w.Name, k.Name))
		}
		kindSeen := map[string]bool{}
		for _, f := range k.Specs {
			if kindSeen[f.Name] {
				panic(fmt.Sprintf("catalog.Register %q: child kind %q declares %q twice", w.Name, k.Name, f.Name))
			}
			kindSeen[f.Name] = true
			if prev, dup := seen[f.Name]; dup {
				panic(fmt.Sprintf("catalog.Register %q: child kind %q shadows %s field %q", w.Name, k.Name, prev, f.Name))
			}
		}
	}

	mu.Lock()
	defer mu.Unlock()

	for _, k := range w.ChildKinds {
		if _, exists := entries[k.Name]; exists {
			panic(fmt.Sprintf("catalog.Register %q: child kind %q collides with a widget name", w.Name, k.Name))
		}
		if _, declared := kindOwners[k.Name]; declared {
			panic(fmt.Sprintf("catalog.Register %q: child kind %q already declared", w.Name, k.Name))
		}
	}
	if _, exists := entries[w.Name]; exists {
		panic(fmt.Sprintf("catalog.Register %q: name collides with existing entry", w.Name))
	}

	for _, k := range w.ChildKinds {
		kindOwners[k.Name] = w.Name
	}
	entries[w.Name] = cloneWidget(w)
}

// All returns every registered widget, sorted by Name.
//
// Intended for main() or test bodies. Calling from another package's init()
// risks observing a partially-populated registry depending on import order.
//
// **invariant:** All is goroutine-safe under the registry lock and returns
// deep copies — no slice or map in an element shares storage with the
// registry, so mutating a result cannot change what later readers see.
func All() []Widget {
	mu.RLock()
	defer mu.RUnlock()

	out := make([]Widget, 0, len(entries))
	for _, w := range entries {
		out = append(out, cloneWidget(w))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Get looks up an entry by Name. Returns ok=false if absent.
//
// **invariant:** Get is goroutine-safe under the registry lock and returns a
// deep copy — no slice or map in the result shares storage with the registry,
// so mutating the result cannot change what later readers see. Function values
// and immutable scalar defaults are shared as they are.
func Get(name string) (Widget, bool) {
	mu.RLock()
	defer mu.RUnlock()
	w, ok := entries[name]
	if !ok {
		return Widget{}, false
	}
	return cloneWidget(w), true
}

// Categories returns the distinct, sorted set of Category values across
// every registered widget. Useful for host palette code that needs to
// enumerate buckets without iterating All().
func Categories() []string {
	mu.RLock()
	defer mu.RUnlock()

	seen := map[string]struct{}{}
	for _, w := range entries {
		if w.Category == "" {
			continue
		}
		seen[w.Category] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// ByCategory returns every registered widget in the given category, sorted
// by Name. The returned slice is freshly allocated and each element is a deep
// copy: no slice or map in an element shares storage with the registry, so
// mutating a result cannot change what later readers see.
func ByCategory(c string) []Widget {
	mu.RLock()
	defer mu.RUnlock()

	var out []Widget
	for _, w := range entries {
		if w.Category == c {
			out = append(out, cloneWidget(w))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// reset clears the registry. Test-only — unexported so it's not
// callable from outside the package, and used by catalog_test.go to keep
// test cases independent.
func reset() {
	mu.Lock()
	defer mu.Unlock()
	entries = map[string]Widget{}
	kindOwners = map[string]string{}
}

// cloneFieldSpec returns a FieldSpec whose slice fields do not share storage
// with f. Default, Get and Set are immutable values or function values and are
// shared as they are.
func cloneFieldSpec(f FieldSpec) FieldSpec {
	f.Options = slices.Clone(f.Options)
	return f
}

// cloneFieldSpecs returns a deep copy of a FieldSpec list, preserving nil.
func cloneFieldSpecs(in []FieldSpec) []FieldSpec {
	if in == nil {
		return nil
	}
	out := make([]FieldSpec, len(in))
	for i, f := range in {
		out[i] = cloneFieldSpec(f)
	}
	return out
}

// cloneChildKinds returns a deep copy of a ChildKind list, preserving nil.
func cloneChildKinds(in []ChildKind) []ChildKind {
	if in == nil {
		return nil
	}
	out := make([]ChildKind, len(in))
	for i, k := range in {
		k.Specs = cloneFieldSpecs(k.Specs)
		out[i] = k
	}
	return out
}

// cloneSignalEntries returns a deep copy of a SignalEntry list, preserving nil.
func cloneSignalEntries(in []SignalEntry) []SignalEntry {
	if in == nil {
		return nil
	}
	out := make([]SignalEntry, len(in))
	for i, s := range in {
		s.ParamTypes = slices.Clone(s.ParamTypes)
		s.Fields = slices.Clone(s.Fields)
		if s.Case != nil {
			c := *s.Case
			s.Case = &c
		}
		out[i] = s
	}
	return out
}

// cloneMethodEntries returns a deep copy of a MethodEntry list, preserving nil.
func cloneMethodEntries(in []MethodEntry) []MethodEntry {
	if in == nil {
		return nil
	}
	out := make([]MethodEntry, len(in))
	for i, m := range in {
		m.ParamTypes = slices.Clone(m.ParamTypes)
		out[i] = m
	}
	return out
}

// cloneStarter returns a deep copy of s, preserving nil slices.
func cloneStarter(s Starter) Starter {
	s.Fields = slices.Clone(s.Fields)
	if s.Children != nil {
		children := make([]StarterChild, len(s.Children))
		for i, c := range s.Children {
			c.Fields = slices.Clone(c.Fields)
			children[i] = c
		}
		s.Children = children
	}
	return s
}

// cloneWidget returns a copy of w whose slices (and their nested slice
// fields) share no storage with w. Function values and immutable scalar
// values are shared as they are.
func cloneWidget(w Widget) Widget {
	w.Fields = cloneFieldSpecs(w.Fields)
	w.Features = cloneFieldSpecs(w.Features)
	w.Style = cloneFieldSpecs(w.Style)
	w.DisplayTypes = slices.Clone(w.DisplayTypes)
	w.Signals = cloneSignalEntries(w.Signals)
	w.Methods = cloneMethodEntries(w.Methods)
	w.Outputs = slices.Clone(w.Outputs)
	w.Inputs = slices.Clone(w.Inputs)
	w.ChildRoles = slices.Clone(w.ChildRoles)
	w.ChildKinds = cloneChildKinds(w.ChildKinds)
	w.Starter = cloneStarter(w.Starter)
	return w
}
