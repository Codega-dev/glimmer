package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// IconDropdownOption is one choice in an IconDropdown: the icon the
// trigger shows while selected and the label its menu row shows. Picks are
// observed via SubscribeChanged with the picked index (the menu is a detour,
// not a second path) — there is no per-option callback.
type IconDropdownOption struct {
	Icon  string
	Label string
	// Disabled greys the menu row and blocks its click. False (enabled)
	// is the zero value.
	Disabled bool
}

// IconDropdown is a space-conserving selector: a single icon button
// showing the active option; clicking it opens a menu of every option.
// It is how a toolbar keeps a mutually-exclusive cluster (text alignment,
// line spacing) readable at one slot instead of N — both as a standalone
// control and as the compact representation of a collapsed ButtonGroup
// section (see Toolbar).
//
// Options arrive in code (AddOption); the trigger button is declared in
// Build (icondropdown.glimmer.go). Selection is widget state: Select
// drives it, Selected reads it, SubscribeChanged observes picks.
//
// **invariant:** Selected is -1 when there are no options, else a valid
// option index; the trigger always shows the selected option's icon.
type IconDropdown struct {
	*core.BaseWidget

	button   *Button
	options  []IconDropdownOption
	selected int
	menu     *Menu
	changed  core.Publisher[int]
}

// NewIconDropdown builds an empty dropdown; options follow via AddOption.
// At read access (core.AccessRead, own or inherited) the selected option's
// icon shows at full strength inside the same faint OutlineVariant ring a
// read-only text field has, clicks and keys open no menu and change nothing,
// and no hover or press layer paints; a disabled dropdown that is also read
// looks disabled.
func NewIconDropdown(id string) *IconDropdown {
	d := &IconDropdown{BaseWidget: core.NewBaseWidget(id), selected: -1}
	d.SetSelf(d)
	d.Build()
	d.wire()
	return d
}

// wire resolves the trigger Build() declared, by its fixed id, and attaches
// the click that opens the menu. At read access the trigger's own hover,
// press, click and key handlers are gated too, so no hover or press layer
// paints and keys open no menu.
func (d *IconDropdown) wire() {
	d.button = core.FindByID(d, d.ID()+"_trigger").(*Button)
	isRead := func() bool { return core.EffectiveAccess(d) == core.AccessRead }
	if hover := d.button.OnHover; hover != nil {
		d.button.OnHover = func(ev *core.HoverEvent) {
			if isRead() {
				core.SetCursorShape(core.CursorShapeDefault)
				if d.button.IsHovered() {
					d.button.SetHovered(false)
				}
				return
			}
			hover(ev)
		}
	}
	if down := d.button.OnMouseDown; down != nil {
		d.button.OnMouseDown = func(ev *core.MouseEvent) {
			if !isRead() {
				down(ev)
			}
		}
	}
	if click := d.button.OnClick; click != nil {
		d.button.OnClick = func(ev *core.MouseEvent) {
			if !isRead() {
				click(ev)
			}
		}
	}
	if key := d.button.OnKeyDown; key != nil {
		d.button.OnKeyDown = func(ev *core.KeyEvent) {
			if !isRead() {
				key(ev)
			}
		}
	}
	d.button.SubscribeClicked(func() {
		if isRead() {
			return
		}
		d.openMenu()
	})
}

// AddOption appends a choice and returns its index. The first option added
// becomes the selection.
func (d *IconDropdown) AddOption(opt IconDropdownOption) int {
	d.options = append(d.options, opt)
	if d.selected < 0 {
		d.selected = 0
		d.syncTrigger()
	}
	d.Repaint()
	return len(d.options) - 1
}

// Options returns the choices in order.
func (d *IconDropdown) Options() []IconDropdownOption {
	return append([]IconDropdownOption(nil), d.options...)
}

// Selected returns the active option index, or -1 when empty.
func (d *IconDropdown) Selected() int { return d.selected }

// Tooltip returns the icon trigger's hover text.
func (d *IconDropdown) Tooltip() string { return d.button.Tooltip }

// SetTooltip sets the icon trigger's hover text.
func (d *IconDropdown) SetTooltip(text string) { d.button.SetTooltip(text) }

// Value returns the selected option's label ("" when nothing is
// selected) — the bindable value, mirroring ComboBox: labels flow into
// queries and record fields, indices stay widget state.
func (d *IconDropdown) Value() string {
	if d.selected >= 0 && d.selected < len(d.options) {
		return d.options[d.selected].Label
	}
	return ""
}

// SetValue selects the first option with a matching label, re-pointing
// the trigger without running any click. No match leaves the selection
// untouched.
func (d *IconDropdown) SetValue(label string) {
	for i, opt := range d.options {
		if opt.Label == label {
			d.selected = i
			d.syncTrigger()
			d.Repaint()
			return
		}
	}
}

// Select makes idx the selection (re-pointing the trigger icon) without
// running its click. Out-of-range indices are ignored.
func (d *IconDropdown) Select(idx int) {
	if idx < 0 || idx >= len(d.options) {
		return
	}
	d.selected = idx
	d.syncTrigger()
	d.Repaint()
}

// SyncSelected adopts an externally owned selection (a collapsed
// ButtonGroup section's Active()) without running any click, so the
// compact trigger tracks the group it stands in for.
func (d *IconDropdown) SyncSelected(idx int) { d.Select(idx) }

// SubscribeChanged registers fn to fire with the picked index on every
// menu pick (not on programmatic Select).
func (d *IconDropdown) SubscribeChanged(fn func(int)) func() {
	return d.changed.Subscribe(fn)
}

// Clear drops every option, resetting the selection to none.
func (d *IconDropdown) Clear() {
	d.options = nil
	d.selected = -1
	d.syncTrigger()
	d.Repaint()
}

func (d *IconDropdown) Measure(c render.Constraints) render.Size {
	if d.button == nil {
		return d.ClampToHints(render.Size{}, c)
	}
	return d.ClampToHints(d.button.Measure(c), c)
}

func (d *IconDropdown) Layout(r render.Rect) {
	d.SetBounds(r)
	if d.button != nil {
		d.button.Layout(r)
	}
}

// Draw paints the trigger, and at read access the faint OutlineVariant ring
// around it, like a read-only text field. The ring takes the trigger's own
// shape, as Button's focus ring does, so it follows the button's corners.
func (d *IconDropdown) Draw(s canvas.Surface) {
	d.BaseWidget.Draw(s)
	if d.button == nil || core.EffectiveAccess(d) != core.AccessRead || !d.button.Enabled {
		return
	}
	b := d.Bounds()
	radius := theme.ShapeRadius(d.button.Shape(), b.W, b.H)
	render.DrawRoundedOutline(s, b, radius, 1, theme.Active().Tokens.OutlineVariant)
}

// syncTrigger points the trigger button at the selected option's icon.
func (d *IconDropdown) syncTrigger() {
	if d.button == nil {
		return
	}
	if d.selected >= 0 && d.selected < len(d.options) {
		d.button.SetStartIcon(d.options[d.selected].Icon)
		return
	}
	d.button.SetStartIcon("")
}

// openMenu reveals the options as a menu anchored under the trigger.
// Each pick adopts the selection and publishes — the menu is a detour,
// not a second path.
func (d *IconDropdown) openMenu() {
	if len(d.options) == 0 || core.EffectiveAccess(d) == core.AccessRead {
		return
	}
	items := make([]menus.MenuItem, 0, len(d.options))
	for i, opt := range d.options {
		i, opt := i, opt
		items = append(items, menus.MenuItem{
			Label:    opt.Label,
			Disabled: opt.Disabled,
			OnClick: func() {
				d.selected = i
				d.syncTrigger()
				d.changed.Publish(i)
				d.Repaint()
			},
		})
	}
	if d.menu == nil {
		d.menu = NewMenu(d.ID()+"_menu", items)
	} else {
		d.menu.Items = items
	}
	d.menu.ShowAnchored(d.button)
}
