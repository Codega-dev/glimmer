// Package prompts composes glimmer's Dialog with input Buttons into ready-made
// modal prompts (Confirm). It lives above dialogs and inputs because a
// button-bearing confirm dialog can't live in the dialogs package itself —
// inputs already imports dialogs, so dialogs importing inputs would cycle.
//
// **invariant:** a Confirm dialog is modal and self-dismissing — it tears down
// on either choice, so callers don't manage its lifecycle.
package prompts
