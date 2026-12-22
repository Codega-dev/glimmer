package mainwindow

import (
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/gpu"
)

// This file is the input boundary: it reads live ebiten/inpututil device state
// and translates ebiten's key/button/cursor codes into glimmer's backend-neutral
// core types. Because the translation lives here (in the app harness, which is
// allowed to link ebiten), dispatch and every widget package handle input
// through core.Key / core.MouseButton / core.CursorShape and build cgo-free.

// installEbitenInput wires the live device state into the backend-neutral hooks:
// the dispatcher's InputSource, the cursor-shape setter, and the cursor-position
// reader. Called once from NewMainWindow. Idempotent.
func installEbitenInput() {
	installTouchCancelTracking()
	installBrowserKeys()
	dispatch.SetInputSource(ebitenInput{})
	core.CursorSetter = func(s core.CursorShape) { ebiten.SetCursorShape(coreToEbitenCursor(s)) }
	core.CursorPositioner = func() (int, int) {
		if d := dispatch.ActiveDispatcher(); d != nil {
			return d.PointerPosition()
		}
		return ebiten.CursorPosition()
	}
	core.OffscreenSurfaceFactory = func(w, h int) canvas.Surface {
		return gpu.NewEbitenSurface(gpu.NewRenderTarget(w, h))
	}
}

// ebitenInput is the live InputSource: thin delegation to ebiten/inpututil with
// code translation at the boundary.
type ebitenInput struct{}

func (ebitenInput) CursorPosition() (int, int) { return ebiten.CursorPosition() }
func (ebitenInput) IsMouseButtonPressed(b core.MouseButton) bool {
	return ebiten.IsMouseButtonPressed(coreToEbitenButton(b))
}
func (ebitenInput) IsMouseButtonJustPressed(b core.MouseButton) bool {
	return inpututil.IsMouseButtonJustPressed(coreToEbitenButton(b))
}
func (ebitenInput) IsMouseButtonJustReleased(b core.MouseButton) bool {
	return inpututil.IsMouseButtonJustReleased(coreToEbitenButton(b))
}
func (ebitenInput) Wheel() (float64, float64) { return ebiten.Wheel() }
func (ebitenInput) IsKeyPressed(k core.Key) bool {
	// Letting a shortcut through can move focus off the canvas (the find bar,
	// the address bar), so the keyup for the modifier may never arrive and
	// Ebiten's blur handler releases only mouse buttons. In the web build the
	// browser's own event flags are the truth for the four modifier keys.
	if held, known := browserModifierHeld(k); known {
		return held
	}
	ek, ok := coreKeyToEbiten[k]
	return ok && ebiten.IsKeyPressed(ek)
}
func (ebitenInput) KeyPressDuration(k core.Key) int {
	ek, ok := coreKeyToEbiten[k]
	if !ok {
		return 0
	}
	return inpututil.KeyPressDuration(ek)
}
func (ebitenInput) AppendJustPressedKeys(out []core.Key) []core.Key {
	for _, ek := range inpututil.AppendJustPressedKeys(nil) {
		if k, ok := ebitenKeyToCore[ek]; ok {
			out = append(out, k)
		}
	}
	return out
}
func (ebitenInput) AppendJustReleasedKeys(out []core.Key) []core.Key {
	for _, ek := range inpututil.AppendJustReleasedKeys(nil) {
		if k, ok := ebitenKeyToCore[ek]; ok {
			out = append(out, k)
		}
	}
	return out
}
func (ebitenInput) AppendInputChars(out []rune) []rune { return ebiten.AppendInputChars(out) }
func (ebitenInput) AppendDroppedFiles(out []core.DroppedFile) []core.DroppedFile {
	fsys := ebiten.DroppedFiles()
	if fsys == nil {
		return out
	}
	return append(out, readDroppedFS(fsys, core.MaxDroppedFileBytes)...)
}
func (ebitenInput) AppendTouches(out []core.Touch) []core.Touch {
	ids := ebiten.AppendTouchIDs(nil)
	type touchEntry struct {
		id   int
		x, y int
	}
	entries := make([]touchEntry, 0, len(ids))
	active := make(map[int]bool, len(ids))
	for _, tid := range ids {
		id := int(tid)
		x, y := ebiten.TouchPosition(tid)
		entries = append(entries, touchEntry{id: id, x: x, y: y})
		active[id] = true
	}
	cancelled := cancelledTouchesForFrame(active)
	sort.Slice(entries, func(i, j int) bool { return entries[i].id < entries[j].id })
	for _, e := range entries {
		out = append(out, core.Touch{ID: e.id, X: e.x, Y: e.y, Cancelled: cancelled[e.id]})
	}
	return out
}

func coreToEbitenButton(b core.MouseButton) ebiten.MouseButton {
	switch b {
	case core.MouseButtonRight:
		return ebiten.MouseButtonRight
	case core.MouseButtonMiddle:
		return ebiten.MouseButtonMiddle
	default:
		return ebiten.MouseButtonLeft
	}
}

func coreToEbitenCursor(s core.CursorShape) ebiten.CursorShapeType {
	switch s {
	case core.CursorShapePointer:
		return ebiten.CursorShapePointer
	case core.CursorShapeEWResize:
		return ebiten.CursorShapeEWResize
	case core.CursorShapeNSResize:
		return ebiten.CursorShapeNSResize
	case core.CursorShapeMove:
		return ebiten.CursorShapeMove
	case core.CursorShapeText:
		return ebiten.CursorShapeText
	default:
		return ebiten.CursorShapeDefault
	}
}

// coreKeyToEbiten maps every core.Key glimmer names to its ebiten code. The
// inverse (ebitenKeyToCore) is derived in init.
var coreKeyToEbiten = map[core.Key]ebiten.Key{
	core.KeyA: ebiten.KeyA, core.KeyB: ebiten.KeyB, core.KeyC: ebiten.KeyC,
	core.KeyD: ebiten.KeyD, core.KeyE: ebiten.KeyE, core.KeyF: ebiten.KeyF,
	core.KeyG: ebiten.KeyG, core.KeyH: ebiten.KeyH, core.KeyI: ebiten.KeyI,
	core.KeyJ: ebiten.KeyJ, core.KeyK: ebiten.KeyK, core.KeyL: ebiten.KeyL,
	core.KeyM: ebiten.KeyM, core.KeyN: ebiten.KeyN, core.KeyO: ebiten.KeyO,
	core.KeyP: ebiten.KeyP, core.KeyQ: ebiten.KeyQ, core.KeyR: ebiten.KeyR,
	core.KeyS: ebiten.KeyS, core.KeyT: ebiten.KeyT, core.KeyU: ebiten.KeyU,
	core.KeyV: ebiten.KeyV, core.KeyW: ebiten.KeyW, core.KeyX: ebiten.KeyX,
	core.KeyY: ebiten.KeyY, core.KeyZ: ebiten.KeyZ,

	core.KeyArrowLeft: ebiten.KeyArrowLeft, core.KeyArrowRight: ebiten.KeyArrowRight,
	core.KeyArrowUp: ebiten.KeyArrowUp, core.KeyArrowDown: ebiten.KeyArrowDown,

	core.KeyEnter: ebiten.KeyEnter, core.KeyKPEnter: ebiten.KeyKPEnter,
	core.KeyEscape: ebiten.KeyEscape, core.KeyBackspace: ebiten.KeyBackspace,
	core.KeyDelete: ebiten.KeyDelete, core.KeyTab: ebiten.KeyTab,
	core.KeySpace: ebiten.KeySpace, core.KeyHome: ebiten.KeyHome,
	core.KeyEnd: ebiten.KeyEnd, core.KeyPageUp: ebiten.KeyPageUp,
	core.KeyPageDown: ebiten.KeyPageDown,
	core.KeySlash:    ebiten.KeySlash, core.KeyPeriod: ebiten.KeyPeriod,

	core.KeyShift: ebiten.KeyShift, core.KeyShiftLeft: ebiten.KeyShiftLeft,
	core.KeyShiftRight: ebiten.KeyShiftRight, core.KeyControl: ebiten.KeyControl,
	core.KeyAlt: ebiten.KeyAlt, core.KeyMeta: ebiten.KeyMeta,

	core.KeyMinus: ebiten.KeyMinus, core.KeyEqual: ebiten.KeyEqual,

	core.Key0: ebiten.Key0, core.Key1: ebiten.Key1, core.Key2: ebiten.Key2,
	core.Key3: ebiten.Key3, core.Key4: ebiten.Key4, core.Key5: ebiten.Key5,
	core.Key6: ebiten.Key6, core.Key7: ebiten.Key7, core.Key8: ebiten.Key8,
	core.Key9: ebiten.Key9,

	core.KeyF1: ebiten.KeyF1, core.KeyF2: ebiten.KeyF2, core.KeyF3: ebiten.KeyF3,
	core.KeyF4: ebiten.KeyF4, core.KeyF5: ebiten.KeyF5, core.KeyF6: ebiten.KeyF6,
	core.KeyF7: ebiten.KeyF7, core.KeyF8: ebiten.KeyF8, core.KeyF9: ebiten.KeyF9,
	core.KeyF10: ebiten.KeyF10, core.KeyF11: ebiten.KeyF11, core.KeyF12: ebiten.KeyF12,

	core.KeyKP0: ebiten.KeyKP0, core.KeyKP1: ebiten.KeyKP1, core.KeyKP2: ebiten.KeyKP2,
	core.KeyKP3: ebiten.KeyKP3, core.KeyKP4: ebiten.KeyKP4, core.KeyKP5: ebiten.KeyKP5,
	core.KeyKP6: ebiten.KeyKP6, core.KeyKP7: ebiten.KeyKP7, core.KeyKP8: ebiten.KeyKP8,
	core.KeyKP9: ebiten.KeyKP9, core.KeyKPAdd: ebiten.KeyKPAdd,
	core.KeyKPSubtract: ebiten.KeyKPSubtract, core.KeyKPMultiply: ebiten.KeyKPMultiply,
	core.KeyKPDivide: ebiten.KeyKPDivide, core.KeyKPDecimal: ebiten.KeyKPDecimal,
	core.KeyKPEqual: ebiten.KeyKPEqual,
}

var ebitenKeyToCore = map[ebiten.Key]core.Key{}

func init() {
	for ck, ek := range coreKeyToEbiten {
		ebitenKeyToCore[ek] = ck
	}
}
