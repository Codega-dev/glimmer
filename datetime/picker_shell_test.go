package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestPickerShell_BuildButtons_LengthMatchesActions(t *testing.T) {
	s := newPickerShell[time.Time]("shell", nil)
	s.SetActions([]PickerAction{ActionCancel, ActionOK})
	if len(s.buttons) != 2 {
		t.Errorf("expected 2 buttons; got %d", len(s.buttons))
	}
}

func TestPickerShell_ActionHandler_Fires(t *testing.T) {
	s := newPickerShell[time.Time]("shell", nil)
	fired := false
	s.ActionHandlers[ActionOK] = func() { fired = true }
	s.SetActions([]PickerAction{ActionOK})
	if len(s.buttons) == 0 {
		t.Fatal("no buttons built")
	}
	s.buttons[0].TriggerClick()
	if !fired {
		t.Error("OK handler should have fired on Click")
	}
}

func TestPickerShell_ViewToggle_Subscribe(t *testing.T) {
	s := newPickerShell[time.Time]("shell", nil)
	count := 0
	s.SubscribeViewToggle(func() { count++ })
	s.viewToggle.Publish(struct{}{})
	if count != 1 {
		t.Errorf("expected 1 viewToggle event; got %d", count)
	}
}

func TestPickerShell_Measure_AccumulatesToolbarAndActions(t *testing.T) {
	body := NewCalendar("cal")
	s := newPickerShell[time.Time]("shell", body)
	s.SetActions([]PickerAction{ActionCancel, ActionOK})
	got := s.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
	bodySize := body.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
	// Portrait: toolbarH + body + actionsH, read from the tokens so the test
	// tracks the theme rather than pinning literal pixel values.
	toolbarH := theme.Active().Tokens.PickerToolbarHeight
	actionsH := theme.Active().Tokens.PickerActionsHeight
	if got.H != bodySize.H+toolbarH+actionsH {
		t.Errorf("portrait shell H = %d; want bodyH(%d) + %d + %d", got.H, bodySize.H, toolbarH, actionsH)
	}
}

func TestActionLabel(t *testing.T) {
	cases := map[PickerAction]string{
		ActionClear:  "Clear",
		ActionCancel: "Cancel",
		ActionToday:  "Today",
		ActionOK:     "OK",
		ActionNow:    "Now",
	}
	for a, want := range cases {
		if got := actionLabel(a); got != want {
			t.Errorf("actionLabel(%v) = %q; want %q", a, got, want)
		}
	}
}
