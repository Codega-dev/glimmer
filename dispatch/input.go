package dispatch

import (
	"sort"

	"github.com/ricochet2200/glimmer/core"
)

// InputSource abstracts the per-frame device reads DispatchFrame makes, so a
// headless harness can drive the REAL dispatcher — hit-testing, popup layer,
// capture stack, drag layer, keyboard focus — with scripted input instead of
// live device state. The live app installs an ebiten-backed source at startup
// (mainwindow); tests install a ScriptInput via SetInputSource; headless, the
// default noop source reports nothing. Keys and buttons are glimmer's own
// backend-neutral core.Key / core.MouseButton, so this package builds cgo-free.
//
// **invariant:** the "just pressed/released" methods report transitions
// relative to the previous frame exactly once — the edge-trigger contract
// inpututil provides — so DispatchFrame's down/up pairing holds.
type InputSource interface {
	CursorPosition() (int, int)
	IsMouseButtonPressed(core.MouseButton) bool
	IsMouseButtonJustPressed(core.MouseButton) bool
	IsMouseButtonJustReleased(core.MouseButton) bool
	Wheel() (xoff, yoff float64)
	IsKeyPressed(core.Key) bool
	AppendJustPressedKeys([]core.Key) []core.Key
	AppendJustReleasedKeys([]core.Key) []core.Key
	KeyPressDuration(core.Key) int
	AppendInputChars([]rune) []rune
	AppendTouches(out []core.Touch) []core.Touch
}

// dropSource is an optional InputSource extension for file drops. It is kept
// separate so sources without drops need no extra method.
type dropSource interface {
	AppendDroppedFiles([]core.DroppedFile) []core.DroppedFile
}

// input is the process-wide source DispatchFrame reads. Package-level (like
// ActiveDispatcher) because the free helpers readModifiers /
// readMouseButtonMask have no Dispatcher receiver. Defaults to a noop source so
// dispatch builds and runs cgo-free; the live app installs an ebiten source.
var input InputSource = noopInput{}

// SetInputSource swaps the input source and returns the previous one so
// harnesses (and the live app) can restore it. Passing nil restores the noop
// source.
func SetInputSource(s InputSource) InputSource {
	prev := input
	if s == nil {
		s = noopInput{}
	}
	input = s
	return prev
}

// noopInput reports no cursor movement, no buttons, no keys — the headless
// default, so DispatchFrame is safe to call with no windowing backend.
type noopInput struct{}

func (noopInput) CursorPosition() (int, int)                      { return 0, 0 }
func (noopInput) IsMouseButtonPressed(core.MouseButton) bool      { return false }
func (noopInput) IsMouseButtonJustPressed(core.MouseButton) bool  { return false }
func (noopInput) IsMouseButtonJustReleased(core.MouseButton) bool { return false }
func (noopInput) Wheel() (float64, float64)                       { return 0, 0 }
func (noopInput) IsKeyPressed(core.Key) bool                      { return false }
func (noopInput) KeyPressDuration(core.Key) int                   { return 0 }
func (noopInput) AppendJustPressedKeys(k []core.Key) []core.Key   { return k }
func (noopInput) AppendJustReleasedKeys(k []core.Key) []core.Key  { return k }
func (noopInput) AppendInputChars(c []rune) []rune                { return c }
func (noopInput) AppendTouches(out []core.Touch) []core.Touch     { return out }

// ScriptInput is a scripted InputSource for headless harnesses. Mutate the
// cursor/button/key state, run one dispatcher frame, then call NextFrame to
// commit the frame's state as "previous" (which is what makes the
// just-pressed/released edges fire exactly once, mirroring inpututil).
//
// **invariant:** between NextFrame calls the reported state is constant — a
// frame observes one coherent snapshot, never a mid-frame mutation.
type ScriptInput struct {
	X, Y    int
	buttons map[core.MouseButton]bool
	prevBtn map[core.MouseButton]bool
	keys    map[core.Key]bool
	prevKey map[core.Key]bool
	keyDur  map[core.Key]int
	WheelX  float64
	WheelY  float64
	Chars   []rune
	touches map[int]core.Touch
	// Drops are the files delivered this frame. NextFrame clears them.
	Drops []core.DroppedFile
}

// NewScriptInput returns a ScriptInput with no buttons or keys held and the
// cursor at the origin.
func NewScriptInput() *ScriptInput {
	return &ScriptInput{
		buttons: map[core.MouseButton]bool{},
		prevBtn: map[core.MouseButton]bool{},
		keys:    map[core.Key]bool{},
		prevKey: map[core.Key]bool{},
		keyDur:  map[core.Key]int{},
		touches: map[int]core.Touch{},
	}
}

// MoveTo sets the cursor position for the current frame.
func (s *ScriptInput) MoveTo(x, y int) { s.X, s.Y = x, y }

// SetButton marks a mouse button held (or released) as of the current frame.
func (s *ScriptInput) SetButton(b core.MouseButton, down bool) { s.buttons[b] = down }

// SetKey marks a key held (or released) as of the current frame.
func (s *ScriptInput) SetKey(k core.Key, down bool) { s.keys[k] = down }

// SetWheel sets the wheel delta reported for the current frame.
func (s *ScriptInput) SetWheel(dx, dy float64) { s.WheelX, s.WheelY = dx, dy }

// Type appends text to the Chars buffer reported for the current frame.
func (s *ScriptInput) Type(text string) { s.Chars = append(s.Chars, []rune(text)...) }

// Touch puts finger id down at x,y, or moves it there, as of the current frame.
func (s *ScriptInput) Touch(id, x, y int) {
	if s.touches == nil {
		s.touches = map[int]core.Touch{}
	}
	s.touches[id] = core.Touch{ID: id, X: x, Y: y}
}

// Lift raises finger id as of the current frame.
func (s *ScriptInput) Lift(id int) { delete(s.touches, id) }

// CancelTouch marks finger id cancelled as of the current frame; NextFrame then
// removes it.
func (s *ScriptInput) CancelTouch(id int) {
	if s.touches == nil {
		s.touches = map[int]core.Touch{}
	}
	t := s.touches[id]
	t.ID = id
	t.Cancelled = true
	s.touches[id] = t
}

// NextFrame commits the current state as the previous frame: button/key
// edges consumed, wheel and chars cleared, held-key durations advanced.
func (s *ScriptInput) NextFrame() {
	for b, d := range s.buttons {
		s.prevBtn[b] = d
	}
	for k, d := range s.keys {
		s.prevKey[k] = d
		if d {
			s.keyDur[k]++
		} else {
			s.keyDur[k] = 0
		}
	}
	s.WheelX, s.WheelY = 0, 0
	s.Chars = nil
	s.Drops = nil
	for id, t := range s.touches {
		if t.Cancelled {
			delete(s.touches, id)
		}
	}
}

func (s *ScriptInput) CursorPosition() (int, int)                   { return s.X, s.Y }
func (s *ScriptInput) IsMouseButtonPressed(b core.MouseButton) bool { return s.buttons[b] }
func (s *ScriptInput) IsMouseButtonJustPressed(b core.MouseButton) bool {
	return s.buttons[b] && !s.prevBtn[b]
}
func (s *ScriptInput) IsMouseButtonJustReleased(b core.MouseButton) bool {
	return !s.buttons[b] && s.prevBtn[b]
}
func (s *ScriptInput) Wheel() (float64, float64)       { return s.WheelX, s.WheelY }
func (s *ScriptInput) IsKeyPressed(k core.Key) bool    { return s.keys[k] }
func (s *ScriptInput) KeyPressDuration(k core.Key) int { return s.keyDur[k] }
func (s *ScriptInput) AppendJustPressedKeys(out []core.Key) []core.Key {
	for k, d := range s.keys {
		if d && !s.prevKey[k] {
			out = append(out, k)
		}
	}
	return out
}
func (s *ScriptInput) AppendJustReleasedKeys(out []core.Key) []core.Key {
	for k, d := range s.keys {
		if !d && s.prevKey[k] {
			out = append(out, k)
		}
	}
	return out
}
func (s *ScriptInput) AppendInputChars(out []rune) []rune { return append(out, s.Chars...) }
func (s *ScriptInput) AppendDroppedFiles(out []core.DroppedFile) []core.DroppedFile {
	return append(out, s.Drops...)
}
func (s *ScriptInput) AppendTouches(out []core.Touch) []core.Touch {
	ids := make([]int, 0, len(s.touches))
	for id := range s.touches {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		out = append(out, s.touches[id])
	}
	return out
}
