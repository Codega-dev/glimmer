package core

// Key is a keyboard key, independent of any backend. The live app translates
// the windowing library's key codes into these at the input boundary (see
// mainwindow); headless code and widgets compare against the Key* constants
// without importing ebiten, so every widget package builds cgo-free.
//
// Values are glimmer's own (iota); they are NOT the backend's key codes — the
// boundary translates. Only add a constant here when a widget needs to name it.
type Key int32

const (
	KeyNone Key = iota
	KeyA
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ

	KeyArrowLeft
	KeyArrowRight
	KeyArrowUp
	KeyArrowDown

	KeyEnter
	KeyKPEnter
	KeyEscape
	KeyBackspace
	KeyDelete
	KeyTab
	KeySpace
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeySlash
	KeyPeriod

	KeyShift
	KeyShiftLeft
	KeyShiftRight
	KeyControl
	KeyAlt
	KeyMeta

	KeyMinus
	KeyEqual

	Key0
	Key1
	Key2
	Key3
	Key4
	Key5
	Key6
	Key7
	Key8
	Key9

	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12

	KeyKP0
	KeyKP1
	KeyKP2
	KeyKP3
	KeyKP4
	KeyKP5
	KeyKP6
	KeyKP7
	KeyKP8
	KeyKP9
	KeyKPAdd
	KeyKPSubtract
	KeyKPMultiply
	KeyKPDivide
	KeyKPDecimal
	KeyKPEqual
)
