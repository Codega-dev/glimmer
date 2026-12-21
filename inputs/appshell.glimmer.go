package inputs

import "github.com/ricochet2200/glimmer/theme"

// Build declares the shell's fixed parts: the three area containers, the page
// stack, the destination group, the drawer and the hamburger. Idempotent, and
// called by the constructor; a designed subclass may call it again.
//
// The parts are kept as fields rather than only added as children: the areas
// are re-placed per Nav in Layout, the destination group moves between the
// shell and the drawer, and the pages are addressed by index, so the shell
// owns each part's identity. AddChild still records them, so the base tree
// walkers see every one.
func (s *AppShell) Build() {
	if s.brand == nil {
		s.brand = shellArea(s.ID() + "-brand")
		s.brand.SetParent(s)
		s.AddChild(s.brand)
	}
	if s.header == nil {
		s.header = shellArea(s.ID() + "-header")
		s.header.SetParent(s)
		s.AddChild(s.header)
	}
	if s.actions == nil {
		s.actions = shellArea(s.ID() + "-actions")
		s.actions.SetParent(s)
		s.AddChild(s.actions)
	}
	if s.stack == nil {
		s.stack = NewStackedWidget(s.ID() + "-pages")
		s.stack.SetParent(s)
		s.stack.SubscribePageChanged(s.onStackPageChanged)
		s.AddChild(s.stack)
	}
	if s.group == nil {
		s.group = NewButtonGroup(s.ID()+"-nav", theme.ButtonNav)
		s.group.SetParent(s)
		s.group.SubscribeChanged(func(i int) {
			if p := s.pageOfEntry(i); p >= 0 {
				s.Select(p)
			}
		})
		s.AddChild(s.group)
	}
	if s.drawer == nil {
		s.drawer = NewDrawer(s.ID() + "-drawer")
		s.drawer.SetVariant(DrawerPermanent)
		s.drawer.SetParent(s)
		s.AddChild(s.drawer)
	}
	if s.menuBtn == nil {
		s.menuBtn = NewButton(s.ID()+"-menu", "")
		s.menuBtn.SetVariant(theme.ButtonIcon)
		s.menuBtn.SetStartIcon(theme.IconMenu)
		s.menuBtn.SetTooltip("Open navigation")
		s.menuBtn.SubscribeClicked(s.ToggleDrawer)
		s.menuBtn.SetParent(s)
		s.AddChild(s.menuBtn)
	}
}
