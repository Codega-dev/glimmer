package inputs

import (
	"github.com/ricochet2200/glimmer/clock"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// Register Discussion: the unbound catalog instance shows the design's Main
// board rows behind an All/Notes/Email filter with a Note/Email composer.
// Real hosts bind their own DiscussionSource; the mention supplier, the
// audiences and the modes are Go seams, so the catalog carries only the
// scalars: the timeline's OverflowY and Target.
func init() {
	emptyFields, emptyActionSignal := discussionEmptyCatalog()
	catalog.Register(catalog.Widget{
		Name:        "Discussion",
		Summary:     "One general discussion thread — notes, messages, anchored comments, suggestions, mentions — with a pinned composer.",
		Category:    "display",
		Constructor: "NewDiscussion",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "Submitted", ParamType: "DiscussionSubmission", Fields: []catalog.SignalField{
				{Name: "ModeKey", Type: "string"}, {Name: "Text", Type: "string"}, {Name: "ParentID", Type: "string"},
			}},
			{Name: "ReplyRequested", ParamType: "string"},
			{Name: "EditRequested", ParamType: "DiscussionEdit"},
			{Name: "DeleteRequested", ParamType: "string"},
			{Name: "ResolveRequested", ParamType: "DiscussionResolve"},
			{Name: "RetryRequested", ParamType: "string"},
			{Name: "JumpRequested", ParamType: "string"},
			{Name: "AttachmentOpened", ParamType: "DiscussionAttachment"},
			{Name: "OriginalRequested", ParamType: "string"},
			{Name: "AttachRequested"},
			emptyActionSignal,
		},
		New: func(id string) core.Widget {
			d := NewDiscussion(id)
			d.SetModes([]DiscussionMode{
				{Key: "note", Label: "Note", Placeholder: "Write a note…", SubmitLabel: "Add note", Tinted: true, WithAudience: true},
				{Key: "email", Label: "Email", Placeholder: "Write an email…", SubmitLabel: "Send email", WithRecipients: true},
			})
			d.SetAudiences([]ComboOption{{Value: "sales", Label: "Sales"}, {Value: "emea", Label: "Sales / EMEA"}})
			d.SetFilters([]ComboOption{{Value: "", Label: "All"}, {Value: "notes", Label: "Notes"}, {Value: "email", Label: "Email"}})
			d.SetSource(NewSampleCommentSource(clock.Now()))
			d.SetStretch(0, 1)
			return d
		},
		Fields: append([]catalog.FieldSpec{
			{
				Name: "OverflowY", Label: "Overflow Y", Type: catalog.FieldEnum,
				Default: OverflowAuto,
				Options: overflowOptions,
				Doc:     "Auto / Scroll / Hidden: the timeline scrolls inside the given height. Visible: the widget takes its content height and the host scrolls.",
				Get:     func(w core.Widget) any { return w.(*Discussion).OverflowY },
				Set:     func(w core.Widget, v any) { w.(*Discussion).OverflowY = v.(Overflow) },
			},
			{
				Name: "Target", Label: "Target comment", Type: catalog.FieldString, Default: "",
				Doc: "Comment id to highlight and scroll to (the deep-link state).",
				Get: func(w core.Widget) any { return w.(*Discussion).target },
				Set: func(w core.Widget, v any) { w.(*Discussion).SetTarget(v.(string)) },
			},
		}, emptyFields...),
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Discussion",
		Name:            "Default",
		Summary:         "Thread bar, timeline and pinned composer; row looks follow each comment's own state.",
		InspectorFields: []string{},
	})
}
