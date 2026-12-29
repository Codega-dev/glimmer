package editors

import (
	"image/color"
	"slices"
	"strconv"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// EditorToolbar surfaces a flavor's Commands as toolbar sections over one
// inputs.Toolbar bar: one ButtonGroup per separator-delimited run of button
// commands — each rail a gapped (hence disconnected) row so member buttons
// keep their explicit toolbar chrome — with dividers between runs and
// custom Widget commands mounted as embedded widgets in command order.
//
// Each rail carries its own selection model through the group's machinery:
// toggle runs (IsActive commands) are MultiToggle rails where clicks flip
// just that entry; plain actions and menu buttons are action entries that
// never check. Custom Widget commands mount directly (groups only host
// Buttons). Narrow widths collapse whole sections by priority (see
// inputs.Toolbar): toggle clusters compact behind one IconDropdown,
// action runs spill trailing buttons into ⋮, the leading app/editor head
// never folds.
//
// Buttons hot-reload IsActive each Update tick: an active toggle shows the
// button's checked state — a neutral selected-surface pill behind the same
// content, Material 3's "selected" treatment.
//
// This is an L3 (compose L2 + data, never Draw): the bar owns the frame,
// the layout, and the overflow; this type owns only the flavor → bar
// mapping and the editor-state polling.
//
// **invariant:** len(btns) == len(cmds) after every Refresh.
// **invariant:** the toolbar hosts exactly one section host, the bar;
// every non-nil btns entry is reachable through it in command order.
// **invariant:** the commands always reflect Editor as of the last SetEditor
// or Refresh; with no editor the toolbar has none.
type EditorToolbar struct {
	*core.BaseWidget
	Editor *Editor

	// PrefixCommands are app-level commands the host wants to surface in
	// the same toolbar as the editor's built-in actions (Save / Undo /
	// Redo) and the flavor's commands. They render first, ahead of the
	// editor's row, with a trailing separator so app actions read as a
	// distinct group. Call Refresh after mutating this slice.
	//
	// Use this instead of building a second toolbar above the editor for
	// page-level controls like Open / Insert Widget — two stacked toolbars
	// double the chrome height and visually fragment what the user reads
	// as one set of editor actions.
	PrefixCommands []Command

	// bar is the single owned section host. Refresh rebuilds its sections
	// wholesale; Measure/Layout/Draw delegate straight to it.
	bar *inputs.Toolbar

	cmds []Command
	// btns mirrors cmds 1:1; each entry is *inputs.Button, a custom
	// core.Widget, or nil for a Separator command.
	btns []core.Widget
	// rails holds one toolbar ButtonGroup per separator-delimited run of
	// button commands, in run order; railOfCmd maps a cmd index to its
	// rail's index in rails (-1 for separators and custom widgets, which
	// mount directly). Refresh rebuilds both wholesale with everything
	// else.
	rails     []*inputs.ButtonGroup
	railOfCmd []int

	// lastActive / lastEnabled mirror cmds 1:1 — the last polled IsActive
	// (toggle selected state) and IsEnabled (action availability) so Update
	// only re-styles a button when its state actually flips.
	lastActive  []bool
	lastEnabled []bool

	unsaved unsavedPoll // of the Save button

	// slot is the button size that Refresh built with; followScale
	// compares it.
	slot int
}

// themedToolbar resolves the active theme's EditorToolbarStyles with Material 3
// defaults filled in for any zero field. Resolving per call (rather than
// caching) keeps SetTheme picked up immediately without an explicit
// invalidate.
func themedToolbar() theme.EditorToolbarStyles {
	th := theme.Active()
	s := th.Editor.Toolbar
	tok := th.Tokens
	if s.Surface.A == 0 {
		s.Surface = tok.SurfaceDim
	}
	if s.Divider.A == 0 {
		s.Divider = tok.OutlineVariant
	}
	if s.BarHeight == 0 {
		s.BarHeight = tok.Space(9)
	}
	if s.PaddingX == 0 {
		s.PaddingX = tok.Space(1)
	}
	if s.ButtonSize == 0 {
		s.ButtonSize = tok.Space(8)
	}
	if s.IconSize == 0 {
		if s.IconSize = tok.Space(theme.IconUnitMd); s.IconSize == 0 {
			s.IconSize = 20
		}
	}
	if s.MenuButtonWidth == 0 {
		s.MenuButtonWidth = tok.Space(33)
	}
	if s.DividerPad == 0 {
		s.DividerPad = tok.Space(theme.GapUnitTight)
	}
	if s.DividerWidth == 0 {
		s.DividerWidth = 1
	}
	if s.DividerVInset == 0 {
		s.DividerVInset = tok.Space(1)
	}
	// ButtonGap defaults to the toolbar item gap (never flush): rails must
	// stay disconnected so member buttons keep their explicit toolbar chrome
	// instead of taking connected-corner snapshots.
	if s.ButtonGap <= 0 {
		s.ButtonGap = tok.Space(theme.GapUnitTight)
	}
	return s
}

// NewEditorToolbar returns a toolbar bound to ed. Reads ed.Flavor.Commands()
// at construction; call Refresh after swapping flavors.
func NewEditorToolbar(ed *Editor) *EditorToolbar {
	t := NewUnboundEditorToolbar(ed.ID() + "_toolbar")
	t.SetEditor(ed)
	return t
}

// NewUnboundEditorToolbar returns a toolbar declared before its editor exists
// (a .glimmer.go declares it). Bind it with SetEditor; until then it shows no
// commands.
//
// **invariant:** the toolbar keeps a legible minimum — one toolbar button
// slot (themedToolbar().ButtonSize) on each axis — so a toolbar declared
// before its editor measures non-zero under tight constraints.
func NewUnboundEditorToolbar(id string) *EditorToolbar {
	t := &EditorToolbar{BaseWidget: core.NewBaseWidget(id)}
	t.Build()
	t.SetStretch(1, 0)
	t.Refresh()
	return t
}

// SetEditor binds or rebinds the toolbar to ed and rebuilds its commands.
// PrefixCommands set before or after survive: Refresh reads them.
func (t *EditorToolbar) SetEditor(ed *Editor) {
	t.Editor = ed
	t.Refresh()
}

// Bar exposes the owned section host for hosts that need it (layout
// introspection, floating vs docked variant selection).
func (t *EditorToolbar) Bar() *inputs.Toolbar { return t.bar }

// SetFloating switches the bar between the Toolbar docked face (flat,
// fused with its surface) and the floating face (raised tonal fill plus
// a discrete shadow). Both faces are catalog variants, so switching is
// symmetric: Floating back to docked clears the elevation it raised.
// An error surfaces an unknown variant (a registry that lost the Toolbar
// base), never a half-applied look.
func (t *EditorToolbar) SetFloating(floating bool) error {
	name := "Docked"
	if floating {
		name = "Floating"
	}
	if err := catalog.ApplyVariant(t.bar, "Toolbar", name); err != nil {
		return err
	}
	t.bar.Repaint()
	return nil
}

// Refresh rebuilds the command list and constructs a fresh bar section per
// command run. Editor-level commands (Save / Undo / Redo) ride ahead of the
// flavor's so every flavor gets the same baseline.
func (t *EditorToolbar) Refresh() {
	t.slot = themedToolbar().ButtonSize
	t.SetMinSize(t.slot, t.slot)
	// Tear down existing sections so a re-Refresh doesn't accumulate.
	// Compact dropdowns bound the old rails, so they go first.
	t.bar.ClearCompacts()
	for _, c := range append([]core.Widget(nil), t.bar.AuthoredChildren()...) {
		t.bar.RemoveChild(c)
	}
	t.btns = t.btns[:0]
	t.rails = nil
	t.railOfCmd = nil

	if t.Editor == nil || t.Editor.Flavor == nil {
		t.cmds = nil
		t.lastActive = nil
		t.lastEnabled = nil
		t.Repaint()
		return
	}

	var cmds []Command
	if len(t.PrefixCommands) > 0 {
		cmds = append(cmds, t.PrefixCommands...)
		cmds = append(cmds, Command{Separator: true}) // app | editor
	}
	if t.Editor.OnSave != nil {
		cmds = append(cmds, Command{
			Label:        "Save",
			Icon:         theme.IconSave,
			ShortcutKey:  core.KeyS,
			ShortcutMods: core.ModPrimary,
			Apply: func(e *Editor) {
				if e.OnSave != nil && e.IsDirty() {
					e.OnSave(e.Path, e.Source())
				}
			},
			IsEnabled: t.unsaved.of,
		})
	}
	cmds = append(cmds,
		Command{
			Label:        "Undo",
			Icon:         theme.IconUndo,
			ShortcutKey:  core.KeyZ,
			ShortcutMods: core.ModPrimary,
			Apply:        func(e *Editor) { e.Undo() },
			IsEnabled:    func(e *Editor) bool { return e.History != nil && e.History.CanUndo(e.Author) },
		},
		Command{
			Label:        "Redo",
			Icon:         theme.IconRedo,
			ShortcutKey:  core.KeyY,
			ShortcutMods: core.ModPrimary,
			Apply:        func(e *Editor) { e.Redo() },
			IsEnabled:    func(e *Editor) bool { return e.History != nil && e.History.CanRedo(e.Author) },
		},
	)
	cmds = append(cmds, Command{Separator: true}) // history | flavor
	cmds = append(cmds, t.Editor.Flavor.Commands()...)
	t.cmds = cmds

	t.railOfCmd = make([]int, len(cmds))
	for i := range t.railOfCmd {
		t.railOfCmd[i] = -1
	}
	s := themedToolbar()
	// Partition button commands into separator-delimited runs; each run
	// becomes one MultiToggle rail section. Custom widgets break runs
	// (groups only host Buttons) and mount as embedded widget sections,
	// dividers in command order.
	var cur []int
	flushRun := func() {
		if len(cur) == 0 {
			return
		}
		rail := inputs.NewButtonGroup(t.ID()+"-rail-"+strconv.Itoa(len(t.rails)), theme.ButtonText)
		rail.Gap = s.ButtonGap
		rail.MultiToggle = true
		t.rails = append(t.rails, rail)
		for _, ci := range cur {
			t.railOfCmd[ci] = len(t.rails) - 1
		}
		cur = nil
	}
	for ci, cmd := range cmds {
		if cmd.Separator || cmd.Widget != nil {
			flushRun()
			continue
		}
		cur = append(cur, ci)
	}
	flushRun()

	railSeen := map[*inputs.ButtonGroup]bool{}
	for ci, cmd := range cmds {
		switch {
		case cmd.Separator:
			t.bar.AddDivider()
			t.btns = append(t.btns, nil)
		case cmd.Widget != nil:
			if cmd.WidgetWidth > 0 {
				cmd.Widget.Base().SetFixedSize(cmd.WidgetWidth, s.ButtonSize)
			}
			t.bar.AddChild(cmd.Widget)
			t.btns = append(t.btns, cmd.Widget)
		default:
			cmd := cmd // capture per iteration
			rail := t.rails[t.railOfCmd[ci]]
			if !railSeen[rail] {
				railSeen[rail] = true
				t.bar.AddChild(rail) // here, not in flushRun: sections keep command order
				// The head run (prefix + Save/Undo/Redo) never folds;
				// flavor runs share one priority so they fold
				// rightmost-first. Runs holding toggles compact behind
				// one icon slot; pure-action runs spill trailing
				// buttons into ⋮, and so do mixed runs: one icon would
				// say nothing of the actions behind it.
				if len(railSeen) == 1 {
					t.bar.SetSectionPriority(rail, -1)
				} else {
					t.bar.SetSectionPriority(rail, 0)
				}
				mode := inputs.ToolbarCollapseSpill
				if runIsToggles(cmds, t.railOfCmd, t.rails, rail) {
					mode = inputs.ToolbarCollapseCompact
				}
				t.bar.SetSectionCollapse(rail, mode)
			}
			t.btns = append(t.btns, t.buildRailButton(rail, cmd))
		}
	}
	t.lastActive = make([]bool, len(t.cmds))
	t.lastEnabled = make([]bool, len(t.cmds))
	for i := range t.lastEnabled {
		t.lastEnabled[i] = true
	}
	// Seed each action command's initial enabled state so a button that
	// starts unavailable (Save with a clean doc, Undo with no history)
	// renders disabled on the first frame, not after the first poll.
	for i, c := range t.cmds {
		if c.IsEnabled == nil || t.btns[i] == nil {
			continue
		}
		en := c.IsEnabled(t.Editor)
		t.lastEnabled[i] = en
		t.applyEnabled(t.btns[i], en)
	}
	t.Repaint()
}

// runIsToggles reports whether every command mapped to rail toggles (IsActive
// set, no Menu): compacting reads better than spilling for a cluster of marks.
func runIsToggles(cmds []Command, railOfCmd []int, rails []*inputs.ButtonGroup, rail *inputs.ButtonGroup) bool {
	ri := slices.Index(rails, rail)
	for i, c := range cmds {
		if railOfCmd[i] == ri && (c.IsActive == nil || c.Menu != nil) {
			return false
		}
	}
	return true
}

// buildRailButton constructs one rail member for cmd on rail: toggles
// (IsActive commands) as checkable destinations in a MultiToggle rail so
// clicks flip just that entry, plain actions and menu buttons as action
// entries that never check. Styling, sizing, and click behavior match the
// pre-section toolbar exactly (same variants, fills, fixed slots, focus
// restore); only the parenting changed — one section host instead of bare
// rails. Update flips toggles to their checked state and keeps menu labels
// in sync, as before.
func (t *EditorToolbar) buildRailButton(rail *inputs.ButtonGroup, cmd Command) *inputs.Button {
	apply := func() { t.run(cmd) }
	s := themedToolbar()
	if cmd.Menu != nil {
		label := cmd.Label
		if cmd.DynamicLabel != nil && t.Editor != nil {
			label = cmd.DynamicLabel(t.Editor)
		}
		b := rail.AddActionButton(t.ID()+"-menu-"+cmd.Label, label, nil)
		b.SetEndIcon(theme.IconExpandMore)
		rail.SetButtonVariant(b, theme.ButtonOutlined)
		applyToolbarMenuFill(b)
		// The block-type dropdown fits its longest label: the width is the
		// widest candidate (the static label plus every menu item DynamicLabel
		// may return) measured in the UI face, plus the button's own horizontal
		// padding and its trailing chevron slot, floored by MenuButtonWidth so
		// the toolbar layout stays stable when the label changes.
		widest := render.MeasureUITextWidth(cmd.Label)
		longest := cmd.Label
		for _, sub := range cmd.Menu {
			if w := render.MeasureUITextWidth(sub.Label); w > widest {
				widest = w
				longest = sub.Label
			}
		}
		padW := 0
		if st := b.EffectiveStyle(); st != nil {
			padW = st.Padding.Left + st.Padding.Right
		}
		slotW := 0
		{
			full := b.Measure(render.Constraints{})
			endName := b.Label.EndIconName
			endImg := b.Label.EndIcon
			b.Label.EndIconName = ""
			b.Label.EndIcon = nil
			bare := b.Measure(render.Constraints{})
			b.Label.EndIconName = endName
			b.Label.EndIcon = endImg
			if d := full.W - bare.W; d > 0 {
				slotW = d
			}
		}
		need := widest + padW + slotW
		current := b.Label.Text
		b.Label.Text = longest
		natural := b.Measure(render.Constraints{})
		b.Label.Text = current
		width := s.MenuButtonWidth
		if need > width {
			width = need
		}
		if natural.W > width {
			width = natural.W
		}
		b.SetFixedSize(width, s.ButtonSize)
		b.Label.Align = inputs.TextAlignLeft
		menu := cmd.Menu // capture
		b.SubscribeClicked(func() {
			t.openMenu(t.bar.AnchorOf(b), menu)
		})
		b.SetTooltip(cmd.Label)
		return b
	}
	label := ""
	if cmd.Icon == "" {
		label = cmd.Label
	}
	b := rail.AddButton(t.ID()+"-"+cmd.Label, label)
	if cmd.Icon != "" {
		rail.SetButtonVariant(b, theme.ButtonIcon)
		b.SetStartIcon(cmd.Icon)
		b.SetIconSize(s.IconSize)
	} else {
		rail.SetButtonVariant(b, theme.ButtonText)
	}
	applyToolbarFill(b)
	b.SetFixedSize(s.ButtonSize, s.ButtonSize) // explicit slot size wins over icon auto-sizing
	if at := cmd.ApplyAt; at != nil {
		cmd.Apply = func(e *Editor) { at(e, t.bar.AnchorOf(b)) }
	}
	b.SubscribeClicked(apply)
	tooltip := cmd.Label
	if cmd.ShortcutKey != core.KeyNone {
		tooltip = cmd.Label + " (" + core.ChordText(cmd.ShortcutKey, cmd.ShortcutMods) + ")"
	}
	b.SetTooltip(tooltip)
	return b
}

// applyToolbarFill installs the editor toolbar's flat presentation on a button:
// transparent at rest so the bar surface shows through, an Material 3 Primary state
// layer on hover / press, and a filled Primary-container pill when the toggle
// is on (SetChecked). Resting content is OnSurfaceVariant and lifts to
// OnSurface on interaction — the boxless, "slick" toolbar of the editor
// redesign mock, replacing the old per-button SurfaceLow fill that
// made every command read as its own grey chip. Applies to both icon and text
// toolbar buttons. Corner rounding comes from the Soft shape role (derived from
// the button size), not a literal. Re-resolves via SetVariant so the overrides
// layer over the variant base; callers set any explicit min size afterwards
// (SetVariant re-runs icon auto-sizing).
func applyToolbarFill(b *inputs.Button) {
	tok := theme.Active().Tokens
	size := themedToolbar().ButtonSize
	radius := theme.ShapeRadius(b.Shape(), size, size)
	mk := func(bg, text color.RGBA) *render.Style {
		bgC, tc := bg, text
		return &render.Style{BackgroundColor: &bgC, TextColor: &tc, BorderRadius: radius}
	}
	var transparent color.RGBA // A:0 — the bar surface shows through at rest
	b.SetFlat(true)
	b.NormalStyle = mk(transparent, tok.OnSurfaceVariant)
	b.HoverStyle = mk(render.WithOpacity(tok.Primary, render.StateHoverOpacity), tok.OnSurface)
	b.PressStyle = mk(render.WithOpacity(tok.Primary, render.StatePressedOpacity), tok.OnSurface)
	b.DisabledStyle = mk(transparent, render.DisabledContent(tok.OnSurfaceVariant))
	// Toggled-on (Bold / Italic / list types): Material 3's selected treatment — a
	// neutral selected surface pill behind the same glyph.
	sel := render.ApplyStateLayer(tok.Surface, tok.OnSurface, render.StateSelectedOpacity)
	b.CheckedStyle = mk(sel, tok.OnSurface)
	b.CheckedHoverStyle = mk(render.HoverColor(sel), tok.OnSurface)
	b.CheckedPressStyle = mk(render.PressedColor(sel), tok.OnSurface)
	b.SetVariant(b.Variant)
}

// applyToolbarMenuFill styles the block-type dropdown as an inset outlined
// control: filled with the lighter Surface tone (the edit-paper colour) so it
// reads as sunk into the SurfaceHigh bar, hairlined with
// OutlineVariant, its outline lifting to Primary on hover (MUI outlined-hover).
// This sets the one menu-opening control apart from the flat icon toggles
// around it — the editor redesign mock's treatment.
func applyToolbarMenuFill(b *inputs.Button) {
	tok := theme.Active().Tokens
	size := themedToolbar().ButtonSize
	radius := theme.ShapeRadius(render.Soft, size, size)
	mk := func(bg, text, border color.RGBA) *render.Style {
		bgC, tc, bc := bg, text, border
		return &render.Style{
			BackgroundColor: &bgC, TextColor: &tc,
			BorderWidth: 0, BorderColor: &bc, BorderRadius: radius,
		}
	}
	b.NormalStyle = mk(tok.SurfaceDim, tok.OnSurface, tok.OutlineVariant)
	b.HoverStyle = mk(tok.SurfaceDim, tok.OnSurface, tok.Primary)
	b.PressStyle = mk(render.PressedColor(tok.SurfaceDim), tok.OnSurface, tok.Primary)
	b.DisabledStyle = mk(tok.SurfaceDim, render.DisabledContent(tok.OnSurface),
		render.WithOpacity(tok.Outline, render.DisabledContentOpacity))
	b.SetVariant(b.Variant)
}

// run gives the doc focus back from the button or menu that was clicked, then
// applies cmd. Focus goes first so that a command that opens a dialog or a
// field keeps the focus it moves there, and closing the dialog returns to the
// doc: the other way round, what is typed next goes into the doc behind it.
func (t *EditorToolbar) run(cmd Command) {
	if t.Editor != nil {
		t.Editor.AcceptFocus()
		if cmd.Apply != nil {
			cmd.Apply(t.Editor)
		}
		t.Editor.Repaint()
	}
	t.Repaint()
}

// openMenu builds and shows a popup menu of items, anchored under the
// button. Each item runs on the editor as a button's command does.
func (t *EditorToolbar) openMenu(anchor core.Widget, items []Command) {
	if t.Editor == nil || len(items) == 0 {
		return
	}
	out := make([]menus.MenuItem, 0, len(items))
	for _, sub := range items {
		sub := sub
		out = append(out, menus.MenuItem{
			Label:   sub.Label,
			OnClick: func() { t.run(sub) },
		})
	}
	m := inputs.NewMenu(t.ID()+"-popup", out)
	m.ShowAnchored(anchor)
}

// followScale rebuilds the bar when its buttons were made for another UI scale.
func (t *EditorToolbar) followScale() {
	if t.slot != themedToolbar().ButtonSize {
		t.Refresh()
	}
}

func (t *EditorToolbar) Measure(c render.Constraints) render.Size {
	t.followScale()
	if t.bar == nil {
		return t.ClampToHints(render.Size{W: 60, H: themedToolbar().BarHeight}, c)
	}
	size := t.bar.Measure(c)
	size.H = max(size.H, themedToolbar().BarHeight)
	return t.ClampToHints(size, c)
}

func (t *EditorToolbar) Layout(r render.Rect) {
	t.SetBounds(r)
	t.followScale()
	if t.bar != nil {
		t.bar.Layout(r)
		t.bar.SyncCompact()
	}
}

// unsavedPoll answers IsDirty for a button that asks in every frame. IsDirty writes the
// whole document out, which for a long one takes most of a frame.
//
// **invariant:** the answer is new after every edit and every save, and never older than
// unsavedPollFrames calls.
type unsavedPoll struct {
	editor *Editor
	edits  int       // validateGen, which counts edits
	saved  [2]string // the baselines of the last save, of the text and of the suggestions
	age    int
	dirty  bool
}

const unsavedPollFrames = 15

func (u *unsavedPoll) of(e *Editor) bool {
	if u.age++; u.editor != e || u.edits != e.validateGen || u.saved != [2]string{e.savedBaseline, e.savedPending} || u.age >= unsavedPollFrames {
		*u = unsavedPoll{editor: e, edits: e.validateGen, saved: [2]string{e.savedBaseline, e.savedPending}, dirty: e.IsDirty()}
	}
	return u.dirty
}

// Update polls each command's IsActive and flips the matching button
// between the flat (inactive) and selected (active) Material 3 presentations. The
// editor has no selection-changed publisher today, so we poll. Compact
// dropdowns repoint at their rail's selection afterwards.
func (t *EditorToolbar) Update() {
	if t.Editor == nil || len(t.cmds) == 0 || len(t.lastActive) != len(t.cmds) {
		return
	}
	for i, c := range t.cmds {
		if c.Separator || c.Widget != nil {
			continue
		}
		// Dropdown labels (e.g. "Heading 1") refresh every tick so the
		// dropdown reflects the caret's current style.
		if c.DynamicLabel != nil {
			if b, ok := t.btns[i].(*inputs.Button); ok {
				want := c.DynamicLabel(t.Editor)
				if b.Label.Text != want {
					b.Label.Text = want
					b.Repaint()
				}
			}
			continue
		}
		if c.IsEnabled != nil {
			en := c.IsEnabled(t.Editor)
			if en != t.lastEnabled[i] {
				t.lastEnabled[i] = en
				t.applyEnabled(t.btns[i], en)
			}
		}
		if c.IsActive == nil {
			continue
		}
		cur := c.IsActive(t.Editor)
		if cur == t.lastActive[i] {
			continue
		}
		t.lastActive[i] = cur
		t.applyActive(t.btns[i], cur)
	}
	if t.bar != nil {
		t.bar.SyncCompact()
	}
}

// applyActive toggles a button into / out of its Material 3 "selected" treatment for
// toolbar toggles like Bold or Italic.
//
// Both icon-only and text toggles use the button's checked state — a neutral
// selected-surface pill behind the same content. Text toggles stay Text-variant
// so their checked pill sizes to the label; they must NOT swap to a filled
// variant, which morphs a labelled button's min size / padding and (squeezed
// back into a fixed toolbar slot with no re-layout) renders garbled.
func (t *EditorToolbar) applyActive(w core.Widget, active bool) {
	b, ok := w.(*inputs.Button)
	if !ok {
		w.Repaint()
		return
	}
	if !b.IsIconOnly() {
		b.SetVariant(theme.ButtonText)
	}
	b.SetChecked(active)
	w.Repaint()
}

// applyEnabled toggles an action button between its normal enabled style
// and the disabled (greyed, unclickable) style. Unlike applyActive's
// flat↔selected swap, the enabled state never emphasises the button — an
// available action just looks normal.
func (t *EditorToolbar) applyEnabled(w core.Widget, enabled bool) {
	if b, ok := w.(*inputs.Button); ok {
		b.SetEnabled(enabled)
	}
	w.Repaint()
}
