package emojinames

import (
	"strings"
	"testing"
)

func TestGroups(t *testing.T) {
	want := []string{"Smileys & Emotion", "People & Body", "Animals & Nature", "Food & Drink",
		"Travel & Places", "Activities", "Objects", "Symbols", "Flags"}
	groups := Groups()
	if len(groups) != len(want) {
		t.Fatalf("%d groups, want %d", len(groups), len(want))
	}
	seen := map[string]bool{}
	for i, g := range groups {
		if g.Name != want[i] {
			t.Errorf("group %d is %q, want %q", i, g.Name, want[i])
		}
		if len(g.Emoji) < 50 {
			t.Errorf("group %q holds only %d emoji", g.Name, len(g.Emoji))
		}
		for _, e := range g.Emoji {
			if e.Text == "" || e.Name == "" || seen[e.Text] {
				t.Errorf("group %q: %q %q is empty or listed twice", g.Name, e.Text, e.Name)
			}
			seen[e.Text] = true
			if len([]rune(e.Text)) > 1 && strings.ContainsAny(e.Text, "\U0001F3FB\U0001F3FC\U0001F3FD\U0001F3FE\U0001F3FF") {
				t.Errorf("%q (%s) is a skin-tone variant", e.Text, e.Name)
			}
		}
	}
	// The keycap # starts with the character that starts a comment line.
	if !seen["#\ufe0f\u20e3"] || !seen["*\ufe0f\u20e3"] {
		t.Error("the keycaps of # and * are not in the list")
	}
}
