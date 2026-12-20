package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the whole chat in one place: a vertical stack, Space(1)
// apart, of the transcript and the dock. It declares structure only, so this
// file is the one the designer edits and every Chat spacing value lives here:
// the stack's gap, the dock's (zero), the drawer's inset, padding and top
// corners, the composer's padding and gap, and the bar's gap.
//
// The transcript is a plain vertical Container, Space(1) between the message
// cards, scrolling vertically (OverflowAuto reserves the scrollbar gutter
// even while the bar is hidden, so text does not re-wrap when it appears).
// Its cards mirror the messages, so membership stays data-driven in Go
// (insertCard / clearCards in chat_messages.go). It stretches both ways and
// takes whatever the dock leaves.
//
// The dock (.dock) is a plain vertical Container with no gap, so the drawer
// sits flush on the composer's top edge. The drawer is the composer-accessory
// slot: a plain wrapper (.accessory-slot) inset Space(3) left and right, so
// the drawer reads a little narrower than the box, holding a Filled panel
// (.accessory-slot.panel) with Space(1) of padding and the Soft shape. (Its
// top corners alone were meant to round, by per-corner radii of Space(2), but
// the designer re-emits those as pixel literals, so the panel takes the Soft
// role on every corner.) The panel scrolls vertically (OverflowAuto), so a
// host widget taller than the drawer's cap stays reachable inside it. The host
// widget mounted with SetComposerAccessory is the panel's only child. The
// wrapper starts hidden and shows exactly while a visible host widget is
// mounted (syncAccessorySlot); a hidden child takes no space and no gap.
//
// The composer (.composer) is one Outlined Container with the Soft shape,
// Space(2) of padding and a vertical stack, Space(1) apart, of the
// staged-attachment strip, the text input and the bar. It stays a real child
// so the half-height cap in Layout has one widget to cap. The strip starts
// hidden and refreshAttachments shows it while something is staged. The input
// is the Bare TextInput (no underline, no fill), multiline from one row,
// Enter submits, stretching across the box; its BorderColor is the Surface
// token, the Outlined box's own fill, so the ring Bare paints while focused
// does not show — the box shows focus instead. The bar (.composer.bar) lays
// its children out left to right, Space(1) apart, centred on the cross axis:
// the + button, the dropdowns (.composer.options, hidden until SetDropdowns
// gives it some; it stretches horizontally, so it is the bar's one child that
// gives up width when the bar is narrow, and Layout caps it at its content
// width), a spacer that pushes the rest to the right edge, the composer-bar
// accessory slot (.composer.bar.accessory, hidden while no visible host widget
// is mounted; the host widget mounted with SetComposerBarAccessory is its only
// child, centred on the bar's cross axis at its own measured width), the
// Compact button (hidden until a compact handler exists and the chat is
// idle), and the trailing slot, where exactly one of the busy spinner, the
// Stop button and the Send button shows (refreshTrailing). Send and Stop are
// the bar's filled buttons (Primary fill, OnPrimary glyph, Soft shape); +
// and Compact are plain icon buttons. The four icons are runtime chrome set
// by wireComposer: the designer cannot read IconName back, so declaring one
// in Build would fork it on the next designer save.
//
// What the designer cannot read back is set by wire() (chat.go and
// chat_composer.go): values read from tokens at run time (the input's
// MaxRows, the four icon buttons' icons and padding), the spinner's size (it takes the
// send button's measured size), the box's focus border (Primary while the
// input has focus, the declared colour otherwise), follow-end on the
// transcript, the subscriptions and the resolution of every declared child
// by id into the struct's fields. Go also supplies two behavioural size caps
// as hints in Layout (chat_layout.go): the composer never takes more than
// half the Chat, the drawer never more than half the space above the
// composer. The widget itself stretches to fill leftover space; the intrinsic
// minimum in NewChat keeps a transcript row plus the composer legible when a
// parent layout shrinks.
func (chat *Chat) Build() {
	chat.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	chat.SetStretch(1, 1)
	_transcript := NewContainer(chat.ID() + ".transcript")
	catalog.ApplyVariant(_transcript, "Container", "Plain")
	_transcript.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_transcript.OverflowY = OverflowAuto
	_transcript.SetStretch(1, 1)
	chat.AddChild(_transcript)
	_dock := NewContainer(chat.ID() + ".dock")
	catalog.ApplyVariant(_dock, "Container", "Plain")
	_dock.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory_slot := NewContainer(chat.ID() + ".accessory-slot")
	catalog.ApplyVariant(_accessory_slot, "Container", "Plain")
	_accessory_slot.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory_slot.SetVisible(false)
	_accessory_slot.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitMd), Right: theme.Active().Tokens.Space(theme.InsetUnitMd)}})
	_accessory_slot_panel := NewContainer(chat.ID() + ".accessory-slot.panel")
	catalog.ApplyVariant(_accessory_slot_panel, "Container", "Filled")
	_accessory_slot_panel.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory_slot_panel.SetShape(render.Soft)
	_accessory_slot_panel.OverflowY = OverflowAuto
	_accessory_slot_panel.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(1), Top: theme.Active().Tokens.Space(1), Right: theme.Active().Tokens.Space(1), Bottom: theme.Active().Tokens.Space(1)}})
	_accessory_slot.AddChild(_accessory_slot_panel)
	_dock.AddChild(_accessory_slot)
	_composer := NewContainer(chat.ID() + ".composer")
	catalog.ApplyVariant(_composer, "Container", "Outlined")
	_composer.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_composer.SetShape(render.Soft)
	_composer.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(theme.InsetUnitSm), Top: theme.Active().Tokens.Space(theme.InsetUnitSm), Right: theme.Active().Tokens.Space(theme.InsetUnitSm), Bottom: theme.Active().Tokens.Space(theme.InsetUnitSm)}})
	composer_attachments := newChatAttachmentStrip(chat.ID() + ".composer.attachments")
	composer_attachments.SetVisible(false)
	_composer.AddChild(composer_attachments)
	_composer_input := NewTextInput(chat.ID() + ".composer.input")
	catalog.ApplyVariant(_composer_input, "TextInput", "Bare")
	_composer_input.BorderColor = theme.ColorValue{Token: "Surface"}
	_composer_input.Multiline = true
	_composer_input.MinRows = 1
	_composer_input.SubmitOnEnter = true
	_composer_input.SetSize(theme.TextInputSizeSmall)
	_composer_input.SetStretch(1, 0)
	_composer.AddChild(_composer_input)
	_composer_bar := NewContainer(chat.ID() + ".composer.bar")
	catalog.ApplyVariant(_composer_bar, "Container", "Plain")
	_composer_bar.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_composer_bar.SetLayoutCrossAlign(core.AlignCenter)
	_composer_plus := NewButton(chat.ID()+".composer.plus", "")
	catalog.ApplyVariant(_composer_plus, "Button", "Icon")
	_composer_bar.AddChild(_composer_plus)
	_composer_options := NewContainer(chat.ID() + ".composer.options")
	catalog.ApplyVariant(_composer_options, "Container", "Plain")
	_composer_options.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_composer_options.SetLayoutCrossAlign(core.AlignCenter)
	_composer_options.SetVisible(false)
	_composer_options.SetStretch(1, 0)
	_composer_bar.AddChild(_composer_options)
	_composer_spacer := NewSpacer(chat.ID() + ".composer.spacer")
	_composer_bar.AddChild(_composer_spacer)
	_composer_bar_accessory := NewContainer(chat.ID() + ".composer.bar.accessory")
	catalog.ApplyVariant(_composer_bar_accessory, "Container", "Plain")
	_composer_bar_accessory.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(0)))
	_composer_bar_accessory.SetLayoutCrossAlign(core.AlignCenter)
	_composer_bar_accessory.SetVisible(false)
	_composer_bar.AddChild(_composer_bar_accessory)
	_composer_compact := NewButton(chat.ID()+".composer.compact", "")
	catalog.ApplyVariant(_composer_compact, "Button", "Icon")
	_composer_compact.SetVisible(false)
	_composer_bar.AddChild(_composer_compact)
	_composer_busy := NewCircularProgress(chat.ID() + ".composer.busy")
	_composer_busy.SetVisible(false)
	_composer_busy.Indeterminate = true
	_composer_bar.AddChild(_composer_busy)
	_composer_stop := NewButton(chat.ID()+".composer.stop", "")
	catalog.ApplyVariant(_composer_stop, "Button", "Icon")
	_composer_stop.SetVisible(false)
	_composer_stop.SetShape(render.Soft)
	_composer_stop.Fill = theme.ColorValue{Token: "Primary"}
	_composer_stop.TextColor = theme.ColorValue{Token: "OnPrimary"}
	_composer_bar.AddChild(_composer_stop)
	_composer_send := NewButton(chat.ID()+".composer.send", "")
	catalog.ApplyVariant(_composer_send, "Button", "Icon")
	_composer_send.SetShape(render.Soft)
	_composer_send.Fill = theme.ColorValue{Token: "Primary"}
	_composer_send.TextColor = theme.ColorValue{Token: "OnPrimary"}
	_composer_bar.AddChild(_composer_send)
	_composer.AddChild(_composer_bar)
	_dock.AddChild(_composer)
	chat.AddChild(_dock)
}
