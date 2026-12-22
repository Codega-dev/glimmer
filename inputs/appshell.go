package inputs

import (
	"image"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ShellNav selects the AppShell's chrome: where the brand, header and actions
// areas sit and how the destinations are shown.
//   - ShellRail (default): a left navigation rail holding the brand at its top
//     and the destinations below it, with a bar over the content carrying the
//     header and actions.
//   - ShellTopTabs: one bar of brand, header and actions above a horizontal tab
//     strip.
//   - ShellDrawer: one top bar of a hamburger button, brand, header and
//     actions; the hamburger toggles a temporary drawer holding the
//     destinations.
//   - ShellSidebar: a permanent, labelled sidebar holding the brand at its top
//     and the destinations below it, with the header and actions in a bar over
//     the content.
//   - ShellSearchHeader: brand, header and actions inside the search bar; pages
//     switch underneath it.
//   - ShellTopBar: brand, inline page buttons, header and actions in one bar.
type ShellNav int

const (
	ShellRail ShellNav = iota
	ShellTopTabs
	ShellDrawer
	ShellSidebar
	ShellSearchHeader
	ShellTopBar
)

// shellNavNames is the catalog/shot label of each chrome, indexed by value.
var shellNavNames = []string{"Rail", "Top Tabs", "Drawer", "Sidebar", "Search Header", "Top Bar"}

// String names the chrome ("Rail", "Top Tabs", …).
func (v ShellNav) String() string {
	if int(v) < 0 || int(v) >= len(shellNavNames) {
		return "ShellNav(" + strconv.Itoa(int(v)) + ")"
	}
	return shellNavNames[v]
}

// shellPage is one destination of an AppShell: the title and icon the chrome
// shows, and the content widget the page displays.
type shellPage struct {
	title   string
	icon    string
	content core.Widget
}

// AppShell is the application frame: a navigation chrome (rail, tab strip,
// drawer, sidebar, search header or top bar) around a set of pages, one shown
// at a time. It is the widget a host installs as its nav.PageHost: pages are
// addressed by index, Select moves the active one and publishes through
// SubscribePageChanged exactly when it changes, and PageAt returns the page
// widget itself.
//
// The three areas are Containers a host fills: Brand, Header and Actions. They
// are empty by default and an empty area takes no space. Nav places them.
//
// **invariant:** page indices are the caller's PageCount indices, never chrome
// entry indices: a spacer or action entry added to the chrome does not shift
// PageAt(i), Active() or Select(i). entries[i] is page i's chrome entry.
// **invariant:** every page widget is reachable by core.FindByID whichever page
// is active, so a routed widget on an inactive page resolves.
// **invariant:** switching Nav (or applying a variant) keeps the same page
// widget instances, the active index and the three areas' children, and
// publishes nothing through SubscribePageChanged.
type AppShell struct {
	*core.BaseWidget

	// Nav selects the chrome. Assigning it re-places the areas and the
	// destinations; every page is kept. SetNav is the repainting setter.
	Nav ShellNav

	// PageBadgeCount is the active page's count badge, the bindable mirror of
	// SetPageBadgeCount / PageBadgeCountAt: writing it sets the badge on the
	// active page's destination and reading it returns that destination's
	// count (0 when it has none). The count itself rides the page, so it
	// survives a Nav switch.
	PageBadgeCount int

	brand, header, actions *Container
	stack                  *StackedWidget
	group                  *ButtonGroup
	drawer                 *Drawer
	menuBtn                *Button

	pages   []shellPage
	entries []int // entries[i] is page i's destination index in group
	badges  []*Badge
	active  int

	inSelect bool
	// barRect is where this Nav paints its chrome bar (empty: none), and
	// railRect / sidebarRect where a rail or sidebar column sits. Layout
	// fills them; Draw and the placement tests read them.
	barRect     render.Rect
	railRect    render.Rect
	sidebarRect render.Rect
	// contentRect is the page area the chrome leaves for the active page.
	contentRect render.Rect

	pageChanged core.Publisher[int]
}

// NewAppShell builds an empty shell in the Rail chrome.
func NewAppShell(id string) *AppShell {
	s := &AppShell{BaseWidget: core.NewBaseWidget(id)}
	s.SetSelf(s)
	s.SetMinSize(theme.Active().Tokens.Space(theme.GapUnitDefault), theme.Active().Tokens.Space(theme.GapUnitDefault))
	s.Build()
	s.wire()
	return s
}

// wire resolves the parts Build declared, sets up the drawer and the
// hamburger, and subscribes to the page stack and the destination group.
func (s *AppShell) wire() {
	// Search the base child list: AllChildren returns the fields set here.
	part := func(suffix string) core.Widget { return core.FindByID(s.BaseWidget, s.ID()+suffix) }
	s.brand, _ = part("-brand").(*Container)
	s.header, _ = part("-header").(*Container)
	s.actions, _ = part("-actions").(*Container)
	s.stack, _ = part("-pages").(*StackedWidget)
	s.stack.SubscribePageChanged(s.onStackPageChanged)
	s.group, _ = part("-nav").(*ButtonGroup)
	s.group.SubscribeChanged(func(i int) {
		if p := s.pageOfEntry(i); p >= 0 {
			s.Select(p)
		}
	})
	s.drawer, _ = part("-drawer").(*Drawer)
	s.drawer.SetVariant(DrawerPermanent)
	s.menuBtn, _ = part("-menu").(*Button)
	s.menuBtn.SetVariant(theme.ButtonIcon)
	s.menuBtn.SetStartIcon(theme.IconMenu)
	s.menuBtn.SetTooltip("Open navigation")
	s.menuBtn.SubscribeClicked(s.ToggleDrawer)
}

// Brand is the shell's brand area: the logo or app name at the chrome's head.
// Empty by default; an empty area takes no space.
func (s *AppShell) Brand() *Container { return s.brand }

// Header is the shell's header area: the title, breadcrumb or search field the
// chrome leads with. Empty by default.
func (s *AppShell) Header() *Container { return s.header }

// Actions is the shell's actions area: account menu, notifications, the
// trailing controls. Empty by default.
func (s *AppShell) Actions() *Container { return s.actions }

// Drawer exposes the navigation drawer: permanent outside the Drawer chrome,
// temporary (and togglable) under it.
func (s *AppShell) Drawer() *Drawer { return s.drawer }

// DrawerOpen reports whether the navigation drawer is open.
func (s *AppShell) DrawerOpen() bool { return s.drawer.Open }

// ToggleDrawer opens or closes the navigation drawer (the hamburger's action).
func (s *AppShell) ToggleDrawer() {
	s.drawer.Open = !s.drawer.Open
	s.relayout()
	s.drawer.Repaint()
	s.Repaint()
}

// closeDrawer dismisses the temporary drawer once a destination in it has been
// picked. It does nothing under the other chromes or with the drawer shut.
func (s *AppShell) closeDrawer() {
	if s.Nav == ShellDrawer && s.drawer.Open {
		s.ToggleDrawer()
	}
}

// DestinationBounds returns page i's chrome entry slot, or the empty rect when
// i is out of range or layout has not run.
func (s *AppShell) DestinationBounds(i int) render.Rect {
	if i < 0 || i >= len(s.entries) {
		return render.Rect{}
	}
	return s.group.EntryBounds(s.entries[i])
}

// PageBadge returns the badge drawn on page i's destination, or nil.
func (s *AppShell) PageBadge(i int) *Badge {
	if i < 0 || i >= len(s.badges) {
		return nil
	}
	return s.badges[i]
}

// pageOfEntry maps a chrome entry index back to its page index (-1 for an
// entry that is not a destination).
func (s *AppShell) pageOfEntry(entry int) int {
	for p, e := range s.entries {
		if e == entry {
			return p
		}
	}
	return -1
}

// content is the active page's widget, or nil.
func (s *AppShell) content() core.Widget {
	if s.active < 0 || s.active >= len(s.pages) {
		return nil
	}
	return s.pages[s.active].content
}

// barHeight is the height of the chrome bar holding the areas: their tallest
// natural height plus the bar's vertical inset, or 0 when they are all empty.
// withBrand says whether the bar holds the brand (it sits in the rail or the
// sidebar under Rail and Sidebar).
func (s *AppShell) barHeight(maxW int, withBrand bool) int {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	h := 0
	any := false
	areas := []*Container{s.header, s.actions}
	if withBrand {
		areas = append(areas, s.brand)
	}
	for _, a := range areas {
		sz := a.Measure(render.Constraints{MaxW: maxW})
		if sz.H > h {
			h = sz.H
		}
		if sz.W > 0 && sz.H > 0 {
			any = true
		}
	}
	if !any {
		return 0
	}
	return h + 2*pad
}

// chromeBarHeight is the height of this Nav's bar, the one value Measure and
// Layout share: the areas' barHeight, grown to hold the control the chrome puts
// beside them (the Drawer's hamburger, the Top Bar's page buttons), so a bar
// with empty areas still holds its control inside the shell.
func (s *AppShell) chromeBarHeight(maxW int) int {
	rail := s.Nav == ShellRail || s.Nav == ShellSidebar
	h := s.barHeight(maxW, !rail)
	inline := 0
	switch s.Nav {
	case ShellDrawer:
		inline = s.menuBtn.Measure(render.Constraints{MaxW: maxW}).H
	case ShellTopBar:
		s.group.Vertical = false
		inline = s.group.Measure(render.Constraints{MaxW: maxW}).H
	}
	if inline > 0 {
		h = max(h, inline+2*theme.Active().Tokens.Space(theme.InsetUnitSm))
	}
	return h
}

// drawerChromeWidth is the temporary drawer's width under the Drawer chrome.
func drawerChromeWidth() int { return theme.Active().Tokens.Space(60) }

// columnBrandBlock is the height a rail or sidebar column gives its brand: the
// brand and the gap under it, or nothing when the brand is empty.
func columnBrandBlock(brand render.Size) int {
	if brand.H <= 0 {
		return 0
	}
	return brand.H + theme.Active().Tokens.Space(theme.GapUnitDefault)
}

// railWidth is a rail or sidebar column's extent: the target width, grown to
// the brand's natural width, inset on both sides. The destinations are held to
// the same width, so a long page title ellipsises instead of widening the
// column.
func (s *AppShell) railWidth(maxH int, target int) int {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	w := max(target, s.brand.Measure(render.Constraints{MaxH: maxH}).W)
	return w + 2*pad
}

// railColumnWidth is the Rail chrome's column: the compact navigation rail.
func (s *AppShell) railColumnWidth(maxH int) int {
	return s.railWidth(maxH, theme.Active().Tokens.Space(20))
}

// sidebarColumnWidth is the Sidebar chrome's column: the wide labelled panel.
func (s *AppShell) sidebarColumnWidth(maxH int) int {
	return s.railWidth(maxH, theme.Active().Tokens.Space(40))
}

// areaRowWidth is the natural width of one row of the enabled areas: every
// non-empty area's width plus a gap between neighbours. An empty area takes no
// space, the same way layoutBar leaves it out.
func (s *AppShell) areaRowWidth(maxH int, withBrand, withHeader, withActions bool) int {
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	areas := make([]*Container, 0, 3)
	if withBrand {
		areas = append(areas, s.brand)
	}
	if withHeader {
		areas = append(areas, s.header)
	}
	if withActions {
		areas = append(areas, s.actions)
	}
	w, n := 0, 0
	for _, a := range areas {
		sz := a.Measure(render.Constraints{MaxH: maxH})
		if sz.W <= 0 {
			continue
		}
		if n > 0 {
			w += gap
		}
		w += sz.W
		n++
	}
	return w
}

// Measure reports the shell's natural size: the active page's, grown by the
// chrome this Nav places around it. It mirrors Layout's placement, so a shell
// laid out at its natural size neither clips a destination nor squeezes an
// area: a rail/sidebar column counts the brand above the destinations, a bar
// counts the areas it holds, the inline chromes count the destination group
// and the Drawer chrome counts the drawer that opens over it.
func (s *AppShell) Measure(c render.Constraints) render.Size {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	gap := tk.Space(theme.GapUnitDefault)
	var page render.Size
	if w := s.content(); w != nil {
		page = w.Measure(c)
	}
	// The destination group measures in the orientation this Nav lays it out.
	s.group.Vertical = s.Nav == ShellRail || s.Nav == ShellSidebar || s.Nav == ShellDrawer
	groupSz := s.group.Measure(render.Constraints{MaxW: c.MaxW, MaxH: c.MaxH})
	menuSz := render.Size{}
	if s.Nav == ShellDrawer {
		menuSz = s.menuBtn.Measure(render.Constraints{MaxH: c.MaxH})
	}
	rail := s.Nav == ShellRail || s.Nav == ShellSidebar
	barH := s.chromeBarHeight(c.MaxW)
	barW := s.areaRowWidth(c.MaxH, !rail, true, true)
	w, h := page.W, page.H
	switch s.Nav {
	case ShellRail, ShellSidebar:
		colW := s.railColumnWidth(c.MaxH)
		if s.Nav == ShellSidebar {
			colW = s.sidebarColumnWidth(c.MaxH)
		}
		brandSz := s.brand.Measure(render.Constraints{MaxW: max(0, colW-2*pad), MaxH: c.MaxH})
		w = colW + max(page.W, barW+2*pad)
		h = max(page.H+barH, 2*pad+columnBrandBlock(brandSz)+groupSz.H)
	case ShellTopTabs, ShellSearchHeader:
		w = max(page.W, max(barW+2*pad, groupSz.W+2*pad))
		h = barH + groupSz.H + page.H
	case ShellDrawer:
		// Room for the open drawer too, open or not, so the hamburger never
		// resizes the shell.
		m := tk.Space(1)
		w = max(page.W, pad+menuSz.W+gap+barW+pad, drawerChromeWidth()+2*m)
		h = barH + max(page.H, groupSz.H+m)
	case ShellTopBar:
		brandSz := s.brand.Measure(render.Constraints{MaxH: c.MaxH})
		lead := 0
		if brandSz.W > 0 {
			lead = brandSz.W + gap
		}
		w = max(page.W, 2*pad+lead+groupSz.W+gap+barW)
		h = barH + page.H
	}
	return s.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout arranges the chrome and the page area within r.
func (s *AppShell) Layout(r render.Rect) {
	s.SetBounds(r)
	s.syncChrome()
	s.barRect, s.railRect, s.sidebarRect = render.Rect{}, render.Rect{}, render.Rect{}
	switch s.Nav {
	case ShellTopTabs:
		s.layoutTopTabs(r)
	case ShellDrawer:
		s.layoutDrawerChrome(r)
	case ShellSidebar:
		s.layoutSidebar(r)
	case ShellSearchHeader:
		s.layoutSearchHeader(r)
	case ShellTopBar:
		s.layoutTopBarChrome(r)
	default:
		s.layoutRail(r)
	}
	s.stack.Layout(s.contentRect)
	s.layoutDrawerWidget()
	s.layoutBadges()
}

// syncChrome points the persistent chrome widgets at this Nav's mode: the
// drawer's variant, anchor, size and open state, and whether the destination
// group lives inside it.
func (s *AppShell) syncChrome() {
	if s.Nav == ShellDrawer {
		s.drawer.SetVariant(DrawerTemporary)
		s.drawer.Anchor = DrawerLeft
		s.drawer.Size = drawerChromeWidth()
		if !sameWidget(s.group.Parent(), s.drawer) {
			// Re-parent by hand rather than through RemoveChild: the drawer's
			// RemoveChild forwards to the page teardown, which would unmount
			// the group. A Nav switch only moves it.
			if sameWidget(s.group.Parent(), s) {
				// A Nav switch moves the group; detach it so it stays mounted.
				s.Base().DetachChild(s.group)
			}
			s.drawer.AddChild(s.group)
		}
		s.group.Vertical = true
		return
	}
	if !sameWidget(s.group.Parent(), s) {
		if sameWidget(s.group.Parent(), s.drawer) {
			// Moving the group back out of the drawer is not a discard.
			s.drawer.Base().DetachChild(s.group)
		}
		s.AddChild(s.group)
	}
	s.drawer.SetVariant(DrawerPermanent)
	s.drawer.Anchor = DrawerLeft
	s.drawer.Size = s.sidebarColumnWidth(max(s.Bounds().H, 1))
	if s.drawer.Open {
		s.drawer.Open = false
	}
}

// layoutDrawerWidget places the navigation drawer: permanent outside the
// Drawer chrome (the rail or sidebar column, whose destinations it holds),
// temporary and overlaid under it.
func (s *AppShell) layoutDrawerWidget() {
	b := s.Bounds()
	if s.Nav == ShellDrawer {
		if s.drawer.Open {
			// The panel opens under the bar, so the hamburger stays reachable
			// to close it; a shell too short for the destinations there raises
			// the panel over the bar rather than spill them out of it (a pick
			// still closes it). The side and foot insets keep the modal
			// drawer's cast shadow inside the shell's bounds.
			m := theme.Active().Tokens.Space(1)
			need := s.group.Measure(render.Constraints{MaxW: s.drawer.Size}).H
			top := max(b.Y+m, min(s.barRect.Bottom(), b.Bottom()-m-need))
			s.drawer.Layout(render.Rect{X: b.X + m, Y: top, W: s.drawer.Size, H: max(0, b.Bottom()-m-top)})
		} else {
			s.drawer.Layout(render.Rect{})
		}
		return
	}
	r := s.sidebarRect
	if r.IsEmpty() {
		r = s.railRect
	}
	if r.IsEmpty() {
		s.drawer.Layout(render.Rect{})
		return
	}
	s.drawer.Layout(r)
}

// layoutRail places the Rail chrome: the brand atop a left rail with the
// destinations under it, and a bar of header then actions over the content.
func (s *AppShell) layoutRail(r render.Rect) {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	railW := min(s.railColumnWidth(r.H), r.W)
	s.railRect = render.Rect{X: r.X, Y: r.Y, W: railW, H: r.H}

	brandSz := s.brand.Measure(render.Constraints{MaxW: max(0, railW-2*pad), MaxH: r.H})
	s.brand.Layout(render.Rect{X: r.X + pad, Y: r.Y + pad, W: max(0, railW-2*pad), H: brandSz.H})

	s.group.Vertical = true
	groupSz := s.group.Measure(render.Constraints{MaxW: max(0, railW-2*pad), MaxH: r.H})
	groupY := r.Y + pad + columnBrandBlock(brandSz)
	s.group.Layout(render.Rect{X: r.X + pad, Y: groupY, W: max(0, railW-2*pad), H: min(groupSz.H, max(0, r.H-pad-(groupY-r.Y)))})

	contentX := r.X + railW
	barH := s.barHeight(r.W-railW, false)
	s.barRect = render.Rect{X: contentX, Y: r.Y, W: r.W - railW, H: barH}
	s.layoutBar(s.barRect, pad, false, true, true)
	s.contentRect = shellRect(contentX, r.Y+barH, r.Right()-contentX, r.H-barH)
}

// layoutTopTabs places the Top Tabs chrome: one bar of brand, header and
// actions above a horizontal tab strip, with the pages under both.
func (s *AppShell) layoutTopTabs(r render.Rect) {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	barH := s.barHeight(r.W, true)
	s.barRect = render.Rect{X: r.X, Y: r.Y, W: r.W, H: barH}
	s.layoutBar(s.barRect, pad, true, true, true)

	s.group.Vertical = false
	groupSz := s.group.Measure(render.Constraints{MaxW: r.W - 2*pad, MaxH: r.H})
	s.group.Layout(render.Rect{X: r.X + pad, Y: r.Y + barH, W: r.W - 2*pad, H: groupSz.H})

	s.contentRect = shellRect(r.X, r.Y+barH+groupSz.H, r.W, r.H-barH-groupSz.H)
}

// layoutDrawerChrome places the Drawer chrome: one top bar of a hamburger,
// brand, header and actions; the destinations live in the temporary drawer.
func (s *AppShell) layoutDrawerChrome(r render.Rect) {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	gap := tk.Space(theme.GapUnitDefault)
	barH := s.chromeBarHeight(r.W)
	s.barRect = render.Rect{X: r.X, Y: r.Y, W: r.W, H: barH}

	menuSz := s.menuBtn.Measure(render.Constraints{MaxH: barH})
	s.menuBtn.Layout(render.Rect{X: r.X + pad, Y: r.Y + (barH-menuSz.H)/2, W: menuSz.W, H: menuSz.H})

	areasX := r.X + pad + menuSz.W + gap
	areasW := max(0, r.W-areasX-pad)
	s.layoutBar(render.Rect{X: areasX, Y: r.Y + pad, W: areasW, H: barH - 2*pad}, 0, true, true, true)

	s.contentRect = shellRect(r.X, r.Y+barH, r.W, r.H-barH)
}

// layoutSidebar places the Sidebar chrome: the brand atop a permanent labelled
// sidebar with the destinations under it, and a bar of header then actions over
// the content.
func (s *AppShell) layoutSidebar(r render.Rect) {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	sideW := min(s.sidebarColumnWidth(r.H), r.W)
	s.sidebarRect = render.Rect{X: r.X, Y: r.Y, W: sideW, H: r.H}

	brandSz := s.brand.Measure(render.Constraints{MaxW: max(0, sideW-2*pad), MaxH: r.H})
	s.brand.Layout(render.Rect{X: r.X + pad, Y: r.Y + pad, W: max(0, sideW-2*pad), H: brandSz.H})

	s.group.Vertical = true
	groupSz := s.group.Measure(render.Constraints{MaxW: max(0, sideW-2*pad), MaxH: r.H})
	groupY := r.Y + pad + columnBrandBlock(brandSz)
	s.group.Layout(render.Rect{X: r.X + pad, Y: groupY, W: max(0, sideW-2*pad), H: min(groupSz.H, max(0, r.H-pad-(groupY-r.Y)))})

	contentX := r.X + sideW
	barH := s.barHeight(r.W-sideW, false)
	s.barRect = render.Rect{X: contentX, Y: r.Y, W: r.W - sideW, H: barH}
	s.layoutBar(s.barRect, pad, false, true, true)
	s.contentRect = shellRect(contentX, r.Y+barH, r.Right()-contentX, r.H-barH)
}

// layoutSearchHeader places the Search Header chrome: brand, header and
// actions in the search bar, the pages switching underneath it. The page
// switcher is centred under the bar, where Top Tabs runs its strip from the
// left edge, so the two chromes differ even with no search field in Header.
func (s *AppShell) layoutSearchHeader(r render.Rect) {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	barH := s.chromeBarHeight(r.W)
	s.barRect = render.Rect{X: r.X, Y: r.Y, W: r.W, H: barH}
	s.layoutBar(s.barRect, pad, true, true, true)

	s.group.Vertical = false
	avail := max(0, r.W-2*pad)
	groupSz := s.group.Measure(render.Constraints{MaxW: avail, MaxH: r.H})
	groupW := min(groupSz.W, avail)
	s.group.Layout(render.Rect{X: r.X + (r.W-groupW)/2, Y: r.Y + barH, W: groupW, H: groupSz.H})

	s.contentRect = shellRect(r.X, r.Y+barH+groupSz.H, r.W, r.H-barH-groupSz.H)
}

// layoutTopBarChrome places the Top Bar chrome: brand, the inline page
// buttons, header and actions in one bar.
func (s *AppShell) layoutTopBarChrome(r render.Rect) {
	tk := theme.Active().Tokens
	pad := tk.Space(theme.InsetUnitSm)
	gap := tk.Space(theme.GapUnitDefault)
	barH := s.chromeBarHeight(r.W)
	s.barRect = render.Rect{X: r.X, Y: r.Y, W: r.W, H: barH}
	innerH := max(0, barH-2*pad)

	brandSz := s.brand.Measure(render.Constraints{MaxH: innerH})
	brandH := min(brandSz.H, innerH)
	s.brand.Layout(render.Rect{X: r.X + pad, Y: r.Y + (barH-brandH)/2, W: brandSz.W, H: brandH})
	groupX := r.X + pad
	if brandSz.W > 0 {
		groupX += brandSz.W + gap
	}

	// A shell narrower than its natural width squeezes the page buttons before
	// the actions, which stay on screen.
	avail := r.Right() - pad - groupX
	if w := s.actions.Measure(render.Constraints{MaxH: innerH}).W; w > 0 {
		avail -= w + gap
	}
	s.group.Vertical = false
	groupSz := s.group.Measure(render.Constraints{MaxH: innerH})
	groupW := max(0, min(groupSz.W, avail))
	s.group.Layout(render.Rect{X: groupX, Y: r.Y + (barH-groupSz.H)/2, W: groupW, H: groupSz.H})

	areasX := groupX + groupW + gap
	areasW := max(0, r.Right()-pad-areasX)
	s.layoutBar(render.Rect{X: areasX, Y: r.Y + pad, W: areasW, H: innerH}, 0, false, true, true)

	s.contentRect = shellRect(r.X, r.Y+barH, r.W, r.H-barH)
}

// layoutBar places the enabled areas in one row inside bar, inset by pad:
// the brand at the left, the actions pinned right, the header between. Each
// area is centred on the row at its natural height, and an empty one takes
// neither width nor gap. A bar with no room parks its areas at empty rects, so
// none keeps the bounds of an earlier layout.
func (s *AppShell) layoutBar(bar render.Rect, pad int, withBrand, withHeader, withActions bool) {
	tk := theme.Active().Tokens
	gap := tk.Space(theme.GapUnitDefault)
	if pad > 0 {
		bar = render.Rect{X: bar.X + pad, Y: bar.Y + pad, W: max(0, bar.W-2*pad), H: max(0, bar.H-2*pad)}
	}
	place := func(a *Container, x, w, h int) {
		if bar.W <= 0 || bar.H <= 0 {
			a.Layout(render.Rect{})
			return
		}
		h = min(h, bar.H)
		a.Layout(render.Rect{X: x, Y: bar.Y + (bar.H-h)/2, W: w, H: h})
	}
	c := render.Constraints{MaxW: max(0, bar.W), MaxH: max(0, bar.H)}
	x := bar.X
	if withBrand {
		sz := s.brand.Measure(c)
		place(s.brand, x, sz.W, sz.H)
		if sz.W > 0 {
			x += sz.W + gap
		}
	}
	right := bar.Right()
	if withActions {
		sz := s.actions.Measure(c)
		right -= sz.W
		place(s.actions, right, sz.W, sz.H)
		if sz.W > 0 {
			right -= gap
		}
	}
	if withHeader {
		w := max(0, right-x)
		place(s.header, x, w, s.header.Measure(render.Constraints{MaxW: w, MaxH: c.MaxH}).H)
	}
}

// layoutBadges positions each page's badge at the right end of its destination,
// vertically centred, so the badge reads as a subscript on the entry. It runs
// after the drawer, and a destination that is not on screen (the closed drawer
// under the Drawer chrome) parks its badge at an empty rect: a badge keeps the
// bounds it was last laid out at, so leaving it alone would paint it over the
// page after the drawer closes.
func (s *AppShell) layoutBadges() {
	for i, b := range s.badges {
		if b == nil {
			continue
		}
		sz := b.NaturalSize()
		bb := s.DestinationBounds(i)
		if sz.W <= 0 || sz.H <= 0 || bb.IsEmpty() {
			b.Layout(render.Rect{})
			continue
		}
		b.Layout(render.Rect{
			X: bb.Right() - sz.W,
			Y: bb.Y + (bb.H-sz.H)/2,
			W: sz.W, H: sz.H,
		})
	}
}

// Draw paints the chrome (rail or sidebar column, bar, destinations, drawer),
// then the active page.
func (s *AppShell) Draw(surf canvas.Surface) {
	s.paintChrome(surf)
	if w := s.content(); w != nil {
		w.Draw(surf)
	}
	if s.Nav == ShellDrawer && s.drawer.Open {
		s.drawer.Draw(surf)
	}
	for _, b := range s.badges {
		if b != nil {
			b.Draw(surf)
		}
	}
}

// paintChrome fills the rail/sidebar column and the bar, then draws the
// widgets that live in them.
func (s *AppShell) paintChrome(surf canvas.Surface) {
	tok := theme.Active().Tokens
	for _, r := range []render.Rect{s.railRect, s.sidebarRect, s.barRect} {
		if r.IsEmpty() {
			continue
		}
		surf.FillRect(rectToImage(r), tok.SurfaceLow)
	}
	if s.Nav != ShellDrawer {
		s.group.Draw(surf)
	}
	s.brand.Draw(surf)
	s.header.Draw(surf)
	s.actions.Draw(surf)
	if s.Nav == ShellDrawer {
		s.menuBtn.Draw(surf)
	}
}

// Children exposes the chrome's live widgets plus the active page, so the
// dispatcher routes events to what is on screen. Hit-testing walks the slice
// from the end, so the last entry wins where two overlap: an open Drawer
// chrome's drawer is listed after the page, since its destinations sit over
// the content and must take the clicks there.
func (s *AppShell) Children() []core.Widget {
	out := []core.Widget{s.brand, s.header, s.actions}
	switch s.Nav {
	case ShellDrawer:
		out = append(out, s.menuBtn)
	default:
		out = append(out, s.group)
	}
	if w := s.content(); w != nil {
		out = append(out, w)
	}
	if s.Nav == ShellDrawer && s.drawer.Open {
		// The drawer holds the destination group; listing it (rather than the
		// group alone) puts the whole panel above the page.
		out = append(out, s.drawer)
	}
	return out
}

// AllChildren returns every child the shell owns, inactive pages and the
// closed drawer's contents included, so core.FindByID resolves a widget on a
// page that is not shown.
func (s *AppShell) AllChildren() []core.Widget {
	out := []core.Widget{s.brand, s.header, s.actions, s.group, s.menuBtn, s.drawer, s.stack}
	return out
}

// syncEntries rebuilds the destination group from the pages: one button per
// page, labelled and iconed. It is the single place the chrome learns the page
// list, so a title or icon change reuses it.
func (s *AppShell) syncEntries() {
	for i, p := range s.pages {
		if i < len(s.entries) {
			if btn := s.group.Button(s.entries[i]); btn != nil {
				btn.Text = p.title
				if p.icon != "" {
					btn.SetStartIcon(p.icon)
				}
				continue
			}
		}
		btn := s.group.AddButton(s.ID()+"-dest-"+strconv.Itoa(i), p.title)
		if btn != nil && p.icon != "" {
			btn.SetStartIcon(p.icon)
		}
		if btn != nil {
			btn.SubscribeClicked(s.closeDrawer)
		}
		s.entries = append(s.entries, s.group.Len()-1)
	}
}

// AddPage appends a page and returns its index. The chrome gains a destination
// entry labelled title (with icon) in the same call. The first page added
// becomes active.
func (s *AppShell) AddPage(title, icon string, content core.Widget) int {
	s.pages = append(s.pages, shellPage{title: title, icon: icon, content: content})
	s.badges = append(s.badges, nil)
	idx := len(s.pages) - 1
	s.syncEntries()
	s.stack.AddPage(content)
	if idx == 0 {
		s.active = 0
		s.group.Select(s.entries[0])
		if content != nil {
			core.FireAppear(content)
		}
	}
	s.relayout()
	s.Repaint()
	return idx
}

// PageCount returns the number of pages.
func (s *AppShell) PageCount() int { return len(s.pages) }

// PageAt returns the content widget of page i, or nil when i is out of range.
func (s *AppShell) PageAt(i int) core.Widget {
	if i < 0 || i >= len(s.pages) {
		return nil
	}
	return s.pages[i].content
}

// Active returns the index of the shown page, or -1 when there are none.
func (s *AppShell) Active() int {
	if len(s.pages) == 0 {
		return -1
	}
	return s.active
}

// Select shows page i, publishing through SubscribePageChanged once when it
// actually changes. Out of range and the already-active index are no-ops.
func (s *AppShell) Select(i int) {
	if i < 0 || i >= len(s.pages) || i == s.active {
		return
	}
	s.inSelect = true
	s.stack.Select(i)
	s.inSelect = false
	s.showPage(i)
	s.pageChanged.Publish(i)
}

// onStackPageChanged keeps the shell's index in step when the page stack is
// switched directly (a Reveal reaching the stack). A select the shell itself
// drove is already reported by Select, so it is skipped.
func (s *AppShell) onStackPageChanged(i int) {
	if s.inSelect || i == s.active {
		return
	}
	s.showPage(i)
	s.pageChanged.Publish(i)
}

// showPage points the chrome, the badge field and the paint state at page i.
func (s *AppShell) showPage(i int) {
	s.active = i
	if i < len(s.entries) {
		s.group.Select(s.entries[i])
	}
	s.PageBadgeCount = s.PageBadgeCountAt(i)
	s.Repaint()
}

// SetPageTitle renames page i's destination. Out of range is a no-op.
func (s *AppShell) SetPageTitle(i int, title string) {
	if i < 0 || i >= len(s.pages) {
		return
	}
	s.pages[i].title = title
	if btn := s.group.Button(s.entries[i]); btn != nil {
		btn.Text = title
		btn.Repaint()
	}
	s.Repaint()
}

// SetPageIcon sets page i's destination icon. Out of range is a no-op.
func (s *AppShell) SetPageIcon(i int, icon string) {
	if i < 0 || i >= len(s.pages) {
		return
	}
	s.pages[i].icon = icon
	if btn := s.group.Button(s.entries[i]); btn != nil {
		btn.SetStartIcon(icon)
	}
	s.Repaint()
}

// SubscribePageChanged registers fn for active-page changes and returns its
// unsubscribe handle.
func (s *AppShell) SubscribePageChanged(fn func(int)) func() {
	return s.pageChanged.Subscribe(fn)
}

// SetPageBadgeCount shows a count badge on page i's destination (n > 0) or
// removes it (n <= 0), mirroring TabView.SetTabBadgeCount: an existing count
// badge updates in place, and an out-of-range index is a no-op. The badge
// rides the page, so it survives a Nav switch.
func (s *AppShell) SetPageBadgeCount(i, n int) {
	if i < 0 || i >= len(s.pages) {
		return
	}
	if n <= 0 {
		s.badges[i] = nil
	} else if b := s.badges[i]; b != nil && b.Variant == BadgeCount {
		b.SetCount(n)
	} else {
		b := NewBadge(s.ID() + "-badge-" + strconv.Itoa(i))
		b.SetCount(n)
		s.badges[i] = b
	}
	if i == s.active {
		s.PageBadgeCount = s.PageBadgeCountAt(i)
	}
	s.layoutBadges()
	s.Repaint()
}

// PageBadgeCountAt returns page i's destination count, 0 when it has no badge
// or i is out of range.
func (s *AppShell) PageBadgeCountAt(i int) int {
	b := s.PageBadge(i)
	if b == nil || b.Variant != BadgeCount {
		return 0
	}
	return b.Count
}

// SetPageBadgeCountField is the save access for the PageBadgeCount field: it
// writes the count onto the active page's destination, like SetPageBadgeCount,
// and keeps the field in step.
func (s *AppShell) SetPageBadgeCountField(n int) {
	s.PageBadgeCount = n
	if len(s.pages) > 0 {
		s.SetPageBadgeCount(s.active, n)
		s.PageBadgeCount = n
	}
	s.Repaint()
}

// RevealChild implements core.Revealer: it selects the page holding child and,
// under Drawer, opens the drawer. It reports false when child belongs to no
// page.
func (s *AppShell) RevealChild(child core.Widget) bool {
	if child == nil {
		return false
	}
	for i, p := range s.pages {
		if p.content == nil {
			continue
		}
		if isWithin(child, p.content) {
			s.Select(i)
			s.revealChrome()
			return true
		}
	}
	// The page stack is on the path: the stack selects the page itself, so
	// the shell only has to open whatever chrome keeps shut.
	if child == core.Widget(s.stack) || isWithin(child, s.stack) {
		s.revealChrome()
		return true
	}
	return false
}

// revealChrome opens the navigation drawer under the Drawer chrome. It moves
// the destination group into the drawer first, when a Nav switch has not been
// laid out yet, so the reveal reaches a group the drawer actually holds.
func (s *AppShell) revealChrome() {
	if s.Nav != ShellDrawer {
		return
	}
	s.syncChrome()
	s.drawer.RevealChild(s.group)
}

// isWithin reports whether w is root or sits in root's subtree.
func isWithin(w, root core.Widget) bool {
	if w == nil || root == nil {
		return false
	}
	for cur := w; cur != nil; cur = cur.Parent() {
		if cur == root {
			return true
		}
	}
	return false
}

// relayout runs Layout again at the current bounds, so a structural change
// shows at once.
func (s *AppShell) relayout() {
	if b := s.Bounds(); !b.IsEmpty() {
		s.Layout(b)
	}
}

// SetNav switches the chrome, keeping every page (same widget instances), the
// active index and the three areas' contents. It publishes nothing through
// SubscribePageChanged.
func (s *AppShell) SetNav(v ShellNav) {
	if v == s.Nav {
		return
	}
	s.Nav = v
	s.relayout()
	s.Repaint()
}

// NavOf reports the chrome the shell shows.
func (s *AppShell) NavOf() ShellNav { return s.Nav }

var _ core.Revealer = (*AppShell)(nil)

// rectToImage converts a render.Rect to the image.Rectangle the surface fill
// takes.
func rectToImage(r render.Rect) image.Rectangle {
	return image.Rect(r.X, r.Y, r.Right(), r.Bottom())
}

// shellRect clamps a rect to non-negative extents, so a shell squeezed smaller
// than its chrome reports empty slots instead of negative ones.
func shellRect(x, y, w, h int) render.Rect {
	return render.Rect{X: x, Y: y, W: max(0, w), H: max(0, h)}
}
