package theme

// WidgetSet declares which named catalog widgets a theme exposes in
// host surfaces. Keys are catalog.Widget.Name values; the catalog
// package is not imported here so that theme stays a leaf of the import
// graph.
//
// Names and groups are owned by the catalog — a theme never renames or
// regroups widgets. Light and Dark differ only in color tokens.
//
// **invariant:** key strings match registered catalog.Widget.Name values;
// entries only control palette visibility, never lookup. Validation is
// lazy at lookup time (themes may be built before all widget packages
// have registered).
type WidgetSet struct {
	// Entries is keyed by catalog widget Name. Absence of a key means
	// "not in this theme's set."
	Entries map[string]WidgetSetEntry
}

// WidgetSetEntry is the per-widget configuration within a WidgetSet.
type WidgetSetEntry struct {
	// Hidden removes this entry from host palettes while still
	// allowing runtime construction via catalog.Get. Useful for deprecated
	// widgets the theme wants to keep working but stop advertising.
	Hidden bool
}

// Includes reports whether name (a canonical catalog Name) is a member of
// this set. A WidgetSet with a nil Entries map includes nothing.
func (s WidgetSet) Includes(name string) bool {
	if s.Entries == nil {
		return false
	}
	_, ok := s.Entries[name]
	return ok
}
