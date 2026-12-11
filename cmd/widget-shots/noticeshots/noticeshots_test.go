package noticeshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

func shotByName(t *testing.T, name string) Shot {
	t.Helper()
	for _, s := range All() {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("notice shot %q not found", name)
	return Shot{}
}

func TestNoticeShotNamesAreUniqueAndPrefixed(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range All() {
		if !strings.HasPrefix(s.Name, "notice-") {
			t.Errorf("%s: name does not start with notice-", s.Name)
		}
		if seen[s.Name] {
			t.Errorf("duplicate notice shot name %q", s.Name)
		}
		seen[s.Name] = true
		if s.W != shotW || s.H != shotH {
			t.Errorf("%s: canvas %dx%d, want shared %dx%d", s.Name, s.W, s.H, shotW, shotH)
		}
	}
}

func TestNoticeShotsConfigureWhatTheyClaim(t *testing.T) {
	action := shotByName(t, "notice-action-and-dismiss").Make()
	if action.ActionLabel != "Retry" {
		t.Errorf("action/dismiss shot ActionLabel = %q, want Retry", action.ActionLabel)
	}
	if !action.Dismissible {
		t.Error("action/dismiss shot Dismissible = false, want true")
	}

	unread := shotByName(t, "notice-unread-meta").Make()
	if !unread.Unread {
		t.Error("unread shot Unread = false, want true")
	}
	if unread.Meta != "3m" {
		t.Errorf("unread shot Meta = %q, want 3m", unread.Meta)
	}

	surfaceShots := map[string]inputs.NoticeSurface{
		"notice-filled-error":     inputs.NoticeFilled,
		"notice-outlined-warning": inputs.NoticeOutlined,
		"notice-inverse-info":     inputs.NoticeInverse,
		"notice-row-info":         inputs.NoticeRow,
	}
	seenSurfaces := map[inputs.NoticeSurface]string{}
	for name, want := range surfaceShots {
		got := shotByName(t, name).Make().Surface
		if got != want {
			t.Errorf("%s Surface = %v, want %v", name, got, want)
		}
		if prev, dup := seenSurfaces[got]; dup {
			t.Errorf("Surface %v shared by %s and %s, want four distinct surfaces", got, prev, name)
		}
		seenSurfaces[got] = name
	}

	severityShots := map[string]inputs.NoticeSeverity{
		"notice-standard-info":    inputs.NoticeInfo,
		"notice-standard-success": inputs.NoticeSuccess,
		"notice-standard-warning": inputs.NoticeWarning,
		"notice-standard-error":   inputs.NoticeError,
	}
	seenSeverities := map[inputs.NoticeSeverity]string{}
	for name, want := range severityShots {
		got := shotByName(t, name).Make().Severity
		if got != want {
			t.Errorf("%s Severity = %v, want %v", name, got, want)
		}
		if prev, dup := seenSeverities[got]; dup {
			t.Errorf("Severity %v shared by %s and %s, want four distinct severities", got, prev, name)
		}
		seenSeverities[got] = name
	}
}

func TestNoticeShotsFitTheirCanvas(t *testing.T) {
	for _, s := range All() {
		n := s.Make()
		sz := n.Measure(render.Constraints{MaxW: shotW - 16, MaxH: shotH - 16})
		if sz.H > shotH-16 {
			t.Errorf("%s: measured height %d exceeds canvas budget %d", s.Name, sz.H, shotH-16)
		}
	}
}
