package mainwindow

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

type noEmojis struct{}

func (noEmojis) HasEmoji(string) bool            { return false }
func (noEmojis) EmojiPicture(string) image.Image { return nil }

// TestWindowInstallsEmoji: a window gives the process a source, and leaves one
// the host set alone.
func TestWindowInstallsEmoji(t *testing.T) {
	prev := dispatch.ActiveDispatcher()
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	NewMainWindow(core.NewBaseWidget("root")).Close()
	if canvas.EmojiGeneration() == 0 {
		t.Error("a window installs no emoji source")
	}
	canvas.SetEmojiSource(noEmojis{})
	t.Cleanup(func() { canvas.SetEmojiSource(nil) })
	set := canvas.EmojiGeneration()
	NewMainWindow(core.NewBaseWidget("root")).Close()
	if canvas.EmojiGeneration() != set {
		t.Error("a window replaces the source the host set")
	}
}
