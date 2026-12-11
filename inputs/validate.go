package inputs

import "github.com/ricochet2200/glimmer/core"

// ValidateTrigger chooses when a field checks itself besides ValidateAll.
// Invariant: ValidateAll always checks every visible, enabled, editable
// field whatever the trigger, so a trigger can only add checks, never
// remove the save-time one.
type ValidateTrigger int

const (
	// ValidateOnSave (the zero value) checks the field only when ValidateAll
	// runs (or Validate is called directly).
	ValidateOnSave ValidateTrigger = iota
	// ValidateOnBlur also checks the field when it loses focus.
	ValidateOnBlur
)

// Validator is a field that checks its own value.
//
// **invariant:** Validate runs
// the field's checks, shows a failure (sets the error and its text) or clears
// an error the field showed itself, and reports whether the value passed; an
// error a host set survives a passing Validate.
type Validator interface {
	Validate() bool
}

// ValidateAll validates every field under root and reports whether all
// passed. Invariant: it walks Children depth-first, skips a widget that is not
// visible together with its subtree, skips a Validator that is disabled or
// read-only, validates any other Validator without descending into it, and
// checks every field (it never stops at the first failure, so every error
// shows at once). It does not move focus. A page's save calls it first
// (`if !inputs.ValidateAll(p) { return }`); a hidden field never blocks a save.
func ValidateAll(root core.Widget) bool {
	if root == nil || !root.Base().IsVisible() {
		return true
	}
	if v, ok := root.(Validator); ok {
		if !validatable(root) {
			return true
		}
		return v.Validate()
	}
	ok := true
	for _, c := range root.Children() {
		if !ValidateAll(c) {
			ok = false
		}
	}
	return ok
}

// requiredMessage is the default message for a required empty field:
// "{Label} is required" with a label, else "Required".
func (t *TextInput) requiredMessage() string {
	if t.validationMessage != "" {
		return t.validationMessage
	}
	if t.label != "" {
		return t.label + " is required"
	}
	return "Required"
}

// showValidationError shows msg as the field's error. Invariant: the error
// state and text that were there before are remembered once, on the first
// failure, so clearValidationError can restore them.
func (t *TextInput) showValidationError(msg string) {
	if !t.ownsError {
		t.ownsError = true
		t.prevError, t.prevErrorText = t.hasError, t.errorText
	}
	t.hasError, t.errorText = true, msg
	t.Repaint()
}

// clearValidationError clears an error the field showed itself and restores
// what a host had set; an error the field does not own is left alone.
func (t *TextInput) clearValidationError() {
	if !t.ownsError {
		return
	}
	t.ownsError = false
	t.hasError, t.errorText = t.prevError, t.prevErrorText
	t.Repaint()
}

// validatable reports whether a Validator takes part in ValidateAll: it must
// be enabled and not read-only. TextInput carries both as fields; the
// composite fields answer Enabled() and ReadOnly().
func validatable(w core.Widget) bool {
	if t, ok := w.(*TextInput); ok {
		return t.Enabled && !t.ReadOnly
	}
	if d, ok := w.(interface{ Enabled() bool }); ok && !d.Enabled() {
		return false
	}
	if r, ok := w.(interface{ ReadOnly() bool }); ok && r.ReadOnly() {
		return false
	}
	return true
}
