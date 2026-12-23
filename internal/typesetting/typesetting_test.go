package typesetting

import "testing"

// TestVersionIsALinkedRelease: the probe sees the release a test binary links,
// so Pick has something to select on.
func TestVersionIsALinkedRelease(t *testing.T) {
	if v := Version(); v != "v0.3.0" && v != "v0.3.5" {
		t.Fatalf("Version() = %q: the probe advance is not one a known release produces", Version())
	}
}

func TestPickReturnsTheLinkedReleasesValue(t *testing.T) {
	v := Version()
	if got := Pick(map[string]string{v: "here", "v0.0.0-other": "elsewhere"}); got != "here" {
		t.Fatalf("Pick = %q, want the value for %s", got, v)
	}
}

func TestPickPanicsForAnUnknownRelease(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Pick returned a value for a release it has none for")
		}
	}()
	Pick(map[string]int{"v0.0.0-other": 1})
}
