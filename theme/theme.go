package theme

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// IconProvider is the runtime source of themed icons. Implementations are
// expected to be safe for concurrent use. The host application (or the
// themes package) supplies a concrete implementation; widgets draw through
// theme.Theme.ResolveIcon (which maps an unknown name to the missing-icon
// glyph), never by calling Get to draw.
//
// **invariant:** Get returns nil, never a placeholder, for an unknown name, and
// Names is sorted.
type IconProvider interface {
	// Get returns the icon rasterised at sizePx as a backend-neutral image
	// (drawn through canvas.Surface.DrawImageRect / render.DrawIcon). A size ≤ 0
	// is treated as the Material 3 default of 24px. Returns nil if the icon is unknown.
	Get(name string, sizePx int) image.Image
	// Names returns the sorted list of available icon names.
	Names() []string
}

// Semantic icon name constants. Values match the Material Symbols snake_case
// names so the default material set resolves them without mapping. Themes
// backed by a different icon set must register the same names.
const (
	IconAccessibility      = "accessibility"
	IconAdd                = "add"
	IconArrowBack          = "arrow_back"
	IconArrowDown          = "arrow_downward"
	IconArrowForward       = "arrow_forward"
	IconArrowUp            = "arrow_upward"
	IconBookmark           = "bookmark"
	IconBuild              = "build"
	IconCheck              = "check"
	IconCheckBox           = "check_box"
	IconCheckCircle        = "check_circle"
	IconClose              = "close"
	IconCode               = "code"
	IconCompress           = "compress"
	IconContentCopy        = "content_copy"
	IconCorporateFare      = "corporate_fare"
	IconCreateNewFolder    = "create_new_folder"
	IconDataObject         = "data_object"
	IconDelete             = "delete"
	IconDownload           = "download"
	IconDragIndicator      = "drag_indicator"
	IconEdit               = "edit"
	IconError              = "error"
	IconFilter             = "filter_list"
	IconFile               = "description"
	IconFolder             = "folder"
	IconFolderOpen         = "folder_open"
	IconFormatBold         = "format_bold"
	IconFormatItalic       = "format_italic"
	IconFormatListBulleted = "format_list_bulleted"
	IconFormatListNumbered = "format_list_numbered"
	IconFormatQuote        = "format_quote"
	IconFormatUnderlined   = "format_underlined"
	IconTitle              = "title"
	IconGrain              = "grain"
	IconHelp               = "help"
	IconHistory            = "history"
	IconHorizontalRule     = "horizontal_rule"
	IconHome               = "home"
	IconImage              = "image"
	IconInfo               = "info"
	IconKey                = "key"
	IconChevronRight       = "chevron_right"
	IconExpandMore         = "expand_more"
	IconKeyboardArrowUp    = "keyboard_arrow_up"
	IconKeyboardArrowDown  = "keyboard_arrow_down"
	IconLink               = "link"
	IconLock               = "lock"
	IconLockOpen           = "lock_open"
	IconMenu               = "menu"
	IconMore               = "more_vert"
	IconNotifications      = "notifications"
	IconPerson             = "person"
	IconRedo               = "redo"
	IconRefresh            = "refresh"
	IconRemove             = "remove"
	IconSave               = "save"
	IconSearch             = "search"
	IconSecurity           = "security"
	IconSend               = "send"
	IconSettings           = "settings"
	IconShare              = "share"
	IconSort               = "sort"
	IconStar               = "star"
	IconStrikethroughS     = "strikethrough_s"
	IconSync               = "sync"
	IconTable              = "grid_on"
	IconTableRows          = "table_rows"
	IconTerminal           = "terminal"
	IconTimeline           = "timeline"
	IconUndo               = "undo"
	IconUpload             = "upload"
	IconVisibility         = "visibility"
	IconWarning            = "warning"
	IconZoomIn             = "zoom_in"
	IconZoomOut            = "zoom_out"
	IconKindText           = "title"
	IconKindNumber         = "pin"
	IconKindChoice         = "check_box"
	IconKindDate           = "calendar_month"
	IconKindFlag           = "flag"
)

// Icon-size scale, in SpacingBase grid units. These replace the former
// IconSize* Tokens: a widget draws an icon at theme.Space(IconUnitMd) etc., so
// the whole scale retunes with SpacingBase and every icon shares the provider's
// raster cache. They are named multiples, not editable Tokens — a widget that
// needs a bespoke icon size passes its own multiple to Space instead.
const (
	IconUnitSm = 4  // 16dp — dense rows, table cells
	IconUnitMd = 5  // 20dp — Button's Icon variant default content
	IconUnitLg = 6  // 24dp — list-item / app-bar icons, small/medium FAB
	IconUnitXL = 10 // 40dp — large FAB icon
)

// Component sizing scale, in SpacingBase grid units. These replace the former
// RowHeight* / ScrollbarWidth / ScrollWheelLineStep / CellPadding / IconLabelGap
// Tokens: named multiples, not editable Tokens, resolved to pixels via
// theme.Space(...). A widget with a per-instance override keeps its own field
// (e.g. Tree.CellPad, Label.IconGap) defaulting to these.
const (
	RowUnitDefault    = 10 // 40dp — standard list/table/menu row height
	RowUnitDense      = 7  // 28dp — compact rows: property panels, spreadsheet grids
	IndentUnitDefault = 4  // 16dp — tree per-depth horizontal step in column 0
	ScrollbarUnits    = 2  // 8dp  — scrollbar gutter thickness
	ScrollStepUnits   = 8  // 32dp — scroll distance per wheel notch (a pixel step)
	IconLabelGapUnits = 4  // 16dp — leading icon → label text gap (Button tightens to Space(2))
)

// ScrollbarGutter is the space a scrollbar of thickness barW claims out of the
// content beside it: the bar itself plus a tight gap (Space(GapUnitTight)), so
// content never touches the bar. Every widget that reserves a scrollbar strip
// (Container, Tree) reads this one answer, so the gutter cannot drift from the
// bar's own thickness.
func (t Tokens) ScrollbarGutter(barW int) int {
	return barW + t.Space(GapUnitTight)
}

// Role-based spacing scale, in SpacingBase grid units. These name the job a
// pad or gap does — an inset (how far content sits from a container edge) or
// a gap (how far siblings sit from each other) — so the same job is written
// the same way in every widget. Resolved to pixels through Tokens.Space, so
// the whole scale retunes with SpacingBase, which stays the single spacing
// lever: these are named multiples, not editable Tokens. A widget with a
// per-instance setting keeps its own field defaulting to the name (as
// Tree.CellPad does). A plain unit count is only for geometry private to the
// widget (a size, an offset that belongs to one drawing).
const (
	InsetUnitSm       = 2 // 8dp  — compact surfaces: popover and filter forms, menus, kanban lanes, pills, plain tooltip, chip content pad, toolbar outer pad
	InsetUnitMd       = 3 // 12dp — panels, mid cards, field vertical padding, table cell padding
	InsetUnitLg       = 4 // 16dp — default container padding: Container/Card, Notice, rich tooltip horizontal, field horizontal padding, accordion header horizontal
	InsetUnitXL       = 6 // 24dp — dialog padding
	GapUnitTight      = 1 // 4dp  — dense stacks and inline items: chat messages and cards, notification stack, kanban tiles, inline chips, toolbar item gap, accordion panels, compact timeline
	GapUnitDefault    = 2 // 8dp  — standard stack, form fields, action buttons (dialog action gap), card slots, kanban lanes, default timeline
	GapUnitLoose      = 3 // 12dp — thread and column breathing room: discussion timeline, filter panel columns
	ScreenMarginUnits = 4 // 16dp — minimum distance from the screen edge
)

// CategoricalCount is the number of slots in the theme's categorical palette
// (Tokens.Categorical): ten hues, the most a reader tells apart at a glance
// before a legend stops helping.
const CategoricalCount = 10

// Tokens are the design primitives a theme is built from. Concrete per-widget
// styles in a Theme should reference Tokens rather than inlining colors so
// that swapping a single token (e.g. Primary) cascades through every widget.
type Tokens struct {
	Primary   color.RGBA
	OnPrimary color.RGBA

	// Link is the inline-link role. Material 3 has no dedicated link token, so by
	// convention LinkText derives from Primary; LinkHover is the hover/underline
	// tint. Both inputs.Link and the editor's inline links read these so the
	// whole theme controls link appearance from one place. Derived in
	// themes/build.go when left zero.
	LinkText  color.RGBA
	LinkHover color.RGBA

	Error   color.RGBA
	OnError color.RGBA

	// Status *Container / On*Container are the soft (tonal) severity pair: the
	// low-emphasis fill + legible text a Standard/soft Notice paints, versus the
	// saturated Error/OnError a Filled Notice uses. When zero they default in
	// themes/normalize_colors.go: the container is the accent mixed over the
	// page (Surface) at render.SoftToneWeight, raised until it separates from
	// the page by render.SoftToneMinContrast (render.SoftOver), and the
	// On*Container is the accent moved toward OnSurface until it reads
	// render.TextContrastMin on its container and on every surface tone
	// (render.TowardContrast) — so a status colour used as text or a border
	// takes the On*Container shade. A soft banner is an editable per-severity
	// pair instead of a draw-time formula. See also WarningContainer /
	// SuccessContainer / InfoContainer below.
	ErrorContainer   color.RGBA
	OnErrorContainer color.RGBA

	// SurfaceDim is the dimmest surface: the ground every canvas and page
	// paints, behind all content. It is Material 3's surfaceDim (the same
	// value in both themes), the bottom of glimmer's surface ladder
	// (SurfaceDim, SurfaceLow, Surface, SurfaceHigh, SurfaceHighest), which is
	// ordered by lightness: higher tones are lighter in both themes. It was
	// renamed in 2026-11; readers of persisted data map the retired name
	// through [LegacyColorToken].
	SurfaceDim color.RGBA
	OnSurface  color.RGBA

	SurfaceVariant   color.RGBA
	OnSurfaceVariant color.RGBA
	SurfaceLow       color.RGBA
	Surface          color.RGBA
	SurfaceHigh      color.RGBA
	SurfaceHighest   color.RGBA

	Outline        color.RGBA
	OutlineVariant color.RGBA

	InversePrimary   color.RGBA
	InverseSurface   color.RGBA
	InverseOnSurface color.RGBA

	Scrim  color.RGBA
	Shadow color.RGBA

	// Semantic severity. Success/Warning/Info/Error signal status. Info is the
	// informational severity (alert "info", color="info") — a peer of
	// Success/Warning, not an accent role.
	//
	// Each status fill pairs with an On* foreground: the legible text/icon tone
	// drawn on it. Every role pair (themes.ContrastPairs) is built by one ink
	// rule in the themes normaliser: an authored On* wins; a zero On* takes
	// whichever of the light and dark inks has the higher WCAG contrast ratio
	// on the fill (render.BestInk); then the fill's lightness moves, hue and
	// saturation kept, until the pair reaches render.TextContrastMin. The
	// status inks never borrow OnPrimary, which would couple them to the
	// Primary family and fail contrast on amber. Author them to override.
	Warning   color.RGBA
	OnWarning color.RGBA
	// WarningContainer / OnWarningContainer are Warning's soft pair — see the
	// ErrorContainer note above. Defaulted from the fill in
	// themes/normalize_colors.go.
	WarningContainer   color.RGBA
	OnWarningContainer color.RGBA
	Success            color.RGBA
	OnSuccess          color.RGBA
	// SuccessContainer / OnSuccessContainer are Success's soft pair.
	SuccessContainer   color.RGBA
	OnSuccessContainer color.RGBA
	Info               color.RGBA
	OnInfo             color.RGBA
	// InfoContainer / OnInfoContainer are Info's soft pair.
	InfoContainer   color.RGBA
	OnInfoContainer color.RGBA

	// Categorical is the theme's categorical palette in slot order: chart
	// series 1-10, label tags and avatars all draw from it, so a hue means
	// the same thing everywhere on the page. Each slot is authored as the
	// STRONG hue — the colour a chart mark paints — and read through
	// CategoricalTone, which derives the Strong, Soft and Ink tones from it
	// against Surface; widgets never index the array raw. A zero slot takes
	// the default hue (DefaultCategorical), filled by the themes normaliser.
	// It is an array, not ten colour roles, so Tokens stays comparable and
	// the slots are not ColorTokens: a .glimmer.go file names a slot by its
	// number, never as a token.
	Categorical [CategoricalCount]color.RGBA

	// SpacingBase is the spacing grid unit (dp) and the sole spacing token: every
	// spacing value is a multiple of it via Tokens.Space (Space(3) = 3 units).
	// normalizeTokens defaults it to 4.
	SpacingBase int

	// Shape is the app-wide default corner-shape family. General widgets that
	// don't pin their own family (their role is render.ShapeInherit) follow this
	// at draw time via theme.ShapeRadius, so a single theme control restyles
	// every general surface. Intrinsic shapes (chip=Pill, avatar=Pill, …) pin
	// their family and ignore this. Defaults to render.Soft (themes/build.go).
	Shape render.ShapeRole

	// ── Chat widget primitives ──────────────────────────────────────────────
	// Tokens consumed by inputs.Chat. Each defaults via themes/build.go.

	// ChatBubbleMaxWidthPct caps a chat bubble's width as a percentage of
	// the transcript's content width, so short messages hug their text and
	// long ones wrap instead of spanning the whole row. The cap applies to
	// the user's own bubbles only; assistant answers and thinking sections
	// take the full row width. Default 80.
	ChatBubbleMaxWidthPct int
	// ChatInputMaxRows caps how many rows the chat composer's multiline
	// input grows to before it scrolls internally. Default 4.
	ChatInputMaxRows int

	// ── Datetime widget primitives ──────────────────────────────────────────
	// Tokens consumed by the datetime package (Calendar, Clock,
	// pickerShell, segmented fields). Each defaults via themes/build.go.

	// CalendarCellSize is the side length of a single day cell in the
	// Calendar grid. Material 3 / MUI default is 40dp.
	CalendarCellSize int
	// CalendarCellGap is the gap between adjacent day cells. Material 3 default is
	// 0 (cells touch); themes may bump to introduce a visible grid.
	CalendarCellGap int
	// CalendarHeaderHeight is the height of the calendar's prev/next +
	// month-year header strip. Default 40dp.
	CalendarHeaderHeight int
	// CalendarMonthGap is the horizontal gap between adjacent calendars
	// in a multi-calendar range picker. Default 6 grid units.
	CalendarMonthGap int

	// ClockFaceSize is the diameter of the AnalogClock face. Material 3 / MUI
	// default is 256dp.
	ClockFaceSize int
	// ClockHandWidth is the stroke width of the AnalogClock hand. Default
	// 3dp.
	ClockHandWidth int
	// ClockHubRadius is the radius of the AnalogClock centre pivot disc; the
	// hand's inner gap and pivot dot scale from it so the pivot stays
	// proportional to the hand. Default 6dp.
	ClockHubRadius int

	// DigitalClockRowHeight is the row height of a DigitalClock /
	// MultiSectionDigitalClock entry. Default 36dp (matches Material 3 dense list
	// row).
	DigitalClockRowHeight int
	// DigitalClockMinWidth is the minimum width of a single DigitalClock
	// column. Sized for a full time label ("12:30 AM"). Default 88dp.
	DigitalClockMinWidth int
	// DigitalClockSectionWidth is the column width for one MultiSection
	// digital-clock strip, which shows a bare two-digit value ("00"–"59")
	// rather than a full time — narrower than DigitalClockMinWidth so the
	// strips hug their content instead of floating in wide gutters.
	// Default 56dp.
	DigitalClockSectionWidth int

	// PickerToolbarHeight is the height of the toolbar strip atop a
	// composite picker. Default 64dp.
	PickerToolbarHeight int
	// PickerActionsHeight is the height of the action bar at the bottom
	// of a Mobile-flavor picker. Default 52dp.
	PickerActionsHeight int
	// PickerSurfaceMaxHeight caps the total picker surface height. Material 3
	// modal date-picker spec is 456dp.
	PickerSurfaceMaxHeight int

	// DialogBackdropOpacity is the alpha (0..1) of the modal backdrop scrim
	// when Dialog.BackdropBlur is enabled. Material 3 default is 0.50. The widget
	// approximates a Gaussian blur by stacking translucent rects so a real
	// blur shader isn't needed.
	DialogBackdropOpacity float64

	// SkeletonOpacityMin / SkeletonOpacityMax bound the Skeleton placeholder
	// fill (alpha 0..1). The resting fill uses their mean; the Pulse animation
	// oscillates between them. Kept above content-legibility floor so even the
	// dimmest frame reads. Defaults 0.24 / 0.36.
	SkeletonOpacityMin float64
	SkeletonOpacityMax float64

	// TooltipMaxWidth caps the plain tooltip popup body in pixels. Material 3 / MUI
	// default is 300dp. Tooltips wrap their text to fit this width.
	TooltipMaxWidth int

	// TooltipRichMaxWidth caps the rich (Material 3) tooltip card body in pixels.
	// Material 3 spec is 320dp.
	TooltipRichMaxWidth int

	// TooltipArrowSize is the base half-extent (px) of the tooltip arrow
	// triangle drawn toward the anchor when ToolTip.Arrow is set.
	// Default 1 grid unit.
	TooltipArrowSize int

	// TooltipAnchorGap is the gap (px) between the anchor edge and the
	// tooltip body when no arrow is drawn. Default 1 grid unit.
	TooltipAnchorGap int

	// TooltipLeaveDelay is how many frames the tooltip waits after the
	// hover ends before dismissing — gives the user time to mouse onto a
	// tooltip with interactive content (e.g. links). MUI default is 0
	// (immediate). Set to e.g. 6 frames (~100ms) for "interactive" mode.
	TooltipLeaveDelay int

	// Motion durations expressed in frames at 60fps. Material 3 spec: short=100ms
	// (6 frames), medium=250ms (15 frames), long=500ms (30 frames). Used
	// for label-float animations, state-layer fades, dialog enter/exit.
	MotionDurationShort  int
	MotionDurationMedium int
	MotionDurationLong   int

	// UndoCoalesceWindow is how long (in frames at 60fps) consecutive
	// same-kind mutations stay in the same undo step. Used by TextInput's
	// typing-run coalescer: keystrokes within this window collapse into
	// one undo entry; a gap longer than this starts a fresh entry.
	// Material 3 has no published guidance here; ~500ms (30 frames) matches what
	// every text editor does.
	UndoCoalesceWindow int

	// BaseFontSize is the "1 rem" root size in FontSize units (text units).
	// Every role's Rem multiplies it, so this single value scales the whole
	// type scale. The default 18 makes the Body role (0.875 rem) FontSize 16,
	// which paints the 12px em of the default UI face at UI scale 1.
	// Defaulted by themes/build.go.
	BaseFontSize int

	// UITextStyles presets — one TextStyle per UI variant. Indexed by
	// the UITextStyleVariant constants. Optimized for dialogs, forms, menus,
	// buttons, notifications, plus the display-size Display Small and
	// Headline roles. themes/build.go populates the MUI v2 defaults; a saved theme
	// written before a role was appended loads with that role zero, which the
	// builder fills with its default. Consumers override individual variants
	// by writing into UITextStyles[variant] before calling SetTheme.
	UITextStyles [uiTextStyleVariantCount]TextStyle

	// EditorTextStyles presets — one TextStyle per editor variant. Indexed by
	// the EditorTextStyleVariant constants. Optimized for markdown, documents,
	// code, rich text editing. themes/build.go populates defaults; consumers
	// override individual variants by writing into EditorTextStyles[variant]
	// before calling SetTheme.
	EditorTextStyles [editorTextStyleVariantCount]TextStyle
}

// UITextStyleVariant selects a text style for UI elements (dialogs, forms,
// buttons, menus, notifications). Inspired by MUI v2 / Material Design 2 which
// uses a pragmatic, flat hierarchy optimized for interface chrome.
// Inherit (the zero value) means "no override — use the field's regular UI text rendering."
// The scale runs Display Large and Display Medium (hero and section headings
// on display pages), Display Small (big dashboard numbers), Headline (page
// titles, headline values), Title (dialogs, section headers), then the smaller
// roles.
// Values are persisted in glimmer files and saved themes, so a new role is
// appended before the count and no existing value ever changes meaning.
type UITextStyleVariant int

const (
	UITextStyleInherit UITextStyleVariant = iota
	// UITextStyleTitle is for dialog titles and section headers (Rem 1.125,
	// weight 600; FontSize 20 at the default base (≈15 px em)) —
	// including the band that names a run of rows: a Tree's column-header strip
	// and the section headings repeated mid-list both resolve their face here.
	UITextStyleTitle
	// UITextStyleSubtitle is for card titles, subsection headers (Rem 1.0;
	// FontSize 18 at the default base (≈13.5 px em)).
	UITextStyleSubtitle
	// UITextStyleBody is for main content in dialogs and panels (Rem 0.875;
	// FontSize 16 at the default base (≈12 px em)).
	UITextStyleBody
	// UITextStyleLabel is for form field labels, list items (Rem 0.8125;
	// FontSize 15 at the default base (≈11.2 px em)).
	UITextStyleLabel
	// UITextStyleCaption is for helper text, timestamps, secondary info
	// (Rem 0.75; FontSize 14 at the default base (≈10.5 px em)).
	UITextStyleCaption
	// UITextStyleButton is for button labels (Rem 0.875, weight 500;
	// FontSize 16 at the default base (≈12 px em)).
	UITextStyleButton
	// UITextStyleOverline is for emphasized metadata, usually uppercase
	// (Rem 0.75, weight 500; FontSize 14 at the default base (≈10.5 px em)).
	UITextStyleOverline
	// UITextStylePlaceholder is for input placeholder text (Rem 0.875, dimmed;
	// FontSize 16 at the default base (≈12 px em)).
	UITextStylePlaceholder
	// UITextStyleDisplaySmall is for big dashboard numbers — KPI figures,
	// funnel and flow counts (Rem 2.0, weight 500; FontSize 36 at the default
	// base (27 px em)). Appended after Placeholder so every older value keeps
	// its number: glimmer files and saved themes store these values.
	UITextStyleDisplaySmall
	// UITextStyleHeadline is for page titles and headline values — the
	// date-time picker's headline (Rem 1.5, weight 600; FontSize 27 at the
	// default base (≈20.25 px em)). Dialogs use Title, not Headline.
	UITextStyleHeadline
	// UITextStyleStrong is emphasised text at Body size, such as totals and
	// the strong part of a line (Rem 0.875, weight 700).
	UITextStyleStrong
	// UITextStyleDisplayLarge is for a display page's hero heading (Rem 4.0,
	// weight 300; FontSize 72 at the default base (54 px em)). Appended after
	// Strong so every older value keeps its number: glimmer files and saved
	// themes store these values. Owner decision, 2026-12-17.
	UITextStyleDisplayLarge
	// UITextStyleDisplayMedium is for section headings on a display page
	// (Rem 3.125, weight 300; FontSize 56 at the default base (42 px em)).
	// Owner decision, 2026-12-17.
	UITextStyleDisplayMedium
	uiTextStyleVariantCount
)

// Deprecated: use UITextStyleDisplaySmall. Kept so code that spells the old name keeps compiling; removed in a later change.
const UITextStyleDisplay = UITextStyleDisplaySmall

// EditorTextStyleVariant selects a text style for document/editor content
// (markdown, code, rich text). Uses a document-centric hierarchy (H1-H6) suitable
// for editing and displaying structured text.
type EditorTextStyleVariant int

const (
	EditorTextStyleInherit EditorTextStyleVariant = iota
	// EditorTextStyleH1 through H6 are document heading levels, sized as
	// ratios to Paragraph (the editor's document scale): H1 2.0, H2 1.75,
	// H3 1.5, H4 1.25, H5 1.125, H6 1.0 (serif, weight 600).
	EditorTextStyleH1 // Rem 2.0 (2.0 × Paragraph)
	EditorTextStyleH2 // Rem 1.75 (1.75 × Paragraph)
	EditorTextStyleH3 // Rem 1.5 (1.5 × Paragraph)
	EditorTextStyleH4 // Rem 1.25 (1.25 × Paragraph)
	EditorTextStyleH5 // Rem 1.125 (1.125 × Paragraph)
	EditorTextStyleH6 // Rem 1.0 (1.0 × Paragraph)
	// EditorTextStyleParagraph is body text in documents (Rem 1.0 — the
	// document scale itself).
	EditorTextStyleParagraph
	// EditorTextStyleCode is code, inline and in blocks (Rem 0.875 —
	// 0.875 × Paragraph; monospace).
	EditorTextStyleCode
	editorTextStyleVariantCount
)

// UITextStyleOption pairs a UI text style variant with a human-readable name for
// variant pickers (the "UI themes" a Label can render as).
type UITextStyleOption struct {
	Variant UITextStyleVariant
	Name    string
}

// UITextStyleVariants returns every UI text style variant in display order
// (Inherit first), each with its display name.
func UITextStyleVariants() []UITextStyleOption {
	return []UITextStyleOption{
		{UITextStyleInherit, "Inherit"},
		{UITextStyleDisplayLarge, "Display Large"},
		{UITextStyleDisplayMedium, "Display Medium"},
		{UITextStyleDisplaySmall, "Display Small"},
		{UITextStyleHeadline, "Headline"},
		{UITextStyleTitle, "Title"},
		{UITextStyleSubtitle, "Subtitle"},
		{UITextStyleBody, "Body"},
		{UITextStyleStrong, "Strong"},
		{UITextStyleLabel, "Label"},
		{UITextStyleCaption, "Caption"},
		{UITextStyleButton, "Button"},
		{UITextStyleOverline, "Overline"},
		{UITextStylePlaceholder, "Placeholder"},
	}
}

// EditorTextStyleOption pairs an editor (document) text style variant with a
// human-readable name.
type EditorTextStyleOption struct {
	Variant EditorTextStyleVariant
	Name    string
}

// EditorTextStyleVariants returns every editor text style variant in display
// order (Inherit first), each with its display name.
func EditorTextStyleVariants() []EditorTextStyleOption {
	return []EditorTextStyleOption{
		{EditorTextStyleInherit, "Inherit"},
		{EditorTextStyleH1, "H1"},
		{EditorTextStyleH2, "H2"},
		{EditorTextStyleH3, "H3"},
		{EditorTextStyleH4, "H4"},
		{EditorTextStyleH5, "H5"},
		{EditorTextStyleH6, "H6"},
		{EditorTextStyleParagraph, "Paragraph"},
		{EditorTextStyleCode, "Code"},
	}
}

// TextStyle is a font preset (size + weight + colour). Glimmer
// renders all UI text with one face, so Bold/Italic/Underline are achieved
// via the scaled-basic-text path in render. UpperCase is consumed by Label
// (and any widget that opts in) — MUI applies it to Overline and Button.
type TextStyle struct {
	// Rem is the role's size as a multiple of Tokens.BaseFontSize — the "rem"
	// model (body = 1.0). When > 0 it is the source of truth: themes/build.go
	// materializes FontSize = round(BaseFontSize × Rem) and LineHeight from it
	// at build time, so changing BaseFontSize rescales the whole type scale
	// proportionally. FontSize may still be set directly (Rem == 0) for callers
	// that want an absolute size.
	Rem float64
	// FontSize is the resolved size in FontSize units (text units), authored
	// directly or derived from Rem × BaseFontSize by the theme builder.
	// render converts it to a pixel em — see docs/kb/text-units.md.
	FontSize   int
	LineHeight int // pixels (≥ FontSize); 0 means use FontSize as line height
	// LineSpacing is the role's line height as a multiple of its natural
	// (font-metric) line height — the CSS line-height model (1.0 = natural,
	// 1.5 = roomy). 0 means unset → treated as 1.0. The editor multiplies its
	// per-line height by this for the role, and a wrapping Label lays its lines
	// at its role's multiple too: values below 1.0 act as 1.0, a label with an
	// explicit TextAttr keeps natural spacing, and single-line labels are
	// unchanged. A Label reads LineSpacing, never LineHeight. The Theme page's
	// font card edits it alongside size / weight. Distinct from inter-block
	// paragraph spacing.
	LineSpacing float64
	// SpaceBefore / SpaceAfter are the editor's block air (dp) above and below
	// a block of this role — a body paragraph, a heading (H1–H6), a code block.
	// Per-role so each font card drives its own; the editor's block layout reads
	// them, falling back to the kind default when 0. Inline roles (Code, Link,
	// Mark, Strikethrough) leave them 0 — they have no block spacing.
	SpaceBefore int
	SpaceAfter  int
	Bold        bool
	Italic      bool
	Underline   bool
	UpperCase   bool
	// Family selects the bundled typeface for this role (Sans default; the
	// editor renders heading variants in Serif). Weight is the variable-font
	// wght axis value (100–900); 0 derives from Bold. These let a theme control
	// per-role typeface and thickness now that fonts are variable.
	Family render.Family
	Weight int
	// FontFamily, when non-empty, names a custom font resolved through
	// render.CustomFaceResolver (e.g. a Google font registered by the host).
	// It overrides Family; if the resolver is unset or the font isn't loaded,
	// rendering falls back to Family. Lets a theme use any installed typeface,
	// not just the three bundled families.
	FontFamily string
	// Color is the role's text colour. The theme builder defaults each UI role
	// to opaque black; a fully-transparent value (A == 0) means "unset", and a
	// Label rendering the role falls back to Tokens.OnSurface. An explicit
	// per-instance Style.TextColor still overrides this.
	Color color.RGBA
}

// ButtonVariant selects which Material 3 button style to use. A new Button is
// Text, the quietest treatment; Filled is a stated choice for the one primary
// action of a container.
type ButtonVariant int

const (
	// ButtonFilled is the highest-emphasis treatment: always a stated choice
	// (at most one per container), never the default — a new Button is Text.
	ButtonFilled ButtonVariant = iota
	ButtonOutlined
	ButtonElevated
	// ButtonText is the quietest treatment and what a new Button is.
	ButtonText
	ButtonTab
	// ButtonIcon is a styling-only circular icon-button look (transparent,
	// Pill shape role, tight equal padding, OnSurfaceVariant icon). It renders
	// through the normal Button/Label path — a no-text button sizes to the
	// 40dp circular container, and any label the caller adds renders inside
	// the resulting pill.
	ButtonIcon
	// ButtonNav is the Material 3 navigation-rail cell: a transparent,
	// icon-above-label destination with an OnSurfaceVariant glyph that lights
	// a SecondaryContainer rounded pill when selected (Checkable + checked).
	// Setting it via Button.SetVariant flips the label into icon-above layout
	// so the whole nav-cell look comes from one call; it is the styling a
	// vertical TabView (the SidebarTabs / nav-rail variant) gives its
	// destination tabs.
	ButtonNav
	// ButtonClose is the dense dismiss affordance (tab close, row remove): a
	// transparent circular 16dp hit target with a 12dp glyph and a state-layer
	// wash on hover/pressed. Variant-owned sizing — Size does not rescale it —
	// so every close ✕ shares one geometry. Set the glyph via SetStartIcon or
	// SetIconName; an explicit SetIconSize still overrides the glyph.
	ButtonClose
	// ButtonStep is the stepper-rail row: a transparent, left-aligned label
	// whose state dot (number disc / check / glow) is painted by the hosting
	// TabView in stepper mode, not by the button itself. Text follows the
	// step state — Primary when active, OnSurface when completed, dimmed
	// otherwise — applied by the host through the per-instance TextColor
	// override. Set by TabView, not in the host palette.
	ButtonStep
)

// FABVariant selects the FAB's color scheme: a neutral surface FAB or a Primary
// container FAB. (Material 3's Secondary/Tertiary FAB roles were dropped with the
// Secondary/Tertiary accent families.)
type FABVariant int

const (
	FABSurface FABVariant = iota // SurfaceHigh bg, Primary icon (default)
	FABPrimary                   // Primary bg, OnPrimary icon
)

// FABSize selects the FAB diameter. Mirrors Material 3's Small (40dp), Regular (56dp),
// and Large (96dp) FAB variants. Corner radius scales with size per the Material 3
// shape scale: Medium=12dp, Large=16dp, ExtraLarge=28dp.
type FABSize int

const (
	FABSizeMedium FABSize = iota // 56dp — Material 3 standard FAB (default)
	FABSizeSmall                 // 40dp — Material 3 small FAB
	FABSizeLarge                 // 96dp — Material 3 large FAB
)

// ButtonSize selects the Material 3 button density. Small uses a compact Space
// multiple for vertical padding (≈32dp height); Medium uses the default
// (≈40dp); Large uses a roomy multiple (≈48dp). Mirrors MUI's `size` prop.
type ButtonSize int

const (
	ButtonSizeMedium ButtonSize = iota
	ButtonSizeSmall
	ButtonSizeLarge
)

// ContainerVariant selects Container's chrome. Three variants:
//   - Filled: a surface fill whose TONE and drop SHADOW both track the container's
//     Elevation field (Material 3 tonal elevation) — flat resting card at level 0, a
//     raised card that lightens and casts a shadow at ≥1. This is the zero value,
//     so a container with no variant set is a plain filled card.
//   - Outlined: a flat surface fill with a hairline outline, no elevation.
//   - Plain: a chrome-free layout host (no fill / border / radius / padding).
type ContainerVariant int

const (
	// ContainerFilled is the default: fill tone + shadow derive from Elevation.
	ContainerFilled ContainerVariant = iota
	ContainerOutlined
	// ContainerPlain is a neutral layout host: no background, border, radius, or
	// padding. It is the chrome-free box used as a scroll viewport (Container with
	// OverflowX/Y set) and anywhere a bare grouping host is wanted.
	ContainerPlain
)

// TextInputVariant selects the MUI TextField variant: outlined (boxed — what
// a new field is; NewTextInput selects it), filled (surface fill + bottom
// underline, a stated choice) or bare (no chrome at idle, focus border only —
// for in-table spreadsheet-style cells where the table grid itself is the
// chrome). Each variant pulls its colours from a per-state style table.
//
// MUI deprecated its underline-only "standard" variant, so glimmer dropped it
// too; the enum order is unchanged (Filled still sorts first in the host's
// variant dropdown) even though Outlined is the default a new field gets.
type TextInputVariant int

const (
	TextInputFilled TextInputVariant = iota
	TextInputOutlined
	TextInputBare
)

// TextInputSize selects the field density. Medium is the 40dp default form
// field, as tall as a Medium button by construction. Small is the 24dp dense
// box (deliberately shorter than the 32dp Small button, so a Small field sits
// inside a 32px table row and stacked forms stay compact; owner decision
// 2026-11-27). Large is the 48dp Material 3 large field, the Large button's
// height. Bare keeps its cell geometry (no floor): it is the table-cell face,
// not a form field.
type TextInputSize int

const (
	TextInputSizeMedium TextInputSize = iota
	TextInputSizeSmall
	// TextInputSizeLarge is the 48dp Material 3 large field, the Large
	// button's height. Appended last so the existing ordinals are unchanged.
	TextInputSizeLarge
)

// TextInputType selects rendering and input-filtering behaviour, matching
// MUI's `type` prop. Password masks rendered glyphs as bullets; Number
// constrains input to digits and minus/decimal; Email reserves a slot for
// future validation. Text is the default unmasked behaviour.
type TextInputType int

const (
	TextInputTypeText TextInputType = iota
	TextInputTypePassword
	TextInputTypeNumber
	TextInputTypeEmail
)

// EditorVariant selects the Editor's chrome. Two variants, mirroring the two
// jobs a rich-text surface does:
//   - Field: an outlined box that reads as a form control, like a multi-line
//     MUI TextField. This is the zero value, so an editor dropped into a form
//     is a field by default. The box does NOT depend on Editable — a read-only
//     field is still a field, and a description that only ever displays must
//     still occupy a legible, findable slot next to the inputs around it.
//   - Page: a chrome-free reading/writing surface — no border, no fill, no
//     focus ring — for when the editor IS the page (a document reader, a chat
//     message body) and a box around it would frame the whole window.
//
// Editable is the orthogonal axis: it governs the caret, input, and editing
// affordances, never the chrome.
type EditorVariant int

const (
	// EditorField is the default: the outlined form-control box.
	EditorField EditorVariant = iota
	// EditorPage is the chrome-free document surface.
	EditorPage
)

// ScrollAreaStyles holds the colours every scrollbar paints, read through
// Theme.ScrollbarColors. Track and Thumb are pointers so a theme may leave
// either unset; the resolver supplies the token default. The thumb's shape is
// not stored here: it comes from the theme's shape role through
// ScrollbarThumbRadius.
type ScrollAreaStyles struct {
	Track *render.Style
	Thumb *render.Style
}

// ScrollbarColors resolves the colours every scrollbar in the framework
// paints. Container and Tree scrolling, the editor, dialogs, dropdowns, the
// file explorer and multi-line text inputs all read this one answer, so they
// cannot drift apart. track is the gutter fill (transparent by default: the
// tinted thumb marks the bar on its own), thumb the resting thumb (Primary
// at render.ScrollbarThumbRestOpacity by default), thumbHot the thumb while
// hovered or dragged (the thumb's colour at render.ActiveIndicatorOpacity,
// or a hover shift when the resting thumb is already that strong). A theme
// overrides track and thumb through ScrollArea; thumbHot always derives. The
// thumb's corner shape is the other half of the answer: see
// ScrollbarThumbRadius.
func (t *Theme) ScrollbarColors() (track, thumb, thumbHot color.RGBA) {
	thumb = render.WithOpacity(t.Tokens.Primary, render.ScrollbarThumbRestOpacity)
	if t.ScrollArea.Track != nil && t.ScrollArea.Track.BackgroundColor != nil {
		track = *t.ScrollArea.Track.BackgroundColor
	}
	if t.ScrollArea.Thumb != nil && t.ScrollArea.Thumb.BackgroundColor != nil {
		thumb = *t.ScrollArea.Thumb.BackgroundColor
	}
	thumbHot = render.WithOpacity(render.Opaque(thumb), render.ActiveIndicatorOpacity)
	if thumbHot.A <= thumb.A {
		thumbHot = render.HoverColor(thumb)
	}
	return track, thumb, thumbHot
}

// ScrollbarThumbRadius returns the corner radius of a scrollbar thumb of the
// given width and height. Invariant: every scrollbar thumb in the framework
// takes its radius from here — the theme's global shape role resolved through
// ShapeRadius — so all scrollbars round (or stay square) together. A
// non-positive size returns 0.
func ScrollbarThumbRadius(w, h int) int {
	return ShapeRadius(render.ShapeInherit, w, h)
}

// EditorStyles bundles the per-Editor style table.
type EditorStyles struct {
	Gutter     *render.Style
	LineNumber *render.Style
	Caret      color.RGBA
	Selection  color.RGBA

	// Inline placeholder text (shown when buffer empty). Falls back to
	// Tokens.OnSurfaceVariant when zero.
	Placeholder color.RGBA

	// Gutter background and line-number defaults. Falls back to
	// Tokens.Surface / Tokens.OnSurfaceVariant / Tokens.OnSurface.
	GutterBackground color.RGBA
	GutterText       color.RGBA
	GutterActiveText color.RGBA

	// Hover popup (LSP hover, signature help). Falls back to
	// Tokens.SurfaceHighest / Tokens.OutlineVariant / Tokens.OnSurface.
	HoverPopupSurface color.RGBA
	HoverPopupBorder  color.RGBA
	HoverPopupText    color.RGBA

	// Completion popup. Falls back as for HoverPopup, with Highlight
	// using a selected-state layer over SurfaceHighest and Detail using OnSurfaceVariant.
	CompletionSurface   color.RGBA
	CompletionBorder    color.RGBA
	CompletionHighlight color.RGBA
	CompletionLabel     color.RGBA
	CompletionDetail    color.RGBA

	// FindMatch is the background drawn behind every find-bar (Ctrl+F)
	// match. The currently-selected match additionally gets the regular
	// Selection highlight on top, so this colour should read distinctly
	// from Selection. Falls back to a translucent Tokens.Warning.
	FindMatch color.RGBA

	// CodeBackground and CodeBorder are the one fill and edge shared by an
	// inline `code` chip and a fenced code block; the glyphs' face and colour
	// come from the Code role (Tokens.EditorTextStyles[EditorTextStyleCode]).
	// Zero falls back to Tokens.SurfaceHighest and Tokens.OutlineVariant — see
	// themedCode in the editors package.
	CodeBackground color.RGBA
	CodeBorder     color.RGBA

	// CodeBlockLangLabel is the small language tag drawn in a code block's
	// header band. Falls back to Tokens.OnSurfaceVariant when zero.
	CodeBlockLangLabel color.RGBA

	// LinkText colours inline links and falls back to Tokens.Primary, so links
	// adapt to the active theme (light / dark / MUI).
	LinkText color.RGBA

	// LinkUnderlineOnHover draws the underline of an inline link only while the
	// pointer is on it, in text and in table cells. Off, every link is underlined;
	// on paper every link is, either way. It costs a cue: a link at rest differs
	// from the text around it by colour alone, so LinkText must have a contrast of
	// at least 3:1 to OnSurface, and a reader on a touch screen never sees an
	// underline.
	LinkUnderlineOnHover bool

	// StrikethroughText colours struck runs (the text and its line). Zero
	// keeps the run's own colour.
	StrikethroughText color.RGBA

	// BlockquoteBar is the colour of the left rule the markdown blockquote
	// chrome paints. Falls back to Tokens.OutlineVariant when zero; the
	// default theme sets it to Primary for an accented pull-quote (the editor
	// redesign look).
	BlockquoteBar color.RGBA

	// CardShape is the shape role of the card that stands in for an embed the
	// editor cannot draw, and of that card's keyboard focus ring. The zero
	// value (render.ShapeInherit) is render.Soft, not Tokens.Shape.
	CardShape render.ShapeRole

	DiagError   color.RGBA
	DiagWarning color.RGBA
	DiagInfo    color.RGBA
	DiagHint    color.RGBA

	RemoteUsernameBG color.RGBA
	RemoteUsernameFG color.RGBA

	// Per-author cursor palette. The author ID is hashed into an index into
	// this slice. Distinct hues for ~6 concurrent collaborators is plenty.
	// Themes that supply a palette override the default warm/cool spread.
	RemoteCursorPalette []color.RGBA

	Keyword     color.RGBA
	String      color.RGBA
	Number      color.RGBA
	Comment     color.RGBA
	TypeName    color.RGBA
	Function    color.RGBA
	Operator    color.RGBA
	Punctuation color.RGBA

	// Toolbar bundles the EditorToolbar look. Falls back to sensible Material 3
	// defaults (Surface, OutlineVariant, a medium icon) when fields are
	// zero so callers can theme just the bits that matter.
	Toolbar EditorToolbarStyles

	// BlockSpacing controls the vertical air around block-level content
	// (headings, lists, tables, images). Falls back to sensible Material 3-style
	// defaults when fields are zero — see EditorBlockSpacing.
	BlockSpacing EditorBlockSpacing
}

// EditorBlockSpacing collects the inter-block margin values the editor's
// layout pass adds between adjacent blocks. Margins collapse the CSS way:
// the gap between two adjacent blocks is max(prev.MarginBottom,
// curr.MarginTop), and a first/last block has its outer margin dropped so
// the editor's padding isn't double-counted. Within a contiguous run of
// list items of the same type the gap is ListItemSpacing instead — keeps
// the list visually cohesive even when the surrounding margins are loose.
//
// **invariant:** zero means "use the Material 3 default" — populate non-zero only
// for the values you want to override.
type EditorBlockSpacing struct {
	// ParagraphMarginTop is the gap above a regular (non-heading, non-list,
	// non-embed) paragraph. Default 0. The per-role
	// EditorTextStyles[Paragraph].SpaceBefore overrides it when set.
	ParagraphMarginTop int
	// ParagraphMarginBottom is the gap below a regular (non-heading, non-list,
	// non-embed) paragraph. Default 8dp. The per-role
	// EditorTextStyles[Paragraph].SpaceAfter overrides it when set.
	ParagraphMarginBottom int

	// HeadingMarginTop is extra air above an H1/H2/H3 paragraph.
	// Default 14dp.
	HeadingMarginTop int
	// HeadingMarginBottom is the air below an H1/H2/H3 paragraph before
	// the next block. Default 8dp.
	HeadingMarginBottom int

	// ListMarginTop is the air above the first item of a contiguous list
	// run. Default 8dp.
	ListMarginTop int
	// ListMarginBottom is the air below the last item of a contiguous
	// list run. Default 8dp.
	ListMarginBottom int
	// ListItemSpacing is the gap between adjacent items of the same list
	// (bullet / ordered / checkbox). Default 0 — items stack tight.
	ListItemSpacing int

	// TableMarginTop / TableMarginBottom frame a block-level table embed.
	// Default 12dp each.
	TableMarginTop    int
	TableMarginBottom int

	// ImageMarginTop / ImageMarginBottom frame a block-level image embed
	// (a paragraph whose sole child is an image EmbedNode). Default 8dp
	// each.
	ImageMarginTop    int
	ImageMarginBottom int

	// CodeBlockMarginTop / CodeBlockMarginBottom frame a fenced code block.
	// Default 12dp each.
	CodeBlockMarginTop    int
	CodeBlockMarginBottom int

	// ListIndent is the horizontal indent step per nesting level of a
	// list — the gutter reserved for an item's marker plus the indent its
	// nested children get. Default 24dp.
	ListIndent int

	// CodeBlockPadding is the inner padding between a code block's
	// background edge and its text. Default 8dp.
	CodeBlockPadding int
	// CodeBlockRadius is the corner radius of a code block's background.
	// Default RadiusSm-ish; 6dp.
	CodeBlockRadius int
}

// EditorToolbarStyles bundles the EditorToolbar's per-theme look. Each
// field has a sensible Material 3 fallback (resolved by the toolbar's themedStyle
// helper) so a theme can override just one or two values without
// re-stating the whole layout.
//
// **invariant:** zero means "use the Material 3 default" — populate non-zero
// only for the values you want to override.
type EditorToolbarStyles struct {
	// Surface is the toolbar's background colour. Default Tokens.SurfaceDim
	// (blends with the editor); use Tokens.Surface for a
	// slightly-raised bar.
	Surface color.RGBA
	// Divider is the colour of the 1dp dividers between command groups.
	// Default Tokens.OutlineVariant.
	Divider color.RGBA

	// BarHeight is the bar's overall height. Default 36dp.
	BarHeight int
	// PaddingX is the outer left/right padding inside the bar. Default
	// 1 unit (Space(1)).
	PaddingX int
	// ButtonGap is the horizontal gap between adjacent buttons inside a
	// group. Default theme.GapUnitTight (1 unit) — rails stay disconnected
	// so member buttons keep their explicit toolbar chrome.
	ButtonGap int
	// ButtonSize is the square hit-target for icon buttons. Default 32dp
	// (MUI "small" icon-button density).
	ButtonSize int
	// IconSize is the rendered icon glyph size inside each button. Default
	// theme.Space(theme.IconUnitMd) (20dp).
	IconSize int
	// MenuButtonWidth is the width of a dropdown command's button (e.g.
	// the heading-level menu). Default 132dp.
	MenuButtonWidth int
	// DividerPad is the horizontal margin on each side of a divider.
	// Default 1 unit (Space(1)); combined with the divider's 1dp width
	// this is the inter-group spacing.
	DividerPad int
	// DividerWidth is the divider line's thickness. Default 1dp.
	DividerWidth int
	// DividerVInset is the top/bottom inset so the divider sits inside
	// the bar rather than spanning it edge-to-edge. Default 1 unit (Space(1)).
	DividerVInset int
}

// CalendarStyles bundles the per-Calendar style table. Surface is the
// outer paper; DayCell drives the per-day background / border at rest;
// DaySelected paints the picked day; DayToday paints the "today" ring.
// Each entry may be nil — Calendar falls back to sensible Tokens-driven
// defaults.
type CalendarStyles struct {
	Surface       *render.Style
	DayCell       *render.Style
	DaySelected   *render.Style
	DayInRange    *render.Style // range picker hover-preview tint
	DayToday      *render.Style
	DayOutOfMonth *render.Style // adjacent-month days shown for grid stability
	DayDisabled   *render.Style
}

// ClockStyles bundles the AnalogClock + DigitalClock style table.
// Face / Tick / Hand drive the analog face; Surface / Item / ItemActive
// drive the digital column.
type ClockStyles struct {
	Face *render.Style
	Tick *render.Style
	Hand *render.Style
}

// RoleStates holds the interaction-state colours derived from one role's fill,
// computed once by the theme builder and read by widgets (rather than each
// widget recomputing a state layer). Base/On are the role's resting pair;
// Hover/Pressed/Selected/DisabledFill/DisabledContent are derived via the rules
// in render (HoverColor, PressedColor, ApplyStateLayer, DisabledFill,
// DisabledContent). It is pure data — a dev may override any field on the built
// Theme; the host UI edits only the seed token, never these.
type RoleStates struct {
	// Hover / Pressed are momentary interaction feedback (a tint of Base toward /
	// away from contrast). Selected is the persistent "active / selected" fill —
	// a neutral on-color state layer over Base (StateSelectedOpacity), stronger
	// than Hover. Selected rows, checked toggles, and the nav pill read it; a
	// Primary accent supplies brand identity alongside it.
	Hover    color.RGBA
	Selected color.RGBA
}

// Theme bundles a token set with the resolved per-widget styles built from
// those tokens.
//
// **invariant:** once CacheCategoricalTones has run, CategoricalTone(slot)
// returns CategoricalTones(Tokens)[slot] for the Tokens it was cached from;
// before it has run, CategoricalTone derives from the current Tokens.
type Theme struct {
	// Icons is the active icon provider. Widgets call Icons.Get(theme.IconXxx, size)
	// at draw time. Nil means no themed icons (widgets fall back to glyphs or
	// their own Icon field). The default MUI theme wires in the material set.
	Icons IconProvider

	Tokens     Tokens
	ScrollArea ScrollAreaStyles
	Editor     EditorStyles
	Calendar   CalendarStyles
	Clock      ClockStyles
	Slides     SlideStyles

	// Interaction-state colours derived from each role's fill (see RoleStates).
	// Populated by the theme builder; widgets read e.g. PrimaryStates.Hover
	// instead of recomputing a state layer.
	PrimaryStates RoleStates

	// WidgetSet declares which catalog widgets this theme exposes, and
	// any per-theme display-name overrides. Populated by themes.Build for
	// the standard light / dark themes; custom themes may narrow the set
	// to enforce a restricted widget vocabulary.
	WidgetSet WidgetSet

	// categorical caches the ten categorical palette tones derived from
	// Tokens (CacheCategoricalTones, called by the theme builder), so
	// CategoricalTone reads a slot instead of re-deriving it per paint;
	// categoricalCached reports whether it has been filled.
	categorical       [CategoricalCount]CategoricalTone
	categoricalCached bool
}

type themeChangeHook struct {
	fn     func()
	active bool
}

var activeTheme *Theme
var themeChangeHooks []*themeChangeHook

// Active returns the current theme, lazily creating an empty Theme if none
// has been set.
func Active() *Theme {
	if activeTheme == nil {
		activeTheme = &Theme{}
	}
	return activeTheme
}

// SetTheme replaces the active theme, binds render's default UI face to its
// Body role and the small face to its Label role (render.SetUITextSizes), and
// then notifies every live hook in subscription order. A hook cancelled during
// the walk is skipped, and a hook subscribed during the walk waits until the
// next SetTheme. Cancelled subscriptions are compacted out after the walk, so
// the registry does not grow unbounded as subscriptions come and go.
//
// **invariant:** text with no style is Body — after SetTheme the default UI
// face (render.DrawUIText, render.UITextHeight) paints t's Body role and the
// small face its Label role, before any hook runs.
func SetTheme(t *Theme) {
	activeTheme = t
	bindUITextSizes(t)
	n := len(themeChangeHooks)
	for i := 0; i < n; i++ {
		h := themeChangeHooks[i]
		if h != nil && h.active && h.fn != nil {
			h.fn()
		}
	}
	live := themeChangeHooks[:0]
	for _, h := range themeChangeHooks {
		if h != nil && h.active {
			live = append(live, h)
		}
	}
	themeChangeHooks = live
}

// SubscribeThemeChange registers a callback that fires on each SetTheme call
// in subscription order and returns a cancel func bound to exactly that
// subscription. Calling the cancel func releases the callback right away and
// removes that hook regardless of any intervening SetTheme compactions or
// other cancellations; later calls are no-ops. A nil callback returns a no-op
// cancel. Used by per-widget color bindings — via [BaseWidget.BindColor] or
// [BaseWidget.AddUnmountCancel] — that must stop re-resolving once the widget
// is detached.
func SubscribeThemeChange(f func()) (cancel func()) {
	if f == nil {
		return func() {}
	}
	h := &themeChangeHook{fn: f, active: true}
	themeChangeHooks = append(themeChangeHooks, h)
	return func() {
		// Drop the closure now, not at the next SetTheme: it usually holds
		// the subscriber (a page, a shell), and a cancelled hook must not
		// keep it reachable until the theme next changes.
		h.active = false
		h.fn = nil
	}
}

// LiveThemeChangeHooks reports how many theme-change subscriptions are
// still registered (not cancelled). It exists so leak tests in other
// packages can show that widgets removed from the tree leave nothing
// behind; nothing else should branch on it.
func LiveThemeChangeHooks() int {
	n := 0
	for _, h := range themeChangeHooks {
		if h != nil && h.active {
			n++
		}
	}
	return n
}

// ResolveStyle returns explicit when non-nil, copy-merged with themeStyle for
// any nil fields.
func ResolveStyle(explicit, themeStyle *render.Style) *render.Style {
	if explicit == nil && themeStyle == nil {
		return nil
	}
	if themeStyle == nil {
		return explicit
	}
	if explicit == nil {
		return themeStyle
	}
	out := explicit.CloneForWrite()
	if out.BackgroundColor == nil {
		out.BackgroundColor = themeStyle.BackgroundColor
	}
	if out.BackgroundGradient == nil {
		out.BackgroundGradient = themeStyle.BackgroundGradient
	}
	if out.TextColor == nil {
		out.TextColor = themeStyle.TextColor
	}
	if out.BorderColor == nil {
		out.BorderColor = themeStyle.BorderColor
	}
	if (out.Padding == render.Box{}) {
		out.Padding = themeStyle.Padding
	}
	if (out.Margin == render.Box{}) {
		out.Margin = themeStyle.Margin
	}
	if out.BorderWidth == 0 {
		out.BorderWidth = themeStyle.BorderWidth
	}
	if out.BorderRadius == 0 {
		out.BorderRadius = themeStyle.BorderRadius
	}
	if out.BorderRadiusTL == 0 {
		out.BorderRadiusTL = themeStyle.BorderRadiusTL
	}
	if out.BorderRadiusTR == 0 {
		out.BorderRadiusTR = themeStyle.BorderRadiusTR
	}
	if out.BorderRadiusBL == 0 {
		out.BorderRadiusBL = themeStyle.BorderRadiusBL
	}
	if out.BorderRadiusBR == 0 {
		out.BorderRadiusBR = themeStyle.BorderRadiusBR
	}
	if out.Elevation == 0 {
		out.Elevation = themeStyle.Elevation
	}
	return out
}
