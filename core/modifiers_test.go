package core

import "testing"

// TestModifiersPrimary pins the platform-primary modifier contract the
// Tree's multi-select gestures read: Ctrl, or Cmd (Meta) on macOS.
func TestModifiersPrimary(t *testing.T) {
	if ModMeta == 0 {
		t.Fatal("ModMeta must be a non-zero modifier bit")
	}
	if ModMeta&(ModShift|ModCtrl|ModAlt) != 0 {
		t.Fatalf("ModMeta must not alias another modifier bit: %v", ModMeta)
	}
	cases := []struct {
		name string
		mods Modifiers
		want bool
	}{
		{"none", 0, false},
		{"shift", ModShift, false},
		{"alt", ModAlt, false},
		{"ctrl", ModCtrl, true},
		{"meta", ModMeta, true},
		{"ctrl+shift", ModCtrl | ModShift, true},
		{"meta+shift", ModMeta | ModShift, true},
		{"ctrl+meta", ModCtrl | ModMeta, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.mods.Primary(); got != tc.want {
				t.Errorf("(%v).Primary() = %v, want %v", tc.mods, got, tc.want)
			}
		})
	}
}
