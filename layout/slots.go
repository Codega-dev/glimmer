package layout

// slot carries one child's (or, for GridLayout, one row's/column's) sizing
// inputs for a single axis, consumed by distributeStretch and
// shrinkProportional. natural is the unconstrained size on that axis — also
// the starting value the paired sizes slice must already hold; min and max
// are the Hints floor/ceiling on that axis (max == 0 means unbounded);
// stretch is the stretch weight on that axis (0 means fixed: the slot never
// grows into leftover space and never shrinks below natural). VerticalLayout
// and HorizontalLayout build one slot per child directly from Hints; Grid
// builds one slot per row (aggregating StretchV/Max.H/Min.H across the row's
// cells) and one per column (aggregating StretchH/Max.W/Min.W across the
// column's cells), since a row or column's size is shared by every cell in it.
type slot struct {
	natural int
	min     int
	max     int
	stretch int
}

// distributeStretch hands extra space (leftover) to slots with positive
// stretch weight, proportionally to weight, clamping each at its max (0 ==
// unbounded) on that axis; room a slot can't claim because it capped out is
// redistributed among the remaining stretchy slots. Mutates sizes in place —
// sizes must already hold each slot's natural size on entry. A proportional
// share that rounds to zero still claims one pixel from the heaviest
// remaining slot so leftover pixels are never silently lost to truncation.
func distributeStretch(sizes []int, slots []slot, leftover, totalStretch int) {
	if totalStretch <= 0 || leftover <= 0 {
		return
	}
	type active struct {
		index   int
		weight  int
		max     int
		current int
	}
	actives := make([]active, 0, len(slots))
	for i, s := range slots {
		if s.stretch <= 0 {
			continue
		}
		actives = append(actives, active{index: i, weight: s.stretch, max: s.max, current: sizes[i]})
	}
	for leftover > 0 && len(actives) > 0 {
		weights := 0
		for _, a := range actives {
			weights += a.weight
		}
		if weights == 0 {
			break
		}
		give := leftover
		next := actives[:0]
		distributed := 0
		for _, a := range actives {
			share := give * a.weight / weights
			if share == 0 && give > 0 {
				// Give one pixel to the heaviest remaining slot to
				// avoid stalling on tiny remainders.
				share = 1
			}
			roomLeft := -1
			if a.max > 0 {
				roomLeft = a.max - a.current
				if roomLeft < 0 {
					roomLeft = 0
				}
			}
			if roomLeft >= 0 && share > roomLeft {
				share = roomLeft
			}
			a.current += share
			sizes[a.index] = a.current
			distributed += share
			if roomLeft < 0 || a.current < a.max {
				next = append(next, a)
			}
			if distributed >= leftover {
				break
			}
		}
		if distributed == 0 {
			break
		}
		leftover -= distributed
		actives = next
	}
}

// shrinkProportional removes overflow pixels from the slots with a positive
// stretch weight only, weighted by natural size, clamping each at its min on
// that axis. A slot with stretch == 0 keeps its natural size: a layout never
// squeezes a child that did not ask to stretch below what it measured (CSS
// flex's min-size: auto). If the stretch slots all reach their min before the
// overflow is absorbed, or there are none, the remainder stays overflow: sizes
// never go negative, and the children run past the area's main-axis end for
// the host to clip or scroll. Mutates sizes in place — sizes must already hold
// each slot's natural size on entry.
func shrinkProportional(sizes []int, slots []slot, overflow int) {
	if overflow <= 0 {
		return
	}
	type active struct {
		index   int
		natural int
		min     int
	}
	actives := make([]active, 0, len(slots))
	for i, s := range slots {
		if s.stretch <= 0 {
			continue
		}
		actives = append(actives, active{index: i, natural: s.natural, min: s.min})
	}
	for overflow > 0 && len(actives) > 0 {
		totalNat := 0
		for _, a := range actives {
			totalNat += a.natural
		}
		if totalNat <= 0 {
			break
		}
		next := actives[:0]
		removed := 0
		for _, a := range actives {
			share := overflow * a.natural / totalNat
			if share == 0 && overflow > 0 {
				share = 1
			}
			room := sizes[a.index] - a.min
			if room < 0 {
				room = 0
			}
			if share > room {
				share = room
			}
			sizes[a.index] -= share
			removed += share
			if sizes[a.index] > a.min {
				next = append(next, a)
			}
			if removed >= overflow {
				break
			}
		}
		if removed == 0 {
			break
		}
		overflow -= removed
		actives = next
	}
}
