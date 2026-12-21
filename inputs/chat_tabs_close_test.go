package inputs

import "testing"

func TestCloseConfirmHoldsTabUntilProceed(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("A")
	var closed []ChatTabsClosed
	ct.SubscribeSessionClosed(func(ev ChatTabsClosed) { closed = append(closed, ev) })

	var asked *Chat
	var proceed func()
	ct.SetCloseConfirm(func(got *Chat, p func()) {
		asked = got
		proceed = p
	})

	ct.tabs.closeButtons[0].TriggerClick()
	if asked != c {
		t.Fatalf("confirm asked for %v, want the tab's chat", asked)
	}
	if ct.Count() != 1 {
		t.Fatalf("Count = %d while confirm is pending, want 1", ct.Count())
	}
	if len(closed) != 0 {
		t.Fatalf("closed events = %d while confirm is pending, want 0", len(closed))
	}

	if proceed == nil {
		t.Fatal("confirm did not receive a proceed callback")
	}
	proceed()
	if ct.Count() != 0 {
		t.Fatalf("Count = %d after proceed, want 0", ct.Count())
	}
	if len(closed) != 1 || closed[0].Chat != c {
		t.Fatalf("closed events after proceed = %+v, want exactly one for the chat", closed)
	}
}

func TestCloseConfirmProceedTwiceClosesOnce(t *testing.T) {
	ct := NewChatTabs("ct")
	ct.NewSession("A")
	keep := ct.NewSession("B")
	var closed []ChatTabsClosed
	ct.SubscribeSessionClosed(func(ev ChatTabsClosed) { closed = append(closed, ev) })

	var proceed func()
	ct.SetCloseConfirm(func(got *Chat, p func()) { proceed = p })

	ct.tabs.closeButtons[0].TriggerClick()
	if proceed == nil {
		t.Fatal("confirm did not receive a proceed callback")
	}
	proceed()
	proceed()
	if ct.Count() != 1 {
		t.Fatalf("Count = %d after two proceeds, want 1", ct.Count())
	}
	if ct.Session(0) != keep {
		t.Error("second proceed closed the remaining tab")
	}
	if len(closed) != 1 {
		t.Errorf("closed events = %d after two proceeds, want 1", len(closed))
	}
}

func TestCloseSessionSkipsConfirm(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("A")
	asked := 0
	ct.SetCloseConfirm(func(got *Chat, p func()) {
		asked++
		p()
	})
	ct.CloseSession(c)
	if asked != 0 {
		t.Errorf("CloseSession asked the confirm %d times, want 0", asked)
	}
	if ct.Count() != 0 {
		t.Errorf("Count = %d after CloseSession, want 0", ct.Count())
	}
}

func TestCloseConfirmNilClosesAtOnce(t *testing.T) {
	ct := NewChatTabs("ct")
	ct.NewSession("A")
	ct.SetCloseConfirm(func(got *Chat, p func()) {})
	ct.SetCloseConfirm(nil)
	ct.tabs.closeButtons[0].TriggerClick()
	if ct.Count() != 0 {
		t.Errorf("Count = %d after close with nil confirm, want 0", ct.Count())
	}
}
