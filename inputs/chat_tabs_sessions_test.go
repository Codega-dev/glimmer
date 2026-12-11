package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

func TestChatTabs_DefaultBodyIsAChat(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("")
	if c == nil {
		t.Fatal("NewSession returned nil Chat")
	}
	if got := ct.SessionBody(c); got != c {
		t.Errorf("SessionBody = %v, want the Chat itself", got)
	}
}

func TestChatTabs_FactoryBodyIsTabBody(t *testing.T) {
	ct := NewChatTabs("ct")
	var factoryChat *Chat
	ct.SetSessionFactory(func(id string) (core.Widget, *Chat) {
		ctr := NewContainer(id + ".custom")
		ctr.SetStretch(1, 1)
		factoryChat = NewChat(id + ".chat")
		factoryChat.SetStretch(1, 1)
		ctr.AddChild(factoryChat)
		return ctr, factoryChat
	})
	c := ct.NewSession("A")
	body := ct.SessionBody(c)
	ctr, ok := body.(*Container)
	if !ok {
		t.Fatalf("SessionBody = %T, want *Container", body)
	}
	if ct.Session(0) != factoryChat || c != factoryChat {
		t.Error("Session(0) is not the factory's Chat")
	}
	ct.ShowError(c, "x")
	ct.Layout(render.Rect{W: 400, H: 400})
	s := ct.sessionOf(c)
	if s == nil {
		t.Fatal("sessionOf returned nil")
	}
	if !s.alert.IsVisible() {
		t.Error("banner is not visible after ShowError")
	}
	if ab, bb := s.alert.Bounds(), ctr.Bounds(); ab.Bottom() > bb.Y {
		t.Errorf("banner %v is not above the Container %v", ab, bb)
	}
}

func TestChatTabs_OpenSessionSelectsExisting(t *testing.T) {
	ct := NewChatTabs("ct")
	first, existed := ct.OpenSession("k1", "A")
	if existed {
		t.Error("first OpenSession existed = true, want false")
	}
	if first == nil {
		t.Fatal("first OpenSession returned nil Chat")
	}
	ct.NewSession("B")
	got, existed := ct.OpenSession("k1", "A")
	if !existed {
		t.Error("second OpenSession existed = false, want true")
	}
	if got != first {
		t.Error("OpenSession did not return the existing chat")
	}
	if ct.Count() != 2 {
		t.Errorf("Count = %d, want 2", ct.Count())
	}
	if ct.Active() != first {
		t.Error("Active is not the reopened chat")
	}
}

func TestChatTabs_SessionClosedCarriesKey(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("A")
	ct.SetSessionKey(c, "k1")
	body := ct.SessionBody(c)
	var got []ChatTabsClosed
	ct.SubscribeSessionClosed(func(ev ChatTabsClosed) { got = append(got, ev) })
	ct.CloseSession(c)
	if len(got) != 1 {
		t.Fatalf("closed events = %d, want 1", len(got))
	}
	if got[0].Chat != c || got[0].Key != "k1" || got[0].Body != body {
		t.Errorf("closed event = %+v, want chat/key/body of the closed session", got[0])
	}
	if ct.Count() != 1-1 {
		t.Errorf("Count = %d, want 0", ct.Count())
	}
	if key := ct.SessionKey(c); key != "" {
		t.Errorf("SessionKey(closed) = %q, want empty", key)
	}
}

func TestChatTabs_RenameRequestedOnHeaderDoubleClick(t *testing.T) {
	ct := NewChatTabs("ct")
	first := ct.NewSession("A")
	second := ct.NewSession("B")
	var got []*Chat
	ct.SubscribeRenameRequested(func(c *Chat) { got = append(got, c) })
	btn := ct.tabs.HeaderButton(0)
	if btn == nil || btn.OnDoubleClick == nil {
		t.Fatal("first header button has no OnDoubleClick")
	}
	btn.OnDoubleClick(&core.MouseEvent{})
	if len(got) != 1 || got[0] != first {
		t.Fatalf("rename event = %v, want the first chat", got)
	}
	ct.CloseSession(first)
	rest := ct.tabs.HeaderButton(0)
	if rest == nil || rest.OnDoubleClick == nil {
		t.Fatal("remaining header button has no OnDoubleClick")
	}
	rest.OnDoubleClick(&core.MouseEvent{})
	if len(got) != 2 || got[1] != second {
		t.Errorf("rename after close = %v, want the remaining chat", got)
	}
}

func TestChatTabs_HistoryMenuReachesStrip(t *testing.T) {
	ct := NewChatTabs("ct")
	items := []menus.MenuItem{{Label: "yesterday"}, {Label: "last week"}}
	ct.SetHistoryMenu(items)
	if got := ct.HistoryMenu(); !reflect.DeepEqual(got, items) {
		t.Errorf("HistoryMenu = %v, want %v", got, items)
	}
	if got := ct.tabs.StripMenu(); !reflect.DeepEqual(got, items) {
		t.Errorf("StripMenu = %v, want %v", got, items)
	}
	ct.SetHistoryMenu(nil)
	if got := ct.HistoryMenu(); len(got) != 0 {
		t.Errorf("HistoryMenu after empty = %v, want empty", got)
	}
	if got := ct.tabs.StripMenu(); len(got) != 0 {
		t.Errorf("StripMenu after empty = %v, want empty", got)
	}
}

func TestChatTabs_ActiveChanged(t *testing.T) {
	ct := NewChatTabs("ct")
	first := ct.NewSession("A")
	second := ct.NewSession("B")
	var got []*Chat
	ct.SubscribeActiveChanged(func(c *Chat) { got = append(got, c) })
	ct.Select(0)
	if len(got) != 1 || got[0] != first {
		t.Fatalf("active changed = %v, want the first chat", got)
	}
	ct.Select(1)
	if len(got) != 2 || got[1] != second {
		t.Fatalf("active changed = %v, want the second chat", got)
	}
}
