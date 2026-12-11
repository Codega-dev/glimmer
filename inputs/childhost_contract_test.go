package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestChildHostContract runs the core.ChildHost invariant over every container
// in this package. The failure it guards is invisible at compile time: a
// container that overrides AddChild to route children into its own fields still
// answers InsertChild and RemoveChild through the promoted BaseWidget methods,
// which read and write a child list the container never lays out or draws. The
// child is accepted and then simply isn't there.
//
// A new container in this package belongs in this table. If it genuinely refuses
// children (layout.Responsive takes its subtree from its cases), it should not
// declare core.ChildHost at all — the compiler keeps it out of this list.
func TestChildHostContract(t *testing.T) {
	installCardTheme(t)
	leaf := func(id string) core.Widget { return NewLabel(id, id) }
	button := func(id string) core.Widget { return NewButton(id, id) }
	menu := func(id string) core.Widget { return NewMenu(id, nil) }

	cases := []struct {
		name     string
		newHost  func() core.ChildHost
		newChild func(id string) core.Widget
	}{
		{"Accordion", func() core.ChildHost { return NewAccordion("acc", "Section") }, leaf},
		{"ButtonGroup", func() core.ChildHost { return NewButtonGroup("bg", theme.ButtonTab) }, button},
		{"Card", func() core.ChildHost { return NewCard("card") }, leaf},
		{"MenuBar", func() core.ChildHost { return NewMenuBar("mb") }, menu},
		{"NotificationList", func() core.ChildHost { return NewNotificationList("nl") }, func(id string) core.Widget { return NewNotice(id, id) }},
		{"SelectableList", func() core.ChildHost { return newContractCardList() }, leaf},
		{"Splitter", func() core.ChildHost { return NewSplitter("sp", SplitterHorizontal) }, leaf},
		{"StackedWidget", func() core.ChildHost { return NewStackedWidget("st") }, leaf},
		{"Stepper", func() core.ChildHost { return NewStepper("step") }, leaf},
		{"TabView", func() core.ChildHost { return NewTabView("tv") }, leaf},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.AssertChildHostContract(t, tc.newHost(), tc.newChild)
		})
	}
}

// newContractCardList builds the only SelectableList shape that hosts children:
// the Card indicator, whose option tiles embed widgets. A Ring or Segmented list
// has no content slot and takes no children at all.
func newContractCardList() *SelectableList {
	s := NewSelectableList("sl", []string{"one", "two"})
	s.Indicator = SelectableIndicatorCard
	return s
}
