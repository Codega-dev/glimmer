package dock

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dockTabHeight is the strip height in px for tab buttons across the
// top of a DockGroup.
const dockTabHeight = 28

// dockTabPadding is horizontal padding inside each tab button: 12px
// (InsetUnitMd). It stays a raw constant because dock/floating.go resolves
// the same padding in the floating frame and that file is outside the
// spacing plan's surface — convert the two together, resolving through
// Space(theme.InsetUnitMd).
const dockTabPadding = 12 // conformance:ignore custom-spacing -- tab padding shared with dock/floating.go; convert together

// dockCloseButtonW is the width reserved on a tab for the "x" close
// glyph when the panel is Closable.
const dockCloseButtonW = 14

// DockZone identifies the part of a DockGroup the cursor is over during
// a tab drag. It controls whether OnDrop merges (Center) or splits
// (the four edges) the target group. ZoneNone means the cursor is
// outside any drop-eligible region.
type DockZone int

const (
	ZoneNone DockZone = iota
	ZoneCenter
	ZoneTop
	ZoneRight
	ZoneBottom
	ZoneLeft
)

// DockGroup is a tabbed pane in a DockArea. Each tab corresponds to
// one DockPanel; the active panel's content fills the area below the
// tab strip. The group itself implements DropTarget so panels dragged
// from elsewhere can be merged in (center zone) or used to split the
// group (edge zones).
//
// **invariant:** active is a valid index into panels (or -1 when the
// group is empty); hoverZone is ZoneNone between drag operations.
type DockGroup struct {
	*core.BaseWidget
	panels []*DockPanel
	active int
	stack  *inputs.StackedWidget

	// area is the DockArea that owns this group's tree slot. Set by
	// DockArea.attachGroup — Move uses it to mutate the tree.
	area *DockArea

	// hoverZone reflects the cursor's current drop zone during an
	// active drag. ZoneNone means no drag in progress (or cursor is
	// not over the group). Cleared on drop or drag-leave so Draw can
	// stop painting the zone preview.
	hoverZone DockZone

	// hotTab is the index of the tab under the cursor (-1 if none).
	// Used to apply hover state styling.
	hotTab int
}

// NewDockGroup creates an empty group with no panels. Add panels via
// AddPanel; the first panel becomes active.
func NewDockGroup(id string) *DockGroup {
	bw := core.NewBaseWidget(id)
	bw.SetStretch(1, 1)
	g := &DockGroup{
		BaseWidget: bw,
		stack:      inputs.NewStackedWidget(id + "_stack"),
		hotTab:     -1,
	}
	g.stack.SetParent(g)
	bw.OnMouseMove = func(ev *core.MouseMoveEvent) {
		idx, _ := g.hitTab(ev.Pos)
		if idx != g.hotTab {
			g.hotTab = idx
			g.RepaintSelf()
		}
	}
	return g
}

// Panels returns a snapshot slice of the group's panels in tab order.
func (g *DockGroup) Panels() []*DockPanel {
	out := make([]*DockPanel, len(g.panels))
	copy(out, g.panels)
	return out
}

// Active returns the index of the active tab, or -1 when empty.
func (g *DockGroup) Active() int {
	if len(g.panels) == 0 {
		return -1
	}
	return g.active
}

// ActivePanel returns the panel for the active tab, or nil when empty.
func (g *DockGroup) ActivePanel() *DockPanel {
	if g.active < 0 || g.active >= len(g.panels) {
		return nil
	}
	return g.panels[g.active]
}

// AddPanel appends p to this group and re-parents it.
func (g *DockGroup) AddPanel(p *DockPanel) {
	if p == nil {
		return
	}
	if p.host != nil && p.host != g {
		p.host.removePanel(p)
	}
	p.host = g
	g.panels = append(g.panels, p)
	g.stack.AddPage(p.Content)
	if len(g.panels) == 1 {
		g.active = 0
	}
	g.Repaint()
}

// removePanel detaches p from this group's tab list and content stack
// without touching p.host (caller — usually DockArea.Move — handles
// re-attaching). Returns true if p was found.
func (g *DockGroup) removePanel(p *DockPanel) bool {
	for i, q := range g.panels {
		if q != p {
			continue
		}
		g.panels = append(g.panels[:i], g.panels[i+1:]...)
		g.stack.DetachPage(i)
		if g.active >= len(g.panels) {
			g.active = len(g.panels) - 1
		}
		if g.active < 0 {
			g.active = 0
		}
		g.Repaint()
		return true
	}
	return false
}

// SelectPanel activates the tab whose panel matches p. No-op if p
// isn't in this group.
func (g *DockGroup) SelectPanel(p *DockPanel) {
	for i, q := range g.panels {
		if q == p {
			g.active = i
			g.stack.Select(i)
			g.Repaint()
			g.publishSelected(q)
			return
		}
	}
}

// publishSelected tells the owning area p became active.
func (g *DockGroup) publishSelected(p *DockPanel) {
	if g.area != nil {
		g.area.panelSelected.Publish(p.ID)
	}
}

// Empty reports whether the group has no panels — DockArea uses this
// to trigger collapse after a Move drains the last panel out.
func (g *DockGroup) Empty() bool { return len(g.panels) == 0 }

// Children exposes the stack (and only the stack) to the dispatcher.
// Tabs are drawn directly in Draw — they don't participate in the
// generic widget tree because the group manages their hit-test inline.
func (g *DockGroup) Children() []core.Widget { return []core.Widget{g.stack} }

// Measure sizes the group as the maximum of its panels' natural sizes
// plus the tab strip height. Panels typically stretch, so this mostly
// returns the stack's measure plus the strip height.
func (g *DockGroup) Measure(c render.Constraints) render.Size {
	innerC := c
	if c.MaxH > 0 {
		innerC.MaxH = max(0, c.MaxH-dockTabHeight)
	}
	contentSize := g.stack.Measure(innerC)
	return g.ClampToHints(render.Size{W: contentSize.W, H: contentSize.H + dockTabHeight}, c)
}

// Layout reserves the top dockTabHeight pixels for the tab strip and
// hands the rest to the stack.
func (g *DockGroup) Layout(r render.Rect) {
	g.SetBounds(r)
	stackArea := render.Rect{
		X: r.X,
		Y: r.Y + dockTabHeight,
		W: r.W,
		H: max(0, r.H-dockTabHeight),
	}
	g.stack.Layout(stackArea)
}

// tabStripBounds returns the rect spanning the tab buttons across
// the top of the group.
func (g *DockGroup) tabStripBounds() render.Rect {
	return render.Rect{X: g.Bounds().X, Y: g.Bounds().Y, W: g.Bounds().W, H: dockTabHeight}
}

// tabRect returns the rect for the i-th tab. Tabs are simple
// fixed-width-by-text-length boxes laid out left-to-right; future
// versions could collapse to a dropdown when the strip overflows.
func (g *DockGroup) tabRect(i int) render.Rect {
	if i < 0 || i >= len(g.panels) {
		return render.Rect{}
	}
	x := g.Bounds().X
	for j := 0; j < i; j++ {
		x += g.tabWidth(j)
	}
	return render.Rect{X: x, Y: g.Bounds().Y, W: g.tabWidth(i), H: dockTabHeight}
}

// tabWidth returns the rendered width for the i-th tab including
// padding and (when Closable) the close-button slot.
func (g *DockGroup) tabWidth(i int) int {
	p := g.panels[i]
	// Proportional measure: the title draws with DrawUIText (sans face), so a
	// monospace measure would under-size the tab and clip the title.
	w := render.MeasureUITextWidth(p.Title) + dockTabPadding*2
	// Account for icon if present
	if p.Icon != nil || p.IconName != "" {
		w += 20 + 4 // 20px icon + 4px gap
	}
	if p.Closable {
		w += dockCloseButtonW
	}
	return w
}

// closeButtonRect returns the close-button hit rect for tab i, or an
// empty rect if the panel isn't Closable.
func (g *DockGroup) closeButtonRect(i int) render.Rect {
	if i < 0 || i >= len(g.panels) || !g.panels[i].Closable {
		return render.Rect{}
	}
	tab := g.tabRect(i)
	return render.Rect{
		X: tab.X + tab.W - dockCloseButtonW - 2,
		Y: tab.Y + (tab.H-dockCloseButtonW)/2,
		W: dockCloseButtonW,
		H: dockCloseButtonW,
	}
}

// zoneAt classifies a cursor position relative to the group's bounds
// into a DockZone. Center is the inner ~50% × 50%; the four edges are
// the outer strips. Anywhere outside bounds is ZoneNone.
//
// The zone test ignores the tab strip (cursor over the strip → none)
// because a drag-onto-the-strip means "merge as a tab," which the
// dispatcher resolves at OnDrop time via the tab list, not the zone.
func (g *DockGroup) zoneAt(p render.Point) DockZone {
	if !g.Bounds().ContainsPoint(p) {
		return ZoneNone
	}
	if p.Y < g.Bounds().Y+dockTabHeight {
		return ZoneCenter // dropping on the strip merges into the tabs
	}
	rx := p.X - g.Bounds().X
	ry := p.Y - g.Bounds().Y - dockTabHeight
	innerW := g.Bounds().W
	innerH := g.Bounds().H - dockTabHeight
	if innerW <= 0 || innerH <= 0 {
		return ZoneCenter
	}
	// Inner 50%×50% box → center.
	cxLo := innerW / 4
	cxHi := innerW - innerW/4
	cyLo := innerH / 4
	cyHi := innerH - innerH/4
	if rx >= cxLo && rx <= cxHi && ry >= cyLo && ry <= cyHi {
		return ZoneCenter
	}
	// Edges: pick by which side the cursor is closest to.
	dLeft := rx
	dRight := innerW - rx
	dTop := ry
	dBottom := innerH - ry
	min := dLeft
	zone := ZoneLeft
	if dRight < min {
		min = dRight
		zone = ZoneRight
	}
	if dTop < min {
		min = dTop
		zone = ZoneTop
	}
	if dBottom < min {
		zone = ZoneBottom
	}
	return zone
}

// StartDrag implements dnd.DragSource: a press on the tab strip arms a
// panel drag carrying that tab's panel ID; anywhere else (the content
// area, an empty strip) cancels. Like ButtonGroup, the pressed tab
// resolves from the press position — tabs are drawn inline, not live
// widgets, so there is no child to stash a press on. DockArea.Move and
// zoneAt already route the drop; this source is the missing third piece
// that makes tabs draggable between groups.
func (g *DockGroup) StartDrag(at render.Point) *dnd.Payload {
	if len(g.panels) == 0 {
		return nil
	}
	local := dispatch.CursorInWidgetSpace(g, render.ScreenPoint(at))
	idx, _ := g.hitTab(local)
	if idx < 0 {
		return nil
	}
	return &dnd.Payload{Type: DockPanelMime, Data: g.panels[idx].ID, Ghost: g.tabDragGhost(idx)}
}

// tabDragGhost renders the cursor-following preview for a tab drag: the
// dragged tab itself — fill plus title — so what the user grabbed and what
// follows the cursor are the same object. Built fresh, not from the paint
// cache, so a tab drag always has a visible cue even before the group's
// first frame is cached (the gesture harness fails an invisible drag).
func (g *DockGroup) tabDragGhost(idx int) canvas.Surface {
	w := g.tabWidth(idx)
	if w <= 0 {
		w = dockTabPadding*2 + dockCloseButtonW
	}
	tok := theme.Active().Tokens
	surf := core.NewOffscreenSurface(w, dockTabHeight)
	surf.FillRect(image.Rect(0, 0, w, dockTabHeight), dockTabFill(tok, true, false))
	p := g.panels[idx]
	closeW := 0
	if p.Closable {
		closeW = dockCloseButtonW
	}
	title := render.FitUITextWithEllipsis(p.Title, w-dockTabPadding*2-closeW)
	render.DrawUIText(surf, title, dockTabPadding,
		(dockTabHeight-render.UITextHeight)/2+render.UITextBaseline, tok.OnSurface)
	return surf
}

// AcceptedTypes (DropTarget) — only dock-panel drags.
func (g *DockGroup) AcceptedTypes() []string { return []string{DockPanelMime} }

func (g *DockGroup) OnDragEnter(_ *core.DragEvent) {}

// OnDragOver classifies the cursor's zone and asks the dispatcher to
// accept the drop if it's not ZoneNone.
func (g *DockGroup) OnDragOver(ev *core.DragEvent) {
	if ev.PayloadType != DockPanelMime {
		return
	}
	zone := g.zoneAt(ev.Pos)
	if zone != g.hoverZone {
		g.hoverZone = zone
		g.RepaintSelf()
	}
	if zone != ZoneNone {
		ev.Accept = true
	}
}

func (g *DockGroup) OnDragLeave(_ *core.DragEvent) {
	if g.hoverZone != ZoneNone {
		g.hoverZone = ZoneNone
		g.RepaintSelf()
	}
}

// OnDrop dispatches to the parent DockArea's Move with the resolved
// zone. Returns true to confirm consumption.
func (g *DockGroup) OnDrop(ev *core.DropEvent) bool {
	if ev.PayloadType != DockPanelMime || g.area == nil {
		return false
	}
	id, _ := ev.Payload.(string)
	panel := g.area.findPanel(id)
	if panel == nil {
		return false
	}
	zone := g.zoneAt(ev.Pos)
	g.hoverZone = ZoneNone
	if zone == ZoneNone {
		return false
	}
	g.area.Move(panel, g, zone)
	return true
}

// Draw paints the tab strip, the active panel content, and (during a
// drag) the translucent zone-preview rect.
func (g *DockGroup) Draw(s canvas.Surface) {
	tok := theme.Active().Tokens
	// Strip background: a flat tonal surface that visually groups the
	// tabs above the content.
	stripBG := tok.OutlineVariant
	s.FillRect(image.Rect(g.Bounds().X, g.Bounds().Y, g.Bounds().X+g.Bounds().W, g.Bounds().Y+dockTabHeight), stripBG)

	dockTok := theme.Active().Tokens
	for i, p := range g.panels {
		tab := g.tabRect(i)
		tabFill := dockTabFill(dockTok, i == g.active, i == g.hotTab)
		tabStyle := &render.Style{BackgroundColor: &tabFill}
		bg := stripBG
		if tabStyle.BackgroundColor != nil {
			bg = *tabStyle.BackgroundColor
		}
		s.FillRect(image.Rect(tab.X, tab.Y, tab.X+tab.W, tab.Y+tab.H), bg)
		// Icon (if present) and title text, vertically centered.
		textX := tab.X + dockTabPadding
		fg := tok.OnSurface
		const iconSize = 16
		img := p.Icon
		if img == nil && p.IconName != "" {
			// Resolve icon through the theme seam (unknown names draw
			// the missing-icon glyph in the same slot).
			img = theme.Active().ResolveIcon(p.IconName, iconSize)
		}
		if img != nil {
			// Draw icon to the left of the text
			iy := tab.Y + (tab.H-iconSize)/2
			s.DrawImageRect(img, image.Rect(textX, iy, textX+img.Bounds().Dx(), iy+img.Bounds().Dy()))
			textX += iconSize + 4
		}
		// Title text.
		closeBtnWidth := 0
		if p.Closable {
			closeBtnWidth = dockCloseButtonW
		}
		title := render.FitUITextWithEllipsis(p.Title, tab.W-dockTabPadding*2-closeBtnWidth-(textX-(tab.X+dockTabPadding)))
		render.DrawUIText(s, title,
			textX,
			tab.Y+(tab.H-render.UITextHeight)/2+render.UITextBaseline,
			fg)
		if p.Closable {
			cb := g.closeButtonRect(i)
			render.DrawUIText(s, "x",
				cb.X+(cb.W-render.MeasureUITextWidth("x"))/2,
				cb.Y+(cb.H-render.UITextHeight)/2+render.UITextBaseline,
				fg)
		}
	}

	g.stack.Draw(s)

	if g.hoverZone != ZoneNone {
		g.drawZonePreview(s)
	}
}

// drawZonePreview paints a translucent rectangle over the half/quadrant
// of the group's content area that a drop would fill, so the user
// previews the post-drop layout before releasing. Pulls from
// DockStyles.DropZoneHot when set; otherwise falls back to a 33%-alpha
// Primary tint so the affordance still reads on themes that haven't
// populated the dock-styles table.
// dockTabFill is a dock tab's background for its state. The strip these sit on
// is OutlineVariant, so a resting tab matches it and only the active tab lifts
// to the container surface; hover is the state layer over the strip tone.
func dockTabFill(t theme.Tokens, active, hot bool) color.RGBA {
	switch {
	case active:
		return t.SurfaceDim
	case hot:
		return render.HoverColor(t.OutlineVariant)
	default:
		return t.OutlineVariant
	}
}

// dockDropZoneFill is the wash over a drop target while a panel is dragged: the
// primary accent at the opacity that reads as a highlight rather than a fill.
func dockDropZoneFill(t theme.Tokens) color.RGBA {
	return render.WithOpacity(t.Primary, render.DropZoneOpacity)
}

func (g *DockGroup) drawZonePreview(s canvas.Surface) {
	tok := theme.Active().Tokens
	preview := dockDropZoneFill(tok)
	x := g.Bounds().X
	y := g.Bounds().Y + dockTabHeight
	w := g.Bounds().W
	h := g.Bounds().H - dockTabHeight
	switch g.hoverZone {
	case ZoneCenter:
		// Full content area highlighted — drop merges into tabs.
	case ZoneTop:
		h /= 2
	case ZoneBottom:
		y += h / 2
		h -= h / 2
	case ZoneLeft:
		w /= 2
	case ZoneRight:
		x += w / 2
		w -= w / 2
	}
	s.FillRect(image.Rect(x, y, x+w, y+h), preview)
}

// hitTab returns the index of the tab containing p, or -1 if none. If
// p hits a close-button rect, hitClose is also set so the caller can
// route to the close action instead of switching tabs.
func (g *DockGroup) hitTab(p render.Point) (idx int, hitClose bool) {
	if !g.tabStripBounds().ContainsPoint(p) {
		return -1, false
	}
	for i := range g.panels {
		if g.tabRect(i).ContainsPoint(p) {
			if g.closeButtonRect(i).ContainsPoint(p) {
				return i, true
			}
			return i, false
		}
	}
	return -1, false
}

// HandleTabClick is invoked by user-set OnMouseDown plumbing (or by
// the DockArea-level event router added later) to switch tabs / close
// panels. Exposed so a host integrating DockGroup directly into a
// custom widget tree can wire it up; the high-level DockArea API
// covers the common case.
func (g *DockGroup) HandleTabClick(p render.Point) bool {
	idx, closeHit := g.hitTab(p)
	if idx < 0 {
		return false
	}
	if closeHit {
		if g.area != nil {
			g.area.ClosePanel(g.panels[idx])
		} else if p := g.panels[idx]; p != nil {
			g.removePanel(p)
			if p.Content != nil {
				core.FireUnmount(p.Content)
				p.Content.SetParent(nil)
			}
			p.host = nil
		}
		return true
	}
	g.active = idx
	g.stack.Select(idx)
	g.Repaint()
	g.publishSelected(g.panels[idx])
	return true
}

// _ verifies interface satisfaction at compile time.
var _ dnd.DragSource = (*DockGroup)(nil)
var _ dnd.DropTarget = (*DockGroup)(nil)
var _ core.Widget = (*DockGroup)(nil)
