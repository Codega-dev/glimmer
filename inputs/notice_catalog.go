package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

var noticeSeverityOptions = []catalog.FieldOption{
	{Value: NoticeInfo, Label: "Info"},
	{Value: NoticeSuccess, Label: "Success"},
	{Value: NoticeWarning, Label: "Warning"},
	{Value: NoticeError, Label: "Error"},
}

var noticeSurfaceOptions = []catalog.FieldOption{
	{Value: NoticeStandard, Label: "Standard"},
	{Value: NoticeFilled, Label: "Filled"},
	{Value: NoticeOutlined, Label: "Outlined"},
	{Value: NoticeInverse, Label: "Inverse"},
	{Value: NoticeRow, Label: "Row"},
}

func init() {
	catalog.Register(catalog.Widget{
		Name: "Notice",
		Summary: "One message: icon, title, wrapped body, meta, unread dot, " +
			"optional action and close. The item behind every NotificationList layout.",
		// Category is deliberately empty: Notice is a member part, never a
		// top-level palette entry (the host's palette projection skips any
		// catalog widget with Category == "" — the narrowest existing flag,
		// since glimmer has no dedicated member-only-widget marker). A
		// NotificationList places Notices itself; its Descendants rules for
		// the "Notice" StyleRole style them, the way Tree maps TreeCell.
		Category:    "",
		Constructor: "NewNotice",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "ActionTapped"},
			{Name: "Closed"},
		},
		New: func(id string) core.Widget { return NewNotice(id, "") },
		Fields: []catalog.FieldSpec{
			{Name: "Title", Label: "Title", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Notice).Title },
				Set: func(w core.Widget, v any) { w.(*Notice).SetTitle(v.(string)) }},
			{Name: "Body", Label: "Body", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Notice).Body },
				Set: func(w core.Widget, v any) { w.(*Notice).SetBody(v.(string)) }},
			{Name: "Icon", Label: "Icon override", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Notice).Icon },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.Icon = v.(string); n.Repaint() }},
			{Name: "ActionLabel", Label: "Action label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Notice).ActionLabel },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.ActionLabel = v.(string); n.Repaint() }},
			{Name: "ActionURL", Label: "Action URL", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Notice).ActionURL },
				Set: func(w core.Widget, v any) { w.(*Notice).ActionURL = v.(string) }},
			{Name: "Meta", Label: "Meta", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Notice).Meta },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.Meta = v.(string); n.Repaint() }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Severity", Label: "Severity", Type: catalog.FieldEnum, Default: NoticeInfo,
				Options: noticeSeverityOptions,
				Get:     func(w core.Widget) any { return w.(*Notice).Severity },
				Set:     func(w core.Widget, v any) { w.(*Notice).SetSeverity(v.(NoticeSeverity)) }},
			{Name: "Surface", Label: "Surface", Type: catalog.FieldEnum, Default: NoticeStandard,
				Options: noticeSurfaceOptions,
				Get:     func(w core.Widget) any { return w.(*Notice).Surface },
				Set:     func(w core.Widget, v any) { n := w.(*Notice); n.Surface = v.(NoticeSurface); n.Repaint() }},
			{Name: "Unread", Label: "Unread", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Notice).Unread },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.Unread = v.(bool); n.Repaint() }},
			{Name: "Dismissible", Label: "Dismissible", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Notice).Dismissible },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.Dismissible = v.(bool); n.Repaint() }},
		},
		Style: []catalog.FieldSpec{
			{Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Notice).effFill() },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.Fill = v.(theme.ColorValue); n.Repaint() }},
			{Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Notice).effText() },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.TextColor = v.(theme.ColorValue); n.Repaint() }},
			{Name: "Accent", Label: "Accent", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Notice).effAccent() },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.Accent = v.(theme.ColorValue); n.Repaint() }},
			{Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Notice).effBorderColor() },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.BorderColor = v.(theme.ColorValue); n.Repaint() }},
			{Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Notice).effBorderWidthValue() },
				Set: func(w core.Widget, v any) { n := w.(*Notice); n.BorderWidth = v.(theme.DimValue); n.Repaint() }},
		},
	})
}
