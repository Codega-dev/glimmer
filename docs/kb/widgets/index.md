# Widget reference

glimmer ships a curated library of widgets covering the surface area of a modern
application UI. Each widget is themeable and, where it makes sense,
variant-driven: you learn one widget and select its treatment by naming a
variant rather than reaching for a different type. This page mirrors the
catalog; follow a link for the per-widget detail (variants, key props, when to
reach for it).

Categories below are `catalog.Widget.Category` values — designer-palette
labels, not Go packages. The `display` and `containers` categories are
implemented in the `inputs` Go package (the old display and
containers packages were folded into `inputs`); likewise `dock`,
`editors`, `files`, `graphs`, `slides`, and `uml` Go packages register their widgets
under the six categories below. Widgets a package only constructs for itself
(such as `ColorPreview` and `SwatchPicker`) have no catalog entry; see
[glimmer files and the catalog](../glimmer-files-and-catalog.md#preview-builders-for-opaque-children).

If nothing in the catalog fits, building your own first-class widget is a
supported path — see [Custom widgets](custom-widgets/index.md).

## `charts` (2)

The plotting platform: one `Chart` widget over frames, marks and statistics.
Chart types (`TimeSeries`, `Scatter`, `ScatterRegression`, `ErrorBand`,
`Histogram`, `Bar`, `StackedArea`, `Sparkline`, …) are variants.

- [Chart](charts/chart/index.md)
- [Scatter3D](charts/scatter3d/index.md)

## `containers` (9)

Layout hosts that hold and arrange children.

- [Accordion](containers/accordion/index.md) (plus `AccordionGroup`)
- [Card](containers/card/index.md)
- [Container](containers/container/index.md) (also the scroll viewport, plus the embeddable `ScrollState`)
- [DockArea](dock/dock-area/index.md) (implemented in `dock`)
- [Drawer](containers/drawer/index.md)
- [Splitter](containers/splitter/index.md)
- [StackedWidget](containers/stacked-widget/index.md)
- [Stepper](containers/stepper/index.md)
- [TabView](containers/tab-view/index.md)

## `datetime` (15)

MUI-X-style editing (implemented in `datetime`).

- [AnalogClock](datetime/analog-clock/index.md)
- [Calendar](datetime/calendar/index.md)
- [DateField](datetime/date-field/index.md)
- [DatePicker](datetime/date-picker/index.md)
- [DateRangePicker](datetime/date-range-picker/index.md)
- [DateTimeField](datetime/date-time-field/index.md)
- [DateTimePicker](datetime/date-time-picker/index.md)
- [DateTimeRangePicker](datetime/date-time-range-picker/index.md)
- [DigitalClock](datetime/digital-clock/index.md)
- [DurationField](datetime/duration-field/index.md)
- [DurationPicker](datetime/duration-picker/index.md)
- [MultiSectionDigitalClock](datetime/multi-section-digital-clock/index.md)
- [TimeField](datetime/time-field/index.md)
- [TimePicker](datetime/time-picker/index.md)
- [TimeRangePicker](datetime/time-range-picker/index.md)

## `dialogs` (1)

- [Dialog](dialogs/dialog/index.md) (implemented in `dialogs`)

## `display` (22)

Non-interactive presentation. All live in `inputs` except where noted.

- Alert — now a Stack [NotificationList](display/notification-list/index.md).
- AlertGroup — now a Stack [NotificationList](display/notification-list/index.md).
- [Avatar](display/avatar/index.md)
- [AvatarGroup](display/avatar-group/index.md) (overlapping avatars with a "+N" overflow circle; binds a list row field in a table column)
- [Backdrop](display/backdrop/index.md)
- [Badge](display/badge/index.md)
- [BadgeOverlay](display/badge-overlay/index.md) (one host with a count or dot badge on its corner)
- [Deck](slides/deck/index.md) (implemented in `slides`: markdown slide decks)
- [DeckEditor](slides/deck-editor/index.md) (implemented in `slides/slideedit`)
- [Diagram](uml/diagram/index.md) (implemented in `uml`, built on `Graph`)
- [GanttBar](display/gantt-bar/index.md)
- [Discussion](display/discussion/index.md)
- [EmptyState](display/empty-state/index.md) (icon, bold title, muted hint and one Filled action for an empty body; a Tree shows one through its `Empty*` fields)
- [Graph](graphs/graph/index.md) (implemented in `graphs`)
- [Image](display/image/index.md)
- [Label](display/label/index.md)
- [Link](display/link/index.md)
- [NotificationList](display/notification-list/index.md)
- [ProgressBar](display/progress-bar/index.md)
- [Separator](display/separator/index.md)
- [Skeleton](display/skeleton/index.md)
- Snackbar — now a Toasts [NotificationList](display/notification-list/index.md).
- [Spacer](display/spacer/index.md)
- Timeline (no dedicated page yet; see the catalog summary)
- [ToolTip](display/tool-tip/index.md)

## `inputs` (35)

Interactive form controls, data rows, and document/file surfaces.

- [Button](inputs/button/index.md) (the icon-only treatment is a `Button` in the `Icon` variant, not a separate type)
- [ButtonGroup](inputs/button-group/index.md) (action bar, segmented selector or multi-state switch)
- [Chat](inputs/chat/index.md)
- [ChatTabs](inputs/chat-tabs/index.md)
- [Checkbox](inputs/checkbox/index.md)
- [Chip](inputs/chip/index.md)
- [DrawOverlay](inputs/draw-overlay/index.md)
- [FitWidth](inputs/fit-width/index.md)
- [ColorField](inputs/color-field/index.md)
- [ColorWheel](inputs/color-wheel/index.md)
- [ColorWheelChooser](inputs/color-wheel-chooser/index.md)
- [ChipInput](inputs/chip-input/index.md)
- [ComboBox](inputs/combo-box/index.md)
- [CommandPalette](inputs/command-palette/index.md)
- [Condition](inputs/condition/index.md)
- [Editor](editors/editor/index.md) (implemented in `editors`)
- [EditorToolbar](inputs/editor-toolbar/index.md) (implemented in `editors`; the formatting bar for an Editor)
- [ExpressionBar](inputs/expression-bar/index.md)
- [FAB](inputs/fab/index.md)
- [FileExplorer](files/file-explorer/index.md) (implemented in `files`)
- [FilterEditor](inputs/filter-editor/index.md) (the operator + value editor for one column filter)
- [FontPicker](inputs/font-picker/index.md)
- [GoEditor](editors/go-editor/index.md) (implemented in `editors`)
- [GradientEditor](inputs/gradient-editor/index.md)
- [IconDropdown](inputs/icon-dropdown/index.md)
- [ImageDialog](inputs/image-dialog/index.md) (implemented in `editors`)
- [Kanban](inputs/kanban/index.md)
- [LinkDialog](inputs/link-dialog/index.md) (implemented in `editors`; opened by `Editor.OpenLinkDialog`)
- [Menu](inputs/menu/index.md)
- [MenuBar](inputs/menu-bar/index.md)
- [NumberInput](inputs/number-input/index.md)
- [OpenFileDialog](files/open-file-dialog/index.md) (implemented in `files`)
- [PropertyGrid](inputs/property-grid/index.md)
- [RadioButton](inputs/radio-button/index.md)
- [RecordButton](inputs/record-button/index.md)
- [RuleEditor](inputs/rule-editor/index.md)
- [SelectableList](inputs/selectable-list/index.md)
- [Slider](inputs/slider/index.md)
- [SpaceField](inputs/space-field/index.md) (the spacing-property editor: a rung combo plus a custom px field)
- [SymbolPicker](inputs/symbol-picker/index.md) (implemented in `editors`; emoji and icons, opened by `Editor.OpenSymbolPicker`)
- [TextInput](inputs/text-input/index.md)
- [Toolbar](inputs/toolbar/index.md)
- [Tree](inputs/tree/index.md) (variants select the `Table` / `List` shapes)

## See also

- [Custom widgets](custom-widgets/index.md) — write your own first-class widget that
  composes glimmer primitives and participates fully in layout, theming, input,
  and focus.
- [Back to the KB index](../index.md)
