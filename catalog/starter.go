package catalog

import (
	"fmt"
	"strconv"

	"github.com/ricochet2200/glimmer/core"
)

// ApplyStarter gives a freshly created instance of the named widget its
// Starter content: the Starter.Fields are set through the widget's
// FieldSpec.Set, in order, then each Starter child is built through the
// catalog, given its own Starter, variant and fields, and added with
// AddChild, in order. A widget with an empty Starter is left unchanged.
// The returned error names the widget and the offending field, child or
// variant when one is unknown.
func ApplyStarter(w core.Widget, name string) error {
	entry, ok := Get(name)
	if !ok {
		return fmt.Errorf("catalog.ApplyStarter: widget %q not registered", name)
	}
	if len(entry.Starter.Fields) == 0 && len(entry.Starter.Children) == 0 {
		return nil
	}
	if err := ApplyFields(w, entry.AllFields(), entry.Starter.Fields); err != nil {
		return fmt.Errorf("catalog.ApplyStarter %q: %w", name, err)
	}
	for i, child := range entry.Starter.Children {
		childEntry, ok := Get(child.Widget)
		if !ok {
			return fmt.Errorf("catalog.ApplyStarter %q: unknown child widget %q", name, child.Widget)
		}
		id := w.ID() + "-starter-" + strconv.Itoa(i)
		childW := childEntry.New(id)
		if err := ApplyStarter(childW, child.Widget); err != nil {
			return err
		}
		if child.Variant != "" {
			if err := ApplyVariant(childW, child.Widget, child.Variant); err != nil {
				return fmt.Errorf("catalog.ApplyStarter %q: child %q: %w", name, child.Widget, err)
			}
		}
		if err := ApplyFields(childW, childEntry.AllFields(), child.Fields); err != nil {
			return fmt.Errorf("catalog.ApplyStarter %q: child %q: %w", name, child.Widget, err)
		}
		w.AddChild(childW)
	}
	return nil
}

// ApplyExample calls the named widget's Example, when it has one.
func ApplyExample(w core.Widget, name string) {
	entry, ok := Get(name)
	if !ok || entry.Example == nil {
		return
	}
	entry.Example(w)
}
