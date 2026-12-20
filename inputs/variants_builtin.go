package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// registerBuiltinVariants registers glimmer's theme built-in variants as
// first-class catalog.Variant DATA, so built-in and project variants form one
// unified list per widget — the host's property panel picker and Variants tab
// both enumerate catalog.Variants(base) and see the same set.
//
// A built-in's style is whatever the widget derives for that variant from live
// tokens, so RegisterBuiltinVariant carries no style data of its own — there is
// no theme-level style table left for it to point at. The only styled structural built-in is
// Button "Nav" (Material 3 nav-rail cell: icon-above layout), carried as a field
// override. Button "Icon" and "Close" need no override — SetVariantName already
// triggers the icon-button sizing via the widget's isIconVariant name check
// (Close additionally pins the dense 12dp/16dp geometry).
//
// The other input widgets carry a typed Variant enum (ChipVariant,
// theme.TextInputVariant, RadioVariant, …); registerEnumWidgetVariants lifts each
// into named catalog built-ins so every widget's variants are "one concept: the
// variant". The enum stays the drawing mechanism — the built-in's FieldOverride
// sets the widget's registered "Variant" FieldSpec, which ApplyVariant routes
// through SetVariant at apply time.
//
// Each widget's descriptor lives in its own <name>_catalog.go file; the go
// tool runs those files' init() before this file's (alphabetical order), so
// the input bases are registered before their variants resolve. Tree lives
// in a later-sorted file, so registerTreeVariants is called from that
// file's init instead. Each widget package registers its OWN built-ins
// (Container from containers, the display widgets from display), because a
// base is only Get-able after its own package's init has run.
func init() { registerBuiltinVariants() }

func registerBuiltinVariants() {
	// Button migrated to the unified style-field model: its variants are enum
	// variants (the "Variant" FieldSpec selects the derived appearance), not theme
	// style-base variants. Nav additionally flips IconAbove (the Material 3 nav-rail
	// icon-above layout) — a variant covers style AND structure.
	for _, bv := range []struct {
		name    string
		value   theme.ButtonVariant
		summary string
	}{
		{"Filled", theme.ButtonFilled, "Highest emphasis: the one primary action of a region. At most one per container."},
		{"Outlined", theme.ButtonOutlined, "Medium emphasis: the alternative that matters beside a primary."},
		{"Elevated", theme.ButtonElevated, "Raised tonal surface: a button that floats over content."},
		{"Text", theme.ButtonText, "Lowest emphasis and the default: secondary actions, dismissals, labelled row actions."},
		{"Tab", theme.ButtonTab, "Rectangular tab-strip button."},
		{"Icon", theme.ButtonIcon, "Icon-only action for toolbars, headers and repeated rows when the glyph is universally recognised. Always set Tooltip."},
		{"Nav", theme.ButtonNav, "Navigation-rail cell (icon above label)."},
		{"Close", theme.ButtonClose, "Dense dismiss affordance (tab close, row remove)."},
	} {
		// SetVariant (driven by this "Variant" override) already applies the Nav
		// icon-above layout and the Icon/Close-button sizing, so no extra
		// structural override is needed.
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:           "Button",
			Name:           bv.name,
			Summary:        bv.summary,
			FieldOverrides: []catalog.FieldOverride{{Field: "Variant", Value: bv.value}},
		})
	}

	// Checkbox ships two built-ins so the property panel picker names both faces:
	// Checkbox is the standard face (no completed-task treatment — it pins
	// the constructor default, so a fresh drop reads as variant-pinned
	// rather than variant-less, like Alert/Info); CheckboxTask flips
	// StrikeOnComplete so a checked option's label reads as a completed task —
	// struck through and dimmed. The task behaviour lives only in the
	// variant, per the "variant covers style AND behavior" rule.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:           "Checkbox",
		Name:           "Checkbox",
		Summary:        "Standard checkbox: plain label, no completed-task treatment.",
		FieldOverrides: []catalog.FieldOverride{{Field: "StrikeOnComplete", Value: false}},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:           "Checkbox",
		Name:           "CheckboxTask",
		Summary:        "Task checkbox: checked labels render struck-through and dimmed.",
		FieldOverrides: []catalog.FieldOverride{{Field: "StrikeOnComplete", Value: true}},
	})

	// Password is a shape, not a look (the CheckboxTask ruling): it pins the
	// Features fields Type and RevealToggle because a password field is a
	// masked entry with a peek toggle. Multiline is hidden along with Type
	// since a password is never multiline.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TextInput",
		Name:    "Password",
		Summary: "Password field: text masked as bullets with a trailing eye toggle that reveals it. Pins Type and RevealToggle because it names a shape (a secret-entry field), not a look.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Type", Value: theme.TextInputTypePassword},
			{Field: "RevealToggle", Value: true},
		},
		InspectorFields: []string{"Text", "Placeholder", "Label", "LeadingIcon", "HelperText", "ErrorText", "Variant", "Size", "Enabled", "Required", "Error"},
	})

	registerEnumWidgetVariants()
}

// registerEnumWidgetVariants lifts the inputs widgets whose "Variant" field is a
// typed enum into named catalog built-ins. ButtonGroup and ComboBox reuse
// another widget's enum type (theme.ButtonVariant / theme.TextInputVariant), so
// their built-in names are the enum const's CamelCase suffix (ButtonFilled →
// "Filled"), which the consumer's enum→variant convergence resolves.
func registerEnumWidgetVariants() {
	catalog.RegisterEnumVariants("Chip", "ChipVariant", []catalog.EnumVariant{
		{Name: "Filled", Value: ChipFilled, Summary: "Solid filled pill (MUI filled chip)."},
		{Name: "Outlined", Value: ChipOutlined, Summary: "Border-only, transparent fill."},
		{Name: "Soft", Value: ChipSoft, Summary: "Pale status fill with dark ink: the status chip for tables."},
	})
	// Label is a tag: it pins the variant and narrows the inspector to what a
	// tag is authored from (its text, palette slot and size; Color is ignored).
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Chip",
		Name:            "Label",
		Summary:         "A tag: one palette hue, pale fill, dark ink. Set the slot.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "ChipVariant", Value: ChipLabel}},
		InspectorFields: []string{"Label", "Slot", "ChipSize"},
	})
	catalog.RegisterEnumVariants("TextInput", "Variant", textInputVariantPairs())
	// ButtonGroup segments render through the Button style path; offer the
	// action-bar faces plus the two selector looks. Each builtin pins Look
	// explicitly so switching variants always lands a deterministic look:
	// the enum faces are action bars, Switch is the pill track, Segmented
	// (and SegmentedMulti) the classic outlined strip.
	for _, bv := range []struct {
		name    string
		value   theme.ButtonVariant
		summary string
	}{
		{"Filled", theme.ButtonFilled, "Solid action bar."},
		{"Outlined", theme.ButtonOutlined, "Outlined action bar."},
		{"Elevated", theme.ButtonElevated, "Elevated action bar."},
		{"Text", theme.ButtonText, "Text-only action bar."},
	} {
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:           "ButtonGroup",
			Name:           bv.name,
			Summary:        bv.summary,
			FieldOverrides: []catalog.FieldOverride{{Field: "Variant", Value: bv.value}, {Field: "Look", Value: ButtonGroupActions}},
		})
	}
	// ComboBox's "Variant" is the trigger text-field's style.
	catalog.RegisterEnumVariants("ComboBox", "Variant", textInputVariantPairs())
	// NumberInput wraps a TextInput; its "Variant" is that field's chrome, like
	// ComboBox. The stepper layout (Plain/Spinner/Adornment) is a separate
	// SpinnerStyle field, not the variant axis.
	catalog.RegisterEnumVariants("NumberInput", "Variant", textInputVariantPairs())
	catalog.RegisterEnumVariants("RadioButton", "Variant", []catalog.EnumVariant{
		{Name: "Ring", Value: RadioRing, Summary: "Ring + dot rows (MUI radio group)."},
		{Name: "Card", Value: RadioCard, Summary: "Outlined radio-card tiles."},
	})
	registerButtonGroupActionBarVariants()
}

// registerButtonGroupActionBarVariants names the uniform action-bar shapes as
// built-ins so a host-built group can pick the dialog-footer geometry
// (gapped, disconnected, Text members) and then add its buttons by hand. These
// cover only what fields can express: uniform variant + gap + orientation.
// The heterogeneous presets (mixed Text/Filled emphasis, Error-tinted Delete,
// pre-populated Cancel + spacer + confirm as action entries) live in
// buttongroup_presets.go's constructors — a field override can neither add
// children nor pin per-button variants, so DestructiveConfirm and WizardFooter
// have no field form. Variant and Vertical are decided by the shape, hence
// hidden from the property panel allow-list; Gap stays surfaced for density tweaks.
func registerButtonGroupActionBarVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ButtonGroup",
		Name:            "DialogActions",
		Summary:         "Save/cancel footer: gapped actions (MUI DialogActions). Add Cancel (Outlined) + spacer + confirm (Filled) as action buttons, or build it in code with NewDialogActionsGroup.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ButtonText}, {Field: "Gap", Value: dialogActionsGap()}, {Field: "Vertical", Value: false}, {Field: "Look", Value: ButtonGroupActions}},
		InspectorFields: []string{"Gap", "Size", "Enabled"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "ButtonGroup",
		Name:    "StackedActions",
		Summary: "Vertical save/cancel footer for narrow dialogs (M3 stacked actions). Add Cancel (Outlined) + spacer + confirm (Filled) as action buttons, or build it in code with NewStackedActionsGroup.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: theme.ButtonText},
			{Field: "Gap", Value: dialogActionsGap()},
			{Field: "Vertical", Value: true},
			{Field: "Look", Value: ButtonGroupActions},
		},
		InspectorFields: []string{"Gap", "Size", "Enabled"},
	})
	// ToolbarFloating is a compact rail raised into a floating command
	// bar: flush Small Text members under a rounded tonal fill plus a
	// discrete shadow (Elevation 2), following the mockup's floating
	// toolbar. CollapseToMenu is pinned on (a floating bar must degrade
	// by folding, never by overpainting); only Elevation is otherwise
	// pinned — the fill follows the tonal ladder, so theme edits cascade.
	// (The plain Toolbar variant was removed: a ButtonGroup renders only
	// Button children, so a mixed toolbar is an inputs.Toolbar, which
	// composes groups with embedded widgets and dividers.)
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ButtonGroup",
		Name:            "ToolbarFloating",
		Summary:         "Floating command bar: the Toolbar rail raised with tonal elevation + shadow, folding the tail into an overflow (more) menu when narrow.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ButtonText}, {Field: "Gap", Value: 0}, {Field: "Size", Value: theme.ButtonSizeSmall}, {Field: "Vertical", Value: false}, {Field: "Look", Value: ButtonGroupActions}, {Field: "Elevation", Value: theme.DimValue{Literal: 2}}, {Field: "CollapseToMenu", Value: true}},
		InspectorFields: []string{"Gap", "Size", "Enabled", "PinnedCount", "CollapseToMenu", "Elevation", "Fill"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ButtonGroup",
		Name:            "Switch",
		Summary:         "Multi-state switch: pill track with a thumb over the checked segment, single-select, starting on the first option. Add 2+ destination buttons; set AllowNone for a switch that can rest at none (-1).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ButtonOutlined}, {Field: "Gap", Value: 0}, {Field: "Vertical", Value: false}, {Field: "AllowNone", Value: false}, {Field: "Look", Value: ButtonGroupSwitch}},
		InspectorFields: []string{"AllowNone", "Gap", "Look", "Size", "Enabled"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ButtonGroup",
		Name:            "Segmented",
		Summary:         "Pick one of N: one outlined strip, the chosen option filled Primary (M3 segmented button). Add 2+ destination buttons.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ButtonOutlined}, {Field: "Gap", Value: 0}, {Field: "Vertical", Value: false}, {Field: "AllowNone", Value: false}, {Field: "MultiToggle", Value: false}, {Field: "Look", Value: ButtonGroupSegmented}},
		InspectorFields: []string{"Vertical", "AllowNone", "Size", "Enabled", "Look"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ButtonGroup",
		Name:            "SegmentedMulti",
		Summary:         "Pick several of N: the same strip, each option toggles on its own.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ButtonOutlined}, {Field: "Gap", Value: 0}, {Field: "Vertical", Value: false}, {Field: "MultiToggle", Value: true}, {Field: "Look", Value: ButtonGroupSegmented}},
		InspectorFields: []string{"Vertical", "Size", "Enabled", "Look"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ButtonGroup",
		Name:            "Navigation",
		Summary:         "Navigation list: icon and label items, the current page under a soft Primary pill. Add one destination per page.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Look", Value: ButtonGroupNavigation}, {Field: "AllowNone", Value: false}, {Field: "MultiToggle", Value: false}, {Field: "Gap", Value: 0}},
		InspectorFields: []string{"Vertical", "Gap", "Size", "Enabled", "Look"},
	})
	for _, sv := range []struct {
		name, summary string
		variant       theme.ButtonVariant
	}{
		{"Split", "Split button: one filled pill, a label segment plus a square chevron segment that opens a menu of the other entries under the whole control. Entry 0 is the label; entries 1..n are the menu rows.", theme.ButtonFilled},
		{"SplitOutlined", "Split button, outlined: the same pill with one hairline outline and divider.", theme.ButtonOutlined},
	} {
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:            "ButtonGroup",
			Name:            sv.name,
			Summary:         sv.summary,
			FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: sv.variant}, {Field: "Gap", Value: 0}, {Field: "Vertical", Value: false}, {Field: "AllowNone", Value: false}, {Field: "MultiToggle", Value: false}, {Field: "Look", Value: ButtonGroupSplit}},
			InspectorFields: []string{"Size", "Enabled", "Look"},
		})
	}
}

// textInputVariantPairs is the shared TextInputVariant face set, used by both
// TextInput and ComboBox (whose trigger is a text field): the one set from
// FieldVariantPairs, so every field-like widget registers the identical set.
func textInputVariantPairs() []catalog.EnumVariant {
	return FieldVariantPairs()
}

// registerTreeVariants lifts the Tree family's typed TreeVariant enum into named
// catalog variants so the Tree's shapes (Grid / Table / List / Embedded) appear
// in the unified property panel picker and the Variants tab like every other widget's
// variants — the "one concept: the variant" convergence.
//
// It is called from lists_catalog_register.go's init (NOT registerBuiltinVariants
// above), right after Tree registers: Tree lives in a later-sorted file than this
// one, so its base is not yet Lookup-able when registerBuiltinVariants runs.
//
// catalog.ApplyVariant routes each built-in's "Variant" FieldOverride through
// FieldSpec.Set → Tree.SetVariant, which does the full hierarchy + chrome (+
// column) reshaping. Each variant also carries an InspectorFields allow-list —
// the style slots (row/header/indent geometry + row-separator / header / divider
// chrome) it surfaces in the host's Style section, per the "move the style
// fields into their variants" model. Listing only STYLE fields leaves the
// content fields fully shown (a style-only allow-list does not content-filter).
//
// The hierarchical variant is named "Tree" (its const is still TreeGrid); Table
// and List keep their names. No enum→name converter change is needed: no source
// sets SetVariant(TreeGrid) explicitly (it is the zero-value default).
func registerTreeVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Tree",
		Summary:         "Hierarchical tree: rows nest with expand/collapse carets.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}},
		InspectorFields: []string{"RowPadV", "Indent", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle", "Selection", "Deletable", "Insertable", "Editable", "ShowSort", "ShowFilter", "ResizableColumns", "RowReorder", "OverflowY", "OverflowX"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Table",
		Summary:         "Flat multi-column table: no carets, root hidden (MUI Table).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeTable}, {Field: "StickyHeader", Value: true}, {Field: "FlatHeader", Value: false}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base: "Tree", Name: "List",
		Summary:         "Flat single-column list: one stretch column, no header.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeList}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "SelectionStyle"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Embedded",
		Summary:         "Table dressed for embedding in flowing content: flat header, Soft frame.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeEmbedded}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "ColumnDividers", "SuppressHeader", "Selection", "Deletable", "Editable", "Pagination", "PageLimit", "ShowSort", "ShowFilter", "ResizableColumns", "RowReorder", "OverflowY", "OverflowX", "FrozenCols", "RowVisible", "Insertable"},
	})
	// Table Compact Actions is the Table with its action columns folded into one
	// trailing kebab (ActionsOverflowAlways), for dense grids where three buttons per
	// row would crowd the data. The fold itself is a Features pin that names a
	// shape, not a look; the chrome half repeats Table's so the two read alike.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Table Compact Actions",
		Summary:         "Flat multi-column table whose action columns fold into one trailing overflow (more) menu per row.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeTable}, {Field: "StickyHeader", Value: true}, {Field: "FlatHeader", Value: false}, {Field: "ActionsOverflow", Value: ActionsOverflowAlways}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle", "ActionsOverflow"},
	})
	// Paginated is orthogonal to the shape variants above: it flips the
	// footer paging chrome on (Source-mode root window) without touching
	// hierarchy or chrome, so Table+Paginated compose in the picker.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base: "Tree", Name: "Paginated",
		Summary:         "Footer paging chrome: sticky Previous / Next over the root window (Source mode).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Pagination", Value: PaginationFooter}},
		InspectorFields: []string{"Pagination", "PageLimit", "ResizableColumns", "RowPadV", "RowSeparator", "StickyHeader", "SelectionStyle"},
	})
	// Gantt is the hierarchical Tree dressed for the timeline treatment:
	// carets + sticky header + column dividers, with the grid columns
	// frozen beside the scrolling date area. The timeline column itself,
	// its scale, and the freeze count are applied in code by SetupGantt
	// (they depend on the bound columns), so the variant carries only
	// the chrome half; GanttCompact trades row breathing room for
	// density, and GanttPortfolio flattens the hierarchy for epic-level
	// roll-ups.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "Gantt",
		Summary:         "Project timeline: hierarchical grid with a frozen task list beside the scrolling date area (pair with SetupGantt).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}, {Field: "StickyHeader", Value: true}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "FlatHeader", "ColumnDividers", "SuppressHeader", "SelectionStyle", "Selection", "FrozenCols", "ShowSort", "ShowFilter", "ResizableColumns", "Editable"},
	})
	// GanttFigure is the Gantt chart as a document figure: read-only, sized to
	// its rows, with no scrolling of its own. Pair it with a TimelineFit so the
	// chart spans whatever width the page gives it.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "GanttFigure",
		Summary:         "A Gantt chart for display: read-only, no selection, sized to its rows, the timeline fitted to the width it is given.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}, {Field: "ReadOnly", Value: true}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "ColumnDividers", "FlatHeader"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "GanttCompact",
		Summary:         "Dense project timeline: Gantt chrome with compact rows.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeGrid}, {Field: "StickyHeader", Value: true}, {Field: "RowPadV", Value: rowPadDenseV}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "ColumnDividers", "SelectionStyle", "FrozenCols", "ResizableColumns"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Tree",
		Name:            "GanttPortfolio",
		Summary:         "Flat epic roll-up: Gantt chrome over a hierarchy-suppressed table for portfolio views.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TreeTable}, {Field: "StickyHeader", Value: true}},
		InspectorFields: []string{"RowPadV", "RowSeparator", "StickyHeader", "ColumnDividers", "SelectionStyle", "FrozenCols", "ResizableColumns"},
	})
}
