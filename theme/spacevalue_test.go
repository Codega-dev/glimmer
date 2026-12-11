package theme

import "testing"

func TestSpaceValue_StringRoundTrip(t *testing.T) {
	cases := []SpaceValue{UnitsSpace(3), UnitsSpace(0.5), UnitsSpace(8), RawSpace(12), RawSpace(0)}
	for _, want := range cases {
		got, ok := ParseSpaceValue(want.String())
		if !ok {
			t.Errorf("ParseSpaceValue(%q) not ok", want.String())
			continue
		}
		if got != want {
			t.Errorf("round-trip %q: got %+v want %+v", want.String(), got, want)
		}
	}
	// Whole multiples must not gain a decimal point.
	if s := UnitsSpace(3).String(); s != "space:3" {
		t.Errorf("UnitsSpace(3).String() = %q, want space:3", s)
	}
	if _, ok := ParseSpaceValue("garbage"); ok {
		t.Error("ParseSpaceValue(garbage) should be !ok")
	}
}

func TestSpaceValue_ResolveAndCapture(t *testing.T) {
	tk := Tokens{SpacingBase: 4}
	if got := UnitsSpace(3).Resolve(tk); got != 12 {
		t.Errorf("UnitsSpace(3).Resolve = %d, want 12", got)
	}
	if got := RawSpace(13).Resolve(tk); got != 13 {
		t.Errorf("RawSpace(13).Resolve = %d, want 13", got)
	}
	// A grid-aligned pixel captures back to a unit rung; an off-scale one stays raw.
	if got := SpaceValueForPx(12, tk); got != UnitsSpace(3) {
		t.Errorf("SpaceValueForPx(12) = %+v, want UnitsSpace(3)", got)
	}
	if got := SpaceValueForPx(13, tk); got != RawSpace(13) {
		t.Errorf("SpaceValueForPx(13) = %+v, want RawSpace(13)", got)
	}
}

func TestSpaceValueNamedRoundTrip(t *testing.T) {
	v, ok := ParseSpaceValue("space:InsetUnitLg")
	if !ok {
		t.Fatal("ParseSpaceValue(space:InsetUnitLg) not ok")
	}
	if v.Units != 4 {
		t.Errorf("Units = %v, want 4", v.Units)
	}
	if v.Name != "InsetUnitLg" {
		t.Errorf("Name = %q, want InsetUnitLg", v.Name)
	}
	if s := v.String(); s != "space:InsetUnitLg" {
		t.Errorf("String() = %q, want space:InsetUnitLg", s)
	}
	if got := v.Resolve(Tokens{SpacingBase: 4}); got != 16 {
		t.Errorf("Resolve at base 4 = %d, want 16", got)
	}
	if got := v.Resolve(Tokens{SpacingBase: 5}); got != 20 {
		t.Errorf("Resolve at base 5 = %d, want 20", got)
	}
	// A named value carries no extra identity: zero-ness and resolution
	// match its bare multiple.
	if v.IsZero() != UnitsSpace(4).IsZero() {
		t.Error("named value IsZero disagrees with its bare multiple")
	}
	if got := v.Resolve(Tokens{SpacingBase: 4}); got != UnitsSpace(4).Resolve(Tokens{SpacingBase: 4}) {
		t.Error("named value Resolve disagrees with its bare multiple")
	}
}

func TestParseSpaceValueUnknownName(t *testing.T) {
	if _, ok := ParseSpaceValue("space:NoSuchUnit"); ok {
		t.Error("ParseSpaceValue(space:NoSuchUnit) should be !ok")
	}
}
