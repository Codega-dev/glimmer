package theme

// SpaceUnit pairs a grid-unit constant's Go name with its value in
// SpacingBase units. SpaceUnitNames is the table the designer reads and
// writes: garnish persists an authored spacing as space:<Name> and resolves
// it back through this table, so it must name every grid-unit constant in
// this package. A new grid-unit constant must be added to it.
//
// (The plan drafts this row as `type SpaceUnitName struct { Name string;
// Units float64 }`, but that name is taken by the value→names lookup below —
// a type and a func cannot share one Go name — so the row is SpaceUnit and
// the two lookups keep the specified names.)
type SpaceUnit struct {
	Name  string
	Units float64
	Use   string // what the role is typically used for, shown by the designer; empty for a sizing multiple that is not a spacing role
}

// SpaceUnitNames lists every exported grid-unit constant of this package as
// {Name, Units, Use}, each written with the constant itself so the compiler
// keeps the table honest when a value changes. Several names share a value
// (e.g. InsetUnitLg, ScreenMarginUnits and IconLabelGapUnits are all 4 units);
// the order below is the table order lookups report.
var SpaceUnitNames = []SpaceUnit{
	{Name: "InsetUnitSm", Units: InsetUnitSm, Use: "compact surfaces: popover and filter forms, menus, kanban lanes, pills, plain tooltip, chip content pad, toolbar outer pad"},
	{Name: "InsetUnitMd", Units: InsetUnitMd, Use: "panels, mid cards, field vertical padding, table cell padding"},
	{Name: "InsetUnitLg", Units: InsetUnitLg, Use: "default container padding: Container/Card, Notice, rich tooltip horizontal, field horizontal padding, accordion header horizontal"},
	{Name: "InsetUnitXL", Units: InsetUnitXL, Use: "dialog padding"},
	{Name: "GapUnitTight", Units: GapUnitTight, Use: "dense stacks and inline items: chat messages and cards, notification stack, kanban tiles, inline chips, toolbar item gap, accordion panels, compact timeline"},
	{Name: "GapUnitDefault", Units: GapUnitDefault, Use: "standard stack, form fields, action buttons (dialog action gap), card slots, kanban lanes, default timeline"},
	{Name: "GapUnitLoose", Units: GapUnitLoose, Use: "thread and column breathing room: discussion timeline, filter panel columns"},
	{Name: "ScreenMarginUnits", Units: ScreenMarginUnits, Use: "minimum distance from the screen edge"},
	{Name: "IconUnitSm", Units: IconUnitSm},
	{Name: "IconUnitMd", Units: IconUnitMd},
	{Name: "IconUnitLg", Units: IconUnitLg},
	{Name: "IconUnitXL", Units: IconUnitXL},
	{Name: "RowUnitDefault", Units: RowUnitDefault},
	{Name: "RowUnitDense", Units: RowUnitDense},
	{Name: "IndentUnitDefault", Units: IndentUnitDefault},
	{Name: "ScrollbarUnits", Units: ScrollbarUnits},
	{Name: "ScrollStepUnits", Units: ScrollStepUnits},
	{Name: "IconLabelGapUnits", Units: IconLabelGapUnits},
}

// SpaceUnitByName returns the grid-unit multiple for a constant name, or
// ok=false when the name is not in SpaceUnitNames.
func SpaceUnitByName(name string) (units float64, ok bool) {
	for _, e := range SpaceUnitNames {
		if e.Name == name {
			return e.Units, true
		}
	}
	return 0, false
}

// SpaceUnitName returns every constant name with the given grid-unit value,
// in table order, since several names share a value.
func SpaceUnitName(units float64) []string {
	var out []string
	for _, e := range SpaceUnitNames {
		if e.Units == units {
			out = append(out, e.Name)
		}
	}
	return out
}

// SpaceRoles returns the spacing roles a designer may pick by name: the
// SpaceUnitNames entries with a non-empty Use field, in table order. It
// returns a copy, so callers cannot edit the registry.
func SpaceRoles() []SpaceUnit {
	roles := make([]SpaceUnit, 0)
	for _, e := range SpaceUnitNames {
		if e.Use != "" {
			roles = append(roles, e)
		}
	}
	return roles
}
