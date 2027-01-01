package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var toolbarNow = time.Date(2026, time.November, 27, 12, 0, 0, 0, time.UTC)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// eachToolbarTheme runs f under the Light and the Dark theme.
func eachToolbarTheme(t *testing.T, f func(t *testing.T)) {
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		t.Run(name, func(t *testing.T) {
			prev := theme.Active()
			defer theme.SetTheme(prev)
			theme.SetTheme(th)
			f(t)
		})
	}
}

// newToolbarPicker is a Toolbar picker valued Last 30 days at the fixed now,
// laid out at (40,30), with a dispatcher and popup layer installed.
func newToolbarPicker(t *testing.T) *DateRangePicker {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	t.Cleanup(clock.Set(clock.Fixed(toolbarNow)))
	p := NewDateRangePicker("tb").WithMode(Toolbar)
	p.SetValue(ShortcutLast30Days().Range(toolbarNow))
	sz := p.Measure(render.Constraints{MaxW: 800, MaxH: 600})
	p.Layout(render.Rect{X: 40, Y: 30, W: sz.W, H: sz.H})
	return p
}

// press delivers a key to the focused widget and bubbles it up the parents.
func press(key core.Key, mods core.Modifiers) {
	ev := &core.KeyEvent{Key: key, Modifiers: mods}
	for w := dispatch.Focused(); w != nil && !ev.Handled; w = w.Parent() {
		if cb := w.Base().OnKeyDown; cb != nil {
			cb(ev)
		}
	}
}

func TestToolbarTriggerLook(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		b := p.tb.trigger
		if b.Variant != theme.ButtonOutlined || b.Size != theme.ButtonSizeSmall {
			t.Errorf("trigger is %v %v, want Outlined Small", b.Variant, b.Size)
		}
		if b.Label.IconName != "calendar_today" || b.Label.EndIconName != theme.IconExpandMore {
			t.Errorf("icons %q / %q", b.Label.IconName, b.Label.EndIconName)
		}
		bb := b.Bounds()
		// The chevron sits in the trailing slot at the button's normal end
		// padding (Space(6) on Outlined); the calendar glyph's leading side is
		// the icon-trimmed Space(4).
		tk := theme.Active().Tokens
		lead := b.IconRect().X - bb.X
		trail := bb.Right() - b.EndIconRect().Right()
		if lead != tk.Space(4) || trail != tk.Space(6) {
			t.Errorf("start icon %dpx from the leading edge (want %d), end icon %dpx from the trailing edge (want %d)", lead, tk.Space(4), trail, tk.Space(6))
		}
	})
}

func TestToolbarTriggerLabel(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		if got := p.tb.trigger.Text; got != "Last 30 days" {
			t.Errorf("label %q", got)
		}
		p.SetValue(Range{Start: day(2026, 10, 29), End: day(2026, 11, 20)})
		if got := p.tb.trigger.Text; got != "Oct 29 – Nov 20, 2026" {
			t.Errorf("label %q", got)
		}
		p.SetValue(Range{Start: day(2025, 12, 20), End: day(2026, 1, 4)})
		if got := p.tb.trigger.Text; got != "Dec 20, 2025 – Jan 4, 2026" {
			t.Errorf("label %q", got)
		}
		p.SetValue(Range{})
		if got := p.tb.trigger.Text; got != "Select dates" {
			t.Errorf("label %q", got)
		}
	})
}

func railButton(p *DateRangePicker, label string) *inputs.Button {
	for i := 0; i < p.tb.rail.Len(); i++ {
		if b := p.tb.rail.Button(i); b != nil && b.Text == label {
			return b
		}
	}
	return nil
}

func TestToolbarPresetSetsDraftNotValue(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		var pubs []Range
		p.SubscribeChanged(func(r Range) { pubs = append(pubs, r) })
		before := p.Value()
		p.tb.trigger.TriggerClick()
		if p.pop == nil {
			t.Fatal("click did not open the popover")
		}
		railButton(p, "Last 7 days").TriggerClick()
		want := ShortcutLast7Days().Range(toolbarNow)
		if !sameRange(p.draft, want) {
			t.Errorf("draft %v, want %v", p.draft, want)
		}
		if got := p.tb.static.cals[0].Range(); !sameRange(got, want) {
			t.Errorf("calendar range %v, want %v", got, want)
		}
		if got := p.tb.summary.Text; got != "Nov 21 – Nov 27, 2026 · 7 days" {
			t.Errorf("summary %q", got)
		}
		if !sameRange(p.Value(), before) || len(pubs) != 0 {
			t.Errorf("value changed or published before Apply: %v %v", p.Value(), pubs)
		}
		p.tb.apply.TriggerClick()
		if !sameRange(p.Value(), want) || len(pubs) != 1 || !sameRange(pubs[0], want) {
			t.Errorf("after Apply value %v pubs %v", p.Value(), pubs)
		}
		if p.pop != nil {
			t.Error("Apply left the popover open")
		}
		if dispatch.Focused() != core.Widget(p.tb.trigger) {
			t.Error("focus did not return to the trigger")
		}
		if got := p.tb.trigger.Text; got != "Last 7 days" {
			t.Errorf("trigger %q", got)
		}
	})
}

func TestToolbarCancelDiscards(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		for _, how := range []string{"cancel", "escape", "outside"} {
			p := newToolbarPicker(t)
			n := 0
			p.SubscribeChanged(func(Range) { n++ })
			before := p.Value()
			p.tb.trigger.TriggerClick()
			railButton(p, "Today").TriggerClick()
			switch how {
			case "cancel":
				p.tb.cancel.TriggerClick()
			case "escape":
				dispatch.SetFocus(p.tb.cancel)
				press(core.KeyEscape, 0)
			case "outside":
				dispatch.ActiveDispatcher().PopupLayer().DismissMissed(render.ScreenPoint{X: 1, Y: 1})
			}
			if p.pop != nil {
				t.Errorf("%s: popover still open", how)
			}
			if !sameRange(p.Value(), before) || n != 0 {
				t.Errorf("%s: committed %v (%d publishes)", how, p.Value(), n)
			}
		}
	})
}

func TestToolbarCalendarPickSelectsCustom(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		p.tb.trigger.TriggerClick()
		if got := p.tb.shortcuts[p.tb.rail.Active()].Label; got != "Last 30 days" {
			t.Fatalf("rail starts on %q", got)
		}
		r := Range{Start: day(2026, 10, 29), End: day(2026, 11, 20)}
		p.tb.static.cals[0].SetRange(r.Start, r.End)
		p.tb.static.cals[0].rangeChanged.Publish(r)
		if got := p.tb.shortcuts[p.tb.rail.Active()].Label; got != "Custom range…" {
			t.Errorf("rail on %q, want Custom range…", got)
		}
		if !sameRange(p.draft, r) {
			t.Errorf("draft %v", p.draft)
		}
	})
}

func TestToolbarKeyboard(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		var pubs []Range
		p.SubscribeChanged(func(r Range) { pubs = append(pubs, r) })
		dispatch.SetFocus(p.tb.trigger)
		press(core.KeyArrowDown, 0)
		if p.pop == nil {
			t.Fatal("Down did not open")
		}
		if dispatch.Focused() != core.Widget(p.tb.rail.Button(2)) {
			t.Fatalf("focus %T, want the Last 30 days rail member", dispatch.Focused())
		}
		press(core.KeyArrowDown, 0)
		if dispatch.Focused() != core.Widget(p.tb.rail.Button(3)) {
			t.Error("Down did not move to the next member")
		}
		if want := ShortcutThisQuarter().Range(toolbarNow); !sameRange(p.draft, want) {
			t.Errorf("draft %v, want %v", p.draft, want)
		}
		press(core.KeyArrowUp, 0)
		if dispatch.Focused() != core.Widget(p.tb.rail.Button(2)) {
			t.Error("Up did not move back")
		}
		cals := p.tb.static.cals
		order := []core.Widget{cals[0], cals[1], p.tb.cancel, p.tb.apply, p.tb.rail.Button(2)}
		for i, w := range order {
			press(core.KeyTab, 0)
			if dispatch.Focused() != w {
				t.Fatalf("Tab stop %d: focus %T %v", i, dispatch.Focused(), dispatch.Focused().ID())
			}
		}
		press(core.KeyTab, core.ModShift)
		if dispatch.Focused() != core.Widget(p.tb.apply) {
			t.Error("Shift+Tab did not go back to Apply")
		}
		press(core.KeyEnter, 0)
		if p.pop != nil || len(pubs) != 1 || !sameRange(p.Value(), ShortcutLast30Days().Range(toolbarNow)) {
			t.Errorf("Enter on Apply: open=%v pubs=%v value=%v", p.pop != nil, pubs, p.Value())
		}
	})
}

func TestToolbarLayout(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		p.tb.trigger.TriggerClick()
		tk := theme.Active().Tokens
		tb := p.tb.trigger.Bounds()
		pb := p.pop.Bounds()
		if pb.X != tb.X {
			t.Errorf("popover X %d, trigger X %d", pb.X, tb.X)
		}
		if pb.Y != tb.Bottom()+tk.Space(1) {
			t.Errorf("popover Y %d, want %d", pb.Y, tb.Bottom()+tk.Space(1))
		}
		body := p.tb.bodyContainer
		bl := body.LayoutEngine().Padding()
		s3 := tk.Space(3)
		if bl != (render.Box{Top: s3, Right: s3, Bottom: s3, Left: s3}) {
			t.Errorf("body padding %v, want Space(3) each", bl)
		}
		if gap := p.tb.apply.Bounds().X - p.tb.cancel.Bounds().Right(); gap != tk.Space(2) {
			t.Errorf("footer buttons %dpx apart, want %d", gap, tk.Space(2))
		}
		if p.tb.apply.Variant != theme.ButtonFilled || p.tb.cancel.Variant != theme.ButtonText {
			t.Errorf("Apply %v Cancel %v", p.tb.apply.Variant, p.tb.cancel.Variant)
		}
		filled := 0
		var walk func(w core.Widget)
		walk = func(w core.Widget) {
			if b, ok := w.(*inputs.Button); ok && b.Variant == theme.ButtonFilled {
				filled++
			}
			for _, c := range w.Children() {
				walk(c)
			}
		}
		walk(body)
		if filled != 1 {
			t.Errorf("%d Filled buttons in the popover, want 1", filled)
		}
	})
}

func TestToolbarReadOnlyAndDisabled(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		p.SetEnabled(false)
		p.tb.trigger.TriggerClick()
		dispatch.SetFocus(p.tb.trigger)
		press(core.KeyArrowDown, 0)
		if p.pop != nil {
			t.Error("a disabled picker opened")
		}
		p.SetEnabled(true)
		p.SetReadOnly(true)
		p.tb.trigger.TriggerClick()
		if p.pop != nil {
			t.Error("a read-only picker opened")
		}
		if got := p.tb.trigger.Text; got != "Last 30 days" {
			t.Errorf("read-only trigger shows %q", got)
		}
		// WithMode keeps the picker-level settings.
		p.WithMode(Toolbar)
		if !p.ReadOnly() {
			t.Error("WithMode dropped ReadOnly")
		}
	})
}

func TestShortcutThisQuarter(t *testing.T) {
	r := ShortcutThisQuarter().Range(toolbarNow)
	if !r.Start.Equal(day(2026, 10, 1)) || !r.End.Equal(day(2026, 12, 31)) {
		t.Errorf("this quarter = %v", r)
	}
}

func TestShortcutCustomHasNoRange(t *testing.T) {
	s := ShortcutCustom()
	if s.Label != "Custom range…" || s.Range != nil {
		t.Errorf("custom shortcut %+v", s)
	}
}

func TestToolbarVariantRegistered(t *testing.T) {
	w, ok := catalog.Get("DateRangePicker")
	if !ok {
		t.Fatal("DateRangePicker not registered")
	}
	p := w.New("x")
	if err := catalog.ApplyVariant(p, "DateRangePicker", "Toolbar"); err != nil {
		t.Fatal(err)
	}
	if got := p.(*DateRangePicker).Mode; got != Toolbar {
		t.Errorf("Toolbar variant gives mode %v", got)
	}
	if err := catalog.ApplyVariant(p, "DateRangePicker", "Picker"); err != nil {
		t.Fatal(err)
	}
	if got := p.(*DateRangePicker).Mode; got != Auto {
		t.Errorf("Picker variant gives mode %v", got)
	}
}

func TestOtherPickersMapToolbarToDesktop(t *testing.T) {
	if m := NewDatePicker("d").WithMode(Toolbar).Mode; m != Desktop {
		t.Errorf("DatePicker %v", m)
	}
	if m := NewTimePicker("t").WithMode(Toolbar).Mode; m != Desktop {
		t.Errorf("TimePicker %v", m)
	}
	if m := NewDateTimePicker("dt").WithMode(Toolbar).Mode; m != Desktop {
		t.Errorf("DateTimePicker %v", m)
	}
}

// A second click on the trigger closes the popover.
func TestToolbarTriggerClosesItsPopover(t *testing.T) {
	eachToolbarTheme(t, func(t *testing.T) {
		p := newToolbarPicker(t)
		d := dispatch.ActiveDispatcher()
		b := p.tb.trigger.Bounds()
		for i, open := range []bool{true, false, true, false} {
			d.SimulateClick(p, core.MouseButtonLeft, render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, time.Now())
			if (p.pop != nil) != open {
				t.Fatalf("after click %d: open=%v, want %v", i+1, p.pop != nil, open)
			}
		}
	})
}
