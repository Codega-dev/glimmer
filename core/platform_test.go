package core

import (
	"runtime"
	"testing"
)

func TestSetPlatformForTestRestores(t *testing.T) {
	before := CurrentPlatform()
	restore := SetPlatformForTest(PlatformMac)
	if CurrentPlatform() != PlatformMac {
		t.Fatalf("CurrentPlatform() = %v, want %v", CurrentPlatform(), PlatformMac)
	}
	restore()
	if CurrentPlatform() != before {
		t.Fatalf("CurrentPlatform() after restore = %v, want %v", CurrentPlatform(), before)
	}
}

func TestDetectHostPlatformMatchesGOOS(t *testing.T) {
	got := detectHostPlatform()
	want := PlatformOther
	if runtime.GOOS == "darwin" || runtime.GOOS == "ios" {
		want = PlatformMac
	}
	if got != want {
		t.Fatalf("detectHostPlatform() = %v, want %v", got, want)
	}
}
