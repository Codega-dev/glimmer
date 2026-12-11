package inputs

// ColumnSizing selects how a column derives its width. The four values are
// the four useful combinations of CSS flexbox's basis/grow pair, named:
//
//	ColumnAuto     flex: 1 1 auto   fit content, then share leftover space
//	ColumnContent  flex: 0 1 auto   fit content exactly, never grow
//	ColumnFixed    flex: 0 0 Width  pinned to Width
//	ColumnStretch  flex: N 1 0      ignore content, split space by Flex weight
//
// ColumnAuto is the zero value because it is what a column almost always
// wants: no configuration produces a grid that fits its content and fills
// its bounds. A column never grows unless its sizing says it may, so a Tree
// whose columns are all Fixed/Content stops short of its right edge rather
// than silently inflating a column the caller pinned — there is no
// "stretch the last one" special case anywhere in the resolver.
type ColumnSizing int

const (
	ColumnAuto ColumnSizing = iota
	ColumnContent
	ColumnFixed
	ColumnStretch
)

// grows reports whether this sizing lets the column claim leftover space.
func (s ColumnSizing) grows() bool {
	return s == ColumnAuto || s == ColumnStretch
}

// columnSpec is one column's sizing input, reduced to plain numbers so the
// resolver can be exercised without building a Tree. The Tree derives
// content and min from its cells; everything else comes off TreeColumn.
type columnSpec struct {
	sizing  ColumnSizing
	width   int // basis when sizing == ColumnFixed
	flex    int // share among growers; <= 0 reads as 1
	min     int // hard floor — a cell narrower than this clips
	max     int // 0 = unbounded
	content int // measured natural width of header + widest cell
}

// resolveColumnWidths turns column specs into pixel widths totalling at most
// available, following CSS flexbox's resolve-flexible-lengths (§9.7): pick a
// base size per column, then grow or shrink toward the target, re-freezing
// any column that hits a min/max clamp and redistributing its violation to
// the columns still free to move.
//
// That freeze-and-redistribute loop is the part a single-pass "divide the
// leftover N ways" gets wrong: a column whose floor exceeds its even share
// silently blows the total, and correcting it afterwards dumps the whole
// error onto whichever unrelated column happens to have slack.
//
// When free space remains and no column may grow, the remainder is left
// unclaimed — the caller paints past the last column's edge. When the
// columns cannot shrink far enough to fit, the total exceeds available and
// the caller clips (or scrolls); crushing a column below its floor breaks
// both paint clipping and hit-testing on the widget inside it.
func resolveColumnWidths(specs []columnSpec, available int) []int {
	w := make([]int, len(specs))
	if len(specs) == 0 {
		return w
	}
	used := 0
	for i, s := range specs {
		base := s.content
		switch s.sizing {
		case ColumnFixed:
			base = s.width
		case ColumnStretch:
			base = 0
		}
		if base < 0 {
			base = 0
		}
		if s.sizing.grows() {
			// A grower's floor is applied as a violation inside growColumns, not
			// pre-clamped here: starting it at its min would let it keep a full
			// share of the leftover on top of the floor and starve its peers.
			w[i] = base
		} else {
			w[i] = clampWidth(base, s.min, s.max)
		}
		used += w[i]
	}
	if free := available - used; free > 0 {
		growColumns(w, specs, free)
	}
	// Floors that growing could not satisfy — or that never saw free space to
	// work with — apply unconditionally; the shrink pass then reclaims whatever
	// overflow that causes from the slack still available elsewhere.
	total := 0
	for i, s := range specs {
		if w[i] < s.min {
			w[i] = s.min
		}
		total += w[i]
	}
	if total > available {
		shrinkColumns(w, specs, total-available)
	}
	return w
}

// growColumns hands free pixels to the growable columns in proportion to
// their flex weight, freezing any that reach their max and re-splitting what
// they could not take among the rest.
func growColumns(w []int, specs []columnSpec, free int) {
	active := make([]int, 0, len(specs))
	for i, s := range specs {
		if s.sizing.grows() && (s.max <= 0 || w[i] < s.max) {
			active = append(active, i)
		}
	}
	for free > 0 && len(active) > 0 {
		totalFlex := 0
		for _, i := range active {
			totalFlex += flexOf(specs[i])
		}
		share := make([]int, len(active))
		granted := 0
		for n, i := range active {
			// The last active column absorbs the integer-division remainder so
			// the grid lands on exactly `available` instead of a pixel short.
			if n == len(active)-1 {
				share[n] = free - granted
			} else {
				share[n] = free * flexOf(specs[i]) / totalFlex
			}
			granted += share[n]
		}
		// Freeze every column its share pushes outside [min, max], then re-split
		// among the rest with only the space those columns did not consume. A
		// column freezing at its min can consume MORE than its share, so free
		// may go negative here — the caller's floor-and-shrink pass settles it.
		clamped := false
		rest := active[:0:0]
		for n, i := range active {
			target := w[i] + share[n]
			switch s := specs[i]; {
			case s.max > 0 && target > s.max:
				free -= s.max - w[i]
				w[i] = s.max
				clamped = true
			case target < s.min:
				free -= s.min - w[i]
				w[i] = s.min
				clamped = true
			default:
				rest = append(rest, i)
			}
		}
		if !clamped {
			for n, i := range active {
				w[i] += share[n]
			}
			return
		}
		active = rest
	}
}

// shrinkColumns reclaims over pixels from the columns with room above their
// floor, in proportion to how much slack each has, freezing any that reach
// their min and re-splitting the rest. Proportional-to-slack means a wide
// text column ellipsizes before a narrow interactive one is crushed.
//
// ColumnFixed does not participate: it is flex: 0 0 Width, shrink factor zero.
// A caller who pins a column to 200px means 200px, so when the pinned columns
// alone overrun the viewport the grid overflows and the host scrolls (ScrollX)
// rather than quietly rendering them at half the width that was asked for.
func shrinkColumns(w []int, specs []columnSpec, over int) {
	for over > 0 {
		totalSlack := 0
		for i, s := range specs {
			if slack := shrinkSlack(w[i], s); slack > 0 {
				totalSlack += slack
			}
		}
		if totalSlack == 0 {
			return // every column sits on its floor; the caller clips
		}
		take := over
		if take > totalSlack {
			take = totalSlack
		}
		taken := 0
		for i, s := range specs {
			slack := shrinkSlack(w[i], s)
			if slack <= 0 {
				continue
			}
			cut := take * slack / totalSlack
			if cut > slack {
				cut = slack
			}
			w[i] -= cut
			taken += cut
		}
		if taken == 0 {
			// Integer division starved every column (take < totalSlack and each
			// share rounded to zero). Peel one pixel off the widest slack so the
			// loop cannot spin.
			widest, best := -1, 0
			for i, s := range specs {
				if slack := shrinkSlack(w[i], s); slack > best {
					widest, best = i, slack
				}
			}
			if widest < 0 {
				return
			}
			w[widest]--
			taken = 1
		}
		over -= taken
	}
}

// shrinkSlack is how much width column i can still give back: the room above
// its floor, or none at all for ColumnFixed, which is pinned and yields to
// horizontal overflow instead. MinWidth still floors every other mode.
func shrinkSlack(w int, s columnSpec) int {
	if s.sizing == ColumnFixed {
		return 0
	}
	return w - s.min
}

// flexOf is the column's grow weight. A growing column with no weight set
// reads as 1 — weight 0 would mean "does not grow", which ColumnContent
// already says more clearly.
func flexOf(s columnSpec) int {
	if s.flex <= 0 {
		return 1
	}
	return s.flex
}

// clampWidth pins v into [min, max]. max == 0 means unbounded, and min wins
// over max when a caller sets them inconsistently — the floor exists to stop
// a cell widget clipping, which is the more damaging failure.
func clampWidth(v, min, max int) int {
	if v < 0 {
		v = 0
	}
	if max > 0 && v > max {
		v = max
	}
	if v < min {
		v = min
	}
	return v
}
