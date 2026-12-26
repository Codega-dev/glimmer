package core

import "math"

// WheelSteps turns wheel movement into whole pixels (or lines, or rows) and
// keeps the fraction for the next event. A trackpad sends many events of a
// small part of a notch each: cut to whole steps one by one they would all be
// nothing. The zero value is ready to use; keep one per scrolled axis.
//
// **invariant:** the sum of what Take returned differs from the sum of what it
// was given by less than one step, for as long as the direction stays the same.
type WheelSteps struct{ rest float64 }

// maxWheelSteps is more than any view scrolls by and fits any int with room.
const maxWheelSteps = 1 << 30

// Take adds delta and returns the whole steps there are now, cut toward zero.
// A change of direction drops the fraction left from the other way, so turning
// round answers at once. A delta that is no number, or infinite, is no movement,
// and none is larger than maxWheelSteps.
func (w *WheelSteps) Take(delta float64) int {
	if math.IsNaN(delta) || math.IsInf(delta, 0) {
		return 0
	}
	delta = min(max(delta, -maxWheelSteps), maxWheelSteps)
	if delta*w.rest < 0 {
		w.rest = 0
	}
	sum := w.rest + delta
	whole := math.Trunc(sum)
	// A sum of tenths ends a hair under the whole number it means.
	if near := math.Round(sum); math.Abs(sum-near) < 1e-6 {
		whole = near
	}
	w.rest = sum - whole
	return int(whole)
}

// Scroll moves offset by delta steps within 0 and limit. used reports whether
// the view took the movement: it moved, or it keeps a fraction to move by
// later. Unused movement belongs to an outer scroll; at either end no fraction
// is kept, so the outer one gets all of it.
func (w *WheelSteps) Scroll(offset, limit int, delta float64) (next int, used bool) {
	next = min(max(offset+w.Take(delta), 0), max(limit, 0))
	if (delta < 0 && next == 0) || (delta > 0 && next >= limit) {
		w.rest = 0
	}
	return next, next != offset || w.rest != 0
}
