package inputs

import (
	"image/color"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TabVariant selects the strip layout:
//   - TabVariantStandard:  tabs sized to their natural label width (default).
//   - TabVariantFullWidth: each tab claims an equal share of the strip width
//     while the labels fit; once they no longer fit the strip keeps natural
//     widths and pans instead of crushing labels.
//
// Overflow needs no opt-in on any variant: whenever the headers need more
// space than the strip (or rail) grants, the strip pans on wheel with edge
// chevrons and viewport clipping — horizontal and vertical, Stepper rail
// included.
type TabVariant int

const (
	TabVariantStandard TabVariant = iota
	TabVariantFullWidth
)

// addButtonWidth is the strip-end / list-end reservation when OnAdd is
// set. 40px gives the "+" glyph room to breathe and matches the tab
// strip's default 32px height plus a bit of padding.
const addButtonWidth = 40

// TabEmphasis selects the Material 3 tab style
// (https://m3.material.io/components/tabs/specs):
//   - TabSecondary (default): a full-width 3dp indicator under the active
//     tab — for tabs within a content area.
//   - TabPrimary: a label-width indicator with rounded top corners — the
//     top-level page navigation style.
type TabEmphasis int

const (
	TabSecondary TabEmphasis = iota
	TabPrimary
)

// TabView shows a strip of tab buttons next to a content area. The
// content area is a StackedWidget whose active page mirrors the strip's
// selected button. The strip is backed by a ButtonGroup so button
// management is shared.
//
// By default the strip is horizontal and sits above the content area
// (MUI Tabs). Setting Vertical = true rotates the layout into a
// left-edge rail with content on the right — the MUI Navigation Rail
// shape, surfaced separately as the [SidebarTabs] variant. Setting
// Stepper = true (vertical only) swaps that rail for a composed vertical
// [Stepper] — one step per destination tab, its active step following the
// shown page — surfaced as the Stepper variant. Per-step state (completed,
// error, disabled, caption, icon, the linear gate) is the Stepper's own API,
// reached through Steps(); plain tabs never show it.
//
// Inline (horizontal only) is for tabs that are a section of a page: the
// TabView paints no surface or frame of its own, and its height follows the
// open tab, so a page that scrolls as one column never holds the blank space
// a taller hidden tab would need — surfaced as the Inline variant.
//
// MUI parity: Variant selects standard / fullWidth strip behaviour.
// Centered (only meaningful in standard) shifts the strip so it sits
// centered when the natural width is shorter than the bar. Overflow needs
// no opt-in: whenever the headers need more space than the strip (or rail)
// grants, the strip pans on wheel with edge chevrons and viewport clipping
// — horizontal and vertical, Stepper rail included. A horizontal strip pans to
// a tab that becomes the active one.
// SetTabIcon attaches a Material Symbols icon
// to a tab — uses the underlying Button's StartIcon path so the icon
// renders left of the label with Material 3 spacing. IconOnly (vertical mode
// only) demotes the label to a tooltip and shows the glyph alone, the
// compact "nav rail" treatment used for app-level navigation. Closable
// adds an icon button (theme.IconClose) at the right edge of each tab;
// clicking it publishes to SubscribeTabClose (or RemoveTab when unset). The close
// button is a proper widget child so it carries Material 3 state-layer hover
// behaviour and the tab label never overlaps it. A pointer that cannot hover
// (a finger) shows the × on every closable tab, since hover is what reveals
// it otherwise; a visible badge yields the slot to the × there, as on hover.
//
// **invariant:** group.Len() == stack.PageCount() at all times —
// AddTab appends one button to group and one page to stack atomically.
type TabView struct {
	*core.BaseWidget
	group *ButtonGroup
	stack *StackedWidget

	// tabSource, when set via SetSource, drives destination-tab membership
	// (one tab per row: label from row.Label, key from row.Key). See
	// tabview_source.go. Do not assign directly.
	tabSource TabSource
	tabUnsub  func()
	tabRows   []data.Row
	fetch     data.FetchState
	dataTick  int
	dataErr   *DataError

	// StripColor tints the tab strip; Fill / BorderColor / BorderWidth are the
	// content surface below it. IndicatorColor tints the Material 3 active-tab
	// indicator (and the selected-cell wash); SeparatorColor tints the
	// strip/content hairline and the rail seam. Zero values follow the theme.
	StripColor     theme.ColorValue
	IndicatorColor theme.ColorValue
	SeparatorColor theme.ColorValue
	Fill           theme.ColorValue
	BorderColor    theme.ColorValue
	BorderWidth    theme.DimValue

	stripStyle      *render.Style
	stripStyleKey   color.RGBA
	contentStyle    *render.Style
	contentStyleKey tabViewContentKey

	// chrome caches the anti-aliased frame and the strip/rail and content
	// surfaces (see paintChrome): static between layout and style changes,
	// and the most expensive thing a TabView draws.
	chrome core.SurfaceCache[tabViewChromeKey]

	StripHeight int
	// RailWidth is the extent of the rail when Vertical = true. Ignored
	// in horizontal mode (StripHeight drives that case). Default 160.
	RailWidth int
	// Inline drops the strip and content surfaces and sizes the TabView to
	// its open tab. Ignored when Vertical is set.
	Inline bool

	// Vertical flips the strip into a left-edge rail with the content
	// stack to its right (MUI Navigation Rail / [SidebarTabs] variant).
	// Set this before the first AddTab — flipping it later does not
	// re-orient the underlying ButtonGroup. Default false.
	Vertical bool
	// IconOnly, when true and Vertical, makes SetTabIcon / SetTabIconByName
	// render a tab as the icon glyph alone, with its label demoted to a
	// tooltip — the compact nav-rail treatment. Ignored in horizontal
	// mode. Default false (label stays visible beside the icon).
	IconOnly bool
	// NavRail, when true and Vertical, styles destination tabs as Material 3
	// navigation-rail cells: icon-above-label with a SecondaryContainer pill
	// behind the selected cell (the theme.ButtonNav variant), and the rail's
	// side-bar indicator is suppressed since the pill is the indicator. This
	// is the Material 3 navigation-rail look as a TabView variant (the rail owns its
	// content pages); pair with IconOnly for a compact icon-only rail. Ignored
	// in horizontal mode. Set before the first AddTab. Default false
	// (full-width text tabs with a side-bar indicator).
	NavRail bool
	// Stepper, when true and Vertical, replaces the button rail with steps
	// (see Steps): the rail is the composed vertical Stepper and the content
	// stack fills the right pane at full height — the Stepper.Vertical split.
	// Spacer and action entries have no step, so a stepper rail does not show
	// them. Vertical-only; horizontal mode ignores it and renders plain tabs.
	// Prefer SetStepper so the rail swaps immediately. Default false.
	Stepper bool

	// steps is the step rail Stepper mode shows: a header-only vertical
	// Stepper holding one step per destination tab, step i mirroring stack
	// page i (label, key, active). It exists for every TabView so per-step
	// state survives toggling Stepper; it is laid out and drawn only while
	// the stepper rail is live. Linear gating is the Stepper's NonLinear,
	// which a TabView defaults to true so plain-tab reachability is kept.
	steps *Stepper

	// variant + Centered drive strip layout (variant through SetVariant /
	// Variant). Centered applies to horizontal standard mode only. Overflow
	// pans on wheel in either orientation (scrollX horizontal, scrollY
	// vertical) whenever the headers exceed the grant — no opt-in.
	variant  TabVariant
	Centered bool

	// Emphasis selects the Material 3 active-indicator style: TabSecondary (default,
	// full-width bar) or TabPrimary (label-width bar, rounded top corners).
	Emphasis TabEmphasis

	// Designer surfaces an "add tab" affordance at the strip end (right
	// edge horizontal / bottom of the rail vertical) when a add
	// subscriber exists AND ShowAddButton is true, plus right-click row
	// events with a row-menu subscriber. Empty by default —
	// production renders are unchanged.
	Designer   DesignerHooks
	tabChanged core.Publisher[int]

	// designerAddPub broadcasts the strip-end "+" click; designerRowMenuPub
	// the tab right-click. Subscribe via SubscribeAddTab /
	// SubscribeDesignerRowMenu.
	designerAddPub     core.Publisher[struct{}]
	designerRowMenuPub core.Publisher[DesignerRowMenuEvent]

	// Closable shows an icon button (theme.IconClose) on each tab; clicking
	// it publishes to SubscribeTabClose subscribers (or, with none, calls
	// RemoveTab). Must be subscribed before AddTab calls — tabs added while
	// Closable=false have no close button and the slot is nil. The close
	// button is sized to closeButtonSize so the tab label is always rendered
	// in the remaining width without overlap.
	Closable bool
	// tabClosePub broadcasts a close-button click with the tab index.
	// Subscribe via SubscribeTabClose.
	tabClosePub  core.Publisher[int]
	closeButtons []*Button

	// ShowAddButton, with an add subscriber present, renders the
	// strip-end "+" affordance that publishes it (the host's add-tab entry
	// point). The host must still subscribe — the flag only decides whether
	// the button is there, so a variant (or instance) controls its
	// visibility. Default false: strips that never opted in render no "+",
	// and the strip keeps the 40px the button would have reserved.
	ShowAddButton bool

	// addButton is the strip-end "+" affordance: a real Button in the Icon
	// variant carrying the add glyph, so it gets Material 3 state-layer
	// hover, a focus ring, and theme reactivity instead of hand-painted
	// pixels. It exists for every TabView but is only part of Children()
	// and only drawn while showAddButton() is true.
	addButton *Button

	// menuButton is the strip-end menu affordance beside the "+" (see
	// SetStripMenu): a real Button in the Icon variant with no icon,
	// tooltip or menu until SetStripMenu is called. It exists for every
	// TabView and is only part of Children() and only drawn while
	// showStripMenu() is true.
	menuButton *Button

	// badges parallels the buttons: badges[i] is the indicator drawn over
	// the top-right corner of tab i, or nil for no badge. Use
	// SetTabBadge / TabBadge.
	badges []*Badge

	// labels / icons parallel the buttons and back the IconOnly logic
	// (vertical mode). labels keeps the original casing so we can re-
	// apply the Material 3 uppercase transform on the button text when the icon
	// is cleared, and surface the label as the tooltip when the label is
	// hidden. icons keeps the semantic icon name so SetTabLabel can
	// re-apply it without losing the glyph.
	labels []string
	icons  []string

	// tabKeys parallels the buttons: an optional caller-assigned key per
	// entry (a record id when the rail is source-bound, else ""). Empty
	// means unkeyed — positional addressing still applies. Appended and
	// spliced alongside labels/icons (including placeholders) so the
	// slices never diverge. Use TabKey / IndexOfTabKey.
	tabKeys []string

	// hidden parallels the buttons: runtime visibility of a rail entry
	// (see SetTabHidden / TabHidden). Appended and spliced alongside the
	// other per-entry slices.
	hidden []bool

	// actionOn parallels the buttons: whether an action entry is drawn in
	// the selected treatment (see SetActionOn / ActionOn).
	actionOn []bool

	// tips holds the explicit hover text per tab; "" = no hover hint.
	// tabTips holds the create-once ToolTip per tab; it stays dormant
	// while its Text is "" (DrawOverlay suppresses an empty-text tooltip)
	// so a tab with no hint costs nothing. Both slices parallel the
	// underlying buttons. Use SetTabTooltip / TabTooltip.
	tips    []string
	tabTips []*ToolTip

	// dragHoverIdx is the rail index a drag is dwelling on, or -1 when no
	// dwell is in progress. dragHoverStart marks when the cursor first
	// landed on that tab; dragHoverLast marks the most recent hover —
	// a gap between the two restarts the dwell, so a stale hover from a
	// finished drag can't instantly switch tabs on the next gesture.
	// See OnDragHover in tabview_dnd.go.
	dragHoverIdx   int
	dragHoverStart time.Time
	dragHoverLast  time.Time

	// scrollX is the horizontal pixel offset of the strip. Wheel events over
	// the strip shift it when the headers overflow; clamped to
	// [0, max(0, naturalW - stripW)].
	scrollX int
	// stripShows is the active tab the strip was last scrolled to show (see
	// scrollToActive).
	stripShows int
	wheel      core.WheelSteps // the part of a pixel the wheel has asked for so far
	// scrollY is the vertical pixel offset of the rail (including the
	// Stepper rail). Wheel events over the rail shift it when the headers
	// overflow; clamped to [0, max(0, naturalH - availH)].
	scrollY int
	// stripNaturalW and stripMaxScroll are stashed at layout time so the
	// scrollable Draw path can decide whether to paint the left / right
	// scroll-arrow affordances without re-measuring every button.
	stripNaturalW  int
	stripMaxScroll int
	// stripNaturalH and stripMaxScrollY are the vertical-rail equivalents:
	// the rail's natural content height and the legal scrollY range, stashed
	// by layoutVertical so the vertical Draw path can clip to the viewport
	// and paint the top / bottom chevrons. Zero when the rail fits.
	stripNaturalH   int
	stripMaxScrollY int
}

// closeIconSize is the rendered icon pixel size inside each close button —
// small (12dp) so the close ✕ doesn't compete visually with the tab
// label. closeButtonSize is the square hit-target; the button is
// vertically centred on the strip (a trailing element aligned with the
// label), with a closeSlotPad horizontal inset from the tab's right edge.
// scrollArrowSlot
// is the width reserved on each end of a scrollable strip for the
// chevron scroll affordances on each end of an overflowing strip or rail
// (MUI Tabs' edge arrows, shown whenever headers exceed the grant).
func closeIconSize() int   { return theme.Active().Tokens.Space(3) }
func closeButtonSize() int { return theme.Active().Tokens.Space(4) }
func scrollArrowSlot() int { return theme.Active().Tokens.Space(6) }

// tabIndicatorSize is how thick the bar of the active tab is.
func tabIndicatorSize() int { return theme.Active().Tokens.Space(0.75) }

// SubscribeTabChanged registers fn to be called whenever the active tab changes.
// Returns a handle that unsubscribes fn when called.
func (tv *TabView) SubscribeTabChanged(fn func(int)) func() {
	return tv.tabChanged.Subscribe(fn)
}
func NewTabView(id string) *TabView {
	tv := &TabView{
		BaseWidget:   core.NewBaseWidget(id),
		StripHeight:  theme.Active().Tokens.Space(8),
		RailWidth:    theme.Active().Tokens.Space(40),
		dragHoverIdx: -1,
	}
	tv.SetStretch(1, 1)

	tv.group = NewButtonGroup(id+"_tabs", theme.ButtonTab)
	tv.group.SetParent(tv)

	tv.stack = NewStackedWidget(id + "_stack")
	tv.stack.SetParent(tv)

	tv.steps = NewStepper(id + "_steps")
	tv.steps.Orientation = StepperVertical
	tv.steps.NonLinear = true
	tv.steps.SetParent(tv)
	tv.steps.hostLayout = func() {
		if tv.stepperRail() {
			tv.relayout()
		}
	}
	// A step the user reaches on the rail (or a keyed jump through Steps)
	// shows its page; the page-changed handler below then syncs the rail
	// buttons and publishes TabChanged.
	tv.steps.SubscribeStepChanged(func(stepIdx int) { tv.stack.Select(stepIdx) })

	// Cross-wire: page changes sync the strip; strip changes sync the stack.
	// Both no-op guards (active==idx) break the feedback cycle. Indices are
	// translated through StackIndex / RailIndex so spacer entries on the
	// rail occupy slots in the group without shifting the stack's page
	// indices.
	tv.stack.SubscribePageChanged(func(stackIdx int) {
		railIdx := tv.group.RailIndex(stackIdx)
		if railIdx < 0 {
			return
		}
		tv.steps.SetActiveStep(stackIdx)
		tv.group.Select(railIdx)
		tv.tabChanged.Publish(railIdx)
	})
	tv.group.SubscribeChanged(func(railIdx int) {
		stackIdx := tv.group.StackIndex(railIdx)
		if stackIdx < 0 {
			return
		}
		tv.stack.Select(stackIdx)
	})
	// The strip-end "+" is a real icon button (Icon variant, add glyph)
	// so it carries state-layer hover, a focus ring and theme reactivity.
	// It exists for every TabView; Children() and Draw only surface it
	// while showAddButton() is true. Clicks publish the designer add
	// entry point through the Button's own click path.
	tv.addButton = NewButton(id+"_add", "")
	tv.addButton.SetVariant(theme.ButtonIcon)
	tv.addButton.SetStartIcon(theme.IconAdd)
	tv.addButton.SetParent(tv)
	tv.addButton.SetTooltip("Add tab")
	tv.addButton.SubscribeClicked(func() { tv.designerAddPub.Publish(struct{}{}) })
	tv.menuButton = NewButton(id+"_menu", "")
	tv.menuButton.SetVariant(theme.ButtonIcon)
	tv.menuButton.SetParent(tv)
	tv.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		if tv.scrollArrowClicked(ev.Pos) {
			ev.Handled = true
			return
		}
	}
	tv.OnWheel = func(ev *core.WheelEvent) {
		b := tv.Bounds()
		if tv.Vertical {
			// Only scroll when the cursor is over the rail column, and only
			// when the rail overflows — fitting rails have nowhere to pan.
			if ev.Pos.X < b.X || ev.Pos.X >= b.X+tv.effectiveRailWidth() {
				return
			}
			if ev.Pos.Y < b.Y || ev.Pos.Y >= b.Bottom() {
				return
			}
			if tv.stripMaxScrollY <= 0 {
				return
			}
			// Either axis advances the rail — the gesture intent is the
			// same as the horizontal path (DX else -DY).
			delta := ev.DX
			if delta == 0 {
				delta = -ev.DY
			}
			tv.scrollY += tv.wheel.Take(delta * float64(tv.scrollStep()))
			tv.Layout(tv.Bounds())
			tv.Repaint()
			ev.Handled = true
			return
		}
		// Only scroll when the cursor is over the strip, and only when the
		// strip overflows.
		if ev.Pos.Y < b.Y || ev.Pos.Y >= b.Y+tv.StripHeight {
			return
		}
		if tv.stripMaxScroll <= 0 {
			return
		}
		// Either axis advances the strip — the gesture intent is the
		// same.
		delta := ev.DX
		if delta == 0 {
			delta = -ev.DY
		}
		tv.scrollX += tv.wheel.Take(delta * float64(tv.scrollStep()))
		tv.Layout(tv.Bounds())
		tv.Repaint()
		ev.Handled = true
	}
	tv.OnContextMenu = func(ev *core.MouseEvent) {
		if !tv.designerRowMenuPub.HasSubscribers() {
			return
		}
		// Hit-test against tab buttons. In horizontal mode the strip is
		// the top StripHeight rows; in vertical mode it's the left
		// RailWidth columns. Ignore right-clicks on the content area.
		b := tv.Bounds()
		if tv.Vertical {
			if ev.Pos.X >= b.X+tv.effectiveRailWidth() {
				return
			}
		} else if ev.Pos.Y >= b.Y+tv.StripHeight {
			return
		}
		for i := 0; i < tv.group.Len(); i++ {
			if tv.tabHiddenAt(i) {
				continue
			}
			if btn := tv.group.Button(i); btn != nil && btn.Bounds().ContainsPoint(ev.Pos) {
				tv.designerRowMenuPub.Publish(DesignerRowMenuEvent{Index: i, Pos: ev.Pos})
				ev.Handled = true
				return
			}
		}
	}
	return tv
}
