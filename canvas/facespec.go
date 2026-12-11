package canvas

import (
	"encoding/binary"
	"strings"
)

// FaceSpec is the single seam through which every backend resolves a
// typeface: family, size, weight axis, and slant travel together, so no
// resolution step can silently drop one (the failure mode that erased
// bold/italic in themed custom fonts when the resolver took only
// family+size).
//
// Italic requests the slanted cut; Oblique is set by the resolver —
// never by callers — when no slanted cut exists and the family tolerates
// synthesis (see ObliqueAllowed). An oblique face shapes the upright
// outlines sheared by ObliqueSkew with advances unchanged, so measure,
// caret, wrapping, and paint agree by construction.
type FaceSpec struct {
	// Family names a custom typeface (e.g. "Roboto Flex"). "" selects
	// the bundled Fam below.
	Family string
	// Fam is the bundled fallback family (Sans/Mono/Serif).
	Fam Family
	// SizePx is the em size in pixels.
	SizePx float64
	// Weight is the variable wght axis value (400 regular, 700 bold).
	Weight int
	// Italic requests the slanted cut.
	Italic bool
	// Slant is the fvar slnt-axis value to shape with (0 = none). Set by
	// registries when satisfying italic from an in-file slant axis (see
	// SlntRange) — the host's own slant mechanism, strictly better
	// than shearing and needing no gate. Callers leave it zero; like
	// Oblique it travels in the cache key.
	Slant float32
	// Oblique synthesizes slant by shearing upright outlines. Set by
	// registries on the degrade path only, and only when no slnt axis
	// exists to drive; callers leave it false and real cuts always win
	// over it.
	Oblique bool
}

// Normalized returns s with the zero weight defaulted to regular.
func (s FaceSpec) Normalized() FaceSpec {
	if s.Weight <= 0 {
		s.Weight = 400
	}
	return s
}

// ObliqueSkew is the faux-italic shear factor (tan 12°): device x shifts
// right by ObliqueSkew per pixel of height above the baseline. The
// standard oblique angle — matches what browsers synthesize when a
// family ships no italic face.
const ObliqueSkew = 0.2126

// ObliqueAllowed reports whether faux-italic synthesis is acceptable for
// family. Obliquing is fine for grotesque/geometric faces but visibly
// wrong for handwriting, whose charm is its drawn slant — shearing those
// produces garbage, so they degrade to upright instead (audibly, via the
// registry's once-per-family log). Families whose file carries a slnt
// axis never reach this question: the axis is the host's own slant.
func ObliqueAllowed(family string) bool {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case "dancing script", "caveat":
		return false
	}
	return true
}

// SlntRange probes raw font bytes for an fvar slant axis (e.g. Roboto
// Flex, whose italics live as slnt in the same file rather than as a
// separate cut). Returns the axis minimum — the full slant to shape
// italic runs with — and true when present. Pure stdlib sfnt/fvar walk
// with bounds checks throughout; anything malformed reports absent
// rather than failing, since registries treat absence as "synthesize or
// degrade" and must never refuse a family over it.
func SlntRange(ttf []byte) (float32, bool) {
	if len(ttf) < 12 || string(ttf[0:4]) == "ttcf" {
		return 0, false
	}
	numTables := int(binary.BigEndian.Uint16(ttf[4:6]))
	if numTables <= 0 || numTables > 64 {
		return 0, false
	}
	for i := 0; i < numTables; i++ {
		off := 12 + i*16
		if off+16 > len(ttf) {
			return 0, false
		}
		if string(ttf[off:off+4]) != "fvar" {
			continue
		}
		foff := int(binary.BigEndian.Uint32(ttf[off+8 : off+12]))
		if foff+16 > len(ttf) {
			return 0, false
		}
		axisCount := int(binary.BigEndian.Uint16(ttf[foff+8 : foff+10]))
		axisSize := int(binary.BigEndian.Uint16(ttf[foff+10 : foff+12]))
		axesOff := foff + int(binary.BigEndian.Uint16(ttf[foff+4:foff+6]))
		if axisCount <= 0 || axisCount > 64 || axisSize < 20 {
			return 0, false
		}
		for a := 0; a < axisCount; a++ {
			r := axesOff + a*axisSize
			if r+20 > len(ttf) {
				return 0, false
			}
			if string(ttf[r:r+4]) != "slnt" {
				continue
			}
			min := fixed162ToFloat32(ttf[r+4 : r+8])
			if min >= 0 {
				return 0, false
			}
			return min, true
		}
		return 0, false
	}
	return 0, false
}

// fixed162ToFloat32 reads a big-endian Fixed 16.16 value.
func fixed162ToFloat32(b []byte) float32 {
	return float32(int32(binary.BigEndian.Uint32(b))) / 65536
}
