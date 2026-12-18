package core

// Platform identifies the host platform for primary-modifier handling.
//
// **invariant:** Platform is a value type whose constants are immutable;
// the process-wide current value is read through CurrentPlatform and changed
// only by SetPlatformForTest.
type Platform int

const (
	// PlatformOther is the zero value: every platform that is not macOS.
	PlatformOther Platform = iota
	// PlatformMac is macOS (and iOS, which shares its modifier conventions).
	PlatformMac
)

// currentPlatform is the process-wide platform value. It is read on the UI
// goroutine only; SetPlatformForTest is the only writer.
var currentPlatform Platform = detectHostPlatform()

// CurrentPlatform reports the platform the UI is running on. It is read on
// the UI goroutine only.
func CurrentPlatform() Platform { return currentPlatform }

// SetPlatformForTest pins the platform for the duration of a test and returns
// a function that restores the previous value. It exists for tests only; no
// production code calls it.
func SetPlatformForTest(p Platform) func() {
	prev := currentPlatform
	currentPlatform = p
	return func() { currentPlatform = prev }
}

// PrimaryModifier is the modifier bit that acts as the platform primary key:
// ModMeta (Cmd) on macOS, ModCtrl elsewhere.
func PrimaryModifier() Modifiers {
	if CurrentPlatform() == PlatformMac {
		return ModMeta
	}
	return ModCtrl
}
