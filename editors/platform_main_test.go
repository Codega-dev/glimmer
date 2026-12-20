package editors

import (
	"os"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestMain(m *testing.M) {
	// Existing tests drive Ctrl chords; tests that need a Mac pin it
	// themselves.
	restore := core.SetPlatformForTest(core.PlatformOther)
	code := m.Run()
	restore()
	os.Exit(code)
}
