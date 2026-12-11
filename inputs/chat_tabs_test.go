package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// setTestTheme installs a minimal deterministic theme (relocated here from
// the former alert_close_test.go, deleted with Alert) so tests needing
// stable tones — close-button chrome, banner colours — don't depend on
// whatever theme ran before them.
func setTestTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SurfaceDim:       color.RGBA{R: 0xff, G: 0xfb, B: 0xfe, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestChatTabsNewSessionAddsTabAndPublishes(t *testing.T) {
	ct := NewChatTabs("ct")
	// The "+" is product behaviour (new session): the workspace opts in
	// so the ShowAddButton gate keeps rendering it.
	if !ct.tabs.ShowAddButton {
		t.Error("ChatTabs must opt into ShowAddButton (its + creates sessions)")
	}
	var got []*Chat
	ct.SubscribeNewSession(func(c *Chat) { got = append(got, c) })

	c1 := ct.NewSession("A")
	c2 := ct.NewSession("") // empty title → auto-named
	if ct.Count() != 2 {
		t.Fatalf("Count = %d, want 2", ct.Count())
	}
	if ct.Session(0) != c1 || ct.Session(1) != c2 {
		t.Error("Session(i) does not track tab order")
	}
	if len(got) != 2 || got[0] != c1 || got[1] != c2 {
		t.Errorf("SubscribeNewSession delivered %d sessions, want the two created", len(got))
	}
}

func TestChatTabsErrorBannerReflowsTranscript(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("A")
	s := ct.sessionOf(c)
	if s == nil {
		t.Fatal("sessionOf returned nil for a known session")
	}
	s.Layout(render.Rect{W: 400, H: 400})
	baseY := s.chat.Bounds().Y

	ct.ShowError(c, "model connection failed")
	if s.chat.Bounds().Y <= baseY {
		t.Errorf("error banner did not push the transcript down (y %d, base %d)", s.chat.Bounds().Y, baseY)
	}
	// The space it reserves must hold the banner itself: the stack host was
	// left hidden (ListLayout written as a field, skipping SetLayout), so it
	// was laid out and then collapsed — a blank gap above the transcript.
	if host := s.alert.stackHost; !host.IsVisible() || host.Bounds().H <= 0 {
		t.Errorf("error banner stack is not shown (visible %v, bounds %v)", host.IsVisible(), host.Bounds())
	}
	ct.ClearError(c)
	if s.chat.Bounds().Y != baseY {
		t.Errorf("clearing the error did not restore the transcript (y %d, base %d)", s.chat.Bounds().Y, baseY)
	}
}

func TestChatTabsCloseRemovesSession(t *testing.T) {
	ct := NewChatTabs("ct")
	ct.NewSession("A")
	keep := ct.NewSession("B")
	ct.closeSession(0)
	if ct.Count() != 1 {
		t.Fatalf("Count = %d after close, want 1", ct.Count())
	}
	if ct.Session(0) != keep {
		t.Error("closing tab 0 should leave the second session at index 0")
	}
}

func TestChatTabsSessionTitleRename(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("A")
	if got := ct.SessionTitle(c); got != "A" {
		t.Fatalf("SessionTitle = %q, want the NewSession title", got)
	}

	ct.SetSessionTitle(c, "ticket-1234")
	if got := ct.SessionTitle(c); got != "ticket-1234" {
		t.Fatalf("SessionTitle = %q after rename, want %q", got, "ticket-1234")
	}
	if btn := ct.tabs.HeaderButton(0); btn == nil || btn.Text != "ticket-1234" {
		t.Errorf("tab strip still shows the old title after SetSessionTitle")
	}

	// Empty titles and unknown sessions are no-ops: tabs are never left
	// untitled, and foreign chats never disturb the strip.
	ct.SetSessionTitle(c, "")
	if got := ct.SessionTitle(c); got != "ticket-1234" {
		t.Errorf("empty SetSessionTitle renamed to %q, want it ignored", got)
	}
	foreign := NewChat("foreign")
	ct.SetSessionTitle(foreign, "nope")
	if got := ct.SessionTitle(foreign); got != "" {
		t.Errorf("SessionTitle(foreign) = %q, want empty", got)
	}
}

func TestChatTabsSessionTitleDefaultNaming(t *testing.T) {
	ct := NewChatTabs("ct")
	c := ct.NewSession("")
	if got := ct.SessionTitle(c); got == "" {
		t.Error("auto-named session has an empty title; NewSession keeps its default")
	}
}
