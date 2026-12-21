package inputs_test

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// allShellNavs is the six chrome values in declaration order.
var allShellNavs = []inputs.ShellNav{
	inputs.ShellRail,
	inputs.ShellTopTabs,
	inputs.ShellDrawer,
	inputs.ShellSidebar,
	inputs.ShellSearchHeader,
	inputs.ShellTopBar,
}

// shellPage builds a page body: a plain container holding a label with a
// fixed id, so a test can find it by id.
func shellPage(id, text string) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetLayout(layout.NewVerticalLayout(0))
	c.AddChild(inputs.NewLabel(id+"-lbl", text))
	return c
}

// newThreePageShell builds a shell with three pages and one child in each of
// the three areas, laid out at a fixed size.
func newThreePageShell(t *testing.T, nav inputs.ShellNav) *inputs.AppShell {
	t.Helper()
	sh := inputs.NewAppShell("shell")
	sh.AddPage("Home", "home", shellPage("p0", "Home"))
	sh.AddPage("Inbox", "inbox", shellPage("p1", "Inbox"))
	sh.AddPage("Settings", "settings", shellPage("p2", "Settings"))
	sh.Brand().AddChild(inputs.NewLabel("brand-lbl", "glimmer"))
	sh.Header().AddChild(inputs.NewLabel("header-lbl", "Workspace"))
	sh.Actions().AddChild(inputs.NewButton("act-btn", "Sign in"))
	sh.SetNav(nav)
	if nav == inputs.ShellDrawer {
		// The destinations live in the drawer, which starts closed.
		sh.ToggleDrawer()
	}
	sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
	return sh
}

// TestAppShellIsPageHost asserts the shell is a nav.PageHost and that a router
// over it resolves #/<page>/<widget> to a widget on an inactive page.
func TestAppShellIsPageHost(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellRail)
	var host nav.PageHost = sh
	if got := host.PageCount(); got != 3 {
		t.Fatalf("PageCount() = %d, want 3", got)
	}
	if _, ok := host.PageAt(0).(*inputs.Container); !ok {
		t.Fatalf("PageAt(0) = %T, want the page container", host.PageAt(0))
	}
	if host.Active() != 0 {
		t.Fatalf("Active() = %d, want 0", host.Active())
	}

	r := nav.New(sh)
	if err := r.Go("#/p2/p2-lbl"); err != nil {
		t.Fatalf(`Go("#/p2/p2-lbl"): %v`, err)
	}
	if got := sh.Active(); got != 2 {
		t.Errorf("Active() after routing to page 2 = %d, want 2", got)
	}
	if got := sh.PageAt(2).ID(); got != "p2" {
		t.Errorf("PageAt(2).ID() = %q, want p2", got)
	}
	if w := core.FindByID(sh.PageAt(2), "p2-lbl"); w == nil {
		t.Error("p2-lbl not found on page 2 after routing")
	}
	// An unknown widget changes nothing.
	if err := r.Go("#/p1/nope"); err == nil {
		t.Error("Go to an unknown widget returned nil, want an error")
	}
	if got := sh.Active(); got != 2 {
		t.Errorf("Active() after a failed navigation = %d, want 2 (unchanged)", got)
	}
}

// TestAppShellVariantSwitchKeepsPages: for every pair of the six variants,
// switching keeps page instances, the active index and area children, and
// fires page-changed zero times.
func TestAppShellVariantSwitchKeepsPages(t *testing.T) {
	for _, from := range allShellNavs {
		for _, to := range allShellNavs {
			if from == to {
				continue
			}
			t.Run(from.String()+"_to_"+to.String(), func(t *testing.T) {
				sh := newThreePageShell(t, from)
				sh.Select(1)
				pages := []core.Widget{sh.PageAt(0), sh.PageAt(1), sh.PageAt(2)}
				brand := sh.Brand().Children()
				header := sh.Header().Children()
				actions := sh.Actions().Children()

				fired := 0
				unsub := sh.SubscribePageChanged(func(int) { fired++ })
				defer unsub()

				sh.SetNav(to)
				sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})

				if fired != 0 {
					t.Errorf("page-changed fired %d times on a Nav switch, want 0", fired)
				}
				if got := sh.Active(); got != 1 {
					t.Errorf("Active() = %d after switch, want 1", got)
				}
				for i, want := range pages {
					if got := sh.PageAt(i); got != want {
						t.Errorf("PageAt(%d) = %p after switch, want the same instance %p", i, got, want)
					}
				}
				for _, c := range []struct {
					name string
					got  []core.Widget
					want []core.Widget
				}{
					{"Brand", sh.Brand().Children(), brand},
					{"Header", sh.Header().Children(), header},
					{"Actions", sh.Actions().Children(), actions},
				} {
					if len(c.got) != len(c.want) {
						t.Errorf("%s has %d children after switch, want %d", c.name, len(c.got), len(c.want))
						continue
					}
					for i := range c.want {
						if c.got[i] != c.want[i] {
							t.Errorf("%s child %d changed on switch", c.name, i)
						}
					}
				}
				if got := sh.NavOf(); got != to {
					t.Errorf("NavOf() = %v, want %v", got, to)
				}
			})
		}
	}
}

// TestAppShellAreaPlacement: for each variant, Brand/Header/Actions bounds sit
// where the placement list says.
func TestAppShellAreaPlacement(t *testing.T) {
	const w, h = 720, 460
	for _, v := range allShellNavs {
		t.Run(v.String(), func(t *testing.T) {
			sh := newThreePageShell(t, v)
			sh.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
			brand := sh.Brand().Bounds()
			header := sh.Header().Bounds()
			actions := sh.Actions().Bounds()
			dest0 := sh.DestinationBounds(0)
			page := sh.PageAt(0).Bounds()

			if brand.IsEmpty() || header.IsEmpty() || actions.IsEmpty() {
				t.Fatalf("an area is empty: brand=%v header=%v actions=%v", brand, header, actions)
			}
			if dest0.IsEmpty() {
				t.Fatal("destination 0 has no bounds")
			}
			switch v {
			case inputs.ShellRail:
				// Brand at the top of the rail, above the destinations.
				if brand.Y >= dest0.Y {
					t.Errorf("Rail: brand.Y %d not above destination.Y %d", brand.Y, dest0.Y)
				}
				// Header then Actions in a bar over the content, right of the rail.
				if header.X <= dest0.Right() {
					t.Errorf("Rail: header.X %d not right of the rail (%d)", header.X, dest0.Right())
				}
				if actions.X < header.Right() {
					t.Errorf("Rail: actions.X %d not right of header (%d)", actions.X, header.Right())
				}
				if header.Y >= page.Y {
					t.Errorf("Rail: header.Y %d not above the page %d", header.Y, page.Y)
				}
			case inputs.ShellTopTabs:
				// One bar of brand, header and actions above the tab strip.
				if !(brand.X < header.X && header.X < actions.X) {
					t.Errorf("Top Tabs: areas not left to right: brand=%v header=%v actions=%v", brand, header, actions)
				}
				if brand.Bottom() > dest0.Y {
					t.Errorf("Top Tabs: bar bottom %d not above the tab strip %d", brand.Bottom(), dest0.Y)
				}
			case inputs.ShellDrawer:
				// One top bar of hamburger, brand, header, actions.
				menu := core.FindByID(sh, "shell-menu")
				if menu == nil {
					t.Fatal("Drawer: hamburger shell-menu not found")
				}
				mb := menu.Bounds()
				if mb.IsEmpty() {
					t.Fatal("Drawer: hamburger has no bounds")
				}
				if !(mb.X < brand.X && brand.X < header.X && header.X < actions.X) {
					t.Errorf("Drawer: not hamburger, brand, header, actions: menu=%v brand=%v header=%v actions=%v", mb, brand, header, actions)
				}
			case inputs.ShellSidebar:
				// Brand at the top of the sidebar, above the destinations.
				if brand.Y >= dest0.Y {
					t.Errorf("Sidebar: brand.Y %d not above destination.Y %d", brand.Y, dest0.Y)
				}
				if !sh.DrawerOpen() {
					t.Log("sidebar drawer rests closed (permanent)")
				}
				// Header and actions in a bar over the content.
				if header.X <= dest0.Right() {
					t.Errorf("Sidebar: header.X %d not right of the sidebar (%d)", header.X, dest0.Right())
				}
				if header.Y >= page.Y {
					t.Errorf("Sidebar: header.Y %d not above the page %d", header.Y, page.Y)
				}
			case inputs.ShellSearchHeader:
				// Brand, header, actions in the search bar; pages under it.
				if !(brand.X < header.X && header.X < actions.X) {
					t.Errorf("Search Header: areas not left to right: brand=%v header=%v actions=%v", brand, header, actions)
				}
				if actions.Bottom() > page.Y {
					t.Errorf("Search Header: bar bottom %d not above the page %d", actions.Bottom(), page.Y)
				}
			case inputs.ShellTopBar:
				// Brand, inline page buttons, header, actions in one bar.
				if !(brand.X < dest0.X && dest0.X < header.X && header.X < actions.X) {
					t.Errorf("Top Bar: not brand, pages, header, actions: brand=%v dest0=%v header=%v actions=%v", brand, dest0, header, actions)
				}
			}
		})
	}
}

// TestAppShellSelectPublishesOnce: Select(i) publishes exactly once; out of
// range and already-active are no-ops.
func TestAppShellSelectPublishesOnce(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellRail)
	var got []int
	sh.SubscribePageChanged(func(i int) { got = append(got, i) })

	sh.Select(1)
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("Select(1) published %v, want one publish of 1", got)
	}
	sh.Select(1)
	if len(got) != 1 {
		t.Errorf("Select on the active page published again: %v", got)
	}
	sh.Select(-1)
	sh.Select(3)
	if len(got) != 1 {
		t.Errorf("out-of-range Select published: %v", got)
	}
	sh.Select(0)
	if len(got) != 2 || got[1] != 0 {
		t.Errorf("after Select(0): %v, want [1 0]", got)
	}
}

// TestAppShellRevealOpensDrawer: under Drawer, revealing a child on an
// inactive page opens the drawer and selects the page.
func TestAppShellRevealOpensDrawer(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellDrawer)
	sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
	sh.ToggleDrawer() // close it: the drawer variant starts open in the helper
	sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
	if sh.DrawerOpen() {
		t.Fatal("drawer starts open, want closed")
	}
	target := core.FindByID(sh.PageAt(2), "p2-lbl")
	if target == nil {
		t.Fatal("p2-lbl not found on page 2")
	}
	var changed []int
	sh.SubscribePageChanged(func(i int) { changed = append(changed, i) })
	if !sh.RevealChild(target) {
		t.Fatal("RevealChild(settings-lbl) = false, want true")
	}
	if !sh.DrawerOpen() {
		t.Error("drawer not open after revealing a child under Drawer")
	}
	if got := sh.Active(); got != 2 {
		t.Errorf("Active() = %d after reveal, want 2", got)
	}
	if len(changed) != 1 || changed[0] != 2 {
		t.Errorf("page-changed = %v, want one publish of 2", changed)
	}
	if sh.RevealChild(nil) {
		t.Error("RevealChild(nil) = true, want false")
	}
	if sh.RevealChild(inputs.NewLabel("outsider", "x")) {
		t.Error("RevealChild(outsider) = true, want false")
	}
}

// TestAppShellPageBadgeCount: a page's badge set through the setter and
// through the PageBadgeCount field shows on that page's destination under
// every variant, stays inside it across a variant switch, and (under Drawer)
// follows the drawer open and closed.
func TestAppShellPageBadgeCount(t *testing.T) {
	for _, v := range allShellNavs {
		t.Run(v.String(), func(t *testing.T) {
			sh := newThreePageShell(t, v)
			// The field writes the active page's destination, so page 1 must be
			// active for both writes to land on the same badge.
			sh.Select(1)

			// check asserts the badge sits inside its destination's slot.
			check := func(when string) {
				t.Helper()
				db := sh.DestinationBounds(1)
				if db.IsEmpty() {
					t.Fatalf("%s: destination 1 has no bounds", when)
				}
				bb := sh.PageBadge(1).Bounds()
				if bb.IsEmpty() || !db.ContainsRect(bb) {
					t.Errorf("%s: badge %v not inside destination 1 %v", when, bb, db)
				}
			}

			sh.SetPageBadgeCount(1, 7)
			if got := sh.PageBadgeCountAt(1); got != 7 {
				t.Errorf("PageBadgeCountAt(1) = %d after SetPageBadgeCount, want 7", got)
			}
			if sh.PageBadge(1) == nil {
				t.Error("PageBadge(1) = nil after SetPageBadgeCount")
			}
			if got := sh.PageBadgeCount; got != 7 {
				t.Errorf("PageBadgeCount field = %d, want 7 (the active page's)", got)
			}
			check("after SetPageBadgeCount")

			// Through the field's save access (what a binding writes).
			sh.SetPageBadgeCountField(4)
			if got := sh.PageBadgeCountAt(1); got != 4 {
				t.Errorf("PageBadgeCountAt(1) = %d after the field write, want 4", got)
			}
			if got := sh.PageBadgeCount; got != 4 {
				t.Errorf("PageBadgeCount = %d after the field write, want 4", got)
			}
			check("after the field write")

			// A Nav switch keeps the count with its page, and re-places the
			// badge inside the new chrome's destination.
			sh.SetNav(inputs.ShellTopTabs)
			sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
			if got := sh.PageBadgeCountAt(1); got != 4 {
				t.Errorf("PageBadgeCountAt(1) = %d after the Nav switch, want 4", got)
			}
			check("after the Nav switch")

			if v == inputs.ShellDrawer {
				// Back under Drawer (the switch above may have closed it).
				sh.SetNav(inputs.ShellDrawer)
				if !sh.DrawerOpen() {
					sh.ToggleDrawer()
				}
				sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
				check("with the drawer open")
				// With the drawer closed its destinations are off screen, so
				// the badge must not stay laid out over the page.
				sh.ToggleDrawer()
				sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
				if bb := sh.PageBadge(1).Bounds(); !bb.IsEmpty() {
					t.Errorf("badge %v still laid out with the drawer closed", bb)
				}
				// Re-opening it places the badge again in one Layout.
				sh.ToggleDrawer()
				sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
				check("after re-opening the drawer")
			}

			// n <= 0 clears it.
			sh.SetPageBadgeCount(1, 0)
			if got := sh.PageBadgeCountAt(1); got != 0 {
				t.Errorf("PageBadgeCountAt(1) = %d after clearing, want 0", got)
			}
			// Out of range is a no-op.
			sh.SetPageBadgeCount(9, 3)
			if got := sh.PageBadgeCountAt(9); got != 0 {
				t.Errorf("PageBadgeCountAt(9) = %d, want 0", got)
			}
		})
	}
}

// TestAppShellPageAccessors: titles and icons are page-addressed and read back
// from the destination entry.
func TestAppShellPageAccessors(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellRail)
	sh.SetPageTitle(1, "Mail")
	sh.SetPageIcon(1, "mail")
	if btn := core.FindByID(sh, "shell-nav"); btn == nil {
		t.Fatal("destination group shell-nav not found")
	}
	dest := core.FindByID(sh, "shell-dest-1")
	if dest == nil {
		t.Fatal("destination entry shell-dest-1 not found")
	}
	if b, ok := dest.(*inputs.Button); ok {
		if b.Text != "Mail" {
			t.Errorf("destination 1 text = %q, want Mail", b.Text)
		}
		if b.Label.IconName != "mail" {
			t.Errorf("destination 1 icon = %q, want mail", b.Label.IconName)
		}
	} else {
		t.Errorf("destination entry = %T, want *inputs.Button", dest)
	}
	if got := sh.PageAt(1).ID(); got != "p1" {
		t.Errorf("PageAt(1).ID() = %q, want p1", got)
	}
	sh.SetPageTitle(9, "x")
	sh.SetPageIcon(-1, "x")
}

// TestAppShellVariantNames: the enum names its six variants in order.
func TestAppShellVariantNames(t *testing.T) {
	want := []string{"Rail", "Top Tabs", "Drawer", "Sidebar", "Search Header", "Top Bar"}
	for i, v := range allShellNavs {
		if got := v.String(); got != want[i] {
			t.Errorf("ShellNav(%d).String() = %q, want %q", i, got, want[i])
		}
	}
}

// TestAppShellSpacerDoesNotShiftPages: a spacer entry added to the destination
// group leaves page indices alone.
func TestAppShellSpacerDoesNotShiftPages(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellRail)
	grp, ok := core.FindByID(sh, "shell-nav").(*inputs.ButtonGroup)
	if !ok {
		t.Fatal("shell-nav is not a ButtonGroup")
	}
	before := []core.Widget{sh.PageAt(0), sh.PageAt(1), sh.PageAt(2)}
	grp.AddSpacer()
	sh.Layout(render.Rect{X: 0, Y: 0, W: 720, H: 460})
	if got := sh.PageCount(); got != 3 {
		t.Errorf("PageCount() = %d after a spacer, want 3", got)
	}
	for i, want := range before {
		if got := sh.PageAt(i); got != want {
			t.Errorf("PageAt(%d) shifted after a spacer", i)
		}
	}
	var got []int
	sh.SubscribePageChanged(func(i int) { got = append(got, i) })
	sh.Select(2)
	if sh.Active() != 2 || len(got) != 1 || got[0] != 2 {
		t.Errorf("Select(2) after a spacer: Active=%d publishes=%v, want 2 and [2]", sh.Active(), got)
	}
}

// TestAppShellCatalogVariants: catalog.Variants("AppShell") lists the six
// chrome names, each applying its ShellNav value through the Nav field.
func TestAppShellCatalogVariants(t *testing.T) {
	got := catalog.Variants("AppShell")
	want := []string{"Drawer", "Rail", "Search Header", "Sidebar", "Top Bar", "Top Tabs"}
	if len(got) != len(want) {
		t.Fatalf("catalog.Variants(\"AppShell\") = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("catalog.Variants(\"AppShell\")[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	for _, v := range allShellNavs {
		w := inputs.NewAppShell("s")
		if err := catalog.ApplyVariant(w, "AppShell", v.String()); err != nil {
			t.Errorf("ApplyVariant(%q): %v", v.String(), err)
		}
		if got := w.NavOf(); got != v {
			t.Errorf("after ApplyVariant(%q) NavOf() = %v", v.String(), got)
		}
	}
}

// TestAppShellDrawerHamburgerToggles: under Drawer the hamburger opens and
// closes the navigation drawer.
func TestAppShellDrawerHamburgerToggles(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellDrawer)
	sh.ToggleDrawer() // close it again: the helper opened it
	if sh.DrawerOpen() {
		t.Fatal("drawer open after toggle, want closed")
	}
	menu, ok := core.FindByID(sh, "shell-menu").(*inputs.Button)
	if !ok {
		t.Fatal("hamburger shell-menu not found")
	}
	menu.TriggerClick()
	if !sh.DrawerOpen() {
		t.Error("hamburger click did not open the drawer")
	}
	menu.TriggerClick()
	if sh.DrawerOpen() {
		t.Error("second hamburger click did not close the drawer")
	}
}

// TestAppShellDestinationClickSelects: clicking a page's destination selects
// that page, and the page-changed signal fires once.
func TestAppShellDestinationClickSelects(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellRail)
	var got []int
	sh.SubscribePageChanged(func(i int) { got = append(got, i) })
	grp := core.FindByID(sh, "shell-nav").(*inputs.ButtonGroup)
	grp.Button(sh.PageCount() - 1).TriggerClick()
	if active := sh.Active(); active != 2 {
		t.Errorf("Active() = %d after clicking destination 2, want 2", active)
	}
	if len(got) != 1 || got[0] != 2 {
		t.Errorf("page-changed = %v, want one publish of 2", got)
	}
}

// TestAppShellOpenDrawerHitTestsDestinations: under Drawer, with the drawer
// open, a click inside each destination resolves to that destination rather
// than to the page painted under it. The drawer sits over the content, so the
// hit test must prefer it.
func TestAppShellOpenDrawerHitTestsDestinations(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellDrawer)
	if !sh.DrawerOpen() {
		t.Fatal("drawer closed, want open (the helper opens it)")
	}
	for i := 0; i < sh.PageCount(); i++ {
		db := sh.DestinationBounds(i)
		if db.IsEmpty() {
			t.Fatalf("destination %d has no bounds", i)
		}
		p := render.Point{X: db.X + db.W/2, Y: db.Y + db.H/2}
		hit := dispatch.HitTest(sh, p)
		if hit == nil {
			t.Fatalf("HitTest(%+v) over destination %d = nil", p, i)
		}
		if hit.ID() != "shell-dest-"+strconv.Itoa(i) && !isWithinID(hit, "shell-dest-"+strconv.Itoa(i)) {
			t.Errorf("HitTest(%+v) over destination %d = %q, want it under shell-dest-%d", p, i, hit.ID(), i)
		}
	}
}

// TestAppShellDrawerCanBeClosed: with the drawer open the hamburger is still
// the thing a click on it reaches, and picking any destination, the active one
// included, closes the drawer.
func TestAppShellDrawerCanBeClosed(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellDrawer)
	mb := core.FindByID(sh, "shell-menu").Bounds()
	p := render.Point{X: mb.X + mb.W/2, Y: mb.Y + mb.H/2}
	if hit := dispatch.HitTest(sh, p); hit == nil || !isWithinID(hit, "shell-menu") {
		t.Errorf("HitTest over the hamburger with the drawer open = %v, want shell-menu", hit)
	}
	grp := core.FindByID(sh, "shell-nav").(*inputs.ButtonGroup)
	for _, i := range []int{0, 2} {
		if !sh.DrawerOpen() {
			sh.ToggleDrawer()
		}
		grp.Button(i).TriggerClick()
		if sh.DrawerOpen() {
			t.Errorf("drawer still open after clicking destination %d", i)
		}
		if sh.Active() != i {
			t.Errorf("Active() = %d, want %d", sh.Active(), i)
		}
	}
}

// TestAppShellDrawerShortShellKeepsDestinations: a Drawer shell too short to
// open its panel under the bar raises it, keeping every destination inside the
// shell.
func TestAppShellDrawerShortShellKeepsDestinations(t *testing.T) {
	sh := newThreePageShell(t, inputs.ShellDrawer)
	grp := core.FindByID(sh, "shell-nav").(*inputs.ButtonGroup)
	h := grp.Measure(render.Constraints{}).H + theme.Active().Tokens.Space(2)
	sh.Layout(render.Rect{W: 360, H: h})
	for i := 0; i < sh.PageCount(); i++ {
		if d := sh.DestinationBounds(i); d.Y < 0 || d.Bottom() > h {
			t.Errorf("destination %d %v leaves the %dpx shell", i, d, h)
		}
	}
}

// isWithinID reports whether w is id or sits in id's subtree.
func isWithinID(w core.Widget, id string) bool {
	for w != nil {
		if w.ID() == id {
			return true
		}
		w = w.Parent()
	}
	return false
}

// TestAppShellChromeFitsMeasuredSize: under every Nav, with the areas empty (the
// default) or filled, a shell laid out at its own measured size keeps every
// area, destination and the hamburger inside its bounds and clear of each
// other, gives each area at least its natural width, and leaves the page its
// natural height.
func TestAppShellChromeFitsMeasuredSize(t *testing.T) {
	for _, v := range allShellNavs {
		for _, filled := range []bool{false, true} {
			name := v.String() + "/empty"
			if filled {
				name = v.String() + "/filled"
			}
			t.Run(name, func(t *testing.T) {
				sh := inputs.NewAppShell("shell")
				sh.AddPage("Home", "home", shellPage("p0", "Home"))
				sh.AddPage("Inbox", "inbox", shellPage("p1", "Inbox"))
				sh.AddPage("Settings", "settings", shellPage("p2", "Settings"))
				areas := []*inputs.Container{sh.Brand(), sh.Header(), sh.Actions()}
				if filled {
					sh.Brand().AddChild(inputs.NewLabel("brand-lbl", "glimmer"))
					sh.Header().AddChild(inputs.NewLabel("header-lbl", "Workspace"))
					sh.Actions().AddChild(inputs.NewButton("act-btn", "Sign in"))
				}
				sh.SetNav(v)
				if v == inputs.ShellDrawer {
					sh.ToggleDrawer()
				}
				sz := sh.Measure(render.Constraints{})
				sh.Layout(render.Rect{W: sz.W, H: sz.H})

				inside := func(what string, r render.Rect) {
					if r.X < 0 || r.Y < 0 || r.Right() > sz.W || r.Bottom() > sz.H {
						t.Errorf("%s %v leaves the shell %dx%d", what, r, sz.W, sz.H)
					}
				}
				apart := func(a, b render.Rect) bool {
					return a.IsEmpty() || b.IsEmpty() ||
						a.Right() <= b.X || b.Right() <= a.X || a.Bottom() <= b.Y || b.Bottom() <= a.Y
				}
				page := sh.PageAt(0)
				var chrome []render.Rect
				for i := 0; i < sh.PageCount(); i++ {
					d := sh.DestinationBounds(i)
					if d.IsEmpty() {
						t.Fatalf("destination %d has no bounds", i)
					}
					inside("destination", d)
					// The open drawer overlays the page, never the bar.
					if v == inputs.ShellDrawer {
						if mb := core.FindByID(sh, "shell-menu").Bounds(); !apart(d, mb) {
							t.Errorf("open drawer's destination %v covers the hamburger %v", d, mb)
						}
					} else {
						chrome = append(chrome, d)
					}
				}
				if v == inputs.ShellDrawer {
					mb := core.FindByID(sh, "shell-menu").Bounds()
					inside("hamburger", mb)
					chrome = append(chrome, mb)
				}
				for _, a := range areas {
					b := a.Bounds()
					natural := a.Measure(render.Constraints{})
					if !filled {
						if !b.IsEmpty() {
							t.Errorf("empty area %s takes space: %v", a.ID(), b)
						}
						continue
					}
					if b.W < natural.W || b.H < natural.H {
						t.Errorf("area %s squeezed: %v, natural %v", a.ID(), b, natural)
					}
					inside(a.ID(), b)
					chrome = append(chrome, b)
				}
				for i := range chrome {
					if !apart(chrome[i], page.Bounds()) {
						t.Errorf("chrome %v overlaps the page %v", chrome[i], page.Bounds())
					}
					for j := i + 1; j < len(chrome); j++ {
						if !apart(chrome[i], chrome[j]) {
							t.Errorf("chrome %v overlaps %v", chrome[i], chrome[j])
						}
					}
				}
				if want := page.Measure(render.Constraints{}).H; page.Bounds().H < want {
					t.Errorf("page height %d, want at least %d", page.Bounds().H, want)
				}
			})
		}
	}
}
