package core

import (
	"sync/atomic"
	"time"

	"github.com/ricochet2200/glimmer/render"
)

// EventID identifies an event for ordering, deduplication, and debugging.
// IDs are monotonically increasing across the lifetime of the process.
type EventID uint64

var lastEventID uint64

func nextEventID() EventID {
	return EventID(atomic.AddUint64(&lastEventID, 1))
}

// NextEventID returns a fresh monotonically-increasing event ID. Exported so
// the dispatcher can stamp events it constructs.
func NextEventID() EventID { return nextEventID() }

// Modifiers is a bitmask of modifier keys held at the time of an event.
type Modifiers uint8

const (
	ModShift Modifiers = 1 << iota
	ModCtrl
	ModAlt
	ModMeta
	// ModPrimary is a binding-only bit meaning the platform's primary key:
	// Cmd on macOS, Ctrl elsewhere. The dispatcher never sets it on an event;
	// an event is compared with a binding through Matches, never Has(ModPrimary).
	ModPrimary
)

// KeyPageUp and KeyPageDown are the page-navigation keys.
//
// Declared here rather than alongside the other Key constants in keys.go:
// keys.go and the mainwindow ebiten mapping sit outside this change's
// surface, so the canonical move (relocate these beside KeyHome/KeyEnd
// and map ebiten.KeyPageUp/KeyPageDown onto them, plus the dispatcher's
// repeatableKeys entry) rides along as a hand-off patch. The values extend
// past KeyKPEqual so they can never collide with keys.go's iota block, and
// the Tree's keyboard path plus its tests read them from here — where they
// are declared makes no difference to callers spelling core.KeyPageUp.
const (
	KeyPageUp   Key = KeyKPEqual + 1
	KeyPageDown Key = KeyKPEqual + 2
)

func (m Modifiers) Has(other Modifiers) bool { return m&other == other }

// Primary reports whether m holds the platform primary modifier: Cmd on macOS,
// Ctrl elsewhere.
func (m Modifiers) Primary() bool { return m&PrimaryModifier() != 0 }

// Matches reports whether event modifiers m satisfy a binding's modifiers.
// Without ModPrimary in binding it is an exact comparison. With ModPrimary,
// binding must not also name ModCtrl or ModMeta; m must equal the binding
// with ModPrimary replaced by the platform primary modifier.
func (m Modifiers) Matches(binding Modifiers) bool {
	if binding&ModPrimary == 0 {
		return m == binding
	}
	if binding&(ModCtrl|ModMeta) != 0 {
		return false
	}
	return m == (binding&^ModPrimary)|PrimaryModifier()
}

// ChordClaimer is implemented by a widget whose parent chain can answer
// whether a keyboard chord is claimed by a declared binding.
//
// **invariant:** ClaimsChord has no side effects and answers from the
// widget's declared bindings only, so it is safe to call between frames
// from a browser key event.
type ChordClaimer interface {
	ClaimsChord(key Key, mods Modifiers) bool
}

// MouseButton identifies a mouse button.
type MouseButton uint8

const (
	MouseButtonLeft MouseButton = iota
	MouseButtonRight
	MouseButtonMiddle
)

// MouseButtonMask is a bitmask of currently-pressed mouse buttons.
type MouseButtonMask uint8

func (m MouseButtonMask) IsPressed(b MouseButton) bool { return m&(1<<b) != 0 }

// PointerKind identifies which device drove a pointer event.
type PointerKind int

const (
	// PointerMouse is the zero value: the mouse drives the pointer.
	PointerMouse PointerKind = iota
	// PointerTouch means the primary touch drives the pointer.
	PointerTouch
)

// Touch is one finger down this frame, in window coordinates. Cancelled is true
// only in the one frame in which the source reports that the browser cancelled
// the touch, after which the touch is gone.
type Touch struct {
	ID        int
	X, Y      int
	Cancelled bool
}

// MouseEvent describes a single mouse press, release, click, or double-click.
// Handlers may set Handled to stop propagation up the parent chain.
//
// # Coordinate convention
//
// MouseEvent carries the cursor position in two spaces: the receiving
// widget's own coordinate space (Pos), and screen pixels (ScreenPos).
// Almost every handler should use Pos — it's the cursor position in the
// same space as the receiver's own Bounds, so simple hit-tests like
// `myRect.ContainsPoint(ev.Pos)` work without any further conversion.
//
// The dispatcher computes Pos by walking the receiver's parent chain
// and applying each CursorTransformer (ScrollArea, Graph node) it
// finds, stopping at the first dispatch.ScreenRooted ancestor (modal
// dialog overlays, etc.) since those re-root their descendants in
// screen-space regardless of the structural tree.
//
// ScreenPos is the raw screen-pixel cursor and is mostly there for
// widgets that explicitly own screen-space bounds — e.g. the dialog
// backdrop-dismiss check, which compares against the dialog's own
// Show-time rect. If you're tempted to reach for ScreenPos to "fix" a
// hit-test, the underlying problem is probably that your widget's
// bounds are in a different coordinate space than its structural
// parent chain implies — see dispatch.ScreenRooted.
type MouseEvent struct {
	ID        EventID
	Pos       render.Point
	ScreenPos render.Point
	Button    MouseButton
	Modifiers Modifiers
	Pointer   PointerKind // device that drove this event
	// Canceled is set on an OnMouseUp that ends a press without completing
	// it (a cancelled touch, or a press a pinch took over); a handler that
	// sees it undoes any pressed state and does not act.
	Canceled bool
	When     time.Time
	Handled  bool
}

// MouseMoveEvent describes a cursor movement. Buttons records which mouse
// buttons were pressed at the time of the move.
type MouseMoveEvent struct {
	ID      EventID
	Pos     render.Point
	Delta   render.Point
	Buttons MouseButtonMask
	Pointer PointerKind // device that drove this event
	When    time.Time
	Handled bool
}

// WheelEvent describes a scroll-wheel tick. DX/DY follow Ebiten's signs.
type WheelEvent struct {
	ID      EventID
	Pos     render.Point
	DX, DY  float64
	When    time.Time
	Handled bool
}

// PinchEvent describes one frame of a two-finger pinch. Center is the
// fingers' midpoint in the receiving widget's space (set per widget as the
// event bubbles, as WheelEvent.Pos is). Scale is this frame's finger
// distance over the previous frame's (1 when the previous distance is 0).
// Pan is the midpoint's movement since the previous frame in whole pixels.
type PinchEvent struct {
	ID      EventID
	Center  render.Point
	Scale   float64
	Pan     render.Point
	Pointer PointerKind
	When    time.Time
	Handled bool
}

// KeyEvent describes a key press or release. Rune is non-zero only when the
// key naturally maps to a character (typically left at zero — see OnTextInput
// for the typed-text stream).
type KeyEvent struct {
	ID        EventID
	Key       Key
	Rune      rune
	Modifiers Modifiers
	Repeat    bool
	When      time.Time
	Handled   bool
}

// FocusEvent fires when a widget gains or loses keyboard focus.
type FocusEvent struct {
	ID     EventID
	Gained bool
	When   time.Time
}

// HoverEvent fires when the cursor enters or leaves a widget. It does not
// propagate up the parent chain; only the immediate hover target is notified.
type HoverEvent struct {
	ID      EventID
	Entered bool
	Pos     render.Point
	Pointer PointerKind // device that drove this event
	When    time.Time
}

// DragEvent fires while a drag is in progress over a potential drop target.
// Set Accept = true in OnDragOver to indicate the target will accept the
// payload if released here. The dispatcher uses Accept to decide whether
// OnDrop fires on mouse-up and to render the overlay's accept/reject hint.
//
// PreviewPainted is set by the target when it has rendered its own
// inline preview of where the dropped widget will land. The
// DragController reads it to suppress the cursor-following ghost while
// an inline preview is visible — without this signal the user sees two
// affordances at once. When the cursor moves off any container that
// can host an inline preview, the next OnDragOver leaves
// PreviewPainted=false and the cursor ghost re-appears so the drag
// still feels grounded in the user's hand.
type DragEvent struct {
	ID EventID
	// Pos is the cursor in the target widget's own coordinate space (so it
	// matches the target's Bounds), localized through any CursorTransformer
	// ancestor — e.g. a graph node whose contents are laid out in node-local
	// coordinates. ScreenPos is the raw screen cursor.
	Pos            render.Point
	ScreenPos      render.Point
	PayloadType    string
	Payload        interface{}
	When           time.Time
	Accept         bool
	PreviewPainted bool
	Handled        bool
}

// DropEvent fires when the user releases the mouse over a target whose
// previous OnDragOver set Accept = true. Targets return true from OnDrop to
// confirm the payload was consumed.
type DropEvent struct {
	ID EventID
	// Pos is the cursor in the target widget's own coordinate space (see
	// DragEvent.Pos); ScreenPos is the raw screen cursor.
	Pos         render.Point
	ScreenPos   render.Point
	PayloadType string
	Payload     interface{}
	When        time.Time
	Handled     bool
}
