package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only: the thread bar (filter + count), the timeline the rows are stamped
// into, the empty / loading / error states, and the composer with its mode,
// audience, recipients, text, attach and submit parts. The timeline is
// declared scrolling (OverflowAuto, stretch 1); each layout pass hands it
// the widget's OverflowY instead (discussion_layout.go), so an absorbing
// value keeps it scrolling above a composer pinned at natural height and
// OverflowVisible makes it as tall as its rows with the composer last. The
// stack's gap is the row gap, Space(3); each pass re-reads it from the
// timeline (rowGap) so the composer's gap and the rows' gap cannot drift. The rows, the mode toggle's buttons and every closure are data- or
// host-driven, so they live in Go: rebuildRows and rebuildModes in
// discussion.go / discussion_rows.go; wire() resolves the declared widgets
// by their fixed ids (the widget's own d.ID() + ".." + the anatomy id).
//
// A hidden child takes no space, so the resting footprint of each optional
// part is zero until its state shows it (see refresh).
func (discussion *Discussion) Build() {
	discussion.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitLoose)))
	_thread_bar := NewContainer(discussion.ID() + ".thread-bar")
	catalog.ApplyVariant(_thread_bar, "Container", "Plain")
	_thread_bar.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitLoose)))
	_thread_bar.SetLayoutCrossAlign(core.AlignCenter)
	_thread_bar.SetVisible(false)
	_thread_filter := NewButtonGroup(discussion.ID()+".thread-filter", theme.ButtonOutlined)
	catalog.ApplyVariant(_thread_filter, "ButtonGroup", "Segmented")
	_thread_bar.AddChild(_thread_filter)
	_thread_count := NewLabel(discussion.ID()+".thread-count", "")
	_thread_count.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_thread_count.Typography = theme.UITextStyleCaption
	_thread_count.Wrap = true
	_thread_count.SetStretch(1, 0)
	_thread_bar.AddChild(_thread_count)
	discussion.AddChild(_thread_bar)
	_timeline := NewContainer(discussion.ID() + ".timeline")
	catalog.ApplyVariant(_timeline, "Container", "Plain")
	_timeline.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitLoose)))
	_timeline.OverflowY = OverflowAuto
	_timeline.SetStretch(1, 1)
	discussion.AddChild(_timeline)
	_empty := NewLabel(discussion.ID()+".empty", "No comments yet")
	_empty.SetVisible(false)
	_empty.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_empty.Align = TextAlignCenter
	discussion.AddChild(_empty)
	_loading := NewContainer(discussion.ID() + ".loading")
	catalog.ApplyVariant(_loading, "Container", "Plain")
	_loading.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_loading.SetVisible(false)
	_loading_1 := NewContainer(discussion.ID() + ".loading-1")
	catalog.ApplyVariant(_loading_1, "Container", "Plain")
	_loading_1.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_loading_1_avatar := NewSkeleton(discussion.ID() + ".loading-1-avatar")
	catalog.ApplyVariant(_loading_1_avatar, "Skeleton", "Circular")
	_loading_1_avatar.WidthUnits = 6
	_loading_1_avatar.HeightUnits = 6
	_loading_1.AddChild(_loading_1_avatar)
	_loading_1_text := NewContainer(discussion.ID() + ".loading-1-text")
	catalog.ApplyVariant(_loading_1_text, "Container", "Plain")
	_loading_1_text.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_loading_1_line_1 := NewSkeleton(discussion.ID() + ".loading-1-line-1")
	catalog.ApplyVariant(_loading_1_line_1, "Skeleton", "Text")
	_loading_1_line_1.WidthUnits = 32
	_loading_1_text.AddChild(_loading_1_line_1)
	_loading_1_line_2 := NewSkeleton(discussion.ID() + ".loading-1-line-2")
	catalog.ApplyVariant(_loading_1_line_2, "Skeleton", "Text")
	_loading_1_line_2.WidthUnits = 20
	_loading_1_text.AddChild(_loading_1_line_2)
	_loading_1.AddChild(_loading_1_text)
	_loading.AddChild(_loading_1)
	_loading_2 := NewContainer(discussion.ID() + ".loading-2")
	catalog.ApplyVariant(_loading_2, "Container", "Plain")
	_loading_2.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_loading_2_avatar := NewSkeleton(discussion.ID() + ".loading-2-avatar")
	catalog.ApplyVariant(_loading_2_avatar, "Skeleton", "Circular")
	_loading_2_avatar.WidthUnits = 6
	_loading_2_avatar.HeightUnits = 6
	_loading_2.AddChild(_loading_2_avatar)
	_loading_2_text := NewContainer(discussion.ID() + ".loading-2-text")
	catalog.ApplyVariant(_loading_2_text, "Container", "Plain")
	_loading_2_text.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_loading_2_line_1 := NewSkeleton(discussion.ID() + ".loading-2-line-1")
	catalog.ApplyVariant(_loading_2_line_1, "Skeleton", "Text")
	_loading_2_line_1.WidthUnits = 32
	_loading_2_text.AddChild(_loading_2_line_1)
	_loading_2_line_2 := NewSkeleton(discussion.ID() + ".loading-2-line-2")
	catalog.ApplyVariant(_loading_2_line_2, "Skeleton", "Text")
	_loading_2_line_2.WidthUnits = 20
	_loading_2_text.AddChild(_loading_2_line_2)
	_loading_2.AddChild(_loading_2_text)
	_loading.AddChild(_loading_2)
	_loading_3 := NewContainer(discussion.ID() + ".loading-3")
	catalog.ApplyVariant(_loading_3, "Container", "Plain")
	_loading_3.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_loading_3_avatar := NewSkeleton(discussion.ID() + ".loading-3-avatar")
	catalog.ApplyVariant(_loading_3_avatar, "Skeleton", "Circular")
	_loading_3_avatar.WidthUnits = 6
	_loading_3_avatar.HeightUnits = 6
	_loading_3.AddChild(_loading_3_avatar)
	_loading_3_text := NewContainer(discussion.ID() + ".loading-3-text")
	catalog.ApplyVariant(_loading_3_text, "Container", "Plain")
	_loading_3_text.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_loading_3_line_1 := NewSkeleton(discussion.ID() + ".loading-3-line-1")
	catalog.ApplyVariant(_loading_3_line_1, "Skeleton", "Text")
	_loading_3_line_1.WidthUnits = 32
	_loading_3_text.AddChild(_loading_3_line_1)
	_loading_3_line_2 := NewSkeleton(discussion.ID() + ".loading-3-line-2")
	catalog.ApplyVariant(_loading_3_line_2, "Skeleton", "Text")
	_loading_3_line_2.WidthUnits = 20
	_loading_3_text.AddChild(_loading_3_line_2)
	_loading_3.AddChild(_loading_3_text)
	_loading.AddChild(_loading_3)
	discussion.AddChild(_loading)
	_error := NewNotice(discussion.ID()+".error", "")
	_error.SetVisible(false)
	_error.SetSeverity(NoticeError)
	discussion.AddChild(_error)
	_comment_composer := NewContainer(discussion.ID() + ".comment-composer")
	catalog.ApplyVariant(_comment_composer, "Container", "Outlined")
	_comment_composer.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_composer_mode_note := NewLabel(discussion.ID()+".composer-mode-note", "")
	_composer_mode_note.SetVisible(false)
	_composer_mode_note.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_composer_mode_note.Typography = theme.UITextStyleCaption
	_comment_composer.AddChild(_composer_mode_note)
	_composer_audience := NewComboBox(discussion.ID()+".composer-audience", []string{})
	_composer_audience.SetVisible(false)
	_composer_audience.SetLabel("Visible to")
	_comment_composer.AddChild(_composer_audience)
	_composer_recipients := NewChipInput(discussion.ID() + ".composer-recipients")
	_composer_recipients.SetVisible(false)
	_composer_recipients.SetPlaceholder("To")
	_comment_composer.AddChild(_composer_recipients)
	_composer_recipients_cc := NewChipInput(discussion.ID() + ".composer-recipients-cc")
	_composer_recipients_cc.SetVisible(false)
	_composer_recipients_cc.SetPlaceholder("Cc")
	_comment_composer.AddChild(_composer_recipients_cc)
	_composer_text := NewTextInput(discussion.ID() + ".composer-text")
	_composer_text.Multiline = true
	_comment_composer.AddChild(_composer_text)
	_composer_staged := NewLabel(discussion.ID()+".composer-staged", "")
	_composer_staged.SetVisible(false)
	_composer_staged.Typography = theme.UITextStyleCaption
	_comment_composer.AddChild(_composer_staged)
	_composer_actions := core.NewBaseWidget(discussion.ID() + ".composer-actions")
	_composer_actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_composer_attach := NewButton(discussion.ID()+".composer-attach", "")
	catalog.ApplyVariant(_composer_attach, "Button", "Icon")
	_composer_attach.SetVisible(false)
	_composer_attach.SetIconName("attach_file")
	_composer_actions.AddChild(_composer_attach)
	_composer_spacer := core.NewBaseWidget(discussion.ID() + ".composer-spacer")
	_composer_spacer.SetStretch(1, 0)
	_composer_actions.AddChild(_composer_spacer)
	_composer_submit := NewButton(discussion.ID()+".composer-submit", "Comment")
	catalog.ApplyVariant(_composer_submit, "Button", "Filled")
	_composer_actions.AddChild(_composer_submit)
	_comment_composer.AddChild(_composer_actions)
	discussion.AddChild(_comment_composer)
}
