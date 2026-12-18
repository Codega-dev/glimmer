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

	t.Run("PlatformOther", func(t *testing.T) {
		restore := SetPlatformForTest(PlatformOther)
		defer restore()
		cases := []struct {
			name string
			mods Modifiers
			want bool
		}{
			{"none", 0, false},
			{"shift", ModShift, false},
			{"alt", ModAlt, false},
			{"ctrl", ModCtrl, true},
			{"meta", ModMeta, false},
			{"ctrl+shift", ModCtrl | ModShift, true},
			{"meta+shift", ModMeta | ModShift, false},
			{"ctrl+meta", ModCtrl | ModMeta, true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := tc.mods.Primary(); got != tc.want {
					t.Errorf("(%v).Primary() = %v, want %v", tc.mods, got, tc.want)
				}
			})
		}
	})

	t.Run("PlatformMac", func(t *testing.T) {
		restore := SetPlatformForTest(PlatformMac)
		defer restore()
		cases := []struct {
			name string
			mods Modifiers
			want bool
		}{
			{"none", 0, false},
			{"shift", ModShift, false},
			{"alt", ModAlt, false},
			{"ctrl", ModCtrl, false},
			{"meta", ModMeta, true},
			{"ctrl+shift", ModCtrl | ModShift, false},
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
	})
}

func TestModifiersMatches(t *testing.T) {
	if ModPrimary&(ModShift|ModCtrl|ModAlt|ModMeta) != 0 {
		t.Fatalf("ModPrimary must not alias a real modifier bit: %v", ModPrimary)
	}

	type mc struct {
		binding, event Modifiers
		want           bool
	}
	run := func(p Platform, cases []mc) {
		restore := SetPlatformForTest(p)
		defer restore()
		for _, tc := range cases {
			if got := tc.event.Matches(tc.binding); got != tc.want {
				t.Errorf("platform=%v binding=%v event=%v: got %v, want %v", p, tc.binding, tc.event, got, tc.want)
			}
		}
	}

	run(PlatformOther, []mc{
		{ModPrimary, ModCtrl, true},
		{ModPrimary, ModMeta, false},
		{ModPrimary, ModCtrl | ModMeta, false},
		{ModPrimary | ModShift, ModCtrl | ModShift, true},
		{ModPrimary, ModCtrl | ModAlt, false},
		{ModPrimary | ModCtrl, ModCtrl, false},
	})
	run(PlatformMac, []mc{
		{ModPrimary, ModMeta, true},
		{ModPrimary, ModCtrl, false},
		{ModPrimary | ModShift, ModMeta | ModShift, true},
		{ModPrimary | ModShift, ModMeta, false},
	})
	run(PlatformOther, []mc{
		{ModCtrl, ModCtrl, true},
		{ModCtrl, ModMeta, false},
		{0, 0, true},
		{0, ModShift, false},
	})
	run(PlatformMac, []mc{
		{ModCtrl, ModCtrl, true},
		{ModCtrl, ModMeta, false},
		{0, 0, true},
		{0, ModShift, false},
	})
}
