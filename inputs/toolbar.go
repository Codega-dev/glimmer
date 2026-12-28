package inputs

import (
	"cmp"
	"image"
	"slices"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ToolbarSectionCollapse names how a group section degrades when the bar
// narrows past a design stop.
type ToolbarSectionCollapse int

const (
	// ToolbarCollapseSpill hides the section's trailing buttons one by one,
	// right-to-left; each hidden button survives as a row in the
	// trailing ⋮ menu that re-fires its click. For action runs.
	ToolbarCollapseSpill ToolbarSectionCollapse = iota
	// ToolbarCollapseCompact hides the whole section at once behind a single
	// IconDropdown standing in its place, bound to the section's options.
	// For exclusive and multi-toggle groups: one slot instead of N.
	ToolbarCollapseCompact
)

// sectionMeta is the per-section collapse policy. Sections are the bar's
// children in order; metadata rides alongside (never inside the child),
// defaulting to priority 0, spill-or-compact by group model.
type sectionMeta struct {
	priority int // fold order: lowest first, ties rightmost-first; negative pins (never folds)
	collapse ToolbarSectionCollapse
	set      bool // explicit collapse mode via SetSectionCollapse
}

// Toolbar is a single-row command bar composed of sections: ButtonGroups
// (each with its own selection model — exclusive destinations,
// MultiToggle, or actions), embedded field widgets, and dividers.
//
// Grammar: `toolbar := <button> & <separator> + variant` (see
// docs/kb/widget-grammar.md), lifted to sections — an L2 that composes L1
// children and paints only its own frame (bar fill, dividers, overflow
// affordances). Member chrome comes from the children themselves.
//
// Overflow is group-aware content-driven fit (docs/kb/breakpoints.md):
// the bar never wraps and never paints past its edge. Each section
// carries a priority (SetSectionPriority, negative pins the fixed head);
// narrowing folds the lowest-priority group sections first. A spilled
// section hides trailing buttons into the ⋮ menu; a compacted section
// hides wholly behind one IconDropdown bound to its options. Embedded
// widgets and dividers never fold — a control with no menu representation
// stays, bounding the bar's minimum width.
//
// **invariant:** Children() returns exactly the laid-out children:
// visible authored sections plus active compact dropdowns plus the ⋮
// button while spilling; folded member buttons take no space (caller-
// hidden inside their group), paint nothing, and receive no hits.
// **invariant:** after Layout, every visible child's bounds are contained
// within the bar's bounds — unless the pinned head plus embedded widgets
// (caller-reserved chrome that never folds) exceed the grant, in which
// case the remainder overpaints rather than dropping controls. The
// collapse engine folds everything it may; only what it must keep can
// stick out.
type Toolbar struct {
	*core.BaseWidget

	// Fill overlays the bar's surface fill; zero means "follow Elevation"
	// (SurfaceAtElevation of the resolved level, so a raised bar reads
	// lighter automatically).
	Fill theme.ColorValue
	// Elevation overlays the bar's Material 3 elevation level; zero means flat (0).
	// It drives BOTH the fill tone and the drop shadow from one value.
	Elevation theme.DimValue
	// GapMult overrides the inter-child gap as a Space multiple; 0 = GapUnitTight.
	// Style: a look-affecting spacing multiple (the RowPadV pattern).
	GapMult int
	// PadMult overrides the outer horizontal padding as a Space multiple;
	// 0 = InsetUnitSm. Style, like GapMult.
	PadMult int

	meta         map[core.Widget]*sectionMeta
	compacts     map[*ButtonGroup]*IconDropdown
	overflowBtn  *Button
	overflowMenu *Menu
	// hiddenBtns marks member buttons the collapse engine folded away
	// (caller-hidden inside their group, so the group lays out the rest).
	hiddenBtns map[*Button]bool
	// before holds, while a row is being fitted, the visibility each member the
	// fold touched had when it began (see fold and settleFold).
	before   map[*core.BaseWidget]bool
	spilling bool
	// actions is the registry forwarded to the overflow menu, so spilled
	// rows can name actions. Stored because the menu only exists after
	// the first spill.
	actions *action.Registry
}

// NewToolbar builds an empty single-row bar with Soft corners.
func NewToolbar(id string) *Toolbar {
	t := &Toolbar{BaseWidget: core.NewBaseWidget(id)}
	t.SetSelf(t)
	t.SetShape(render.Soft)
	return t
}

// gap returns the inter-child gap in px from the Space grid.
func (t *Toolbar) gap() int {
	mult := float64(t.GapMult)
	if mult <= 0 {
		mult = theme.GapUnitTight
	}
	if v := theme.Active().Tokens.Space(mult); v > 0 {
		return v
	}
	// conformance:ignore custom-spacing -- fixed 4px fallback keeps an item gap when the theme grid is zero
	return 4
}

// pad returns the outer horizontal padding in px from the Space grid.
func (t *Toolbar) pad() int {
	mult := float64(t.PadMult)
	if mult <= 0 {
		mult = theme.InsetUnitSm
	}
	if v := theme.Active().Tokens.Space(mult); v > 0 {
		return v
	}
	// conformance:ignore custom-spacing -- fixed 8px fallback keeps the outer pad when the theme grid is zero
	return 8
}

// dividerWidth is the fixed slot width of a *Separator divider child:
// hairline plus symmetric pads.
func (t *Toolbar) dividerWidth() int {
	// conformance:ignore custom-spacing -- hairline divider stroke is fixed at 1px by design
	return t.gap()*2 + 1
}

// resolvedElevation is the elevation the bar paints with: the override
// when set, else flat 0. Both fill tone and shadow read from it.
func (t *Toolbar) resolvedElevation() int {
	if !t.Elevation.IsZero() {
		return t.Elevation.Resolve(theme.Active().Tokens)
	}
	return 0
}

// effFill reports the override when set, else the derived tone recovered
// as a token value, so the property panel shows a concrete slot before anything
// is overridden.
func (t *Toolbar) effFill() theme.ColorValue {
	if !t.Fill.IsZero() {
		return t.Fill
	}
	return theme.ColorValueForColor(theme.Active().Tokens.SurfaceAtElevation(t.resolvedElevation()))
}

// effElevation reports the override when set, else the flat default.
func (t *Toolbar) effElevation() theme.DimValue {
	if !t.Elevation.IsZero() {
		return t.Elevation
	}
	return theme.DimValue{}
}

// Floating reports whether the bar currently reads as a floating bar
// (resolved elevation above flat) rather than a docked one.
func (t *Toolbar) Floating() bool { return t.resolvedElevation() > 0 }

// SetGapMult overrides the gap multiple and repaints.
func (t *Toolbar) SetGapMult(mult int) {
	t.GapMult = mult
	t.Repaint()
}

// SetPadMult overrides the outer padding multiple and repaints.
func (t *Toolbar) SetPadMult(mult int) {
	t.PadMult = mult
	t.Repaint()
}

// metaFor returns the section policy for an authored child, creating the
// default (priority 0, model-derived collapse) on first touch.
func (t *Toolbar) metaFor(w core.Widget) *sectionMeta {
	if t.meta == nil {
		t.meta = map[core.Widget]*sectionMeta{}
	}
	m, ok := t.meta[w]
	if !ok {
		m = &sectionMeta{}
		t.meta[w] = m
	}
	return m
}

// AddSection appends a section child with a collapse priority: the lowest
// priority folds first, ties fold rightmost-first, negative never folds
// (the fixed head). Groups and embedded widgets alike; dividers and
// embedded widgets never fold regardless (no menu representation).
func (t *Toolbar) AddSection(w core.Widget, priority int) {
	t.AddChild(w)
	t.metaFor(w).priority = priority
}

// SetSectionPriority resets a section's fold priority (negative pins).
// Unknown children are ignored.
func (t *Toolbar) SetSectionPriority(w core.Widget, priority int) {
	if m, ok := t.meta[w]; ok {
		m.priority = priority
		t.Repaint()
		return
	}
	for _, ch := range t.BaseWidget.Children() {
		if ch == w {
			t.metaFor(w).priority = priority
			t.Repaint()
			return
		}
	}
}

// SetSectionCollapse pins how a group section degrades: spill trailing
// buttons into ⋮, or compact wholly behind an IconDropdown. Non-group
// sections ignore it (they never fold).
func (t *Toolbar) SetSectionCollapse(g *ButtonGroup, mode ToolbarSectionCollapse) {
	m := t.metaFor(g)
	m.collapse = mode
	m.set = true
	t.Repaint()
}

// collapseMode resolves a group section's degradation: the explicit pin
// when set, else compact for groups holding destinations (exclusive or
// multi-toggle clusters read best as one icon slot) and spill for
// all-action runs.
func (t *Toolbar) collapseMode(g *ButtonGroup) ToolbarSectionCollapse {
	if m, ok := t.meta[g]; ok && m.set {
		return m.collapse
	}
	for i := 0; i < g.Len(); i++ {
		if g.IsDestination(i) {
			return ToolbarCollapseCompact
		}
		if b := g.Button(i); b != nil && b.Checkable {
			return ToolbarCollapseCompact
		}
	}
	return ToolbarCollapseSpill
}

// AddDivider appends a divider section: a fixed-width vertical line
// between command groups. Dividers never fold; a divider with no visible
// section on either side hides itself so a collapsed tail leaves no stray
// rule.
func (t *Toolbar) AddDivider() *Separator {
	s := NewSeparator(t.ID() + "-sep")
	t.AddChild(s)
	t.metaFor(s).priority = -1
	return s
}

// isInternal reports whether w is bar chrome (the ⋮ button, compact
// dropdowns) rather than an authored section.
func (t *Toolbar) isInternal(w core.Widget) bool {
	if w == nil || w == t.overflowBtn {
		return w != nil
	}
	for _, c := range t.compacts {
		if c == w {
			return true
		}
	}
	return false
}

// AuthoredChildren returns the section children in bar order, skipping
// bar chrome (⋮, compact dropdowns) and detached widgets.
func (t *Toolbar) AuthoredChildren() []core.Widget {
	var out []core.Widget
	for _, ch := range t.BaseWidget.Children() {
		if ch == nil || t.isInternal(ch) || !ch.Base().IsVisible() {
			continue
		}
		out = append(out, ch)
	}
	return out
}

// Children exposes the laid-out children for hit-testing: visible
// sections, active compact dropdowns, and the ⋮ button while spilling.
func (t *Toolbar) Children() []core.Widget {
	var out []core.Widget
	for _, ch := range t.BaseWidget.Children() {
		if ch == nil || !ch.Base().IsVisible() {
			continue
		}
		if _, ok := ch.(*Separator); ok {
			// Divider slots the collapse hid (no visible section on
			// either side) take no space and no hits.
			if ch.Bounds().W <= 0 {
				continue
			}
		}
		out = append(out, ch)
	}
	return out
}

// sectionWidth measures one section at row height h: dividers take the
// fixed slot, groups their natural row (honoring caller-hidden folded
// members), compact dropdowns their trigger, widgets their natural width.
func (t *Toolbar) sectionWidth(ch core.Widget, h int) int {
	if _, ok := ch.(*Separator); ok {
		return t.dividerWidth()
	}
	return ch.Measure(render.Constraints{MaxH: h}).W
}

// rowHeight is the bar's content height: the tallest natural section.
func (t *Toolbar) rowHeight() int {
	h := 0
	for _, ch := range t.AuthoredChildren() {
		if _, ok := ch.(*Separator); ok {
			continue
		}
		if sz := ch.Measure(render.Constraints{}); sz.H > h {
			h = sz.H
		}
	}
	if h <= 0 {
		h = theme.Active().Tokens.Space(8)
	}
	return h
}

// ensureOverflowBtn lazily builds the internal ⋮ button, parented to the
// bar but never part of the authored order.
func (t *Toolbar) ensureOverflowBtn() *Button {
	if t.overflowBtn != nil {
		return t.overflowBtn
	}
	b := NewButton(t.ID()+"_overflow", "")
	b.SetVariant(theme.ButtonIcon)
	b.SetStartIcon(theme.IconMore)
	b.SetTooltip("More")
	b.Checkable = false
	b.Base().SetVisible(false) // parked until the first spill
	b.SubscribeClicked(func() { t.openOverflowMenu() })
	t.overflowBtn = b
	t.AddChild(b)
	return b
}

// overflowSize measures the ⋮ slot.
func (t *Toolbar) overflowSize() render.Size {
	return t.ensureOverflowBtn().Measure(render.Constraints{})
}

// IsOverflowing reports whether the bar currently hides any member button
// in the ⋮ menu.
func (t *Toolbar) IsOverflowing() bool { return t.spilling && len(t.hiddenBtns) > 0 }

// OverflowCount returns how many member buttons are currently folded away.
func (t *Toolbar) OverflowCount() int { return len(t.hiddenBtns) }

// foldedName is what a menu calls a button that has no room in the bar: its text, or
// for an icon button its tooltip, which is its accessible name.
func foldedName(b *Button) string { return cmp.Or(b.Text, b.Tooltip, b.ID()) }

// AnchorOf is what a menu that b opens belongs under: b, or while b is folded away the
// button that b is behind.
func (t *Toolbar) AnchorOf(b *Button) core.Widget {
	if !t.hiddenBtns[b] {
		return b
	}
	for g, d := range t.compacts {
		if d != nil && d.Base().IsVisible() && slices.Contains(groupButtons(g), b) {
			return d
		}
	}
	return t.overflowBtn
}

// spilledOptions builds one menu row per folded member button, in bar
// order. Each pick re-fires the hidden button's own click, so closures
// run exactly as if it were visible.
func (t *Toolbar) spilledOptions() []menus.MenuItem {
	var items []menus.MenuItem
	for _, ch := range t.AuthoredChildren() {
		g, ok := ch.(*ButtonGroup)
		if !ok {
			continue
		}
		for i := 0; i < g.Len(); i++ {
			b := g.Button(i)
			if b == nil || !t.hiddenBtns[b] {
				continue
			}
			items = append(items, menus.MenuItem{
				Label:    foldedName(b),
				Disabled: !b.Enabled,
				OnClick:  func() { b.TriggerClick() },
			})
		}
	}
	return items
}

// openOverflowMenu reveals the spilled buttons as a menu anchored under ⋮.
func (t *Toolbar) openOverflowMenu() {
	items := t.spilledOptions()
	if t.overflowBtn == nil || len(items) == 0 {
		return
	}
	if t.overflowMenu == nil {
		t.overflowMenu = NewMenu(t.ID()+"_overflow_menu", items)
	} else {
		t.overflowMenu.Items = items
	}
	t.overflowMenu.SetActions(t.actions)
	t.overflowMenu.ShowAnchored(t.overflowBtn)
}

// SetActions installs the action registry forwarded to the overflow menu,
// so spilled rows can name actions. The menu is built lazily on the first
// spill; the registry applies then, or at once when it exists. Nil
// restores literal rows.
func (t *Toolbar) SetActions(reg *action.Registry) {
	t.actions = reg
	if t.overflowMenu != nil {
		t.overflowMenu.SetActions(reg)
	}
}

// compactFor lazily builds the IconDropdown standing in for a compacted
// group section, bound to the section's member buttons: one option per
// button (icon + label), picking re-fires the button's click.
func (t *Toolbar) compactFor(g *ButtonGroup) *IconDropdown {
	if d, ok := t.compacts[g]; ok && d != nil {
		return d
	}
	d := NewIconDropdown(g.ID() + "_compact")
	var targets []*Button
	for i := 0; i < g.Len(); i++ {
		b := g.Button(i)
		if b == nil {
			continue
		}
		icon := b.Label.IconName
		d.AddOption(IconDropdownOption{
			Icon:     icon,
			Label:    foldedName(b),
			Disabled: !b.Enabled,
		})
		targets = append(targets, b)
	}
	// A compact pick re-fires the corresponding member button's click.
	d.SubscribeChanged(func(idx int) {
		if idx >= 0 && idx < len(targets) {
			targets[idx].TriggerClick()
		}
	})
	if t.compacts == nil {
		t.compacts = map[*ButtonGroup]*IconDropdown{}
	}
	t.compacts[g] = d
	t.AddChild(d)
	d.Base().SetVisible(false) // shown only while its section is compacted
	// A rebuilding group (Reset + repopulate) invalidates the bound
	// options; hosts rebuild compacts by clearing them first (see
	// ClearCompacts). The subscription below keeps the trigger tracking
	// exclusive-group selection while expanded.
	g.SubscribeChanged(func(idx int) { d.SyncSelected(idx) })
	return d
}

// ClearCompacts drops every bound compact dropdown (after a group
// rebuilds its membership) and reparents fresh ones on next collapse.
func (t *Toolbar) ClearCompacts() {
	for _, d := range t.compacts {
		t.RemoveChild(d)
	}
	t.compacts = nil
}

// SyncCompact repoints every active compact trigger at its group's
// current selection (exclusive groups; multi-toggle groups keep the last
// pick). Hosts with polled selection (the editor toolbar's Update) call
// this after polling.
func (t *Toolbar) SyncCompact() {
	for g, d := range t.compacts {
		if d.Base().IsVisible() && g.Active() >= 0 {
			d.SyncSelected(g.Active())
		}
	}
}

// fold sets a member's visibility while the row is being fitted.
func (t *Toolbar) fold(w core.Widget, visible bool) {
	b := w.Base()
	if _, seen := t.before[b]; !seen {
		t.before[b] = b.IsVisible()
	}
	b.ProbeVisible(visible)
}

// settleFold ends a fit. With keep it makes known what the fit changed, and only
// that; without, the row stands as it stood.
//
// **invariant:** fitting a row that folds as it did marks no widget: the row is
// fitted on every Measure and Layout, and a mark each time would repaint the window
// at the frame rate.
func (t *Toolbar) settleFold(keep bool) {
	changed := false
	for b, was := range t.before {
		now := b.IsVisible()
		b.ProbeVisible(was)
		if keep && now != was {
			b.SetVisible(now)
			changed = true
		}
	}
	t.before = nil
	if changed {
		t.Repaint() // its dividers follow the sections
	}
}

// clearCollapse restores every folded member button and parks the ⋮
// button and the compact dropdowns.
func (t *Toolbar) clearCollapse() {
	for b := range t.hiddenBtns {
		t.fold(b, true)
	}
	t.hiddenBtns = nil
	t.spilling = false
	if t.overflowBtn != nil {
		t.fold(t.overflowBtn, false)
	}
	for _, d := range t.compacts {
		t.fold(d, false)
	}
}

// groupLaidOut reports whether a group section occupies a slot: it has
// a visible member button or its compact dropdown stands in. A spilled-dry
// group (every member folded, no compact) takes no space — unlike a
// ButtonGroup's 80px empty floor, which would wedge the bar open.
func (t *Toolbar) groupLaidOut(g *ButtonGroup) bool {
	if d, compacted := t.compacts[g]; compacted && d.Base().IsVisible() {
		return true
	}
	return hasVisibleMember(g)
}

// groupButtons returns a group section's member buttons in order.
func groupButtons(g *ButtonGroup) []*Button {
	var out []*Button
	for i := 0; i < g.Len(); i++ {
		if b := g.Button(i); b != nil {
			out = append(out, b)
		}
	}
	return out
}

// hasVisibleMember reports whether a group section still shows a member
// button (a spilled-dry section has nothing left to fold).
func hasVisibleMember(g *ButtonGroup) bool {
	for _, b := range groupButtons(g) {
		if b.Base().IsVisible() {
			return true
		}
	}
	return false
}

// collapseToFit degrades sections until the row fits avail (content width
// excluding outer padding): lowest priority first, ties rightmost-first.
// Pinned sections, dividers, and embedded widgets never fold. It leaves
// visibilities, compact dropdowns, and the ⋮ button placed for Layout.
//
// The caller must start from the fully expanded row (layoutRow does, via
// clearCollapse): the fold depends only on avail, so repeated Measure and
// Layout calls at the same width give the same result.
func (t *Toolbar) collapseToFit(sections []core.Widget, widths map[core.Widget]int, h, avail int) {
	if t.hiddenBtns == nil {
		t.hiddenBtns = map[*Button]bool{}
	}
	for {
		if t.rowWidth(sections, widths, h) <= avail {
			return
		}
		// Lowest priority first, ties rightmost-first. Sections with
		// nothing left to degrade (fully compacted, or spilled dry) are
		// skipped — otherwise a dry rightmost section would win every
		// tie-break and strand the sections left of it unfolded.
		best := -1
		for i, ch := range sections {
			g, ok := ch.(*ButtonGroup)
			if !ok {
				continue
			}
			m := t.metaFor(ch)
			if m.priority < 0 {
				continue
			}
			if _, compacted := t.compacts[g]; compacted && t.compacts[g].Base().IsVisible() {
				continue
			}
			if t.collapseMode(g) == ToolbarCollapseSpill && !hasVisibleMember(g) {
				continue
			}
			if best < 0 {
				best = i
				continue
			}
			bm := t.metaFor(sections[best])
			if m.priority < bm.priority || (m.priority == bm.priority && i > best) {
				best = i
			}
		}
		if best < 0 {
			return // nothing left to fold; the remainder overpaints
		}
		g := sections[best].(*ButtonGroup)
		if t.collapseMode(g) == ToolbarCollapseCompact {
			d := t.compactFor(g)
			for _, b := range groupButtons(g) {
				t.hiddenBtns[b] = true
				t.fold(b, false)
			}
			t.fold(d, true)
			d.SyncSelected(g.Active())
			continue
		}
		// Spill: hide the rightmost visible member button.
		btns := groupButtons(g)
		hid := false
		for k := len(btns) - 1; k >= 0; k-- {
			if btns[k].Base().IsVisible() {
				t.hiddenBtns[btns[k]] = true
				t.fold(btns[k], false)
				t.spilling = true
				hid = true
				break
			}
		}
		if !hid {
			return
		}
	}
}

// dividerShown reports whether the divider at sections[i] takes a slot: only
// with a visible section between it and the divider before it, and one behind
// it, so what folds away leaves neither a stray rule nor two in a row.
func (t *Toolbar) dividerShown(sections []core.Widget, i int) bool {
	shown := func(ch core.Widget) bool {
		if g, ok := ch.(*ButtonGroup); ok {
			return t.groupLaidOut(g)
		}
		_, rule := ch.(*Separator)
		return !rule
	}
	run := i
	for run > 0 {
		if _, rule := sections[run-1].(*Separator); rule {
			break
		}
		run--
	}
	return slices.ContainsFunc(sections[run:i], shown) && slices.ContainsFunc(sections[i+1:], shown)
}

// rowWidth is the width of the row as it stands, folded sections included.
//
// **invariant:** it counts exactly the slots layoutRow hands out — a hidden
// divider or a spilled-dry group adds neither width nor gap. A wider sum
// folds buttons that fit.
func (t *Toolbar) rowWidth(sections []core.Widget, widths map[core.Widget]int, h int) int {
	sum, n := 0, 0
	for i, ch := range sections {
		w := widths[ch]
		switch c := ch.(type) {
		case *Separator:
			if !t.dividerShown(sections, i) {
				continue
			}
			w = t.dividerWidth()
		case *ButtonGroup:
			if !t.groupLaidOut(c) {
				continue
			}
			if d, ok := t.compacts[c]; ok && d.Base().IsVisible() {
				w = d.Measure(render.Constraints{MaxH: h}).W
			} else {
				// Fresh measure: the group shrinks as its members fold away.
				w = c.Measure(render.Constraints{MaxH: h}).W
			}
		}
		sum += w
		n++
	}
	if t.spilling {
		sum += t.overflowSize().W
		n++
	}
	if n > 0 {
		sum += t.gap() * (n - 1)
	}
	return sum
}

// layoutRow fits sections into the row, degrading by priority while the
// natural row exceeds avail. It first restores the fully expanded row, so
// section widths and the fold decision depend only on avail and the authored
// content: repeated Measure and Layout calls at the same width give the same
// result. The caller ends the fit with settleFold. It returns per-section rects (compact dropdown rects stand in for
// compacted groups) and the row height.
func (t *Toolbar) layoutRow(avail int) (map[core.Widget]render.Rect, int) {
	t.before = map[*core.BaseWidget]bool{}
	t.clearCollapse()
	sections := t.AuthoredChildren()
	h := t.rowHeight()
	widths := make(map[core.Widget]int, len(sections))
	for _, ch := range sections {
		widths[ch] = t.sectionWidth(ch, h)
	}
	if avail > 0 && t.rowWidth(sections, widths, h) > avail {
		t.collapseToFit(sections, widths, h, avail)
	}
	rects := make(map[core.Widget]render.Rect, len(sections)+2)
	x := 0
	for i, ch := range sections {
		if _, ok := ch.(*Separator); ok {
			if !t.dividerShown(sections, i) {
				continue
			}
			rects[ch] = render.Rect{X: x, Y: 0, W: t.dividerWidth(), H: h}
			x += t.dividerWidth() + t.gap()
			continue
		}
		if g, ok := ch.(*ButtonGroup); ok {
			if d, compacted := t.compacts[g]; compacted && d.Base().IsVisible() {
				w := d.Measure(render.Constraints{MaxH: h}).W
				rects[d] = render.Rect{X: x, Y: 0, W: w, H: h}
				x += w + t.gap()
				continue
			}
			if !hasVisibleMember(g) {
				continue // spilled dry: no slot
			}
			// Fresh measure: the group shrank as members folded away.
			w := g.Measure(render.Constraints{MaxH: h}).W
			rects[ch] = render.Rect{X: x, Y: 0, W: w, H: h}
			x += w + t.gap()
			continue
		}
		w := widths[ch]
		rects[ch] = render.Rect{X: x, Y: 0, W: w, H: h}
		x += w + t.gap()
	}
	if t.spilling {
		more := t.ensureOverflowBtn()
		t.fold(more, true)
		rects[more] = render.Rect{X: x, Y: 0, W: t.overflowSize().W, H: h}
	}
	return rects, h
}

func (t *Toolbar) Measure(c render.Constraints) render.Size {
	pad := t.pad()
	avail := c.MaxW - pad*2
	if c.MaxW <= 0 {
		avail = 0 // unbounded: no folding, natural row
	}
	// Measuring tries a width; only Layout gives the row one.
	hidden, spilling := t.hiddenBtns, t.spilling
	rects, h := t.layoutRow(avail)
	t.settleFold(false)
	t.hiddenBtns, t.spilling = hidden, spilling
	w := pad * 2
	n := 0
	for _, r := range rects {
		w += r.W
		n++
	}
	if n > 0 {
		w += t.gap() * (n - 1)
	}
	// conformance:ignore custom-spacing -- empty-bar minimum width is a fixed chrome size, not spacing
	if w < pad*2+60 && len(t.AuthoredChildren()) == 0 {
		w = pad*2 + 60
	}
	return t.ClampToHints(render.Size{W: w, H: h}, c)
}

func (t *Toolbar) Layout(r render.Rect) {
	t.SetBounds(r)
	// No blanket repaint: SetBounds dirties on geometry change and settleFold
	// repaints when the fold does change. Children
	// dirty themselves on move. An unconditional repaint here
	// re-rasterised every toolbar at the frame rate.
	rects, h := t.layoutRow(r.W - t.pad()*2)
	t.settleFold(true)
	y := r.Y + (r.H-h)/2
	if y < r.Y {
		y = r.Y
	}
	x0 := r.X + t.pad()
	for ch, rc := range rects {
		rc := render.Rect{X: x0 + rc.X, Y: y, W: rc.W, H: rc.H}
		ch.Layout(rc)
	}
	// Sections hidden by the collapse (folded groups' members hide
	// inside their group; stray dividers collapse to zero) must not
	// linger on screen with stale bounds.
	for _, ch := range t.BaseWidget.Children() {
		if _, placed := rects[ch]; placed || t.isInternal(ch) && ch.Base().IsVisible() {
			continue
		}
		if _, ok := ch.(*Separator); ok {
			ch.Layout(render.Rect{X: x0, Y: y, W: 0, H: h})
		} else if g, ok := ch.(*ButtonGroup); ok {
			// A group the collapse compacted or spilled dry has no slot:
			// drop its stale bounds instead of leaving a phantom rect.
			g.SetBounds(render.Rect{})
		}
	}
}

// Draw paints the bar frame (fill + dividers + elevation shadow), then
// lets the laid-out children render themselves. Separator children are
// divider slots: the bar paints their line here and never calls their own
// horizontal-rule Draw.
func (t *Toolbar) Draw(surf canvas.Surface) {
	t.DrawCachedSelf(surf, func(layer canvas.Surface) {
		tok := theme.Active().Tokens
		elev := t.resolvedElevation()
		fill := t.Fill.Or(tok.SurfaceAtElevation(elev))
		// The cached layer starts at the bar's own corner, not the screen's.
		at := t.Bounds()
		b := render.Rect{W: at.W, H: at.H}
		radius := theme.ShapeRadius(t.Shape(), b.W, b.H)
		if elev > 0 {
			render.DrawElevationShadowRounded(layer, b, radius, elev)
		}
		render.DrawRoundedFilled(layer, b, radius, fill)
		col := tok.OutlineVariant
		if col.A == 0 {
			col = tok.Outline
		}
		// The divider stroke is inset top and bottom by the compact-surface pad so
		// its ends clear the bar edge by the same 8dp as the outer padding.
		inset := tok.Space(theme.InsetUnitSm)
		if inset < 0 {
			inset = 0
		}
		for _, ch := range t.BaseWidget.Children() {
			if _, ok := ch.(*Separator); !ok {
				continue
			}
			cb := ch.Bounds()
			if cb.W <= 0 || cb.H <= 0 {
				continue
			}
			lx := cb.X - at.X + cb.W/2
			top := cb.Y - at.Y + inset
			bot := cb.Y - at.Y + cb.H - inset
			if bot > top {
				layer.FillRect(image.Rect(lx, top, lx+1, bot), col)
			}
		}
	})
	for _, ch := range t.Children() {
		if _, ok := ch.(*Separator); ok {
			continue
		}
		ch.Draw(surf)
	}
}
