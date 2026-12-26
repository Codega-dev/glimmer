package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// notificationListVariantOptions enumerates the Variant enum for the
// host picker and the screenshot sweep.
var notificationListVariantOptions = []catalog.FieldOption{
	{Value: NotificationListDefault, Label: "Default"},
	{Value: NotificationListCompact, Label: "Compact"},
}

// notificationListLayoutOptions enumerates the ListLayout enum, registered
// under the host-facing name "Layout".
var notificationListLayoutOptions = []catalog.FieldOption{
	{Value: NotificationListLayoutList, Label: "List"},
	{Value: NotificationListLayoutStack, Label: "Stack"},
	{Value: NotificationListLayoutToasts, Label: "Toasts"},
}

// noticeAnchorOptions enumerates the Toasts layout's six screen positions.
var noticeAnchorOptions = []catalog.FieldOption{
	{Value: NoticeAnchorBottomCenter, Label: "Bottom center"},
	{Value: NoticeAnchorBottomLeft, Label: "Bottom left"},
	{Value: NoticeAnchorBottomRight, Label: "Bottom right"},
	{Value: NoticeAnchorTopCenter, Label: "Top center"},
	{Value: NoticeAnchorTopLeft, Label: "Top left"},
	{Value: NoticeAnchorTopRight, Label: "Top right"},
}

// notificationListEmptyCatalog returns the four catalog FieldSpecs every
// empty-state owner shares (EmptyIcon, EmptyTitle, EmptyHint, EmptyAction,
// in that order) with the list's getters and setters, plus the EmptyAction
// signal entry. Names, labels, defaults and order match the Tree's
// long-standing surface, so a host moving between owners meets the same
// fields.
func notificationListEmptyCatalog() ([]catalog.FieldSpec, catalog.SignalEntry) {
	return emptySlotCatalog(treeEmptyIconDefault,
		func(w core.Widget) any { return w.(*NotificationList).EmptyIcon },
		func(w core.Widget, v any) { n := w.(*NotificationList); n.EmptyIcon = v.(string); n.Repaint() },
		func(w core.Widget) any { return w.(*NotificationList).EmptyTitle },
		func(w core.Widget, v any) {
			n := w.(*NotificationList)
			n.EmptyTitle = v.(string)
			n.syncEmpty()
			n.Repaint()
		},
		func(w core.Widget) any { return w.(*NotificationList).EmptyHint },
		func(w core.Widget, v any) { n := w.(*NotificationList); n.EmptyHint = v.(string); n.Repaint() },
		func(w core.Widget) any { return w.(*NotificationList).EmptyAction },
		func(w core.Widget, v any) { n := w.(*NotificationList); n.EmptyAction = v.(string); n.Repaint() },
	)
}

func notificationListSpec() catalog.Widget {
	_, notificationListEmptyActionSignal := notificationListEmptyCatalog()
	return catalog.Widget{
		Name:        "NotificationList",
		Summary:     "Persistent feed of notices with a per-row action button and dismiss: a Tree specialised at construction, reading omni's notification columns by default.",
		Category:    "display",
		Constructor: "NewNotificationList",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeNotifications,
		// The Tree's detail-record and action plumbing carries over unchanged,
		// so a detail binding reads the same outputs whatever the shape.
		Outputs: []catalog.BindOutput{treeSelectedRowOutput, treeActivatedRowOutput, treeActionRowOutput},
		// ChildRoles names the StyleRole every authored, posted, and
		// source-row Notice is tagged with, so a variant's Descendants list
		// can style them — SetDescendantRules maps the role to the Notice
		// catalog entry's FieldSpecs, the way Tree maps TreeCell.
		ChildRoles: []catalog.ChildRole{
			{Name: "Notice", Summary: "Every item the Stack/Toasts layouts and the List rows present."},
		},
		Signals: []catalog.SignalEntry{
			{
				Name: "ActionTapped", ParamType: "RowActivated",
				Fields: treeRowSignalFields, Record: treeRowSignalRecord,
			},
			{
				Name: "Dismissed", ParamType: "RowActivated",
				Fields: treeRowSignalFields, Record: treeRowSignalRecord,
			},
			{
				Name: "MarkedRead", ParamType: "RowActivated",
				Fields: treeRowSignalFields, Record: treeRowSignalRecord,
			},
			// Closed fires alongside Dismissed whenever any item — an
			// authored child, a posted item, or a bound source row — is
			// closed by the person. The single-banner callers (ShowError,
			// …) subscribe to this rather than Dismissed, which carries a
			// Tree row payload the single-banner path has none of.
			{Name: "Closed"},
			// The Tree's own row signals remain available: RowClicked drives
			// the mark-read behaviour, Activated/SelectionChanged/RowsChanged
			// serve detail bindings, and RowAction (cased by column) is the
			// wire the composite must not break — the feed routes its two
			// buttons through FireRowAction, so a Case on either action
			// column still receives Row.
			treeRowClickedSignal,
			treeActivationSignal,
			treeRowsChangedSignal,
			treeSelectionSignal,
			treeRowActionSignal,
			notificationListEmptyActionSignal,
		},
		Methods: []catalog.MethodEntry{
			{Name: "MarkRead", ParamTypes: []string{"RowActivated"}, Doc: "Mark the payload's row read (no-op when already read)."},
			{Name: "Dismiss", ParamTypes: []string{"RowActivated"}, Doc: "Write dismissed_at and hide the payload's row until reload."},
			{Name: "MarkAllRead", Doc: "Mark every loaded row read (loaded rows only, never the whole table)."},
			{Name: "Reload", Doc: "Re-fetch the feed from the top."},
			{Name: "Show", Doc: "Makes the whole list visible."},
			{Name: "Hide", Doc: "Collapses the whole list to zero size."},
			{Name: "SetBody", ParamTypes: []string{"string"}, Doc: "Edits the single posted item's body, creating it when there is none."},
			{Name: "SetTitle", ParamTypes: []string{"string"}, Doc: "Edits the single posted item's title, creating it when there is none."},
			{Name: "ShowInfo", ParamTypes: []string{"string"}, Doc: "Single-banner helper: Set the one posted item to msg at Info severity and Show()."},
			{Name: "ShowSuccess", ParamTypes: []string{"string"}, Doc: "Single-banner helper: Set the one posted item to msg at Success severity and Show()."},
			{Name: "ShowWarning", ParamTypes: []string{"string"}, Doc: "Single-banner helper: Set the one posted item to msg at Warning severity and Show()."},
			{Name: "ShowError", ParamTypes: []string{"string"}, Doc: "Single-banner helper: Set the one posted item to msg at Error severity and Show()."},
			{Name: "Remove", ParamTypes: []string{"string"}, Doc: "Detaches the posted item with the given key (Post's return value)."},
			{Name: "Clear", Doc: "Detaches every posted item; authored children and the bound source are untouched."},
		},
		New: func(id string) core.Widget { return NewNotificationList(id) },
		Example: func(w core.Widget) {
			n := w.(*NotificationList)
			n.Put("example-info", NoticeData{Title: "Welcome", Body: "Your workspace is ready.", Severity: NoticeInfo, Dismissible: true})
			n.Put("example-success", NoticeData{Title: "Saved", Body: "Changes were saved.", Severity: NoticeSuccess, Dismissible: true})
			n.Put("example-warning", NoticeData{Title: "Heads up", Body: "Maintenance is scheduled tonight.", Severity: NoticeWarning, Dismissible: true})
			n.Show()
		},
		Fields:   append(notificationListFields(), notificationListEmptyFields()...),
		Features: notificationListFeatures(),
		Style:    notificationListStyle(),
	}
}

func notificationListFields() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "TitleField", Label: "Title field",
			Type: catalog.FieldString, Default: notificationDefaultTitleField,
			Doc: "Record key for the headline (TreeNode.Label).",
			Get: func(w core.Widget) any { return w.(*NotificationList).TitleField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).TitleField = v.(string) },
		},
		{
			Name: "BodyField", Label: "Body field",
			Type: catalog.FieldString, Default: notificationDefaultBodyField,
			Doc: "Record key for the supporting line (TreeNode.Detail, wrapped).",
			Get: func(w core.Widget) any { return w.(*NotificationList).BodyField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).BodyField = v.(string) },
		},
		{
			Name: "SeverityField", Label: "Severity field",
			Type: catalog.FieldString, Default: notificationDefaultSeverityField,
			Doc: "Record key for the severity (info/success/warning/error): leading icon plus its colour role.",
			Get: func(w core.Widget) any { return w.(*NotificationList).SeverityField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).SeverityField = v.(string) },
		},
		{
			Name: "IconField", Label: "Icon field",
			Type: catalog.FieldString, Default: notificationDefaultIconField,
			Doc: "Record key overriding the severity icon when set.",
			Get: func(w core.Widget) any { return w.(*NotificationList).IconField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).IconField = v.(string) },
		},
		{
			Name: "TimeField", Label: "Time field",
			Type: catalog.FieldString, Default: notificationDefaultTimeField,
			Doc: "Record key for the trailing relative time.",
			Get: func(w core.Widget) any { return w.(*NotificationList).TimeField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).TimeField = v.(string) },
		},
		{
			Name: "ReadField", Label: "Read field",
			Type: catalog.FieldString, Default: notificationDefaultReadField,
			Doc: "Record key written on read; empty reads unread.",
			Get: func(w core.Widget) any { return w.(*NotificationList).ReadField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).ReadField = v.(string) },
		},
		{
			Name: "DismissedField", Label: "Dismissed field",
			Type: catalog.FieldString, Default: notificationDefaultDismissedField,
			Doc: "Record key written on dismiss.",
			Get: func(w core.Widget) any { return w.(*NotificationList).DismissedField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).DismissedField = v.(string) },
		},
		{
			Name: "ActionLabelField", Label: "Action label field",
			Type: catalog.FieldString, Default: notificationDefaultActionLabelField,
			Doc: "Record key for the action button's text; empty renders no button on that row.",
			Get: func(w core.Widget) any { return w.(*NotificationList).ActionLabelField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).ActionLabelField = v.(string) },
		},
		{
			Name: "ActionURLField", Label: "Action URL field",
			Type: catalog.FieldString, Default: notificationDefaultActionURLField,
			Doc: "Record key for the app URL the action button opens via nav.Open.",
			Get: func(w core.Widget) any { return w.(*NotificationList).ActionURLField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).ActionURLField = v.(string) },
		},
		{
			Name: "ScopeField", Label: "Scope field",
			Type: catalog.FieldString, Default: notificationDefaultScopeField,
			Doc: "Record key for the scope chip; empty and user render no chip.",
			Get: func(w core.Widget) any { return w.(*NotificationList).ScopeField },
			Set: func(w core.Widget, v any) { w.(*NotificationList).ScopeField = v.(string) },
		},
	}
}

func notificationListEmptyFields() []catalog.FieldSpec {
	fields, _ := notificationListEmptyCatalog()
	return fields
}

func notificationListFeatures() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "Variant", Label: "Variant",
			Type: catalog.FieldEnum, Default: NotificationListDefault,
			Options: notificationListVariantOptions,
			Doc:     "Density shape: Default (two-line rows) or Compact (headline only, denser rows).",
			Get:     func(w core.Widget) any { return w.(*NotificationList).Variant() },
			Set:     func(w core.Widget, v any) { w.(*NotificationList).SetVariant(v.(NotificationListVariant)) },
		},
		{
			Name: "Layout", Label: "Layout",
			Type: catalog.FieldEnum, Default: NotificationListLayoutList,
			Options: notificationListLayoutOptions,
			Doc:     "Presentation: List (the Tree-backed feed), Stack (a vertical Notice stack), or Toasts (floating Notices).",
			Get:     func(w core.Widget) any { return w.(*NotificationList).ListLayout },
			Set:     func(w core.Widget, v any) { w.(*NotificationList).SetLayout(v.(NotificationListLayout)) },
		},
		{
			Name: "Surface", Label: "Notice surface",
			Type: catalog.FieldEnum, Default: NoticeStandard,
			Options: noticeSurfaceOptions,
			Doc:     "The Notice surface Stack/Toasts items use; List always forces Row regardless of this field.",
			Get:     func(w core.Widget) any { return w.(*NotificationList).Surface },
			Set: func(w core.Widget, v any) {
				n := w.(*NotificationList)
				n.Surface = v.(NoticeSurface)
				n.rebuildConcat()
			},
		},
		{
			Name: "MaxVisible", Label: "Max visible",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Stack: items shown while collapsed (0 = all). Toasts: concurrently-shown toasts (0 falls back to 3).",
			Get: func(w core.Widget) any { return w.(*NotificationList).MaxVisible },
			Set: func(w core.Widget, v any) { n := w.(*NotificationList); n.MaxVisible = v.(int); n.rebuildConcat() },
		},
		{
			Name: "Expanded", Label: "Expanded",
			Type: catalog.FieldBool, Default: false,
			Doc: "Stack: reveals overflow folded behind MaxVisible.",
			Get: func(w core.Widget) any { return w.(*NotificationList).Expanded },
			Set: func(w core.Widget, v any) { n := w.(*NotificationList); n.Expanded = v.(bool); n.rebuildConcat() },
		},
		{
			Name: "Anchor", Label: "Anchor",
			Type: catalog.FieldEnum, Default: NoticeAnchorBottomCenter,
			Options: noticeAnchorOptions,
			Doc:     "Toasts: screen position.",
			Get:     func(w core.Widget) any { return w.(*NotificationList).Anchor },
			Set:     func(w core.Widget, v any) { w.(*NotificationList).Anchor = v.(NoticeAnchor) },
		},
		{
			Name: "AutoHideDuration", Label: "Auto-hide duration",
			Type: catalog.FieldInt, Default: 240,
			Doc: "Toasts: frames before a shown toast auto-hides (0 = never).",
			Get: func(w core.Widget) any { return w.(*NotificationList).AutoHideDuration },
			Set: func(w core.Widget, v any) { w.(*NotificationList).AutoHideDuration = v.(int) },
		},
		{
			Name: "Open", Label: "Open",
			Type: catalog.FieldBool, Default: true,
			Get: func(w core.Widget) any { return w.(*NotificationList).Open },
			Set: func(w core.Widget, v any) {
				n := w.(*NotificationList)
				if v.(bool) {
					n.Show()
				} else {
					n.Hide()
				}
			},
		},
	}
}

func notificationListStyle() []catalog.FieldSpec {
	return []catalog.FieldSpec{
		{
			Name: "UnreadDot", Label: "Unread dot",
			Type: catalog.FieldColor, Default: theme.ColorValue{},
			Doc: "Unread dot ink (unset = the Primary token).",
			Get: func(w core.Widget) any { return w.(*NotificationList).effUnreadDot() },
			Set: func(w core.Widget, v any) { w.(*NotificationList).UnreadDot = v.(theme.ColorValue) },
		},
		{
			Name: "SecondaryText", Label: "Secondary text",
			Type: catalog.FieldColor, Default: theme.ColorValue{},
			Doc: "Detail + time ink (unset = OnSurfaceVariant).",
			Get: func(w core.Widget) any { return w.(*NotificationList).effSecondaryText() },
			Set: func(w core.Widget, v any) { w.(*NotificationList).SecondaryText = v.(theme.ColorValue) },
		},
		{
			Name: "IconSize", Label: "Icon size",
			Type: catalog.FieldDim, Default: theme.DimValue{},
			Doc: "Severity glyph size, as a spacing-grid multiple (unset = the dense icon unit).",
			Get: func(w core.Widget) any { return w.(*NotificationList).IconSize },
			Set: func(w core.Widget, v any) { w.(*NotificationList).IconSize = v.(theme.DimValue) },
		},
		{
			Name: "GapMult", Label: "Gap",
			Type: catalog.FieldInt, Default: 0,
			Doc: "Stack/Toasts inter-item gap, as a Space multiple (0 = 1).",
			Get: func(w core.Widget) any { return w.(*NotificationList).GapMult },
			Set: func(w core.Widget, v any) {
				n := w.(*NotificationList)
				n.GapMult = v.(int)
				n.applyGap()
				n.Repaint()
			},
		},
	}
}

func notificationListVariantDefault() catalog.Variant {
	return catalog.Variant{
		Base:            "NotificationList",
		Name:            "Default",
		Summary:         "Two-line rows: severity icon, unread dot, headline plus supporting line, scope chip and relative time.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: NotificationListDefault}},
		InspectorFields: []string{"Variant", "UnreadDot", "SecondaryText", "IconSize"},
	}
}

func notificationListVariantCompact() catalog.Variant {
	return catalog.Variant{
		Base:            "NotificationList",
		Name:            "Compact",
		Summary:         "Headline-only rows: the detail line is hidden and rows are denser.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: NotificationListCompact}},
		InspectorFields: []string{"Variant", "UnreadDot", "SecondaryText", "IconSize"},
	}
}

func notificationListVariantList() catalog.Variant {
	return catalog.Variant{
		Base:            "NotificationList",
		Name:            "List",
		Summary:         "The Tree-backed feed: paged rows, a per-row action button and dismiss.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Layout", Value: NotificationListLayoutList}},
		InspectorFields: []string{"Layout"},
	}
}

func notificationListVariantStack() catalog.Variant {
	return catalog.Variant{
		Base:    "NotificationList",
		Name:    "Stack",
		Summary: "A vertical stack of Notices in the page's layout, Standard surface — AlertGroup's shape, generalised.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Layout", Value: NotificationListLayoutStack},
			{Field: "Surface", Value: NoticeStandard},
		},
		InspectorFields: []string{"Layout", "Surface", "MaxVisible", "Expanded", "GapMult"},
	}
}

func notificationListVariantStackFilled() catalog.Variant {
	return catalog.Variant{
		Base:    "NotificationList",
		Name:    "Stack Filled",
		Summary: "A vertical Notice stack with the saturated Filled surface.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Layout", Value: NotificationListLayoutStack},
			{Field: "Surface", Value: NoticeFilled},
		},
		InspectorFields: []string{"Layout", "Surface", "MaxVisible", "Expanded", "GapMult"},
	}
}

func notificationListVariantStackOutlined() catalog.Variant {
	return catalog.Variant{
		Base:    "NotificationList",
		Name:    "Stack Outlined",
		Summary: "A vertical Notice stack with the border-only Outlined surface.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Layout", Value: NotificationListLayoutStack},
			{Field: "Surface", Value: NoticeOutlined},
		},
		InspectorFields: []string{"Layout", "Surface", "MaxVisible", "Expanded", "GapMult"},
	}
}

func notificationListVariantToasts() catalog.Variant {
	return catalog.Variant{
		Base:    "NotificationList",
		Name:    "Toasts",
		Summary: "Notices floating at Anchor through an overlay, Inverse (dark, tone-agnostic) surface — Snackbar's shape, generalised.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Layout", Value: NotificationListLayoutToasts},
			{Field: "Surface", Value: NoticeInverse},
			{Field: "MaxVisible", Value: 3},
		},
		InspectorFields: []string{"Layout", "Surface", "Anchor", "AutoHideDuration", "MaxVisible"},
	}
}

func notificationListVariantToastsLight() catalog.Variant {
	return catalog.Variant{
		Base:    "NotificationList",
		Name:    "Toasts Light",
		Summary: "Floating Notices with the same-surface Standard look instead of the dark Inverse bar.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Layout", Value: NotificationListLayoutToasts},
			{Field: "Surface", Value: NoticeStandard},
			{Field: "MaxVisible", Value: 3},
		},
		InspectorFields: []string{"Layout", "Surface", "Anchor", "AutoHideDuration", "MaxVisible"},
	}
}

func init() {
	catalog.Register(notificationListSpec())
	catalog.RegisterBuiltinVariant(notificationListVariantDefault())
	catalog.RegisterBuiltinVariant(notificationListVariantCompact())

	// The Layout family: List pins the Tree-backed feed explicitly; Stack
	// and its surface siblings pin a vertical Notice stack; Toasts and its
	// Light sibling pin the floating overlay presentation. Layout and
	// Surface stay plain fields, so a host can recombine them freely —
	// these six are the named starting points.
	catalog.RegisterBuiltinVariant(notificationListVariantList())
	catalog.RegisterBuiltinVariant(notificationListVariantStack())
	catalog.RegisterBuiltinVariant(notificationListVariantStackFilled())
	catalog.RegisterBuiltinVariant(notificationListVariantStackOutlined())
	catalog.RegisterBuiltinVariant(notificationListVariantToasts())
	catalog.RegisterBuiltinVariant(notificationListVariantToastsLight())
}
