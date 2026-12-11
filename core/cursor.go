package core

// CursorShape is a mouse-cursor appearance, independent of any backend. Widgets
// request a shape with SetCursorShape; the live app wires CursorSetter to the
// windowing library at startup (see mainwindow). Headless, the setter is a
// no-op, so widget packages that change the cursor still build cgo-free.
type CursorShape int

const (
	CursorShapeDefault CursorShape = iota
	CursorShapePointer
	CursorShapeEWResize
	CursorShapeNSResize
	CursorShapeMove
	CursorShapeText
)

// CursorSetter, when non-nil, applies a requested cursor shape to the window.
// The live app installs it once at startup; nil means no windowing backend
// (headless), where SetCursorShape is a no-op.
var CursorSetter func(CursorShape)

// SetCursorShape requests the given cursor shape through the installed setter,
// or does nothing headless.
func SetCursorShape(s CursorShape) {
	if CursorSetter != nil {
		CursorSetter(s)
	}
}

// CursorPositioner, when non-nil, reports the pointer position in window
// coordinates. The live app installs it at startup; nil (headless) reports the
// origin. Prefer event-delivered positions where possible — this global read is
// for the few widgets (tooltips, graph hover) that poll between events.
var CursorPositioner func() (int, int)

// CursorPosition returns the current pointer position, or (0,0) headless.
func CursorPosition() (int, int) {
	if CursorPositioner != nil {
		return CursorPositioner()
	}
	return 0, 0
}
