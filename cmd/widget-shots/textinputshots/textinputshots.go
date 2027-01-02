// Package textinputshots provides TextInput widget shot factories shared
// by the widget-shots binary (which renders each Shot to a PNG) and by
// the inputs state-assertion tests (which build the same widget
// and inspect its observable state without rendering).
//
// Mirrors the cmd/widget-shots/numberinputshots layout: a single Shot
// struct with a factory, dimensions, human-facing Desc, and Expect lines
// that the verification doc reads back to a human reviewer.
package textinputshots

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one TextInput variant.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.TextInput
	Desc   string
	Expect string
}

// MakeWidget converts the factory's *inputs.TextInput into a core.Widget
// so the widget-shots binary can render through its shared render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every TextInput shot in stable order. The widget-shots
// binary appends these to its shots slice; the state-assertion suite
// iterates over the same slice.
func All() []Shot {
	return []Shot{
		// ── Empty / placeholder / value ─────────────────────────────────
		shotEmpty(),
		shotPlaceholder(),
		shotWithValue(),

		// ── Variants ────────────────────────────────────────────────────
		shotOutlined(),
		shotFilled(),

		// ── Sizes ───────────────────────────────────────────────────────
		shotSizeSmall(),

		// ── Labels ──────────────────────────────────────────────────────
		shotLabelIdle(),
		shotLabelFloated(),
		shotLabelRequired(),
		shotLabelFocused(),

		// ── Types ───────────────────────────────────────────────────────
		shotTypePassword(),
		shotTypeNumber(),
		shotTypeEmail(),

		// ── Supporting text ─────────────────────────────────────────────
		shotHelper(),
		shotError(),
		shotErrorText(),
		shotCounter(),

		// ── Adornments ──────────────────────────────────────────────────
		shotStartAdornment(),
		shotEndAdornment(),
		shotBothAdornments(),

		// ── States ──────────────────────────────────────────────────────
		shotDisabled(),
		shotReadOnly(),
		shotFocused(),

		// ── Multiline ───────────────────────────────────────────────────
		shotMultiline(),
		shotMultilineMinRows(),
		shotMultilineScrolled(),
		shotMultilineResizable(),
	}
}

// ── shot factories ────────────────────────────────────────────────────────

func shotEmpty() Shot {
	return Shot{
		Name: "textinput-empty", W: 320, H: 130,
		Desc:   "Bare outlined field (the default). No label, no placeholder, no value — the M3 empty state.",
		Expect: "Outlined field (the default) with no inner content. No label above; no helper below.",
		Make:   func() *inputs.TextInput { return inputs.NewTextInput("empty") },
	}
}

func shotPlaceholder() Shot {
	return Shot{
		Name: "textinput-placeholder", W: 320, H: 130,
		Desc:   "Empty field with a Placeholder ('Search products...').",
		Expect: "Outlined field (the default) with muted (OnSurfaceVariant) 'Search products...' inside, no value, no label.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("placeholder")
			t.SetPlaceholder("Search products...")
			return t
		},
	}
}

func shotWithValue() Shot {
	return Shot{
		Name: "textinput-with-value", W: 320, H: 130,
		Desc:   "Field with a value, no label, no helper.",
		Expect: "Outlined field (the default) with 'Hello world' rendered left-justified in OnSurface tone.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("withvalue")
			t.SetText("Hello world")
			return t
		},
	}
}

func shotOutlined() Shot {
	return Shot{
		Name: "textinput-variant-outlined", W: 320, H: 130,
		Desc:   "MUI Outlined variant: full rectangular border, label notched into top.",
		Expect: "Rectangular outline, 'Email' label notched into the top border, value 'billing@example.com' inside the field.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("outlined")
			t.SetVariant(theme.TextInputOutlined)
			t.SetLabel("Email")
			t.SetText("billing@example.com")
			return t
		},
	}
}

func shotFilled() Shot {
	return Shot{
		Name: "textinput-variant-filled", W: 320, H: 130,
		Desc:   "MUI Filled variant: SurfaceHighest fill + bottom underline only.",
		Expect: "Field has a grey/tinted fill (no left/right/top borders), with a bottom underline. 'Email' label sits above the value inside the fill area. Value 'user@example.com' visible.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("filled")
			t.SetVariant(theme.TextInputFilled)
			t.SetLabel("Email")
			t.SetText("user@example.com")
			return t
		},
	}
}

func shotSizeSmall() Shot {
	return Shot{
		Name: "textinput-size-small", W: 320, H: 130,
		Desc:   "Size=Small — denser vertical padding (MUI dense TextField).",
		Expect: "Outlined field (the default) at noticeably reduced height vs default (Small 24px box). 'Name' label floated into the top border notch, value 'Jane' visible.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("small")
			t.SetSize(theme.TextInputSizeSmall)
			t.SetLabel("Name")
			t.SetText("Jane")
			return t
		},
	}
}

func shotLabelIdle() Shot {
	return Shot{
		Name: "textinput-label-idle", W: 320, H: 130,
		Desc:   "Outlined field (the default) with Label set, empty, not focused — label sits IDLE inside the field at the value baseline (M3 placeholder behaviour).",
		Expect: "Outlined field (the default) with 'First name' label rendered inside the field at the text baseline (idle placeholder position). Field is empty.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("label-idle")
			t.SetLabel("First name")
			return t
		},
	}
}

func shotLabelFloated() Shot {
	return Shot{
		Name: "textinput-label-floated", W: 320, H: 130,
		Desc:   "Outlined field (the default) with Label set and a value — label is floated into the top border notch.",
		Expect: "Outlined field (the default) with 'First name' label floated into the top border notch in a smaller / floated position. Value 'Alex' visible inside the field.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("label-floated")
			t.SetLabel("First name")
			t.SetText("Alex")
			return t
		},
	}
}

func shotLabelRequired() Shot {
	return Shot{
		Name: "textinput-label-required", W: 320, H: 130,
		Desc:   "Label + Required=true — asterisk appended to the floated label.",
		Expect: "'Password' label floated into the top border notch with a red '*' appended. Value '••••' (or similar mask) visible.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("label-required")
			t.SetLabel("Password")
			t.Required = true
			t.Type = theme.TextInputTypePassword
			t.SetText("hunter2")
			return t
		},
	}
}

func shotLabelFocused() Shot {
	return Shot{
		Name: "textinput-label-focused", W: 320, H: 130,
		Desc:   "Outlined field (the default) with Label set, empty, FOCUSED — label floats even with no value (focus triggers float).",
		Expect: "Outlined field (the default) with 'Search' label floated into the top border notch. Outline drawn in Primary tone (2px). Field is empty; a caret may or may not be visible depending on blink phase.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("label-focused")
			t.SetLabel("Search")
			t.SetFocused(true)
			return t
		},
	}
}

func shotTypePassword() Shot {
	return Shot{
		Name: "textinput-type-password", W: 320, H: 130,
		Desc:   "Type=Password — every character is masked as a bullet glyph.",
		Expect: "Outlined field (the default) showing six bullet glyphs '••••••' instead of the underlying text 'hunter'.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("password")
			t.Type = theme.TextInputTypePassword
			t.SetText("hunter")
			return t
		},
	}
}

func shotTypeNumber() Shot {
	return Shot{
		Name: "textinput-type-number", W: 320, H: 130,
		Desc:   "Type=Number — filters keyboard input to digits / '.' / '-' (visually identical when populated).",
		Expect: "Outlined field (the default) showing value '12345'. (Type=Number's main effect is input filtering, which a static shot cannot demonstrate; the visual is the same as Text type.)",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("number")
			t.Type = theme.TextInputTypeNumber
			t.SetText("12345")
			return t
		},
	}
}

func shotTypeEmail() Shot {
	return Shot{
		Name: "textinput-type-email", W: 320, H: 130,
		Desc:   "Type=Email — semantic type hint for accessibility (no visual difference).",
		Expect: "Outlined field (the default) showing value 'user@example.com'. Type=Email's effect is on input method (mobile keyboards), not rendering.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("email")
			t.Type = theme.TextInputTypeEmail
			t.SetText("user@example.com")
			return t
		},
	}
}

func shotHelper() Shot {
	return Shot{
		Name: "textinput-helper", W: 320, H: 130,
		Desc:   "HelperText='8-20 characters' rendered beneath the field in OnSurfaceVariant.",
		Expect: "Outlined field (the default) with value 'mypass'; below the field a muted (OnSurfaceVariant) row reading '8-20 characters'.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("helper")
			t.SetLabel("Password")
			t.SetText("mypass")
			t.SetHelperText("8-20 characters")
			return t
		},
	}
}

func shotError() Shot {
	return Shot{
		Name: "textinput-error", W: 320, H: 130,
		Desc:   "Error=true with no ErrorText — only the underline turns red.",
		Expect: "Outlined field (the default) with the outline drawn in Error (red, 2px). No supporting-text row beneath the field.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("error")
			t.SetLabel("Email")
			t.SetText("bad@")
			t.SetError(true)
			return t
		},
	}
}

func shotErrorText() Shot {
	return Shot{
		Name: "textinput-error-text", W: 320, H: 130,
		Desc:   "Error=true with ErrorText — red underline plus an error message below.",
		Expect: "Outlined field (the default) with a red Error outline; supporting-text row beneath reads 'Enter a valid email address' in the Error tone.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("error-text")
			t.SetLabel("Email")
			t.SetText("bad@")
			t.SetError(true)
			t.SetErrorText("Enter a valid email address")
			return t
		},
	}
}

func shotCounter() Shot {
	return Shot{
		Name: "textinput-counter", W: 320, H: 130,
		Desc:   "MaxLength=20 with ShowCounter=true — character counter appears beneath the field on the right.",
		Expect: "Outlined field (the default) with value 'Hello world'; below the field, on the right, a small '11/20' counter in OnSurfaceVariant.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("counter")
			t.SetLabel("Title")
			t.SetText("Hello world")
			t.MaxLength = 20
			t.ShowCounter = true
			return t
		},
	}
}

func shotStartAdornment() Shot {
	return Shot{
		Name: "textinput-start-adornment", W: 320, H: 130,
		Desc:   "StartAdornment — a leading icon (search) inside the field's left edge.",
		Expect: "Outlined field (the default) with a small search icon inset from the left outline edge by the field's padding, vertically centered on the value row. Value 'cats' rendered to its right with a small gap.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("start-adornment")
			t.SetText("cats")
			t.SetStartAdornment(newIconAdornment(t.ID()+"_icon", theme.IconSearch))
			return t
		},
	}
}

func shotEndAdornment() Shot {
	return Shot{
		Name: "textinput-end-adornment", W: 320, H: 130,
		Desc:   "EndAdornment — a trailing icon (visibility marker) inside the field's right edge.",
		Expect: "Outlined field (the default) with value 'hunter2' and a visibility (eye) icon inset from the right outline edge by the field's padding, vertically centered on the value row. Icon fully visible with breathing room from the edge.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("end-adornment")
			t.SetText("hunter2")
			t.SetEndAdornment(newIconAdornment(t.ID()+"_eye", theme.IconVisibility))
			return t
		},
	}
}

func shotBothAdornments() Shot {
	return Shot{
		Name: "textinput-both-adornments", W: 320, H: 130,
		Desc:   "Both start (lock) and end (visibility) adornments.",
		Expect: "Outlined field (the default) with a lock icon at the left, value 'hunter2' centered, and a visibility icon at the right edge — all vertically centered on the value row, equal margins from the outline edge.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("both-adornments")
			t.SetText("hunter2")
			t.SetStartAdornment(newIconAdornment(t.ID()+"_lock", theme.IconLock))
			t.SetEndAdornment(newIconAdornment(t.ID()+"_eye", theme.IconVisibility))
			return t
		},
	}
}

func shotDisabled() Shot {
	return Shot{
		Name: "textinput-disabled", W: 320, H: 130,
		Desc:   "Enabled=false — chrome and value fade to the disabled tones.",
		Expect: "Outlined field (the default) with a transparent body; outline OnSurface at DisabledContainerOpacity, label and value dimmed at DisabledContentOpacity. Click / typing have no effect (not testable in a static shot).",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("disabled")
			t.SetLabel("Username")
			t.SetText("guest")
			t.Enabled = false
			return t
		},
	}
}

func shotReadOnly() Shot {
	return Shot{
		Name: "textinput-readonly", W: 320, H: 130,
		Desc:   "ReadOnly=true — chrome stays at enabled tone but every editing interaction is suppressed.",
		Expect: "Outlined field (the default) with a faint OutlineVariant outline (2px while focused) and full-strength value. Distinct from disabled: label and value at full opacity — ReadOnly's effect is on editing, not look, beyond the faint ring.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("readonly")
			t.SetLabel("Username")
			t.SetText("guest")
			t.ReadOnly = true
			return t
		},
	}
}

func shotFocused() Shot {
	return Shot{
		Name: "textinput-focused", W: 320, H: 130,
		Desc:   "focused=true — the outline takes the Primary tone (2px). Caret placed at end of value (conventional behavior when a populated field receives focus programmatically).",
		Expect: "Outlined field (the default) with a Primary-toned 2px outline. 'Email' label floated into the top border notch. Value 'user@' visible with caret at the end ('user@|').",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("focused")
			t.SetLabel("Email")
			t.SetText("user@")
			t.SetFocused(true)
			t.SetCaretPosition(len([]rune(t.Text())))
			return t
		},
	}
}

func shotMultiline() Shot {
	return Shot{
		Name: "textinput-multiline", W: 320, H: 130,
		Desc:   "Multiline=true with a two-line value, MinRows=0 (grows to fit).",
		Expect: "Outlined field (the default) tall enough to show two lines of text: 'Hello world' on line 1, 'second line' on line 2.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("multiline")
			t.SetLabel("Note")
			t.Multiline = true
			t.SetText("Hello world\nsecond line")
			return t
		},
	}
}

func shotMultilineMinRows() Shot {
	return Shot{
		Name: "textinput-multiline-minrows", W: 320, H: 130,
		Desc:   "Multiline + MinRows=4 + empty text — field reserves vertical space for four rows.",
		Expect: "Outlined field (the default) at roughly the height of four text rows, empty inside. 'Notes' label floated into the top border notch.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("multiline-minrows")
			t.SetLabel("Notes")
			t.Multiline = true
			t.MinRows = 4
			return t
		},
	}
}

func shotMultilineScrolled() Shot {
	return Shot{
		Name: "textinput-multiline-scrolled", W: 320, H: 130,
		Desc:   "Multiline + MaxRows=3 with 6 lines of text — internal scrollbar visible.",
		Expect: "Outlined field (the default) clipped to three rows of visible content; a slim scrollbar track on the right edge with a thumb sitting near the top (scrollLine starts at 0).",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("multiline-scrolled")
			t.SetLabel("Log")
			t.Multiline = true
			t.MaxRows = 3
			t.SetText("line 1\nline 2\nline 3\nline 4\nline 5\nline 6")
			return t
		},
	}
}

func shotMultilineResizable() Shot {
	return Shot{
		Name: "textinput-multiline-resizable", W: 320, H: 130,
		Desc:   "Multiline + Resizable=true — paints a SE-corner resize handle (HTML textarea default). Drag the handle at runtime to grow the field.",
		Expect: "Outlined multiline field (the default) with two short lines of text. In the bottom-right corner, a small diagonal-stripe resize handle is drawn in the Outline tone.",
		Make: func() *inputs.TextInput {
			t := inputs.NewTextInput("multiline-resizable")
			t.SetLabel("Comment")
			t.Multiline = true
			t.SetText("Resize me by\ndragging the corner.")
			t.Resizable = true
			return t
		},
	}
}

// silence "imported and not used" until/unless a shot needs the display
// package for a state-layer composition.
var _ = inputs.StateHoverOpacity

// iconAdornment is a non-interactive icon widget used inside TextInput's
// Start/EndAdornment slot for inline decorations (search prefix, lock,
// visibility marker). It measures to exactly the icon's pixel size with
// a small horizontal halo so the field's existing padding governs the
// gap between icon and text. For genuinely-clickable adornments (a
// real password-visibility toggle), use a Button in its Icon variant with a
// small SetIconSize instead — this widget is purely visual.
type iconAdornment struct {
	*core.BaseWidget
	name string
	size int
}

func newIconAdornment(id, name string) *iconAdornment {
	return &iconAdornment{
		BaseWidget: core.NewBaseWidget(id),
		name:       name,
		size:       18,
	}
}

func (a *iconAdornment) Measure(c render.Constraints) render.Size {
	return a.ClampToHints(render.Size{W: a.size, H: a.size}, c)
}

func (a *iconAdornment) Draw(s canvas.Surface) {
	provider := theme.Active().Icons
	if provider == nil {
		return
	}
	icon := provider.Get(a.name, a.size)
	if icon == nil {
		return
	}
	tok := theme.Active().Tokens
	r := a.Bounds()
	iw, ih := icon.Bounds().Dx(), icon.Bounds().Dy()
	dx := r.X + (r.W-iw)/2
	dy := r.Y + (r.H-ih)/2
	s.DrawImageRectTinted(icon, image.Rect(dx, dy, dx+iw, dy+ih), tok.OnSurfaceVariant)
}
