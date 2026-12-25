// Package accessshots provides the six access-read shots: each shows one
// toggle widget at write and at read side by side.
package accessshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one access-read scene.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// All returns every access-read shot in stable order.
func All() []Shot {
	return []Shot{
		{
			Name: "access-checkbox", W: 520, H: 120,
			Desc:   "Checkbox at write (left) and at read (right).",
			Expect: "Both show the checked mark at full strength; the read one has no hover or state layer.",
			Make: func() core.Widget {
				row := inputs.NewContainer("access-checkbox-row")
				row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
				w := inputs.NewCheckbox("access-checkbox-write", []string{"Enabled"})
				w.SetChecked(true)
				row.AddChild(w)
				r := inputs.NewCheckbox("access-checkbox-read", []string{"Enabled"})
				r.SetChecked(true)
				r.SetAccess(core.AccessRead)
				row.AddChild(r)
				return row
			},
		},
		{
			Name: "access-radio", W: 520, H: 120,
			Desc:   "RadioButton at write (left) and at read (right).",
			Expect: "Both show the selected ring and dot at full strength; the read one has no hover or state layer.",
			Make: func() core.Widget {
				row := inputs.NewContainer("access-radio-row")
				row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
				w := inputs.NewRadioButton("access-radio-write", []string{"One", "Two"})
				w.SetValue("Two")
				row.AddChild(w)
				r := inputs.NewRadioButton("access-radio-read", []string{"One", "Two"})
				r.SetValue("Two")
				r.SetAccess(core.AccessRead)
				row.AddChild(r)
				return row
			},
		},
		{
			Name: "access-slider", W: 560, H: 120,
			Desc:   "Slider at write (left) and at read (right).",
			Expect: "Both show the filled track and value label; the read one draws no thumb.",
			Make: func() core.Widget {
				row := inputs.NewContainer("access-slider-row")
				row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
				w := inputs.NewSlider("access-slider-write")
				w.Min, w.Max = 0, 100
				w.SetValue(40)
				w.ValueLabelDisplay = inputs.SliderValueLabelOn
				row.AddChild(w)
				r := inputs.NewSlider("access-slider-read")
				r.Min, r.Max = 0, 100
				r.SetValue(40)
				r.ValueLabelDisplay = inputs.SliderValueLabelOn
				r.SetAccess(core.AccessRead)
				row.AddChild(r)
				return row
			},
		},
		{
			Name: "access-buttongroup", W: 560, H: 120,
			Desc:   "Segmented ButtonGroup at write (left) and at read (right).",
			Expect: "Both show the selected segment at full strength; the read one has no hover or press layer.",
			Make: func() core.Widget {
				row := inputs.NewContainer("access-buttongroup-row")
				row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
				w := inputs.NewSegmentedGroup("access-buttongroup-write", "One", "Two")
				w.Select(1)
				row.AddChild(w)
				r := inputs.NewSegmentedGroup("access-buttongroup-read", "One", "Two")
				r.Select(1)
				r.SetAccess(core.AccessRead)
				row.AddChild(r)
				return row
			},
		},
		{
			Name: "access-dropdown", W: 560, H: 120,
			Desc:   "ComboBox (Dropdown) at write (left) and at read (right).",
			Expect: "Both show the selected option at full strength; the read one has the faint OutlineVariant ring and no chevron.",
			Make: func() core.Widget {
				row := inputs.NewContainer("access-dropdown-row")
				row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
				w := inputs.NewComboBox("access-dropdown-write", []string{"Alpha", "Beta", "Gamma"})
				w.SetSelected(1, true)
				row.AddChild(w)
				r := inputs.NewComboBox("access-dropdown-read", []string{"Alpha", "Beta", "Gamma"})
				r.SetSelected(1, true)
				r.SetAccess(core.AccessRead)
				row.AddChild(r)
				return row
			},
		},
		{
			Name: "access-icondropdown", W: 300, H: 120,
			Desc:   "IconDropdown at write (left) and at read (right).",
			Expect: "Both show the selected icon at full strength; the read one has the faint OutlineVariant ring.",
			Make: func() core.Widget {
				row := inputs.NewContainer("access-icondropdown-row")
				row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
				w := inputs.NewIconDropdown("access-icondropdown-write")
				w.AddOption(inputs.IconDropdownOption{Icon: "home", Label: "Home"})
				w.AddOption(inputs.IconDropdownOption{Icon: "settings", Label: "Settings"})
				row.AddChild(w)
				r := inputs.NewIconDropdown("access-icondropdown-read")
				r.AddOption(inputs.IconDropdownOption{Icon: "home", Label: "Home"})
				r.AddOption(inputs.IconDropdownOption{Icon: "settings", Label: "Settings"})
				r.SetAccess(core.AccessRead)
				row.AddChild(r)
				return row
			},
		},
	}
}
