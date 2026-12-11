// Package comboboxshots provides ComboBox (MUI Select) widget shot
// factories shared by the widget-shots binary (which renders each Shot
// to a PNG) and by the inputs state-assertion tests (which build
// the same widget and inspect its observable state without rendering).
//
// Mirrors the cmd/widget-shots/numberinputshots layout: a single Shot
// struct with a factory, dimensions, human-facing Desc, and Expect lines
// that the verification doc reads back to a human reviewer.
package comboboxshots

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

const shotW, shotH = 360, 1280

// Shot describes one ComboBox variant.
type Shot struct {
	Name   string
	W, H   int
	Top    bool
	Make   func() *inputs.ComboBox
	Desc   string
	Expect string
}

// MakeWidget converts the factory's *inputs.ComboBox into a core.Widget
// so the widget-shots binary can render through its shared render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every ComboBox shot in stable order. The widget-shots
// binary appends these to its shots slice; the state-assertion suite
// iterates over the same slice.
func All() []Shot {
	return []Shot{
		// Single-select: trigger states
		shotClosedDefault(),
		shotClosedWithSelection(),
		shotClosedNothingSelected(),
		shotOpenSingle(),
		shotOpenWithSelection(),

		// Multi-select
		shotMultiClosedEmpty(),
		shotMultiClosedSeveral(),
		shotMultiOpen(),
		shotMultiOpenAllPicked(),

		// Chip adornment
		shotChipIcon(),
		shotChipText(),
		shotChipIconAndText(),

		// Option order
		shotSortedDefault(),
		shotSortOff(),

		// GroupBy
		shotGrouped(),
		shotGroupedOpen(),

		// RenderValue
		shotRenderValueCount(),

		// Trigger variants inherited from TextInput
		shotVariantFilled(),
		shotVariantOutlined(),
		shotLabelAndPlaceholder(),

		// Sizes
		shotSizeSmall(),
		shotSmallLabelValue(),

		// Disabled / ReadOnly / Error / Required / Focused-empty
		shotDisabled(),
		shotReadOnly(),
		shotError(),
		shotRequired(),
		shotFocusedEmpty(),

		// Long list — scrollbar visible when open
		shotOpenScrolling(),

		// Empty option list
		shotEmpty(),
	}
}

// ── shot factories ────────────────────────────────────────────────────────

func shotClosedDefault() Shot {
	return Shot{
		Name: "combobox-closed-default", W: shotW, H: shotH,
		Desc:   "Default single-select, collapsed, Selected=0 — with a floating label and helper text (the standard MUI Select chrome).",
		Expect: "Outlined trigger (the default) with 'Fruit' label floated into the top border notch, 'Apple' as the value, trailing down-chevron. Helper text 'Pick one' below the field in OnSurfaceVariant.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("closed-default", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().SetHelperText("Pick one")
			return cb
		},
	}
}

func shotClosedWithSelection() Shot {
	return Shot{
		Name: "combobox-closed-selected", W: shotW, H: shotH,
		Desc:   "Single-select with a non-first option chosen (Selected=2).",
		Expect: "Outlined trigger (the default) reading 'Cherry'; down-chevron at the right edge; no dropdown.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("closed-selected", []string{"Apple", "Banana", "Cherry"})
			cb.Selected = 2
			return cb
		},
	}
}

func shotClosedNothingSelected() Shot {
	return Shot{
		Name: "combobox-closed-empty-selection", W: shotW, H: shotH,
		Desc:   "Single-select with Selected=-1 (nothing chosen) and a label. The label sits in the value area as a MUI-style placeholder.",
		Expect: "Outlined trigger (the default) with 'Fruit' (the label) sitting in the value area (in OnSurfaceVariant idle tone) since nothing is selected; down-chevron at the right edge; helper text 'Pick one' below.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("closed-empty-sel", []string{"Apple", "Banana", "Cherry"})
			cb.Selected = -1
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().SetHelperText("Pick one")
			return cb
		},
	}
}

func shotOpenSingle() Shot {
	return Shot{
		Name: "combobox-open", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default), single-select dropdown expanded with Selected=0.",
		Expect: "Outlined trigger (the default) with up-chevron at the right edge sits flush against a menu paper below so the two read as one connected control. Paper contains 'Apple' (selected overlay), 'Banana', 'Cherry'.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("open", []string{"Apple", "Banana", "Cherry"})
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotOpenWithSelection() Shot {
	return Shot{
		Name: "combobox-open-selected", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default), open dropdown, Selected=1, hot row tracking Selected.",
		Expect: "Outlined trigger (the default) open with 'Banana' in the value area; dropdown paper below with 'Banana' row highlighted as selected; up-chevron at the trigger's right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("open-selected", []string{"Apple", "Banana", "Cherry"})
			cb.Selected = 1
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotMultiClosedEmpty() Shot {
	return Shot{
		Name: "combobox-multi-closed-empty", W: shotW, H: shotH,
		Desc:   "Multiple=true, nothing picked yet — label sits in the value area (placeholder-style) like the single-select empty state.",
		Expect: "Outlined trigger (the default) with 'Colors' label in the value area, down-chevron, and 'Pick any' helper text below.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("multi-closed-empty", []string{"Red", "Green", "Blue"})
			cb.Multiple = true
			cb.Trigger().SetLabel("Colors")
			cb.Trigger().SetHelperText("Pick any")
			return cb
		},
	}
}

func shotMultiClosedSeveral() Shot {
	return Shot{
		Name: "combobox-multi-closed-several", W: shotW, H: shotH,
		Desc:   "Multiple=true with three picks — trigger summarises them as a comma-joined list.",
		Expect: "Outlined trigger (the default) reading 'Red, Green, Blue' (comma-joined). Down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("multi-closed-several", []string{"Red", "Green", "Blue", "Yellow"})
			cb.Multiple = true
			cb.SetSelected(0, true)
			cb.SetSelected(1, true)
			cb.SetSelected(2, true)
			return cb
		},
	}
}

func shotMultiOpen() Shot {
	return Shot{
		Name: "combobox-multi-open", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default), Multiple=true, open, two picks (Red + Blue) — checked rows show a leading checkbox cell.",
		Expect: "Outlined trigger (the default) open with 'Red, Blue' in the value area; dropdown paper sits flush against the trigger's bottom edge. Each row carries an M3 checkbox cell (Primary-filled with OnPrimary check when picked). 'Red' and 'Blue' checked + selected overlay; 'Green' shows an empty box.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("multi-open", []string{"Red", "Green", "Blue"})
			cb.Multiple = true
			cb.SetSelected(0, true)
			cb.SetSelected(2, true)
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotMultiOpenAllPicked() Shot {
	return Shot{
		Name: "combobox-multi-open-all", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default), Multiple=true, every option picked — every dropdown row shows a filled checkbox cell.",
		Expect: "Outlined trigger (the default) reading 'Red, Green, Blue'; every dropdown row shows a leading Primary-filled checkbox plus the selected overlay.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("multi-open-all", []string{"Red", "Green", "Blue"})
			cb.Multiple = true
			for i := 0; i < 3; i++ {
				cb.SetSelected(i, true)
			}
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotChipIcon() Shot {
	return Shot{
		Name: "combobox-chip-icon", W: shotW, H: shotH,
		Desc:   "Outlined trigger (the default) with a leading ComboChip holding an icon (no text) — purpose-at-a-glance affordance.",
		Expect: "Outlined trigger (the default) with a small rounded pill on the left holding a 'star' icon, then the value 'Apple' to its right, then the down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("chip-icon", []string{"Apple", "Banana", "Cherry"})
			cb.Chips = []inputs.ComboChip{{IconName: theme.IconStar}}
			return cb
		},
	}
}

func shotChipText() Shot {
	return Shot{
		Name: "combobox-chip-text", W: shotW, H: shotH,
		Desc:   "Multi-select with ChipDisplay=true — each picked option renders as a chip pill inside the trigger (MUI's renderValue=Chip pattern).",
		Expect: "Outlined trigger (the default) with three chip pills ('Red', 'Green', 'Blue') filling the value area, down-chevron at the right edge; helper text 'Pick any' below. No comma-joined value text — the chips ARE the value inputs.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("chip-text", []string{"Red", "Green", "Blue", "Yellow"})
			cb.Multiple = true
			cb.ChipDisplay = true
			cb.SetSelected(0, true)
			cb.SetSelected(1, true)
			cb.SetSelected(2, true)
			cb.Trigger().SetLabel("Colors")
			cb.Trigger().SetHelperText("Pick any")
			return cb
		},
	}
}

func shotChipIconAndText() Shot {
	return Shot{
		Name: "combobox-chip-icon-text", W: shotW, H: shotH,
		Desc:   "Outlined trigger (the default) with a ComboChip holding both an icon and text.",
		Expect: "Outlined trigger (the default) with a left-side pill showing a 'home' icon followed by 'house' text, then the value 'Apple', then the down-chevron.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("chip-icon-text", []string{"Apple", "Banana", "Cherry"})
			cb.Chips = []inputs.ComboChip{{IconName: theme.IconHome, Text: "house"}}
			return cb
		},
	}
}

func shotSortedDefault() Shot {
	return Shot{
		Name: "combobox-sorted-default", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default); default option order: SortOptions is on, so an unordered option list is listed alphabetically by label.",
		Expect: "Outlined trigger (the default) with open paper listing 'Almond', 'Pecan', 'Walnut' — alphabetical, not the supplied Walnut/Almond/Pecan order. The trigger still shows 'Walnut': sorting reorders rows, not the option list, so Walnut is option 0 either way.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("sorted-default", []string{"Walnut", "Almond", "Pecan"})
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotSortOff() Shot {
	return Shot{
		Name: "combobox-sort-off", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default) with SortOptions off — the opt-out for a list whose supplied order carries meaning (severity here).",
		Expect: "Outlined trigger (the default) with open paper listing 'Low', 'Medium', 'High' in that supplied order (sorted it would read High, Low, Medium). 'Low' carries the selected overlay.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("sort-off", []string{"Low", "Medium", "High"})
			cb.SortOptions = false
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotGrouped() Shot {
	return Shot{
		Name: "combobox-grouped-closed", W: shotW, H: shotH,
		Desc:   "GroupBy callback set; closed — trigger ignores groups and just shows the value.",
		Expect: "Outlined trigger (the default) reading 'apple'; down-chevron at the right edge. Group headers are a dropdown-only concern and not visible here.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("grouped-closed", []string{"apple", "apricot", "banana", "blueberry"})
			cb.GroupBy = groupByFirstLetter
			return cb
		},
	}
}

func shotGroupedOpen() Shot {
	return Shot{
		Name: "combobox-grouped-open", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default) with GroupBy splitting the options into two sticky-style headers ('A', 'B') with two options each.",
		Expect: "Outlined trigger (the default) open over a menu paper whose body interleaves: header 'A', rows 'apple' + 'apricot', header 'B', rows 'banana' + 'blueberry'. Headers render in OnSurfaceVariant; options in OnSurface. 'apple' (Selected=0) carries the selected overlay.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("grouped-open", []string{"apple", "apricot", "banana", "blueberry"})
			cb.GroupBy = groupByFirstLetter
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotRenderValueCount() Shot {
	return Shot{
		Name: "combobox-render-value", W: shotW, H: shotH,
		Desc:   "Multiple=true with a RenderValue that summarises the pick count instead of joining values.",
		Expect: "Outlined trigger (the default) reading '2 selected' instead of the default 'Red, Blue' join; down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("render-value", []string{"Red", "Green", "Blue"})
			cb.Multiple = true
			cb.SetSelected(0, true)
			cb.SetSelected(2, true)
			cb.RenderValue = func(sel []int) string {
				return fmt.Sprintf("%d selected", len(sel))
			}
			return cb
		},
	}
}

func shotVariantFilled() Shot {
	return Shot{
		Name: "combobox-variant-filled", W: shotW, H: shotH,
		Desc:   "Trigger.Variant=Filled — MUI Filled-style background fill + bottom underline.",
		Expect: "Trigger with a tinted (SurfaceHighest) fill and a bottom underline rather than a full outline; value 'Apple' inside; down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("variant-filled", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetVariant(theme.TextInputFilled)
			return cb
		},
	}
}

func shotVariantOutlined() Shot {
	return Shot{
		Name: "combobox-variant-outlined", W: shotW, H: shotH,
		Desc:   "Trigger.Variant=Outlined — MUI Outlined-style full border with the label notched into the top border.",
		Expect: "Outlined trigger with a full rectangular border and 'Email' label notched into the top border; value 'Apple' inside; down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("variant-outlined", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetLabel("Email")
			cb.Trigger().SetVariant(theme.TextInputOutlined)
			return cb
		},
	}
}

func shotLabelAndPlaceholder() Shot {
	return Shot{
		Name: "combobox-label-placeholder", W: shotW, H: shotH,
		Desc:   "Outlined trigger (the default) with BOTH a Label and a Placeholder, nothing selected (Selected=-1). The label floats into the notch when a placeholder is set (MUI parity), so it never paints over the placeholder.",
		Expect: "Outlined trigger (the default) with 'Server Table' floated into the top border notch and 'Select a table' shown as the placeholder in the value area — the two must NOT be painted on top of each other. Down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("label-placeholder", []string{"users", "orders", "products"})
			cb.Selected = -1
			cb.Trigger().SetLabel("Server Table")
			cb.Trigger().SetPlaceholder("Select a table")
			return cb
		},
	}
}

func shotSmallLabelValue() Shot {
	return Shot{
		Name: "combobox-small-label-value", W: shotW, H: shotH,
		Desc:   "Outlined trigger (the default) at Size=Small WITH a Label AND a selected value — the 24px dense box with the label floated into the notch, so the value never paints on top of it.",
		Expect: "Dense Outlined trigger (the default) with 'Category' floated into the top border notch and the value 'None' on the value row — the two must NOT overlap. Down-chevron at the right edge, 24px box.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("small-label-value", []string{"None", "bugs"})
			cb.Trigger().SetLabel("Category")
			cb.Trigger().SetSize(theme.TextInputSizeSmall)
			return cb
		},
	}
}

func shotSizeSmall() Shot {
	return Shot{
		Name: "combobox-size-small", W: shotW, H: shotH,
		Desc:   "Outlined trigger (the default) at Trigger.Size=Small — denser vertical padding (MUI dense Select).",
		Expect: "Outlined trigger (the default) with 'Apple' fitted into the dense row; down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("size-small", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetSize(theme.TextInputSizeSmall)
			return cb
		},
	}
}

func shotDisabled() Shot {
	return Shot{
		Name: "combobox-disabled", W: shotW, H: shotH,
		Desc:   "SetEnabled(false) — chrome fades, the dropdown can't be opened.",
		Expect: "Outlined trigger (the default) with 'Fruit' label and value 'Apple' rendered at the disabled tone; helper text 'Pick one' below also dimmed. No down-chevron: it cannot act, so it hides.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("disabled", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().SetHelperText("Pick one")
			cb.SetEnabled(false)
			return cb
		},
	}
}

func shotReadOnly() Shot {
	return Shot{
		Name: "combobox-readonly", W: shotW, H: shotH,
		Desc:   "SetReadOnly(true) — the frame's faint read-only ring; the value stays selectable but the dropdown can't be opened.",
		Expect: "Outlined trigger (the default) with the faint read-only outline, 'Fruit' label + 'Apple' value at full strength and the 'Pick one' helper. No down-chevron: it cannot act, so it hides.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("readonly", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().SetHelperText("Pick one")
			cb.SetReadOnly(true)
			return cb
		},
	}
}

func shotError() Shot {
	return Shot{
		Name: "combobox-error", W: shotW, H: shotH,
		Desc:   "Trigger.Error=true with ErrorText — invalid state surfaced via the field's Error styling.",
		Expect: "Outlined trigger (the default) with 'Fruit' label + 'Apple' value rendered with an Error-toned underline (Tokens.Error); below the field, error text 'Please pick a fruit' in the same Error tone.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("error", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().SetError(true)
			cb.Trigger().SetErrorText("Please pick a fruit")
			return cb
		},
	}
}

func shotFocusedEmpty() Shot {
	return Shot{
		Name: "combobox-focused-empty", W: shotW, H: shotH,
		Desc:   "Trigger marked focused (without Expanded) and Selected=-1 — shows the active-state chrome alone, no dropdown.",
		Expect: "Outlined trigger (the default) with a Primary-toned 2px outline and label 'Fruit' floated into the top border notch; value area empty; down-chevron at the right edge; helper text 'Pick one' below.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("focused-empty", []string{"Apple", "Banana", "Cherry"})
			cb.Selected = -1
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().SetHelperText("Pick one")
			cb.Trigger().SetFocused(true)
			return cb
		},
	}
}

func shotRequired() Shot {
	return Shot{
		Name: "combobox-required", W: shotW, H: shotH,
		Desc:   "Trigger.Required=true — appends an Error-toned asterisk to the floated label.",
		Expect: "Outlined trigger (the default) with label 'Fruit *' (asterisk in Error tone), value 'Apple', down-chevron, helper text 'Required' below.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("required", []string{"Apple", "Banana", "Cherry"})
			cb.Trigger().SetLabel("Fruit")
			cb.Trigger().Required = true
			cb.Trigger().SetHelperText("Required")
			return cb
		},
	}
}

func shotOpenScrolling() Shot {
	return Shot{
		Name: "combobox-open-scrolling", W: shotW, H: shotH, Top: true,
		Desc:   "Outlined trigger (the default) with an open dropdown of 30 options — the paper caps height and a scrollbar appears on the right edge.",
		Expect: "Outlined trigger (the default) open over a menu paper showing the top slice of the option list; a slim scrollbar track on the right edge of the paper with a thumb near the top.",
		Make: func() *inputs.ComboBox {
			opts := make([]string, 30)
			for i := range opts {
				opts[i] = fmt.Sprintf("Option %02d", i+1)
			}
			cb := inputs.NewComboBox("open-scrolling", opts)
			cb.SetExpanded(true)
			return cb
		},
	}
}

func shotEmpty() Shot {
	return Shot{
		Name: "combobox-empty", W: shotW, H: shotH,
		Desc:   "Empty Options slice + Selected=-1 — the trigger still renders the label as a placeholder so callers know what the combobox is for even when there's nothing to pick.",
		Expect: "Outlined trigger (the default) with 'Fruit' label sitting in the value area (idle placeholder position) and the down-chevron at the right edge.",
		Make: func() *inputs.ComboBox {
			cb := inputs.NewComboBox("empty", nil)
			cb.Selected = -1
			cb.Trigger().SetLabel("Fruit")
			return cb
		},
	}
}

// groupByFirstLetter returns the upper-case first letter of v as the
// group key. Shared by the grouped shots so the dropdown body height
// computation stays in lockstep with the test fixture.
func groupByFirstLetter(_ int, v string) string {
	if v == "" {
		return ""
	}
	return strings.ToUpper(v[:1])
}
