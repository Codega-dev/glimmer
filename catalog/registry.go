package catalog

import (
	"fmt"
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
	for _, k := range w.ChildKinds {
		if k.Name == "" {
			panic(fmt.Sprintf("catalog.Register %q: child kind with empty Name", w.Name))
		}
		if len(k.Specs) == 0 {
			panic(fmt.Sprintf("catalog.Register %q: child kind %q carries no specs", w.Name, k.Name))
		}
		if _, exists := entries[k.Name]; exists {
			panic(fmt.Sprintf("catalog.Register %q: child kind %q collides with a widget name", w.Name, k.Name))
		}
		if _, declared := kindOwner(k.Name); declared {
			panic(fmt.Sprintf("catalog.Register %q: child kind %q already declared", w.Name, k.Name))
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

	if _, exists := entries[w.Name]; exists {
		panic(fmt.Sprintf("catalog.Register %q: name collides with existing entry", w.Name))
	}

	for _, k := range w.ChildKinds {
		kindOwners[k.Name] = w.Name
	}
	entries[w.Name] = w
}

// All returns every registered widget, sorted by Name.
//
// Intended for main() or test bodies. Calling from another package's init()
// risks observing a partially-populated registry depending on import order.
func All() []Widget {
	mu.RLock()
	defer mu.RUnlock()

	out := make([]Widget, 0, len(entries))
	for _, w := range entries {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Get looks up an entry by Name. Returns ok=false if absent.
func Get(name string) (Widget, bool) {
	mu.RLock()
	defer mu.RUnlock()
	w, ok := entries[name]
	return w, ok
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
// by Name. The returned slice is freshly allocated.
func ByCategory(c string) []Widget {
	mu.RLock()
	defer mu.RUnlock()

	var out []Widget
	for _, w := range entries {
		if w.Category == c {
			out = append(out, w)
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
