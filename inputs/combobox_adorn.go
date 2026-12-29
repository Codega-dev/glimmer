package inputs

import (
	"image"
	"image/color"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// comboTrailing is the trigger's trailing adornment: the expand/collapse chevron
// and, when the combo clears all (Clearable, and its chips don't carry a multi
// selection — see ComboBox.clearsAll), a leading clear "✕". It lives as the
// trigger's single EndAdornment so TextInput's Layout handles vertical centring
// + right-edge inset; it draws both glyphs within its own bounds.
//
// The adornment owns the clear interaction itself rather than delegating to
// ComboBox: it is the deepest widget under the ✕, so it receives the mouse-down
// first (before the editable trigger swallows it for caret placement) and with
// ev.Pos already in its own coordinate space (so the hit-test is scroll-correct).
// A handled ✕ click stops there; a click on the chevron isn't handled, so it
// bubbles to the trigger's open/close.
//
// The clear slot is always reserved when Clearable (so toggling a selection
// never relayouts the field), but the ✕ only appears — per the Material 3/MUI hover
// pattern — while the menu is expanded or the adornment is hovered, and only
// when there's a selection to clear (no dead control). A disabled or
// read-only combo shows neither the ✕ nor the chevron: neither can act, so
// both hide (the slot stays reserved, so the value does not move). The click is gated on
// the selection, not on Expanded, because the popover dismisses on the same
// click (flipping Expanded false) before this handler runs.
type comboTrailing struct {
	*core.BaseWidget
	cb       *ComboBox
	hovered  bool // pointer over the adornment (reveals the ✕)
	hotClear bool // pointer over the ✕ specifically (state-layer halo)
}

func newComboTrailing(cb *ComboBox) *comboTrailing {
	a := &comboTrailing{
		BaseWidget: core.NewBaseWidget(cb.ID() + "_trailing"),
		cb:         cb,
	}
	a.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || a.cb.inert() {
			return
		}
		if a.cb.clearsAll() && a.cb.hasSelection() && a.clearRect().Contains(ev.Pos.X, ev.Pos.Y) {
			a.cb.ClearSelection()
			ev.Handled = true // don't let it fall through to open/close
		}
	}
	a.OnMouseMove = func(ev *core.MouseMoveEvent) {
		hot := !a.cb.inert() && a.cb.clearsAll() && a.cb.hasSelection() && a.clearRect().Contains(ev.Pos.X, ev.Pos.Y)
		if !a.hovered || hot != a.hotClear {
			a.hovered, a.hotClear = true, hot
			a.RepaintSelf()
		}
	}
	a.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered && (a.hovered || a.hotClear) {
			a.hovered, a.hotClear = false, false
			a.RepaintSelf()
		}
	}
	return a
}

// comboChevronSize is sized to fit the field's text row so tight cell
// layouts (e.g., a ComboBox in a tree row constrained to BasicTextHeight)
// don't break the bounds-containment invariant. The clear ✕ matches it.
func comboChevronSize() int { return render.BasicTextHeight }

// comboClearGap separates the clear ✕ from the chevron (token-driven).
func comboClearGap() int {
	if g := theme.Active().Tokens.Space(1); g > 0 {
		return g
	}
	return 4
}
func (a *comboTrailing) Measure(_ render.Constraints) render.Size {
	w := comboChevronSize()
	if a.cb.clearsAll() {
		w += comboClearGap() + comboChevronSize()
	}
	return render.Size{W: w, H: comboChevronSize()}
}

// clearRect is the absolute rect of the clear ✕ (the left slot), or the zero
// Rect when the combo isn't Clearable. ComboBox.OnMouseDown / OnMouseMove use it
// for hit-testing + hover.
func (a *comboTrailing) clearRect() render.Rect {
	if !a.cb.clearsAll() {
		return render.Rect{}
	}
	b := a.Bounds()
	return render.Rect{X: b.X, Y: b.Y + (b.H-comboChevronSize())/2, W: comboChevronSize(), H: comboChevronSize()}
}
func (a *comboTrailing) chevronRect() render.Rect {
	b := a.Bounds()
	return render.Rect{X: b.X + b.W - comboChevronSize(), Y: b.Y + (b.H-comboChevronSize())/2, W: comboChevronSize(), H: comboChevronSize()}
}
func (a *comboTrailing) Draw(s canvas.Surface) {
	if a.cb.inert() {
		return // disabled or read-only: no control here can act, so none shows
	}
	tok := theme.Active().Tokens

	// Clear ✕ in the left slot — shown only while the menu is expanded or the
	// adornment is hovered (Material 3/MUI clear-on-hover), and only when there's a
	// selection to clear (no dead control).
	if a.cb.clearsAll() && a.cb.hasSelection() && (a.cb.Expanded() || a.hovered) {
		drawClearGlyph(s, a.clearRect(), tok.OnSurfaceVariant, a.hotClear, false)
	}

	// Chevron in the right slot.
	name := "expand_more"
	if a.cb.Expanded() {
		name = "expand_less"
	}
	r := a.chevronRect()
	img := theme.Active().ResolveIcon(name, r.W)
	if img == nil {
		return
	}
	s.DrawImageRectTinted(img,
		image.Rect(r.X, r.Y, r.X+img.Bounds().Dx(), r.Y+img.Bounds().Dy()),
		color.RGBA{tok.OnSurface.R, tok.OnSurface.G, tok.OnSurface.B, 255})
}

// comboChipAdornment hosts the leading chips strip as real Chip widgets —
// one small outlined Chip per non-empty entry of ComboBox.activeChips —
// laid out left to right inside the trigger's StartAdornment slot. It walks
// ComboBox.Chips at sync time so callers can mutate the slice without
// rewiring the adornment. The chips are never exposed through Children: a
// click anywhere but a chip's ✕ must fall through to the trigger so it still
// opens the list (see the comment on comboTrailing).
//
// When the chips carry a multi selection (ComboBox.chipsCarrySelection) the
// hovered chip — and only it — turns Deletable, growing a ✕ that removes its
// value. No slot is reserved: the hovered chip widens and the chips after it
// shift, then settle back when the pointer leaves. The adornment owns that
// interaction, like comboTrailing owns its clear: it is the deepest widget
// under the chips, so it hit-tests the hovered chip's ✕ itself and handles
// only a press on it; every other press stays unhandled and bubbles to the
// trigger.
type comboChipAdornment struct {
	*core.BaseWidget
	cb        *ComboBox
	chips     []*Chip
	vals      []string // per chip: the selection value it removes ("" for static)
	selection bool     // the chips were built as selection chips
	status    []bool   // per chip: built as a status chip
	tones     []Tone   // per chip: the status chip's tone

	hot int // index of the hovered chip, or -1
}

func newComboChipAdornment(cb *ComboBox) *comboChipAdornment {
	a := &comboChipAdornment{
		BaseWidget: core.NewBaseWidget(cb.ID() + "_chip"),
		cb:         cb,
		hot:        -1,
	}
	a.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || !a.removable() {
			return
		}
		i := a.chipAt(ev.Pos.X, ev.Pos.Y)
		if i < 0 || !a.chips[i].pointInDelete(ev.Pos.X, ev.Pos.Y) {
			return // not on a ✕: bubble to the trigger (open / caret)
		}
		ev.Handled = true
		a.setHot(-1, false)
		a.cb.deselectValue(a.vals[i])
	}
	a.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if !a.removable() {
			a.setHot(-1, false)
			return
		}
		i := a.chipAt(ev.Pos.X, ev.Pos.Y)
		a.setHot(i, i >= 0 && a.chips[i].pointInDelete(ev.Pos.X, ev.Pos.Y))
	}
	a.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			a.setHot(-1, false)
		}
	}
	return a
}

// removable reports whether the chips are per-value removable right now: they
// carry the selection and the combo can act (enabled and not read-only) — an
// inert combo's chips never reveal a ✕.
func (a *comboChipAdornment) removable() bool {
	return a.cb.chipsCarrySelection() && !a.cb.inert()
}

// chipAt returns the index of the chip under (x, y), or -1.
func (a *comboChipAdornment) chipAt(x, y int) int {
	for i, c := range a.chips {
		if c.Bounds().Contains(x, y) {
			return i
		}
	}
	return -1
}

// setHot makes chip i the only Deletable one (its ✕ shows) and marks whether
// the pointer is on that ✕ (its state-layer halo). A ✕ appearing or going
// changes chip widths, so that relayouts the strip (Repaint); a halo-only
// change just repaints. No-op when nothing changed.
func (a *comboChipAdornment) setHot(i int, onDelete bool) {
	a.hot = i
	resized, halo := false, false
	for j, c := range a.chips {
		del := j == i
		hotDel := del && onDelete
		if c.Deletable != del {
			c.Deletable = del
			resized = true
		}
		if c.hotDelete != hotDel {
			c.hotDelete = hotDel
			halo = true
		}
	}
	switch {
	case resized:
		a.Repaint()
	case halo:
		a.RepaintSelf()
	}
}

// syncChips rebuilds the Chip widgets exactly when the chip list changed:
// the same count with the same icon name and text per index keeps the
// steady-state slice, so a steady-state Measure, Layout or Draw allocates
// nothing. Chips it discards are released with core.FireUnmount because
// they are never removed through RemoveChild. Each chip is a small
// outlined Chip (today's pill look, now from the chip's own tokens) with
// its parent set so repaints bubble. The trigger's enabled state is
// mirrored onto the chips on every sync, so a disabled ComboBox dims them.
func (a *comboChipAdornment) syncChips() {
	active := a.cb.activeChips()
	deletable := a.cb.chipsCarrySelection()
	n := 0
	for i := range active {
		if active[i].IconName != "" || active[i].Text != "" {
			n++
		}
	}
	if len(a.chips) == n && a.selection == deletable {
		same := true
		j := 0
		for i := range active {
			if active[i].IconName == "" && active[i].Text == "" {
				continue
			}
			c := a.chips[j]
			if c.Icon != active[i].IconName || c.Label.Text != active[i].Text ||
				a.vals[j] != active[i].value || a.status[j] != active[i].status ||
				a.tones[j] != active[i].tone {
				same = false
				break
			}
			j++
		}
		if same {
			for _, c := range a.chips {
				c.SetEnabled(a.cb.input.Enabled)
			}
			if !a.removable() && a.hot >= 0 {
				a.setHot(-1, false) // disabled under the pointer: drop the revealed ✕
			}
			return
		}
	}
	for _, c := range a.chips {
		core.FireUnmount(c)
	}
	a.chips = a.chips[:0]
	a.vals = a.vals[:0]
	a.status = a.status[:0]
	a.tones = a.tones[:0]
	a.selection = deletable
	a.hot = -1 // the chip set moved; the next mouse move re-finds the hovered chip
	j := 0
	for i := range active {
		if active[i].IconName == "" && active[i].Text == "" {
			continue
		}
		var c *Chip
		if active[i].status {
			c = NewStatusChip(a.cb.ID()+"_chip_"+strconv.Itoa(j), active[i].Text, active[i].IconName, active[i].tone)
		} else {
			c = NewChip(a.cb.ID()+"_chip_"+strconv.Itoa(j), active[i].Text)
			c.SetChipSize(ChipSizeSmall)
			c.SetChipVariant(ChipOutlined)
			c.Icon = active[i].IconName
		}
		// Chips start without a ✕; setHot grows one on the hovered
		// selection chip.
		c.SetParent(a)
		c.SetEnabled(a.cb.input.Enabled)
		a.chips = append(a.chips, c)
		a.vals = append(a.vals, active[i].value)
		a.status = append(a.status, active[i].status)
		a.tones = append(a.tones, active[i].tone)
		j++
	}
}

func (a *comboChipAdornment) Measure(_ render.Constraints) render.Size {
	a.syncChips()
	row := a.cb.smallChipRow()
	if len(a.chips) == 0 {
		if row {
			return render.Size{W: a.emptyRowWidth(), H: chipFieldRowHeight()}
		}
		return render.Size{}
	}
	gap := theme.Active().Tokens.Space(1)
	totalW := 0
	maxH := 0
	for i, c := range a.chips {
		sz := c.Measure(render.Constraints{})
		if i > 0 {
			totalW += gap
		}
		totalW += sz.W
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	if row {
		// One Small chip row plus Space(1) above and below, and the same
		// inset on the leading edge, so the 2px ring never touches a chip.
		return render.Size{W: gap + totalW, H: chipFieldRowHeight()}
	}
	return render.Size{W: totalW, H: maxH}
}

// emptyRowWidth is the width an empty Small chip row reserves: exactly what
// keeps the prompt and the resting label at the field's padding, where they
// sit in a combo without a chip strip (the frame starts the text one gap
// past the strip, and the strip spans the whole box height).
func (a *comboChipAdornment) emptyRowWidth() int {
	w := a.cb.input.themedStyle().Padding.Left - theme.Active().Tokens.Space(theme.GapUnitDefault)
	if w < 0 {
		return 0
	}
	return w
}

func (a *comboChipAdornment) Layout(r render.Rect) {
	a.syncChips()
	a.SetBounds(r)
	gap := theme.Active().Tokens.Space(1)
	x := r.X
	if a.cb.smallChipRow() {
		x += gap
	}
	for _, c := range a.chips {
		sz := c.Measure(render.Constraints{})
		y := r.Y + (r.H-sz.H)/2
		if y < r.Y {
			y = r.Y
		}
		c.Layout(render.Rect{X: x, Y: y, W: sz.W, H: sz.H})
		x += sz.W + gap
	}
}
func (a *comboChipAdornment) Draw(s canvas.Surface) {
	a.syncChips()
	for _, c := range a.chips {
		c.Draw(s)
	}
}
func comboMinWidth() int { return theme.Active().Tokens.Space(comboMinWidthMult) }

// smallChipRow reports whether the trigger is a Small chip field: its chips
// carry a multi selection (Multiple with ChipDisplay, or an editable
// Multiple) in a Small form field. The value area of such a field holds
// chips, so it reserves one Small chip row plus Space(1) above and below —
// 24 + 8 = 32, the frame's content rule — whether or not a chip is present,
// and the field does not jump from 24 to 32 when the first value is added.
// At Medium and Large the 40 / 48 box already holds that row; Bare keeps its
// cell geometry.
func (c *ComboBox) smallChipRow() bool {
	return c.chipsCarrySelection() && c.input.Size() == theme.TextInputSizeSmall &&
		c.input.Variant() != theme.TextInputBare
}

// chipFieldRowHeight is a chip field's row at Small: one Small chip (the
// chip's own height unit, never copied) plus Space(1) above and below.
func chipFieldRowHeight() int {
	return smallChipHeight() + 2*theme.Active().Tokens.Space(1)
}
