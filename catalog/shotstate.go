package catalog

// ShotState is an interaction state a static render can force a widget into,
// so screenshot tooling captures hover / focus / pressed / disabled chrome
// without a live event loop. renderCombo in cmd/variant-shots builds a fresh
// widget and draws it with no dispatcher, so these states never activate
// naturally; a ShotStater lets the tool drive them for one frame.
//
// ShotNormal (the zero value) is the resting state.
type ShotState int

const (
	ShotNormal ShotState = iota
	ShotHover
	ShotFocus
	ShotPressed
	ShotDisabled
)

// String returns the state's slug (also the shot's file name).
func (s ShotState) String() string {
	switch s {
	case ShotHover:
		return "hover"
	case ShotFocus:
		return "focused"
	case ShotPressed:
		return "pressed"
	case ShotDisabled:
		return "disabled"
	default:
		return "normal"
	}
}

// ShotStater is implemented by widgets that can force their reported
// interaction state for a single static render (screenshot tooling only).
//
// The implementation must drive the SAME internal flags the live dispatcher
// would set for that interaction — its hovered / pressed / focused / enabled
// state — and re-resolve its visual style, so the shot reflects the widget's
// real state-layer styling (render.ApplyStateLayer / DisabledFill /
// DisabledContent) rather than a bespoke preview. It must NOT reach into the
// render layer directly.
//
// SetShotState reports whether the widget models the requested state: false
// means "not applicable" (e.g. a plain Button has no distinct focus chrome, a
// Spacer has no interaction chrome at all) and the caller should skip that
// shot. ShotNormal must reset to the resting state and return true. Each call
// is expected to start from a clean state, so the caller can drive states in
// any order on a fresh instance.
//
// **invariant:** SetShotState is a pure visual-state override for a single
// static render — it mutates only the widget's own interaction flags and never
// publishes signals, opens overlays, or otherwise fires the side effects a
// real gesture would.
type ShotStater interface {
	SetShotState(ShotState) bool
}

// ShotOpener is implemented by widgets that draw only while open (Dialog,
// Menu, ToolTip, Drawer, Backdrop, OpenFileDialog, ImageDialog, LinkDialog).
// It is for picture tools only: the widget opens itself through the same
// call its live code uses (Dialog.Show, Menu.Show, ToolTip.Open, the Open
// field), so the picture shows the real open chrome, and it returns with
// the widget at its resting open frame, with no opening animation in
// progress.
//
// **invariant:** OpenForShot must not fire the side effects of a real open
// beyond the visual open itself — no signals, no focus changes that
// outlive the shot.
type ShotOpener interface {
	OpenForShot(screenW, screenH int)
}
