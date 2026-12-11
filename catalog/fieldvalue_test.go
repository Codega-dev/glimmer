package catalog

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestFieldValueRoundTrip: every conditionable field type encodes to the
// stored string and decodes back to the same Go-typed value.
func TestFieldValueRoundTrip(t *testing.T) {
	type mode int
	enum := FieldSpec{Name: "Mode", Type: FieldEnum, Options: []FieldOption{{Value: mode(0), Label: "Off"}, {Value: mode(1), Label: "On"}}}
	cases := []struct {
		spec FieldSpec
		v    any
	}{
		{FieldSpec{Type: FieldBool}, true},
		{FieldSpec{Type: FieldInt}, 42},
		{FieldSpec{Type: FieldFloat}, 2.5},
		{FieldSpec{Type: FieldString}, "hello"},
		{FieldSpec{Type: FieldIcon}, "warning"},
		{FieldSpec{Type: FieldColor}, theme.TokenColor(theme.ColorError)},
		{FieldSpec{Type: FieldColor}, theme.ColorValue{}},
		{FieldSpec{Type: FieldDim}, theme.DimValue{Literal: 3}},
		{enum, mode(1)},
	}
	for _, tc := range cases {
		s, ok := EncodeFieldValue(tc.spec, tc.v)
		if !ok {
			t.Errorf("%v %v: encode refused", tc.spec.Type, tc.v)
			continue
		}
		got, err := DecodeFieldValue(tc.spec, s)
		if err != nil {
			t.Errorf("%v %q: decode: %v", tc.spec.Type, s, err)
			continue
		}
		if got != tc.v {
			t.Errorf("%v: %v → %q → %v", tc.spec.Type, tc.v, s, got)
		}
	}
	if _, err := DecodeFieldValue(enum, "Sideways"); err == nil {
		t.Error("an unknown enum label must not decode")
	}
	if Conditionable(FieldSpec{Type: FieldFunc}) {
		t.Error("a callback field has no value to condition")
	}
}

// TestDecodeFieldValueRefusesListFields: a FieldString spec whose Default is
// a list (not a string) cannot take a scalar row value — decoding one value
// must error instead of handing spec.Set a string it would panic on. A plain
// string spec and a nil-Default string spec still decode the string.
func TestDecodeFieldValueRefusesListFields(t *testing.T) {
	list := FieldSpec{Name: "Options", Type: FieldString, Default: []string(nil)}
	if _, err := DecodeFieldValue(list, "a,b"); err == nil {
		t.Error("DecodeFieldValue(list-backed Options, \"a,b\") = nil error, want the takes-a-list error")
	}
	plain := FieldSpec{Name: "Value", Type: FieldString, Default: ""}
	if v, err := DecodeFieldValue(plain, "x"); err != nil || v != "x" {
		t.Errorf("DecodeFieldValue(plain string, \"x\") = %v, %v; want \"x\", nil", v, err)
	}
	blank := FieldSpec{Name: "Value", Type: FieldString}
	if v, err := DecodeFieldValue(blank, "x"); err != nil || v != "x" {
		t.Errorf("DecodeFieldValue(nil-Default string, \"x\") = %v, %v; want \"x\", nil", v, err)
	}
}
