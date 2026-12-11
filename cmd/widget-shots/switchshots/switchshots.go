// Package switchshots provides Switch-variant ButtonGroup shot factories
// shared by the widget-shots binary and any inputs state-assertion
// tests. Covers the multi-state switch states: off selected, on selected,
// none selected (the AllowNone rest state), and disabled.
package switchshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// Shot describes one Switch-variant shot. Make returns the configured widget
// as a core.Widget so state tests can type-assert back to *inputs.ButtonGroup.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Switch shot in stable order.
func All() []Shot {
	return []Shot{
		shotOff(),
		shotOn(),
		shotNone(),
		shotDisabled(),
	}
}

func shotOff() Shot {
	return Shot{
		Name: "switch-off", W: 220, H: 80,
		Desc:   "Switch group with the Off segment selected.",
		Expect: "A pill track with a Primary hairline; the Off segment carries the thumb (white pill), On paints a dim label on the bare track.",
		Make: func() core.Widget {
			g := inputs.NewSwitchGroup("s", "Off", "On")
			g.SetSwitchOn(false)
			return g
		},
	}
}

func shotOn() Shot {
	return Shot{
		Name: "switch-on", W: 220, H: 80,
		Desc:   "Switch group with the On segment selected.",
		Expect: "A pill track with a Primary hairline; the On segment carries the thumb (white pill), Off paints a dim label on the bare track.",
		Make: func() core.Widget {
			g := inputs.NewSwitchGroup("s", "Off", "On")
			g.SetSwitchOn(true)
			return g
		},
	}
}

func shotNone() Shot {
	return Shot{
		Name: "switch-none", W: 220, H: 80,
		Desc:   "Switch group at rest with no selection (the AllowNone state).",
		Expect: "A pill track with a Primary hairline and no thumb — both segments paint dim labels on the bare track.",
		Make: func() core.Widget {
			g := inputs.NewSwitchGroup("s", "Off", "On")
			g.AllowNone = true
			g.SetActive(-1)
			return g
		},
	}
}

func shotDisabled() Shot {
	return Shot{
		Name: "switch-disabled", W: 220, H: 80,
		Desc:   "Switch group with On selected and the whole rail disabled.",
		Expect: "Same pill track and thumb as switch-on but everything paints dimmed, including the Primary hairline; no interaction cue.",
		Make: func() core.Widget {
			g := inputs.NewSwitchGroup("s", "Off", "On")
			g.SetSwitchOn(true)
			g.SetEnabled(false)
			return g
		},
	}
}
