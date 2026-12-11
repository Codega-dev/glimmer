package theme

import (
	"strconv"
	"strings"
)

// SpaceValue is an authored spacing value: either a multiple of the spacing base
// unit (Units — follows the theme, the common case) or a raw pixel literal (Px with
// Raw set — the escape hatch for an off-scale value). It is the spacing analogue of
// [ColorValue]: the authored form, whose [SpaceValue.String] is its persisted
// encoding. Because a unit value is intrinsically base-relative, there is no
// token-vs-literal identity to track — Raw alone selects which field carries the
// value.
type SpaceValue struct {
	Units float64 // multiples of Tokens.SpacingBase (3 ⇒ Space(3)); used unless Raw
	Px    int     // literal pixels; used only when Raw
	Raw   bool    // true ⇒ Px is the value and Units is ignored
	// Name is the authored grid-unit constant (e.g. "InsetUnitLg" from
	// SpaceUnitNames); Units is its value. Empty means the value was authored
	// as a bare multiple, not as a name. Resolve and IsZero ignore it; only
	// String and ParseSpaceValue carry it.
	Name string
}

// UnitsSpace builds a theme-relative value of mult base units.
func UnitsSpace(mult float64) SpaceValue { return SpaceValue{Units: mult} }

// RawSpace builds a fixed-pixel value — the off-scale escape hatch.
func RawSpace(px int) SpaceValue { return SpaceValue{Px: px, Raw: true} }

// NamedSpace builds a theme-relative value from a SpaceUnitNames constant
// name (e.g. NamedSpace("InsetUnitLg")). ok is false for an unknown name.
func NamedSpace(name string) (SpaceValue, bool) {
	units, ok := SpaceUnitByName(name)
	if !ok {
		return SpaceValue{}, false
	}
	return SpaceValue{Units: units, Name: name}, true
}

// IsZero reports whether v carries no intent (no units, no raw pixels) — the
// "unset" sentinel a widget dimension FIELD uses to fall back to its derived
// default. Mirrors [DimValue.IsZero]. A field whose zero is a meaningful value
// must not use this sentinel.
func (v SpaceValue) IsZero() bool { return v.Units == 0 && v.Px == 0 && !v.Raw }

// Resolve returns the pixel value: the literal when Raw, else base×Units via
// [Tokens.Space] (which itself floors an unset base to the default grid unit).
func (v SpaceValue) Resolve(t Tokens) int {
	if v.Raw {
		return v.Px
	}
	return t.Space(v.Units)
}

// String encodes v for storage: "space:<Name>" for a named value
// ("space:InsetUnitLg"), "space:<mult>" for a unit value ("space:3",
// "space:0.5"), or the bare pixel count for a raw value ("12"). Exact inverse of
// [ParseSpaceValue]; nothing else should assemble or take apart a spacing string.
func (v SpaceValue) String() string {
	if v.Raw {
		return strconv.Itoa(v.Px)
	}
	if v.Name != "" {
		return "space:" + v.Name
	}
	return "space:" + strconv.FormatFloat(v.Units, 'g', -1, 64)
}

// ParseSpaceValue decodes the storage form produced by [SpaceValue.String]:
// "space:<f>" → a unit value, "space:<Name>" → the named table entry (Units
// from the table, Name kept), a bare integer → a raw pixel value. ok is false for
// anything else so a caller keeps its previous value rather than snapping to zero.
func ParseSpaceValue(s string) (SpaceValue, bool) {
	if rest, ok := strings.CutPrefix(s, "space:"); ok {
		if f, err := strconv.ParseFloat(rest, 64); err == nil {
			return UnitsSpace(f), true
		}
		if units, ok := SpaceUnitByName(rest); ok {
			return SpaceValue{Units: units, Name: rest}, true
		}
		return SpaceValue{}, false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return RawSpace(n), true
	}
	return SpaceValue{}, false
}

// SpaceValueForPx captures a resolved pixel value back into an authorable
// SpaceValue, preferring a scale rung that currently resolves to px (so the value
// keeps following the theme) and falling back to a raw literal otherwise. It is the
// natural inverse of [SpaceValue.Resolve] for a consumer that only has the flattened
// pixel value — e.g. seeding the picker from a widget's existing padding.
// It never produces a name: a captured pixel value is a bare multiple.
func SpaceValueForPx(px int, t Tokens) SpaceValue {
	for _, m := range SpacingScale {
		if t.Space(m) == px {
			return UnitsSpace(m)
		}
	}
	return RawSpace(px)
}
