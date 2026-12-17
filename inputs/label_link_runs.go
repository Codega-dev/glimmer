package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// runIsLinkRun reports whether r is an activatable link run: it must have both
// text and a target. An empty Text is not a stop; an empty Link is plain text.
func runIsLinkRun(r LabelRun) bool { return r.Text != "" && r.Link != "" }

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
