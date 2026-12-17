package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// runIsLinkRun reports whether r is an activatable link run: it must have both
// text and a target. An empty Text is not a stop; an empty Link is plain text.
func runIsLinkRun(r LabelRun) bool { return r.Text != "" && r.Link != "" }

func (l *Label) hasLinkRun() bool {
	for _, r := range l.Runs {
		if runIsLinkRun(r) {
			return true
		}
	}
	return false
}

// syncLinkRuns observes the public Runs slice. It installs this label's own
// mouse handlers when it has link runs and is not Selectable, and removes them
// when the link runs go away.
func (l *Label) syncLinkRuns() {
	has := l.hasLinkRun()
	if has {
		l.linkRunsActive = true
	} else {
		l.linkRunsActive = false
	}
	if l.Selectable {
		// wireSelectionHandlers owns the handler slots while Selectable.
		l.linkHandlersOwned = false
	} else if l.linkRunsActive && !l.editing && !l.linkHandlersOwned {
		l.wireLinkHandlers()
	} else if !l.linkRunsActive && l.linkHandlersOwned {
		l.unwireLinkHandlers()
	}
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
}

// unwireLinkHandlers removes the handlers wireLinkHandlers installed and
// restores the ones they replaced.
func (l *Label) unwireLinkHandlers() {
	if !l.linkHandlersOwned {
		return
	}
	l.OnMouseDown = l.linkPrevMouseDown
	l.OnMouseUp = l.linkPrevMouseUp
	l.linkPrevMouseDown = nil
	l.linkPrevMouseUp = nil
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
