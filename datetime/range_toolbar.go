package datetime

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"
	"image"
	"math"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// toolbarEmptyLabel is the trigger text of a picker with no value.
const toolbarEmptyLabel = "Select dates"

// rangeToolbar is the Toolbar-mode half of a DateRangePicker: the trigger
// button that is the picker's face, and, while the popover is open, the
// widgets of its body.
//
// **invariant:** the popover body is built afresh on every open from the
// committed value, so a Cancel, an Escape or an outside click discards the
// draft with it; only Apply copies draft into value and publishes through
// changed, exactly once. Rail and calendar picks write draft alone. The rail
// highlights the preset equal to draft, else "Custom range…", else nothing.
type rangeToolbar struct {
	trigger *inputs.Button
	cons    *Constraints

	// Open-popover widgets; nil while closed.
	rail          *inputs.ButtonGroup
	summary       *inputs.Label
	cancel, apply *inputs.Button
	static        *DateRangePicker
	shortcuts     []PickerShortcut
	bodyContainer *inputs.Container
}

// toolbarRule is a 1px vertical rule in OutlineVariant.
type toolbarRule struct{ *core.BaseWidget }

func newToolbarRule(id string) *toolbarRule {
	r := &toolbarRule{core.NewBaseWidget(id)}
	r.SetSelf(r)
	r.SetStretch(0, 1)
	r.SkipTabStop = true
	return r
}

func (r *toolbarRule) Measure(render.Constraints) render.Size { return render.Size{W: 1} }
func (r *toolbarRule) Layout(b render.Rect)                   { r.SetBounds(b) }
func (r *toolbarRule) Draw(s canvas.Surface) {
	b := r.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	col := theme.Active().Tokens.OutlineVariant
	s.FillRect(image.Rect(b.X, b.Y, b.X+1, b.Y+b.H), col)
}

// toolbarAnchor is the popover's anchor: the trigger's rect plus a Space(1)
// strip below it, which is the gap the popover paper (flush below its anchor)
// leaves to the trigger. Every other widget method is the trigger's.
type toolbarAnchor struct {
	core.Widget
	gap int
}

func (a toolbarAnchor) Bounds() render.Rect {
	b := a.Widget.Bounds()
	b.H += a.gap
	return b
}

// toolbarShortcuts is the rail's presets: Shortcuts, else ToolbarShortcuts.
func (p *DateRangePicker) toolbarShortcuts() []PickerShortcut {
	if p.Shortcuts != nil {
		return p.Shortcuts
	}
	return ToolbarShortcuts()
}

func sameRange(a, b Range) bool { return a.Start.Equal(b.Start) && a.End.Equal(b.End) }

// shortcutMatch is the index of the first shortcut whose range for now equals
// r, or -1.
func shortcutMatch(sc []PickerShortcut, r Range, now time.Time) int {
	for i, s := range sc {
		if s.Range != nil && sameRange(rangeDateOnly(s.Range(now)), r) {
			return i
		}
	}
	return -1
}

// formatRangeDates writes r as "Oct 29 – Nov 27, 2026" ("Dec 20, 2025 –
// Jan 4, 2026" across years, one date when the ends are equal).
func formatRangeDates(r Range) string {
	const full = "Jan 2, 2006"
	switch {
	case r.Start.IsZero() && r.End.IsZero():
		return ""
	case r.End.IsZero():
		return r.Start.Format(full) + " – …"
	case r.Start.IsZero() || r.Start.Equal(r.End):
		return r.End.Format(full)
	case r.Start.Year() == r.End.Year():
		return r.Start.Format("Jan 2") + " – " + r.End.Format(full)
	}
	return r.Start.Format(full) + " – " + r.End.Format(full)
}

// toolbarSummary is the footer text: the dates and the inclusive day count.
func toolbarSummary(r Range) string {
	if r.IsEmpty() {
		return "No dates selected"
	}
	s := formatRangeDates(r)
	if !r.IsComplete() {
		return s
	}
	days := int(math.Round(r.End.Sub(r.Start).Hours()/24)) + 1
	if days < 1 {
		days = 1
	}
	if days == 1 {
		return s + " · 1 day"
	}
	return fmt.Sprintf("%s · %d days", s, days)
}

// triggerText is the committed value as the trigger shows it: the label of
// the first shortcut matching it, else the formatted dates, else "Select dates".
func (p *DateRangePicker) triggerText() string {
	if p.value.IsEmpty() {
		return toolbarEmptyLabel
	}
	if i := shortcutMatch(p.toolbarShortcuts(), p.value, clock.Now()); i >= 0 {
		return p.toolbarShortcuts()[i].Label
	}
	return formatRangeDates(p.value)
}

func (p *DateRangePicker) updateTrigger() {
	if p.tb != nil {
		p.tb.trigger.SetText(p.triggerText())
	}
}

// initToolbar builds the trigger and wires the Toolbar mode.
func (p *DateRangePicker) initToolbar(id string, h pickerHooks[Range]) {
	t := &rangeToolbar{}
	p.tb = t
	b := inputs.NewButton(id+"-trigger", toolbarEmptyLabel)
	b.SetVariant(theme.ButtonOutlined)
	b.SetSize(theme.ButtonSizeSmall)
	b.SetStartIcon("calendar_today")
	b.SetEndIcon(theme.IconExpandMore)
	b.SubscribeClicked(p.openToolbar)
	prev := b.OnKeyDown
	b.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyArrowDown {
			p.openToolbar()
			ev.Handled = true
			return
		}
		if prev != nil {
			prev(ev)
		}
	}
	t.trigger = b
	h.toFace = func(Range) { p.updateTrigger() }
	h.constrain = func(c Constraints) {
		t.cons = &c
		if t.static != nil {
			t.static.SetConstraints(c)
		}
	}
	p.configure(Toolbar, nil, b, h)
}

// activeShortcut is the rail member that stands for draft.
func (p *DateRangePicker) activeShortcut() int {
	sc := p.tb.shortcuts
	if i := shortcutMatch(sc, p.draft, clock.Now()); i >= 0 {
		return i
	}
	for i, s := range sc {
		if s.Range == nil {
			return i
		}
	}
	return -1
}

// syncDraft refreshes the summary, the rail highlight and Apply from draft.
func (p *DateRangePicker) syncDraft(rail bool) {
	t := p.tb
	t.summary.SetText(toolbarSummary(p.draft))
	t.apply.SetEnabled(p.draft.IsComplete())
	if rail {
		t.rail.SetActive(p.activeShortcut())
	}
}

// Open opens the Toolbar popover on the committed value, as a click on the
// trigger does; it does nothing in any other mode, while the popover is open,
// or when the picker is disabled or read-only.
func (p *DateRangePicker) Open() {
	if p.Mode == Toolbar {
		p.openToolbar()
	}
}

// openToolbar opens the popover on the committed value. A disabled or
// read-only picker does not open, nor does one that this press on the trigger
// has just closed.
func (p *DateRangePicker) openToolbar() {
	if p.pop != nil || !p.Enabled() || p.ReadOnly() || core.EffectiveAccess(p) == core.AccessRead {
		return
	}
	t := p.tb
	id := p.ID()
	tk := theme.Active().Tokens
	anchor := toolbarAnchor{t.trigger, tk.Space(1)}
	if inputs.PopoverClosedByPress(id+"-popup", anchor) {
		return
	}
	p.draft = p.value
	t.shortcuts = p.toolbarShortcuts()

	t.static = newDateRangePicker(id+"-static", Static, 2)
	if t.cons != nil {
		t.static.SetConstraints(*t.cons)
	}
	t.static.SetValue(p.draft)
	if p.draft.IsEmpty() {
		for i, c := range t.static.cals {
			c.SetDisplay(monthOffset(clock.Now(), i))
		}
	}
	t.static.SubscribeChanged(func(r Range) {
		p.draft = r
		p.syncDraft(true)
	})

	rail := inputs.NewButtonGroup(id+"-rail", theme.ButtonText)
	rail.Look = inputs.ButtonGroupNavigation
	rail.Vertical = true
	rail.SetSize(theme.ButtonSizeSmall)
	for i, s := range t.shortcuts {
		rail.AddButton(fmt.Sprintf("%s-rail-%d", id, i), s.Label)
	}
	rail.SubscribeChanged(func(i int) {
		if i >= 0 && i < len(t.shortcuts) {
			p.pickShortcut(i, true)
		}
	})
	t.rail = rail

	t.summary = inputs.NewLabel(id+"-summary", "")
	t.summary.Typography = theme.UITextStyleBody
	t.summary.SetTextColor(tk.OnSurfaceVariant)
	t.summary.SetStretch(1, 0)
	t.cancel = inputs.NewButton(id+"-cancel", "Cancel")
	t.cancel.SetVariant(theme.ButtonText)
	t.cancel.SetSize(theme.ButtonSizeSmall)
	t.cancel.SubscribeClicked(p.cancelToolbar)
	t.apply = inputs.NewButton(id+"-apply", "Apply")
	t.apply.SetVariant(theme.ButtonFilled)
	t.apply.SetSize(theme.ButtonSizeSmall)
	t.apply.SubscribeClicked(p.applyToolbar)

	top := inputs.NewContainer(id + "-top")
	top.SetVariant(theme.ContainerPlain)
	top.SetLayout(layout.NewHorizontalLayout(tk.Space(theme.GapUnitLoose)))
	top.AddChild(rail)
	top.AddChild(newToolbarRule(id + "-rule"))
	top.AddChild(t.static)

	foot := inputs.NewContainer(id + "-foot")
	foot.SetVariant(theme.ContainerPlain)
	fl := layout.NewHorizontalLayout(tk.Space(theme.GapUnitDefault))
	fl.CrossAlign = core.AlignCenter
	foot.SetLayout(fl)
	foot.AddChild(t.summary)
	foot.AddChild(t.cancel)
	foot.AddChild(t.apply)

	body := inputs.NewContainer(id + "-body")
	body.SetVariant(theme.ContainerPlain)
	bl := layout.NewVerticalLayout(tk.Space(theme.GapUnitLoose))
	bl.InnerPadding = render.Box{Top: tk.Space(theme.InsetUnitMd), Right: tk.Space(theme.InsetUnitMd), Bottom: tk.Space(theme.InsetUnitMd), Left: tk.Space(theme.InsetUnitMd)}
	body.SetLayout(bl)
	body.AddChild(top)
	body.AddChild(inputs.NewSeparator(id + "-sep"))
	body.AddChild(foot)
	body.OnKeyDown = p.toolbarKey
	t.bodyContainer = body

	p.syncDraft(true)

	pop := inputs.NewPopover(id+"-popup", anchor, body)
	pop.Fixed = true
	pop.SetOnDismiss(func() {
		p.pop = nil
		core.FireUnmount(body) // the next open builds another
	})
	p.pop = pop
	pop.Show()
	pop.Layout(render.Rect{})
	dispatch.SetFocus(p.railFocus())
}

// monthOffset is the first day of the month i months after base's own month,
// starting from base's first-of-month. AddDate normalises a day-of-month past
// the target month's length (31 January + 1 month = "31 February" = 3 March),
// so the stagger has to be counted from a first-of-month, which every month
// has.
func monthOffset(base time.Time, i int) time.Time {
	return firstOfMonth(base).AddDate(0, i, 0)
}

// railFocus is the rail member that takes focus: the active one, else the first.
func (p *DateRangePicker) railFocus() core.Widget {
	r := p.tb.rail
	if b := r.Button(max(r.Active(), 0)); b != nil {
		return b
	}
	return p.tb.trigger
}

// pickShortcut applies rail member i to the draft. "Custom range…" (no
// Range) changes nothing and, when toCalendar, hands focus to the first
// calendar. The rail highlight stays on the member picked.
func (p *DateRangePicker) pickShortcut(i int, toCalendar bool) {
	t := p.tb
	s := t.shortcuts[i]
	if s.Range == nil {
		t.rail.SetActive(i)
		if toCalendar && len(t.static.cals) > 0 {
			dispatch.SetFocus(t.static.cals[0])
		}
		return
	}
	r := rangeDateOnly(s.Range(clock.Now()))
	p.draft = r
	t.static.SetValue(r)
	p.syncDraft(false)
	t.rail.SetActive(i)
}

// closeToolbar closes the popover without committing and returns focus to
// the trigger.
func (p *DateRangePicker) closeToolbar() {
	if p.pop == nil {
		return
	}
	p.closePopup()
	p.tb.rail, p.tb.static, p.tb.bodyContainer = nil, nil, nil
	dispatch.SetFocus(p.tb.trigger)
}

func (p *DateRangePicker) cancelToolbar() { p.closeToolbar() }

// applyToolbar commits the draft, publishes once and closes.
func (p *DateRangePicker) applyToolbar() {
	if p.pop == nil || !p.draft.IsComplete() {
		return
	}
	p.value = p.draft
	p.updateTrigger()
	p.changed.Publish(p.value)
	p.closeToolbar()
}

// toolbarKey is the popover's keyboard, reached by key events bubbling from
// the focused widget: Escape cancels; Up / Down in the rail move the active
// preset and apply it to the draft; Tab and Shift+Tab cycle rail → first
// calendar → second calendar → Cancel → Apply → rail inside the popover.
func (p *DateRangePicker) toolbarKey(ev *core.KeyEvent) {
	t := p.tb
	if p.pop == nil || t.rail == nil {
		return
	}
	foc := dispatch.Focused()
	switch ev.Key {
	case core.KeyEscape:
		p.closeToolbar()
		ev.Handled = true
	case core.KeyArrowUp, core.KeyArrowDown:
		fb, ok := foc.(*inputs.Button)
		if !ok || t.rail.IndexOf(fb) < 0 {
			return
		}
		i := t.rail.IndexOf(fb)
		if ev.Key == core.KeyArrowUp {
			i--
		} else {
			i++
		}
		i = min(max(i, 0), t.rail.Len()-1)
		dispatch.SetFocus(t.rail.Button(i))
		p.pickShortcut(i, false)
		ev.Handled = true
	case core.KeyTab:
		stops := []core.Widget{p.railFocus()}
		for _, c := range t.static.cals {
			stops = append(stops, c)
		}
		stops = append(stops, t.cancel)
		if t.apply.Enabled {
			stops = append(stops, t.apply)
		}
		cur := -1
		if fb, ok := foc.(*inputs.Button); ok && t.rail.IndexOf(fb) >= 0 {
			cur = 0
		}
		for i, s := range stops {
			if s == foc {
				cur = i
			}
		}
		if cur < 0 {
			return
		}
		step := 1
		if ev.Modifiers&core.ModShift != 0 {
			step = len(stops) - 1
		}
		dispatch.SetFocus(stops[(cur+step)%len(stops)])
		ev.Handled = true
	}
}
