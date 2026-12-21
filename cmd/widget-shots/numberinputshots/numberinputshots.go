// Package numberinputshots provides NumberInput widget shot factories
// shared by the widget-shots binary (which renders each Shot to a PNG)
// and by the inputs state-assertion tests (which build the same
// widget and inspect its observable state without rendering).
//
// Mirrors the cmd/widget-shots/treeshots layout: a single Shot struct
// with a factory, dimensions, human-facing Desc, and Expect lines that
// gen_review writes into docs/notes/numberinput-verification.md.
package numberinputshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one NumberInput variant.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.NumberInput
	Desc   string
	Expect string
}

// MakeWidget converts the factory's *inputs.NumberInput into a core.Widget
// so the widget-shots binary can render through its shared render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every NumberInput shot in stable order. The widget-shots
// binary appends these to its shots slice; the state-assertion suite
// iterates over the same slice.
func All() []Shot {
	return []Shot{
		// ── Value display ───────────────────────────────────────────────
		shotDefault(),
		shotPositive(),
		shotNegative(),

		// ── Bounds / clamping ───────────────────────────────────────────
		shotWithMinMax(),
		shotAtMin(),
		shotAtMax(),

		// ── Step / decimals / digits ────────────────────────────────────
		shotWithStep(),
		shotWithDecimals(),
		shotDigitsNarrow(),
		shotDigitsWide(),

		// ── Validation / supporting text ────────────────────────────────
		shotError(),
		shotErrorCustomText(),
		shotErrorDerivedText(),
		shotWithHelperText(),

		// ── Style variants ──────────────────────────────────────────────
		shotAdornmentStyle(),
		shotSpinnerStyle(),
		shotSpinnerStyleAtMax(),
		shotWithLabel(),
		shotWithLabelRequired(),
		shotVariantOutlined(),

		// ── States & extras (MUI parity) ────────────────────────────────
		shotDisabled(),
		shotReadOnly(),
		shotSizeSmall(),
		shotWithPrefix(),
	}
}

// ── shot factories ────────────────────────────────────────────────────────

func shotDefault() Shot {
	return Shot{
		Name: "numberinput-default", W: 280, H: 100,
		Desc:   "Default NumberInput (NumberInputPlain): Label='Number', Value=0, no stepper affordance — a bare numeric text field. Outlined field (the default).",
		Expect: "Outlined field (the default) with the 'Number' label floated into the top border notch. Value '0' right-justified inside the field. No +/- column or chevrons; the field reads as an ordinary outlined TextField.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("default")
			n.SetLabel("Number")
			return n
		},
	}
}

func shotPositive() Shot {
	return Shot{
		Name: "numberinput-positive", W: 280, H: 100,
		Desc:   "Value=42, unbounded.",
		Expect: "Value field reads '42'; both spinner buttons enabled (unbounded range).",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("positive")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetValue(42)
			return n
		},
	}
}

func shotNegative() Shot {
	return Shot{
		Name: "numberinput-negative", W: 280, H: 100,
		Desc:   "Value=-7, unbounded — verifies the minus sign renders inside the value field.",
		Expect: "Value field reads '-7'; both spinner buttons enabled.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("negative")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetValue(-7)
			return n
		},
	}
}

func shotWithMinMax() Shot {
	return Shot{
		Name: "numberinput-with-min-max", W: 280, H: 100,
		Desc:   "Min=0, Max=100, Value=50 (mid-range). Spinners stay enabled.",
		Expect: "Value field reads '50'; both spinners enabled (Value is strictly between Min and Max).",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("with-min-max")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetRange(0, 100)
			n.SetValue(50)
			return n
		},
	}
}

func shotAtMin() Shot {
	return Shot{
		Name: "numberinput-at-min", W: 280, H: 100,
		Desc:   "Value pinned to Min=0 (range [0,100]) — '−' button must render disabled.",
		Expect: "Value field reads '0'; '−' button border + glyph at reduced opacity (disabled); '+' button enabled.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("at-min")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetRange(0, 100)
			n.SetValue(0)
			return n
		},
	}
}

func shotAtMax() Shot {
	return Shot{
		Name: "numberinput-at-max", W: 280, H: 100,
		Desc:   "Value pinned to Max=100 (range [0,100]) — '+' button must render disabled.",
		Expect: "Value field reads '100'; '+' button border + glyph at reduced opacity (disabled); '−' button enabled.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("at-max")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetRange(0, 100)
			n.SetValue(100)
			return n
		},
	}
}

func shotWithStep() Shot {
	return Shot{
		Name: "numberinput-with-step", W: 280, H: 100,
		Desc:   "Step=5, Value=15 (plain default). Arrow-up while focused would move to 20.",
		Expect: "Value field reads '15'; visually identical to default (plain, no stepper); Step is observable via the state assertion (tt.Step == 5).",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("with-step")
			n.Step = 5
			n.SetValue(15)
			return n
		},
	}
}

func shotWithDecimals() Shot {
	return Shot{
		Name: "numberinput-decimals", W: 280, H: 100,
		Desc:   "Decimals=2, Value=3.14, Step=0.01 — float inputs.",
		Expect: "Value field reads '3.14' (two decimal places), wider to fit four characters with leading digit.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("decimals")
			n.Decimals = 2
			n.Step = 0.01
			n.Digits = 4
			n.SetValue(3.14)
			return n
		},
	}
}

func shotDigitsNarrow() Shot {
	return Shot{
		Name: "numberinput-digits-narrow", W: 280, H: 100,
		Desc:   "Digits=1 — narrowest sensible capacity. Tests the field doesn't collapse below readability.",
		Expect: "Value field is noticeably narrower than the default; still wide enough to comfortably render a single digit ('5') with its horizontal padding.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("digits-narrow")
			n.Digits = 1
			n.SetValue(5)
			return n
		},
	}
}

func shotDigitsWide() Shot {
	return Shot{
		Name: "numberinput-digits-wide", W: 280, H: 100,
		Desc:   "Digits=8 — wide capacity, useful for currency or counters.",
		Expect: "Value field is significantly wider than default; reads '12345678' fully inside the field with no clipping.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("digits-wide")
			n.Digits = 8
			n.SetValue(12345678)
			return n
		},
	}
}

func shotError() Shot {
	return Shot{
		Name: "numberinput-error", W: 280, H: 100,
		Desc:   "Outlined field (the default) with Error=true and no ErrorText and no bounds (so derived text is empty).",
		Expect: "Value field outline rendered in the Error tone (red, 2px); no supporting-text row beneath (ErrorText is empty and no bounds to derive a message from).",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("error")
			n.SetValue(42)
			n.SetError(true)
			return n
		},
	}
}

func shotErrorCustomText() Shot {
	return Shot{
		Name: "numberinput-error-custom-text", W: 280, H: 100,
		Desc:   "Outlined field (the default) with Error=true and a caller-supplied ErrorText.",
		Expect: "Red Error outline; supporting-text row beneath reads the custom message 'Required for shipping calculation' in the Error tone.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("error-custom")
			n.SetValue(0)
			n.SetErrorText("Required for shipping calculation")
			n.SetError(true)
			return n
		},
	}
}

func shotErrorDerivedText() Shot {
	return Shot{
		Name: "numberinput-error-derived-text", W: 280, H: 100,
		Desc:   "Outlined field (the default) with Error=true, bounds [0,10] and no explicit ErrorText — auto-derived message.",
		Expect: "Red Error outline; supporting-text row reads 'Must be between 0 and 10' in the Error tone.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("error-derived")
			n.SetRange(0, 10)
			n.SetValue(5) // need to set Value before Error so the SetError trigger fires after bounds
			n.SetError(true)
			return n
		},
	}
}

func shotAdornmentStyle() Shot {
	return Shot{
		Name: "numberinput-adornment-style", W: 280, H: 100,
		Desc:   "Outlined field (the default) with SpinnerStyle=NumberInputAdornment: +/- chevrons stacked inside the field's right edge (MUI 'NumberField' pattern). No longer the default — opt in where stepping is the primary interaction.",
		Expect: "Single outlined field (the default) reading '5'; stacked ▲/▼ chevrons inside the right edge, separated from the value by a vertical divider line.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("adornment-style")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetValue(5)
			return n
		},
	}
}

func shotSpinnerStyle() Shot {
	return Shot{
		Name: "numberinput-spinner-style", W: 280, H: 100,
		Desc:   "Outlined field (the default) with SpinnerStyle=NumberInputSpinner: square '−' and '+' buttons flanking the outlined value field (MUI 'NumberSpinner' pattern).",
		Expect: "Three flush-touching segments: square '−' button | outlined value field reading '5' | square '+' button. All share one outlined frame with no internal seam.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("spinner-style")
			n.SetSpinnerStyle(inputs.NumberInputSpinner)
			n.SetValue(5)
			return n
		},
	}
}

func shotSpinnerStyleAtMax() Shot {
	return Shot{
		Name: "numberinput-spinner-style-at-max", W: 280, H: 100,
		Desc:   "SpinnerStyle=NumberInputSpinner at Max=10 — '+' button disabled.",
		Expect: "Spinner layout with the right '+' button at reduced opacity; '−' stays enabled.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("spinner-style-max")
			n.SetSpinnerStyle(inputs.NumberInputSpinner)
			n.SetRange(0, 10)
			n.SetValue(10)
			return n
		},
	}
}

func shotWithLabel() Shot {
	return Shot{
		Name: "numberinput-with-label", W: 280, H: 100,
		Desc:   "Outlined field (the default) with default Adornment style and a floating label ('Quantity').",
		Expect: "Outlined field (the default) with stacked +/- inside the right edge AND a 'Quantity' label floated into the top border notch.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("with-label")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetLabel("Quantity")
			n.SetValue(3)
			return n
		},
	}
}

func shotWithLabelRequired() Shot {
	return Shot{
		Name: "numberinput-with-label-required", W: 280, H: 100,
		Desc:   "Outlined field (the default) with default Adornment style, a floating label and Required=true (asterisk on label).",
		Expect: "'Age' label floated into the top border notch with a red '*' appended; stacked +/- inside the right edge.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("with-label-required")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetLabel("Age")
			n.SetRequired(true)
			n.SetValue(0)
			return n
		},
	}
}

func shotWithHelperText() Shot {
	return Shot{
		Name: "numberinput-with-helper", W: 280, H: 100,
		Desc:   "Outlined field (the default) with Error=false and HelperText shown beneath the field.",
		Expect: "Field outline normal (not red); supporting-text row reads 'Pick a value between 0 and 100' in OnSurfaceVariant (muted) tone.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("helper")
			n.SetRange(0, 100)
			n.SetValue(25)
			n.SetHelperText("Pick a value between 0 and 100")
			return n
		},
	}
}

func shotDisabled() Shot {
	return Shot{
		Name: "numberinput-disabled", W: 280, H: 100,
		Desc:   "Outlined field (the default) with Disabled=true — the whole control is non-interactive.",
		Expect: "Transparent body with a dimmed outline, value '42' and label 'Quantity' at the disabled tone. No chevron column: the steppers hide when no step can act, so the value runs to the padding. No state-layer on hover; clicks / wheel / arrow keys are no-ops.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("disabled")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetLabel("Quantity")
			n.SetValue(42)
			n.SetEnabled(false)
			return n
		},
	}
}

func shotReadOnly() Shot {
	return Shot{
		Name: "numberinput-readonly", W: 280, H: 100,
		Desc:   "Outlined field (the default) with ReadOnly=true — faint OutlineVariant ring with a full-strength value; every value-mutating interaction is suppressed.",
		Expect: "Faint OutlineVariant outline with value '7' and label 'Quantity' at full strength. No chevron column: read-only users cannot step, so the steppers hide and the value runs to the padding. Typing, wheel, arrow keys are no-ops.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("readonly")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetLabel("Quantity")
			n.SetValue(7)
			n.SetReadOnly(true)
			return n
		},
	}
}

func shotSizeSmall() Shot {
	return Shot{
		Name: "numberinput-size-small", W: 280, H: 100,
		Desc:   "Outlined field (the default) at Size=Small — the 24px dense box (M3 / MUI small TextField).",
		Expect: "Outlined field (the default) with the value '5' and the +/- chevrons fitted into the denser 24px row.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("size-small")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetSize(theme.TextInputSizeSmall)
			n.SetValue(5)
			return n
		},
	}
}

func shotVariantOutlined() Shot {
	return Shot{
		Name: "numberinput-variant-outlined", W: 280, H: 100,
		Desc:   "Variant=Outlined — MUI Outlined-style full border with the label notched into the top border.",
		Expect: "Outlined field with a full rectangular border and the 'Quantity' label notched into the top border; value '17' inside.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("variant-outlined")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetLabel("Quantity")
			n.SetValue(17)
			n.SetVariant(theme.TextInputOutlined)
			return n
		},
	}
}

func shotWithPrefix() Shot {
	return Shot{
		Name: "numberinput-with-prefix", W: 280, H: 100,
		Desc:   "StartAdornment 'US$' prefix (MUI InputAdornment position=start).",
		Expect: "Field shows 'US$' in OnSurfaceVariant (muted) immediately before the value '199', with the +/- chevrons still flush to the right edge.",
		Make: func() *inputs.NumberInput {
			n := inputs.NewNumberInput("with-prefix")
			n.SetSpinnerStyle(inputs.NumberInputAdornment)
			n.SetPrefix("US$")
			n.SetValue(199)
			return n
		},
	}
}
