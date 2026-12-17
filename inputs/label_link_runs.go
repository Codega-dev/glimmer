package inputs

import (
	"reflect"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// runIsLinkRun reports whether r is an activatable link run: it must have both
// text and a target. An empty Text is not a stop; an empty Link is plain text.
func runIsLinkRun(r LabelRun) bool { return r.Text != "" && r.Link != "" }

// SetBounds shadows the embedded BaseWidget.SetBounds so laying the label out
// also observes the current Runs slice.
func (l *Label) SetBounds(r render.Rect) {
	l.syncLinkRuns()
	l.BaseWidget.SetBounds(r)
}

func (l *Label) hasLinkRun() bool {
	for _, r := range l.Runs {
		if runIsLinkRun(r) {
			return true
		}
	}
	return false
}

func (l *Label) firstLinkRun() int {
	for i, r := range l.Runs {
		if runIsLinkRun(r) {
			return i
		}
	}
	return -1
}

func (l *Label) nextLinkRun(from int) int {
	for i := from + 1; i < len(l.Runs); i++ {
		if runIsLinkRun(l.Runs[i]) {
			return i
		}
	}
	return -1
}

func (l *Label) prevLinkRun(from int) int {
	for i := from - 1; i >= 0; i-- {
		if runIsLinkRun(l.Runs[i]) {
			return i
		}
	}
	return -1
}

func labelRunsDataPtr(runs []LabelRun) uintptr {
	if len(runs) == 0 {
		return 0
	}
	return reflect.ValueOf(runs).Pointer()
}

func (l *Label) linkRunsSliceChanged() bool {
	if labelRunsDataPtr(l.Runs) != l.linkRunsSeenPtr ||
		len(l.Runs) != l.linkRunsSeenLen || len(l.Runs) != len(l.linkRunsSeen) {
		return true
	}
	for i := range l.Runs {
		if l.Runs[i] != l.linkRunsSeen[i] {
			return true
		}
	}
	return false
}

func (l *Label) recordLinkRuns() {
	l.linkRunsSeenPtr = labelRunsDataPtr(l.Runs)
	l.linkRunsSeenLen = len(l.Runs)
	l.linkRunsSeen = append(l.linkRunsSeen[:0], l.Runs...)
}

// syncLinkRuns observes the public Runs slice. It keeps Focusable and
// SkipTabStop right for link runs, installs/removes this label's own handlers
// on the non-Selectable path, and keeps focusedLinkRun valid.
func (l *Label) syncLinkRuns() {
	changed := false
	if !l.linkInit {
		l.linkInit = true
		l.recordLinkRuns()
		l.focusedLinkRun = l.firstLinkRun()
		l.linkPressRun = 0
	} else if l.linkRunsSliceChanged() {
		l.recordLinkRuns()
		l.focusedLinkRun = l.firstLinkRun()
		changed = true
	}
	has := l.hasLinkRun()
	if has && !l.linkRunsActive {
		l.linkRunsActive = true
		changed = true
		if !(l.Focusable && !l.SkipTabStop) {
			l.linkRunsSaved = true
			l.linkRunsPrevFocus = l.Focusable
			l.linkRunsPrevSkip = l.SkipTabStop
			l.Focusable = true
			l.SkipTabStop = false
		}
	} else if !has && l.linkRunsActive {
		l.linkRunsActive = false
		changed = true
		if l.linkRunsSaved {
			l.Focusable = l.linkRunsPrevFocus
			l.SkipTabStop = l.linkRunsPrevSkip
			l.linkRunsSaved = false
		}
		l.focusedLinkRun = -1
		l.linkHasFocus = false
		l.linkPressRun = 0
	}
	if l.linkRunsActive && l.linkRunsSaved && (!l.Focusable || l.SkipTabStop) {
		l.Focusable = true
		l.SkipTabStop = false
	}
	if l.focusedLinkRun >= len(l.Runs) ||
		(l.focusedLinkRun >= 0 && !runIsLinkRun(l.Runs[l.focusedLinkRun])) {
		if l.focusedLinkRun != l.firstLinkRun() {
			changed = true
		}
		l.focusedLinkRun = l.firstLinkRun()
	}
	if l.Selectable {
		// wireSelectionHandlers owns the handler slots while Selectable.
		l.linkHandlersOwned = false
	} else if l.linkRunsActive && !l.editing && !l.linkHandlersOwned {
		l.wireLinkHandlers()
	} else if !l.linkRunsActive && l.linkHandlersOwned {
		l.unwireLinkHandlers()
	}
	if changed {
		l.RepaintSelf()
	}
}

// handleLinkFocus updates link-run focus. Gaining focus focuses the first
// link run regardless of how focus arrived (core.FocusEvent has no
// direction, so Shift+Tab entry focuses the first run too); losing focus
// clears it.
func (l *Label) handleLinkFocus(ev *core.FocusEvent) {
	if ev.Gained {
		if !l.linkRunsActive {
			l.linkHasFocus = false
			l.focusedLinkRun = -1
			return
		}
		l.linkHasFocus = true
		l.focusedLinkRun = l.firstLinkRun()
		l.RepaintSelf()
		return
	}
	had := l.linkHasFocus || l.focusedLinkRun >= 0
	l.linkHasFocus = false
	l.focusedLinkRun = -1
	l.linkPressRun = 0
	if had {
		l.RepaintSelf()
	}
}

// handleLinkKey handles Tab / Shift+Tab between link stops and Enter / Space
// activation. Tab past the last stop (or Shift+Tab before the first) is left
// unhandled so the dispatcher moves focus on.
func (l *Label) handleLinkKey(ev *core.KeyEvent) bool {
	if !l.linkRunsActive || l.focusedLinkRun < 0 || l.focusedLinkRun >= len(l.Runs) ||
		!runIsLinkRun(l.Runs[l.focusedLinkRun]) {
		return false
	}
	switch ev.Key {
	case core.KeyTab:
		if ev.Modifiers.Has(core.ModShift) {
			prev := l.prevLinkRun(l.focusedLinkRun)
			if prev < 0 {
				return false
			}
			l.focusedLinkRun = prev
		} else {
			next := l.nextLinkRun(l.focusedLinkRun)
			if next < 0 {
				return false
			}
			l.focusedLinkRun = next
		}
		ev.Handled = true
		l.RepaintSelf()
		return true
	case core.KeyEnter, core.KeySpace:
		l.activateLinkRun(l.focusedLinkRun)
		ev.Handled = true
		return true
	}
	return false
}

// linkRunAtPoint returns the index of the activatable link run piece under the
// absolute point, or -1 when the point is on plain text or outside the runs.
func (l *Label) linkRunAtPoint(absX, absY int) int {
	if !l.hasLinkRun() {
		return -1
	}
	st := l.themedStyle()
	lineH, _ := l.wrapLineHeight()
	if lineH <= 0 {
		return -1
	}
	x := absX - l.Bounds().X
	y := absY - l.Bounds().Y
	if y < st.Padding.Top {
		return -1
	}
	i := (y - st.Padding.Top) / lineH
	innerW := l.wrapInnerW(st)
	rls := l.runsLayout(innerW)
	if i < 0 || i >= len(rls) {
		return -1
	}
	rl := rls[i]
	xLine := l.runLineX(rl.Width, innerW, st)
	relX := x - xLine
	if relX < 0 {
		return -1
	}
	for _, p := range rl.Pieces {
		if relX >= p.X && relX < p.X+p.Width {
			if p.Run >= 0 && p.Run < len(l.Runs) && runIsLinkRun(l.Runs[p.Run]) {
				return p.Run
			}
			return -1
		}
	}
	return -1
}

// handleLinkMouseDown arms a link run for activation when the left button goes
// down on it. Right and middle presses never arm a link.
func (l *Label) handleLinkMouseDown(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft || l.editing {
		l.linkPressRun = 0
		return
	}
	l.linkPressRun = l.linkRunAtPoint(ev.Pos.X, ev.Pos.Y) + 1
}

// handleLinkMouseUp activates the armed link run when the left button releases
// on a piece of the same run and, on a Selectable label, the gesture left an
// empty selection.
func (l *Label) handleLinkMouseUp(ev *core.MouseEvent) bool {
	if ev.Button != core.MouseButtonLeft {
		return false
	}
	pressed := l.linkPressRun - 1
	l.linkPressRun = 0
	if pressed < 0 {
		return false
	}
	if l.Selectable && !l.editing {
		a, b := l.selectionRange()
		if a != b {
			return false
		}
	}
	if l.linkRunAtPoint(ev.Pos.X, ev.Pos.Y) != pressed {
		return false
	}
	if pressed >= len(l.Runs) || !runIsLinkRun(l.Runs[pressed]) {
		return false
	}
	l.activateLinkRun(pressed)
	return true
}

// wireLinkHandlers installs this label's own link handlers for the
// non-Selectable path, chaining whatever the slots already held.
func (l *Label) wireLinkHandlers() {
	l.linkHandlersOwned = true
	prevDown := l.OnMouseDown
	l.linkPrevMouseDown = prevDown
	l.OnMouseDown = func(ev *core.MouseEvent) {
		l.syncLinkRuns()
		if prevDown != nil {
			prevDown(ev)
		}
		l.handleLinkMouseDown(ev)
	}
	prevUp := l.OnMouseUp
	l.linkPrevMouseUp = prevUp
	l.OnMouseUp = func(ev *core.MouseEvent) {
		l.syncLinkRuns()
		if prevUp != nil {
			prevUp(ev)
		}
		l.handleLinkMouseUp(ev)
	}
	prevKey := l.OnKeyDown
	l.linkPrevKeyDown = prevKey
	l.OnKeyDown = func(ev *core.KeyEvent) {
		l.syncLinkRuns()
		if prevKey != nil {
			prevKey(ev)
		}
		if !ev.Handled {
			l.handleLinkKey(ev)
		}
	}
	prevFocus := l.OnFocus
	l.linkPrevFocus = prevFocus
	l.OnFocus = func(ev *core.FocusEvent) {
		l.syncLinkRuns()
		if prevFocus != nil {
			prevFocus(ev)
		}
		l.handleLinkFocus(ev)
	}
}

// unwireLinkHandlers removes the handlers wireLinkHandlers installed and
// restores the ones they replaced.
func (l *Label) unwireLinkHandlers() {
	if !l.linkHandlersOwned {
		return
	}
	l.OnMouseDown = l.linkPrevMouseDown
	l.OnMouseUp = l.linkPrevMouseUp
	l.OnKeyDown = l.linkPrevKeyDown
	l.OnFocus = l.linkPrevFocus
	l.linkPrevMouseDown = nil
	l.linkPrevMouseUp = nil
	l.linkPrevKeyDown = nil
	l.linkPrevFocus = nil
	l.linkHandlersOwned = false
}

// SubscribeLinkActivated registers fn to receive the classified LinkTarget
// whenever a link run in the label is activated (by click or by Enter / Space
// while focused). Returns an unsubscribe handle.
func (l *Label) SubscribeLinkActivated(fn func(core.LinkTarget)) func() {
	return l.linkActivated.Subscribe(fn)
}

// activateLinkRun publishes the classified target for runIdx once, then routes
// the href the way Link does.
func (l *Label) activateLinkRun(runIdx int) {
	if runIdx < 0 || runIdx >= len(l.Runs) {
		return
	}
	r := l.Runs[runIdx]
	if !runIsLinkRun(r) {
		return
	}
	l.linkActivated.Publish(core.ClassifyLink(r.Link))
	openLinkHref(r.Link)
}
