package dnd

import (
	"fmt"

	"github.com/ricochet2200/glimmer/core"
)

// Trace, when non-nil, receives one line per drag state transition (press
// armed / no source, threshold cross, StartDrag outcome, target change,
// accept flip, drop, cancel). Nothing sets it by default: a host or harness
// wires it (for example Trace = func(m string) { log.Println("dnd:", m) }).
// While it is nil, tracef formats nothing, so tracing costs a nil check.
var Trace func(msg string)

// tracef formats only when Trace is set. core.Widget arguments are rendered by
// traceWidget inside that branch, so call sites pass widgets, not strings.
func tracef(format string, args ...any) {
	if Trace == nil {
		return
	}
	for i, a := range args {
		switch w := a.(type) {
		case nil:
			args[i] = "<none>"
		case core.Widget:
			args[i] = traceWidget(w)
		}
	}
	Trace(fmt.Sprintf(format, args...))
}

// traceWidget names a widget for trace lines: concrete type + widget ID.
func traceWidget(w core.Widget) string {
	if w == nil {
		return "<none>"
	}
	return fmt.Sprintf("%T(%s)", w, w.Base().ID())
}
