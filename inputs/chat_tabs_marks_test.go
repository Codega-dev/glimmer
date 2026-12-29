package inputs

import "testing"

// A tab in the background tells of its answer until somebody looks.
func TestChatTabsMarkAnswersInTheBackground(t *testing.T) {
	setTestTheme(t)
	ct := NewChatTabs("ct")
	a, _ := ct.NewSession("A"), ct.NewSession("B")
	mark := func() string {
		ct.Update()
		switch b := ct.tabs.TabBadge(0); {
		case b == nil:
			return "none"
		case b.Fill.IsZero():
			return "answered"
		default:
			return "answering"
		}
	}
	for i, step := range []struct {
		do   func()
		want string
	}{
		{func() {}, "none"},
		{func() { a.SetBusy(true) }, "answering"},
		{func() { a.SetBusy(false) }, "answered"},
		{func() {}, "answered"},
		{func() { ct.Select(0) }, "none"},
		{func() { a.SetBusy(true) }, "none"},
		{func() { ct.Select(1) }, "answering"},
		{func() { ct.Select(0) }, "none"},
		{func() { a.SetBusy(false); ct.Select(1) }, "none"},
	} {
		step.do()
		if got := mark(); got != step.want {
			t.Errorf("step %d: %s, want %s", i, got, step.want)
		}
	}
}

// A long title is cut in its tab only.
func TestChatTabsTitleLimit(t *testing.T) {
	setTestTheme(t)
	ct := NewChatTabs("ct")
	ct.TitleLimit = 10
	const title = "Größe of the harbour"
	c := ct.NewSession(title)
	for range 2 {
		if got := ct.tabs.HeaderButton(0).Label.Text; got != "Größe of…" {
			t.Errorf("the tab says %q", got)
		}
		if got := ct.SessionTitle(c); got != title {
			t.Errorf("the title is %q", got)
		}
		ct.SetSessionTitle(c, title)
	}
}
