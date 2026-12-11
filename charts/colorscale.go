package charts

import "sort"

// ColorScale assigns palette slots to series by name, so several charts agree
// on what colour a given series is.
//
// A chart on its own colours by position: first series drawn takes the first
// slot. Put two charts side by side and that breaks down — a plugin that is
// alone on one chart and second on another gets two different colours, and the
// reader has to re-learn the key for every panel. Sharing one scale makes the
// name the thing that carries the colour, which is what a legend implies it
// already does.
//
// This is the grammar-of-graphics idea that a scale spans the panels it is
// shared across, rather than being re-fitted per panel.
//
// Slots are handed out first-come and never renumbered: a series that arrives
// later takes the next free slot rather than shuffling the colours a reader is
// already looking at. Within one batch names are sorted, so a single chart's
// own series are assigned deterministically.
//
// **invariant:** once a name has a slot it keeps it for the scale's lifetime.
type ColorScale struct {
	slots map[string]int
	next  int
}

// NewColorScale returns an empty scale. Charts that should agree on colour
// share one; a chart with no scale colours by position, which is the right
// behaviour for a chart standing alone.
func NewColorScale() *ColorScale {
	return &ColorScale{slots: map[string]int{}}
}

// Assign registers a batch of series names, giving each an unused slot. Names
// already known keep the slot they have. Sorting the batch keeps one chart's
// own assignment independent of the order its frames happened to arrive in.
func (s *ColorScale) Assign(names []string) {
	if s == nil || len(names) == 0 {
		return
	}
	fresh := make([]string, 0, len(names))
	for _, n := range names {
		if n == "" {
			continue
		}
		if _, known := s.slots[n]; !known {
			fresh = append(fresh, n)
		}
	}
	if len(fresh) == 0 {
		return
	}
	sort.Strings(fresh)
	if s.slots == nil {
		s.slots = map[string]int{}
	}
	for _, n := range fresh {
		if _, known := s.slots[n]; known {
			continue // a duplicate within the batch
		}
		s.slots[n] = s.next
		s.next++
	}
}

// Slot is the palette index for a name, registering it if new.
func (s *ColorScale) Slot(name string) int {
	if s == nil {
		return 0
	}
	if i, ok := s.slots[name]; ok {
		return i
	}
	s.Assign([]string{name})
	return s.slots[name]
}

// Len is how many distinct series the scale has seen. One means the whole
// group speaks about a single thing, which is what lets a chart take the
// theme's own accent instead of a categorical slot.
func (s *ColorScale) Len() int {
	if s == nil {
		return 0
	}
	return len(s.slots)
}
