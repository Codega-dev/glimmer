package editors

import (
	"github.com/ricochet2200/glimmer/core"
)

// effectiveEditable reports whether the editor accepts edits right now: the
// SetEditable setter and the effective access are independent, and either
// makes the editor read-only. Read from the parent chain on every call, so
// an ancestor's access change takes effect on the next input or frame
// without a setter round-trip. AccessHidden is not special here: the
// visibility fold already hides the subtree; only AccessRead gates edits.
func (e *Editor) effectiveEditable() bool {
	return e.editable && core.EffectiveAccess(e) != core.AccessRead
}

// accessLocked reports whether effective access currently makes this
// editor read-only, regardless of the SetEditable setter.
func (e *Editor) accessLocked() bool {
	return core.EffectiveAccess(e) == core.AccessRead
}

// refreshAccess observes the current effective-access read state and acts
// on a change from the last observation. Entering read cancels edit state
// in progress, without writing anything: completion, the quick-fix menu,
// and the find bar's replace input (locked, not cleared). Hover docs are
// not edit state and are left alone. Leaving read unlocks the find bar's
// replace input again, unless SetEditable(false) is in effect. The cached
// frame is invalidated either way so a caret painted under write is not
// served from the cache under read (and vice versa).
func (e *Editor) refreshAccess() {
	locked := e.accessLocked()
	if locked == e.accessRead {
		return
	}
	e.accessRead = locked
	if locked {
		e.hideCompletion()
		e.dismissQuickFix()
		e.setReplaceReadOnly(true)
		if e.selectedEmbedID != "" {
			e.selectedEmbedID = ""
		}
	} else {
		// Leaving read unlocks the replace input. This is access-only:
		// SetEditable(false) never locked it, so it does not lock it here.
		e.setReplaceReadOnly(false)
	}
	e.Repaint()
}

// setReplaceReadOnly locks or unlocks the find bar's replace input. The
// query field stays editable in both states (finding is not editing), and
// the replace field is only locked, never cleared, so returning to write
// restores it without reopening the find bar.
func (e *Editor) setReplaceReadOnly(readOnly bool) {
	if e.find == nil || e.find.replaceInput == nil {
		return
	}
	e.find.replaceInput.SetReadOnly(readOnly)
}

// dismissQuickFix closes an open quick-fix menu without applying a fix.
func (e *Editor) dismissQuickFix() {
	if e.quickFixMenu != nil {
		e.quickFixMenu.Hide()
		e.quickFixMenu = nil
	}
}
