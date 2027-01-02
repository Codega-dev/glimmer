package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (tv *TabView) Draw(s canvas.Surface) {
	if tv.waitingData() {
		tv.drawDataWaiting(s)
		return
	}
	if tv.failedData() {
		tv.drawDataError(s)
		return
	}
	if tv.Vertical {
		tv.drawVertical(s)
		return
	}
	// Frame, strip and content surfaces first, from the chrome cache; an
	// Inline TabView has none and shows the page it sits on.
	if !tv.inline() {
		tv.drawChrome(s)
	}
	tok := theme.Active().Tokens

	// A collapsed strip (StripHeight 0, e.g. a single-tab TabView used as a
	// plain panel) paints nothing strip-related — no background, separator,
	// buttons, or active indicator would otherwise leave a stray sliver.
	if tv.StripHeight > 0 {
		sb := tv.Bounds()
		sepCol := tv.SeparatorColor.Or(tok.OutlineVariant)
		// The divider stops before the strip-end add slot: the add button
		// sits on the strip surface and no divider paints behind it.
		sepW := sb.W
		if tv.stripEndReserve() > 0 {
			sepW -= tv.stripEndReserve()
			if sepW < 0 {
				sepW = 0
			}
		}
		s.FillRect(image.Rect(sb.X, sb.Y+tv.StripHeight-1, sb.X+sepW, sb.Y+tv.StripHeight), sepCol)

		// Overflowing strips place tabs past the strip's bounds. Clip
		// the group's draw target so off-screen tabs don't bleed into
		// sibling widgets to the left/right of the TabView. When the strip
		// scrolls, reserve a chevron-arrow slot on each side and clip to
		// the inner span so tabs slide UNDER the arrows. The same visible
		// span bounds the active-tab indicator below: it is the area the
		// tab buttons scroll in, excluding scroll buttons and the add
		// slot.
		stripLeft, stripRight := tv.Bounds().X, tv.Bounds().Right()
		if tv.stripEndReserve() > 0 {
			stripRight -= tv.stripEndReserve()
			if stripRight < stripLeft {
				stripRight = stripLeft
			}
		}
		if tv.stripMaxScroll > 0 {
			// Reserve a slot only behind a painted arrow; the resting edge
			// belongs to the tabs edge-to-edge.
			if tv.scrollArrowFirstActive() {
				stripLeft += scrollArrowSlot()
			}
			if tv.scrollArrowSecondActive() {
				stripRight -= scrollArrowSlot()
				if stripRight < stripLeft {
					stripRight = stripLeft
				}
			}
		}
		visibleStrip := image.Rect(
			stripLeft, tv.Bounds().Y,
			stripRight, tv.Bounds().Y+tv.StripHeight,
		)
		stripTarget := s
		if tv.stripMaxScroll > 0 {
			stripTarget = s.SubSurface(visibleStrip)
		}
		tv.group.Draw(stripTarget)

		// Scroll-arrow affordances on each edge of an overflowing strip.
		// Painted AFTER tv.group.Draw so the arrows sit over any tab that
		// slid up to the inner clip edge. Each arrow has a Surface fill so
		// nothing peeks through. Visible only when overflow exists on that
		// side (scrollX > 0 left, scrollX < max right).
		if tv.stripMaxScroll > 0 {
			tv.drawScrollArrows(s, tok)
		}

		// Close buttons paint after the label buttons. The active tab always
		// shows its × — its reserved close slot is never empty — and hovering
		// either half of a tab shows it there; an inactive tab at rest hides
		// it because close icons are noisy. A pointer that cannot hover (a
		// finger) gets the × on every closable tab instead (shouldPaintCloseAt).
		// A resting badged tab lets the dirty-dot take the slot instead
		// (badgeShouldPaintAt). Like the labels they stay within the strip:
		// the × of a tab cut off at its end must not land on the "+".
		for i, cb := range tv.closeButtons {
			if cb == nil {
				continue
			}
			if !tv.shouldPaintCloseAt(i) {
				continue
			}
			cb.Draw(stripTarget)
		}

		// Material 3 active-tab indicator (3dp, IndicatorColor over Primary).
		//   - Secondary (default): a flat bar spanning the full tab slot
		//     (label button + close button or badge).
		//   - Primary: a shorter bar the width of the label, centred under the
		//     tab, with rounded top corners.
		indCol := tv.IndicatorColor.Or(tok.Primary)
		if activeIdx := tv.group.Active(); activeIdx >= 0 && !tv.tabHiddenAt(activeIdx) {
			if ab := tv.group.Button(activeIdx); ab != nil {
				b := ab.Bounds()
				// Clip the bar to the visible tab area: an active tab
				// partly scrolled out shows only the matching part of
				// its indicator, and one fully scrolled out shows none.
				// The Secondary bar spans the whole tab slot (label
				// button + close button or badge), so its span is intersected
				// with the visible strip in full; the Primary bar is
				// inset and centred within the label button.
				var ind render.Rect
				bar := tabIndicatorSize()
				if tv.Emphasis == TabPrimary {
					inset := tok.Space(4)
					indW := b.W - 2*inset
					if indW < tok.Space(6) {
						indW = b.W / 2
					}
					ind = render.Rect{X: b.X + (b.W-indW)/2, Y: b.Bottom() - bar, W: indW, H: bar}
				} else {
					ind = render.Rect{X: b.X, Y: b.Bottom() - bar, W: b.W + tv.closeWidthAt(activeIdx) + tv.badgeWidthAt(activeIdx), H: bar}
				}
				clip := image.Rect(ind.X, ind.Y, ind.X+ind.W, ind.Y+ind.H).Intersect(visibleStrip)
				if !clip.Empty() {
					cr := render.Rect{X: clip.Min.X, Y: clip.Min.Y, W: clip.Dx(), H: clip.Dy()}
					if tv.Emphasis == TabPrimary {
						rad := theme.ShapeRadius(render.ShapeInherit, ind.W, ind.H)
						pc := indCol
						st := &render.Style{BackgroundColor: &pc, BorderRadiusTL: rad, BorderRadiusTR: rad}
						render.DrawBackgroundBorder(s, st, cr)
					} else {
						s.FillRect(clip, indCol)
					}
				}
			}
		}

		// Per-tab badges. When the tab has a close-button slot, the badge
		// sits centered in that slot (replacing the close icon, since the
		// close-button draw above skipped this tab). Otherwise the badge
		// belongs to its label: it anchors a Space(theme.GapUnitTight) gap
		// past the label text end (the button's right edge minus its own
		// right padding),
		// vertically centred on the strip, so it reads as a subscript on
		// the label (Gmail-style "Spam 5") rather than floating between
		// the two tabs.
		//
		// On a tab with both a badge AND a close button, hover swaps them:
		// while the user is pointing at the tab, the close × paints in the
		// shared slot and the badge yields. See badgeShouldPaintAt.
		for i, badge := range tv.badges {
			if badge == nil {
				continue
			}
			if !tv.badgeShouldPaintAt(i) {
				continue
			}
			btn := tv.group.Button(i)
			if btn == nil {
				continue
			}
			bb := btn.Bounds()
			sz := badge.NaturalSize()
			if sz.W <= 0 || sz.H <= 0 {
				continue
			}
			var x, y int
			if i < len(tv.closeButtons) && tv.closeButtons[i] != nil {
				cbb := tv.closeButtons[i].Bounds()
				x = cbb.X + (cbb.W-sz.W)/2
				y = cbb.Y + (cbb.H-sz.H)/2
			} else {
				x = bb.Right() - tabLabelPadRight(btn) + tok.Space(theme.GapUnitTight)
				y = bb.Y + (bb.H-sz.H)/2
			}
			badge.Layout(render.Rect{X: x, Y: y, W: sz.W, H: sz.H})
			badge.Draw(stripTarget)
		}
	}

	tv.stack.Draw(s)

	// The strip-end "+" is a real icon button (see layoutAddButton),
	// drawn last so it sits over the strip surface, inside the rounded
	// container. No fill or divider paints behind it.
	if tv.showAddButton() && tv.addButton != nil {
		tv.addButton.Draw(s)
	}
	if tv.showStripMenu() && tv.menuButton != nil {
		tv.menuButton.Draw(s)
	}
}

// drawScrollArrows paints the chevron affordances on the live edges of an
// overflowing strip. Horizontal strips get chevron-left / chevron-right;
// vertical rails get chevron-up / chevron-down over the rail column. Each
// arrow has a Surface fill so any tab that's slid up to the inner clip edge
// stays masked behind the arrow. Only edges with content to scroll toward
// paint (MUI scrollButtons="auto"): a rail at rest shows no top chevron, so
// its first row is never clipped by one.
func (tv *TabView) drawScrollArrows(s canvas.Surface, tok theme.Tokens) {
	first, second, ok := tv.scrollArrowSlots()
	if !ok {
		return
	}
	tone := func(active bool) color.RGBA {
		if active {
			return tok.OnSurfaceVariant
		}
		return tok.Outline
	}
	const iconSz = 18
	if tv.Vertical {
		paintArrow := func(slot render.Rect, iconName string) {
			s.FillRect(image.Rect(slot.X, slot.Y, slot.X+slot.W, slot.Y+slot.H), tok.SurfaceDim)
			img := theme.Active().ResolveIcon(iconName, iconSz)
			if img == nil {
				return
			}
			ix := slot.X + (slot.W-iconSz)/2
			iy := slot.Y + (slot.H-iconSz)/2
			dst := image.Rect(ix, iy, ix+img.Bounds().Dx(), iy+img.Bounds().Dy())
			s.DrawImageRectTinted(img, dst, tone(true))
		}
		// Only live edges paint: at rest the first row owns the rail top
		// edge-to-edge instead of hiding under a dimmed chevron.
		firstLive, secondLive := tv.scrollArrowFirstActive(), tv.scrollArrowSecondActive()
		if firstLive {
			paintArrow(first, "keyboard_arrow_up")
		}
		if secondLive {
			paintArrow(second, "keyboard_arrow_down")
		}
		// Horizontal dividers between each painted arrow and the inner rail.
		sepCol := tv.SeparatorColor.Or(tok.OutlineVariant)
		if sepCol.A > 0 {
			if firstLive {
				s.FillRect(image.Rect(first.X, first.Y+first.H-1, first.X+first.W, first.Y+first.H), sepCol)
			}
			if secondLive {
				s.FillRect(image.Rect(second.X, second.Y, second.X+second.W, second.Y+1), sepCol)
			}
		}
		return
	}
	stripY := tv.Bounds().Y
	stripH := tv.StripHeight
	paintArrow := func(slotX int, iconName string) {
		s.FillRect(image.Rect(slotX, stripY, slotX+scrollArrowSlot(), stripY+stripH-1), tok.SurfaceDim)
		img := theme.Active().ResolveIcon(iconName, iconSz)
		if img == nil {
			return
		}
		ix := slotX + (scrollArrowSlot()-iconSz)/2
		iy := stripY + (stripH-iconSz)/2
		dst := image.Rect(ix, iy, ix+img.Bounds().Dx(), iy+img.Bounds().Dy())
		s.DrawImageRectTinted(img, dst, tone(true))
	}
	firstLive, secondLive := tv.scrollArrowFirstActive(), tv.scrollArrowSecondActive()
	if firstLive {
		paintArrow(first.X, "chevron_left")
	}
	if secondLive {
		paintArrow(second.X, "chevron_right")
	}
	// Vertical dividers between each painted arrow and the inner strip.
	sepCol := tv.SeparatorColor.Or(tok.OutlineVariant)
	if sepCol.A > 0 {
		if firstLive {
			s.FillRect(image.Rect(first.Right(), stripY, first.Right()+1, stripY+stripH-1), sepCol)
		}
		if secondLive {
			s.FillRect(image.Rect(second.X-1, stripY, second.X, stripY+stripH-1), sepCol)
		}
	}
}

// drawVertical paints the rail (left) + content (right) layout used by
// SidebarTabs. The active-tab indicator is a 3dp IndicatorColor bar on the
// right edge of the rail (Material 3 nav-rail convention); the host "+"
// sits below the last rail button.
// tabViewContentKey is what the derived content surface depends on, so the
// memo rebuilds exactly when one of them moves.
type tabViewContentKey struct {
	fill, border color.RGBA
	width        int
}

// tabViewChromeKey is everything paintChrome reads besides the bounds' size.
type tabViewChromeKey struct {
	vertical       bool
	frame          color.RGBA
	radius         int
	split          int // strip height, or rail width when vertical
	strip, content render.StylePaintKey
}

// chromeParts resolves the frame and the two surfaces Draw paints under the
// tabs and pages: the strip (or rail) and the content pane. split is the strip
// height, or the rail width when vertical.
func (tv *TabView) chromeParts() (key tabViewChromeKey, strip, content *render.Style) {
	tok := theme.Active().Tokens
	b := tv.Bounds()
	r := tabViewContainerRadius(tv.Shape(), b.W, b.H)
	inner := r - 1
	if inner < 0 {
		inner = 0
	}
	stripStyle := tv.ResolveStyle(tv.stripChrome())
	contentStyle := tv.contentChrome()
	if tv.Vertical {
		railStyle := stripStyle
		if tv.NavRail && stripStyle != nil {
			// A nav rail sits one tonal step deeper than an ordinary sidebar-tab
			// strip, so the light active pill gains contrast and
			// the rail reads as a distinct sidebar surface rather than a faint tint
			// of the content pane. Scoped to NavRail so plain SidebarTabs are
			// unchanged.
			rs := *stripStyle
			deep := tok.SurfaceHighest
			rs.BackgroundColor = &deep
			railStyle = &rs
		}
		strip = withTabViewCorners(railStyle, inner, 0, inner, 0)
		// Squared at the rail seam, rounded at the outer right corners.
		content = withTabViewCorners(contentStyle, 0, r, 0, r)
		key.split = tv.effectiveRailWidth()
	} else {
		if tv.StripHeight > 0 {
			strip = withTabViewCorners(stripStyle, inner, inner, 0, 0)
		}
		// Squared at the strip seam, rounded at the outer bottom corners. A
		// collapsed strip (StripHeight 0) owns the whole bounds, so all four.
		content = withTabViewCorners(contentStyle, 0, 0, r, r)
		if tv.StripHeight <= 0 {
			content = withTabViewCorners(contentStyle, r, r, r, r)
		}
		key.split = max(tv.StripHeight, 0)
	}
	key.vertical = tv.Vertical
	key.frame = tok.OutlineVariant
	key.radius = r
	key.strip = strip.PaintKey()
	key.content = content.PaintKey()
	return key, strip, content
}

// drawChrome paints the frame, the strip (or rail) and the content surface
// through the chrome cache. Every other part of the TabView paints over these
// and none of them under, so painting them first, together, matches the
// interleaved order the two Draw paths used to paint them in.
func (tv *TabView) drawChrome(s canvas.Surface) {
	key, strip, content := tv.chromeParts()
	tv.chrome.Draw(s, tv.ID()+"/chrome", tv.Bounds(), key, func(dst canvas.Surface, b render.Rect) {
		if key.frame.A > 0 {
			canvas.DrawRoundedFrame(dst, image.Rect(b.X, b.Y, b.Right(), b.Bottom()), key.radius, 1, key.frame)
		}
		if key.vertical {
			render.DrawBackgroundBorder(dst, strip, render.Rect{X: b.X, Y: b.Y, W: key.split, H: b.H})
			render.DrawBackgroundBorder(dst, content, render.Rect{X: b.X + key.split, Y: b.Y, W: b.W - key.split, H: b.H})
			return
		}
		if key.split > 0 {
			render.DrawBackgroundBorder(dst, strip, render.Rect{X: b.X, Y: b.Y, W: b.W, H: key.split})
		}
		render.DrawBackgroundBorder(dst, content, render.Rect{X: b.X, Y: b.Y + key.split, W: b.W, H: b.H - key.split})
	})
}

// tabViewContainerRadius resolves the TabView's outer corner radius from its
// shape role under the same width-based rule Tree.Draw uses, so the two agree
// by construction: rounding is a property of the container width, not of the
// content height, clamped to half the height so a short widget cannot clip
// its rows. Both widgets default to ShapeInherit, which follows the
// project-wide Shape token.
func tabViewContainerRadius(shape render.ShapeRole, w, h int) int {
	r := theme.ShapeRadius(shape, w, w)
	if r > h/2 {
		r = h / 2
	}
	if r < 0 {
		r = 0
	}
	return r
}

// withTabViewCorners returns a copy of st with the four corners set to the
// given radii. A host-pinned radius (uniform or per-corner) always wins:
// when the incoming style carries any nonzero radius it is returned unchanged.
// A zero radius returns st itself, so a Sharp TabView paints exactly as before.
func withTabViewCorners(st *render.Style, tl, tr, bl, br int) *render.Style {
	if st == nil || tl|tr|bl|br == 0 {
		return st
	}
	if st.BorderRadius != 0 || st.BorderRadiusTL|st.BorderRadiusTR|st.BorderRadiusBL|st.BorderRadiusBR != 0 {
		return st
	}
	cp := *st
	cp.BorderRadiusTL, cp.BorderRadiusTR, cp.BorderRadiusBL, cp.BorderRadiusBR = tl, tr, bl, br
	return &cp
}

// tabViewTones are the strip and content fills, and the hairline that divides
// them. The strip is the recessed base of the elevation hierarchy: content
// sits on it.
func tabViewTones(t theme.Tokens) (strip, content, border color.RGBA) {
	return t.SurfaceLow, t.SurfaceDim, t.OutlineVariant
}

// stripChrome / contentChrome derive the two surfaces with the widget's own
// style fields overlaid, rebuilt only when something they depend on moves:
// ResolveStyle keys its cache on the pointer it is handed, so a freshly built
// Style every frame would re-resolve every frame.
func (tv *TabView) stripChrome() *render.Style {
	t := theme.Active().Tokens
	dStrip, _, _ := tabViewTones(t)
	col := tv.StripColor.Or(dStrip)
	if tv.stripStyle == nil || tv.stripStyleKey != col {
		c := col
		tv.stripStyle = &render.Style{BackgroundColor: &c}
		tv.stripStyleKey = col
	}
	return tv.stripStyle
}
func (tv *TabView) contentChrome() *render.Style {
	t := theme.Active().Tokens
	_, dContent, dBorder := tabViewTones(t)
	key := tabViewContentKey{fill: tv.Fill.Or(dContent), border: tv.BorderColor.Or(dBorder), width: tv.BorderWidth.Or(1)}
	if tv.contentStyle == nil || tv.contentStyleKey != key {
		fill, border := key.fill, key.border
		tv.contentStyle = &render.Style{BackgroundColor: &fill, BorderColor: &border, BorderWidth: key.width}
		tv.contentStyleKey = key
	}
	return tv.contentStyle
}

// effStripColor / effIndicatorColor / effSeparatorColor / effFill /
// effBorderColor / effBorderWidth report what the property panel should show:
// the override when set, else the derived default recovered to its theme
// token.
func (tv *TabView) effStripColor() theme.ColorValue {
	if !tv.StripColor.IsZero() {
		return tv.StripColor
	}
	strip, _, _ := tabViewTones(theme.Active().Tokens)
	return theme.ColorValueForColor(strip)
}
func (tv *TabView) effIndicatorColor() theme.ColorValue {
	if !tv.IndicatorColor.IsZero() {
		return tv.IndicatorColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.Primary)
}
func (tv *TabView) effSeparatorColor() theme.ColorValue {
	if !tv.SeparatorColor.IsZero() {
		return tv.SeparatorColor
	}
	_, _, border := tabViewTones(theme.Active().Tokens)
	return theme.ColorValueForColor(border)
}
func (tv *TabView) effFill() theme.ColorValue {
	if !tv.Fill.IsZero() {
		return tv.Fill
	}
	_, content, _ := tabViewTones(theme.Active().Tokens)
	return theme.ColorValueForColor(content)
}
func (tv *TabView) effBorderColor() theme.ColorValue {
	if !tv.BorderColor.IsZero() {
		return tv.BorderColor
	}
	_, _, border := tabViewTones(theme.Active().Tokens)
	return theme.ColorValueForColor(border)
}
func (tv *TabView) effBorderWidth() theme.DimValue {
	if !tv.BorderWidth.IsZero() {
		return tv.BorderWidth
	}
	return theme.DimValue{Literal: 1}
}
func (tv *TabView) drawVertical(s canvas.Surface) {
	// Frame, rail and content surfaces first, from the chrome cache.
	tv.drawChrome(s)
	tok := theme.Active().Tokens
	b := tv.Bounds()
	railRect := render.Rect{X: b.X, Y: b.Y, W: tv.effectiveRailWidth(), H: b.H}

	// Overflowing rails clip their content to the viewport, minus the span
	// behind each painted chevron, so tail steps never paint past the
	// widget bounds — and, symmetrically, so a rail at rest never clips its
	// first row under a chevron that isn't there. The step rail pans and
	// clips with the same target.
	if tv.stripMaxScrollY > 0 {
		top, bottom, _ := tv.scrollArrowSlots()
		viewportTop, viewportBottom := tv.railViewport()
		clipTop, clipBottom := viewportTop, viewportBottom
		if tv.scrollArrowFirstActive() {
			clipTop = top.Y + top.H
		}
		if tv.scrollArrowSecondActive() {
			clipBottom = bottom.Y
		}
		railTarget := s
		hasClip := clipBottom > clipTop
		if hasClip {
			railTarget = s.SubSurface(image.Rect(railRect.X, clipTop, railRect.X+railRect.W, clipBottom))
		}
		if hasClip {
			// Selected-cell wash (plain rails only) — clipped so a scrolled-out
			// selection never paints over the chevrons or the rail edge.
			if !tv.NavRail && !tv.Stepper {
				indCol := tv.IndicatorColor.Or(tok.Primary)
				if activeIdx := tv.group.Active(); activeIdx >= 0 && !tv.tabHiddenAt(activeIdx) {
					if ab := tv.group.Button(activeIdx); ab != nil {
						cell := ab.Bounds()
						fill := render.WithOpacity(indCol, render.StateSelectedOpacity)
						railTarget.FillRect(image.Rect(railRect.X, cell.Y, railRect.X+railRect.W, cell.Y+cell.H), fill)
					}
				}
			}
			tv.drawRail(railTarget)
			if activeIdx := tv.group.Active(); activeIdx >= 0 && !tv.tabHiddenAt(activeIdx) && !tv.NavRail && !tv.Stepper {
				if ab := tv.group.Button(activeIdx); ab != nil {
					ab2 := ab.Bounds()
					indColV := tv.IndicatorColor.Or(tok.Primary)
					railTarget.FillRect(image.Rect(railRect.Right()-tabIndicatorSize(), ab2.Y, railRect.Right(), ab2.Y+ab2.H), indColV)
				}
			}
		}
		tv.drawScrollArrows(s, tok)

		sepColV := tv.SeparatorColor.Or(tok.OutlineVariant)
		if sepColV.A > 0 {
			s.FillRect(image.Rect(railRect.Right()-1, railRect.Y, railRect.Right(), railRect.Y+railRect.H), sepColV)
		}

		tv.stack.Draw(s)

		// The rail-end "+" is a real icon button (see layoutAddButton),
		// drawn last so it sits over the rail surface. No fill paints
		// behind it.
		if tv.showAddButton() && tv.addButton != nil {
			tv.addButton.Draw(s)
		}
		if tv.showStripMenu() && tv.menuButton != nil {
			tv.menuButton.Draw(s)
		}
		return
	}

	// Selected-cell state layer: a Primary wash across the active tab's row,
	// widened to the full rail so the selection reads as a filled cell. The
	// right-edge Primary bar (below) then confirms the selection instead of
	// carrying it alone. NavRail draws its own SecondaryContainer pill, and
	// stepper rails carry state dots, so this plain-rail treatment is scoped
	// to the neither-NavRail-nor-Stepper path.
	if !tv.NavRail && !tv.Stepper {
		indCol := tv.IndicatorColor.Or(tok.Primary)
		if activeIdx := tv.group.Active(); activeIdx >= 0 && !tv.tabHiddenAt(activeIdx) {
			if ab := tv.group.Button(activeIdx); ab != nil {
				cell := ab.Bounds()
				fill := render.WithOpacity(indCol, render.StateSelectedOpacity)
				s.FillRect(image.Rect(railRect.X, cell.Y, railRect.X+railRect.W, cell.Y+cell.H), fill)
			}
		}
	}

	tv.drawRail(s)

	// Material 3 vertical-tab indicator: 3dp IndicatorColor bar on the right edge of
	// the rail. NavRail cells carry their own SecondaryContainer pill
	// indicator, and stepper rails carry state dots, so the side bar is
	// suppressed there to avoid a redundant double marker.
	indColV := tv.IndicatorColor.Or(tok.Primary)
	if activeIdx := tv.group.Active(); activeIdx >= 0 && !tv.tabHiddenAt(activeIdx) && !tv.NavRail && !tv.Stepper {
		if ab := tv.group.Button(activeIdx); ab != nil {
			ab2 := ab.Bounds()
			s.FillRect(image.Rect(railRect.Right()-tabIndicatorSize(), ab2.Y, railRect.Right(), ab2.Y+ab2.H), indColV)
		}
	}

	sepColV := tv.SeparatorColor.Or(tok.OutlineVariant)
	if sepColV.A > 0 {
		s.FillRect(image.Rect(railRect.Right()-1, railRect.Y, railRect.Right(), railRect.Y+railRect.H), sepColV)
	}

	tv.stack.Draw(s)

	// The rail-end "+" is a real icon button (see layoutAddButton),
	// drawn last so it sits over the rail surface. No fill paints
	// behind it.
	if tv.showAddButton() && tv.addButton != nil {
		tv.addButton.Draw(s)
	}
	if tv.showStripMenu() && tv.menuButton != nil {
		tv.menuButton.Draw(s)
	}
}

// drawRail paints the live rail onto target: the composed step rail while
// Stepper mode shows it, else the button group.
func (tv *TabView) drawRail(target canvas.Surface) {
	if tv.stepperRail() {
		tv.steps.Draw(target)
		return
	}
	tv.group.Draw(target)
}

// shouldPaintCloseAt reports whether the close-button affordance for the
// tab at i should render this frame. The active tab always shows its × —
// its reserved close slot is never empty. Otherwise the close button
// paints whenever EITHER half of the tab — the label button or the close
// button itself — is hovered. Considering only the label button created a
// "vanishing X" bug: the cursor moved off the label as it crossed onto the
// X, hover flipped to the close button, the predicate dropped, and the X
// disappeared mid-aim.
//
// A pointer that cannot hover (a finger) has no hover state to reveal the ×
// with, so when core.HoverAvailable() is false every tab with a close button
// shows it. The badge yields to it exactly as it does on hover
// (badgeShouldPaintAt), so a tab with both shows the ×.
func (tv *TabView) shouldPaintCloseAt(i int) bool {
	if i < 0 || i >= len(tv.closeButtons) || tv.tabHiddenAt(i) {
		return false
	}
	cb := tv.closeButtons[i]
	if cb == nil {
		return false
	}
	if !core.HoverAvailable() {
		return true
	}
	if i == tv.group.Active() {
		return true
	}
	// When the tab is hovered, the close × ALWAYS wins — even on a tab
	// with a visible badge (dirty dot). The badge draw loop checks
	// the inverse predicate (badgeShouldPaintAt) and steps out of the
	// close slot so the two affordances swap cleanly on hover instead
	// of the badge silently hiding the close button forever.
	btn := tv.group.Button(i)
	if btn != nil && btn.IsHovered() {
		return true
	}
	if cb.IsHovered() {
		return true
	}
	return false
}

// badgeShouldPaintAt reports whether tab i's badge should paint this
// frame. The badge yields to the close × when the tab is hovered AND a
// close button exists — the two share the close-button slot and the
// close takes precedence on hover (Chrome / VS Code / IntelliJ
// convention: "the dirty dot is also your close target").
func (tv *TabView) badgeShouldPaintAt(i int) bool {
	if !tv.badgeVisibleAt(i) {
		return false
	}
	// No close button on this tab → badge always paints.
	if i >= len(tv.closeButtons) || tv.closeButtons[i] == nil {
		return true
	}
	// Close button exists — hide the badge while the close is taking
	// over its slot. shouldPaintCloseAt already encodes the hover rule.
	return !tv.shouldPaintCloseAt(i)
}
