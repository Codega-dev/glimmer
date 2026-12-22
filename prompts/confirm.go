package prompts

import (
	"strconv"
	"sync/atomic"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
)

// confirmSeq numbers the confirm dialogs, so two of them alive at once — a
// nested confirm, or a second opened before the first is dismissed — do not
// collide in core.FindByID or in anything else keyed by id. Atomic because a
// confirm can be raised from a widget callback on any goroutine the host
// drives.
var confirmSeq atomic.Uint64

// Confirm shows a modal dialog titled message with Cancel / confirmLabel
// actions, sized to the running app via anchor's root bounds, and calls
// onConfirm when the user accepts. The dialog dismisses on either choice. The
// host's auto-plumbed row-delete composes this rather than hand-rolling a
// dialog per page.
//
// The footer is a DialogActions ButtonGroup (Cancel/Outlined + confirm/Filled via
// NewDialogActionsGroup), so the emphasis convention lives in the preset, not
// in per-button calls here. The Dialog footer already right-aligns its actions
// at an 8px inter-action gap, so the preset's spacer is dropped — inside this
// footer it would consume no leftover space and only add a second dead gap
// between the pair.
//
// Returns the dialog for inspection (tests) or early dismissal; callers that
// don't need it ignore the return.
func Confirm(anchor core.Widget, message, confirmLabel string, onConfirm func()) *dialogs.Dialog {
	d := newConfirmDialog(message, confirmLabel, onConfirm)
	w, h := rootBounds(anchor)
	d.Show(w, h)
	return d
}

// newConfirmDialog builds the Confirm dialog without showing it, so tests can
// drive the footer headlessly (button clicks, footer geometry, re-show). Each
// dialog and its actions group take their own id from confirmSeq: with one
// fixed id, two confirms alive together — a nested confirm, or a second one
// opened before the first is dismissed — collided in core.FindByID and in
// anything else keyed by id.
func newConfirmDialog(message, confirmLabel string, onConfirm func()) *dialogs.Dialog {
	id := "prompt-confirm-" + strconv.FormatUint(confirmSeq.Add(1), 10)
	d := dialogs.NewDialog(id)
	d.Title = message

	actions := inputs.NewDialogActionsGroup(id+"-actions", "Cancel", confirmLabel,
		func() { d.Close() },
		func() {
			d.Close()
			if onConfirm != nil {
				onConfirm()
			}
		})
	// The Dialog footer right-aligns its actions itself; the preset's spacer
	// would sit at zero width here and only widen the pair's gap. Drop it so
	// the migrated footer stays pixel-comparable to the old two-button row.
	actions.RemoveButton(1)
	d.AddAction(actions)
	return d
}

// rootBounds returns the viewport size by walking to the top of anchor's parent
// chain — the same way a page sizes a modal to the screen.
func rootBounds(anchor core.Widget) (int, int) {
	if anchor == nil {
		return 0, 0
	}
	b := core.RootOf(anchor).Bounds()
	return b.W, b.H
}
