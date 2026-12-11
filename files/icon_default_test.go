package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestDefaultFileIconName covers the built-in kind→icon mapping the explorer
// uses when no IconFor is wired: open/closed folder for directories, a generic
// document for files.
func TestDefaultFileIconName(t *testing.T) {
	cases := []struct {
		name     string
		entry    FileEntry
		expanded bool
		want     string
	}{
		{"collapsed folder", FileEntry{IsDir: true}, false, theme.IconFolder},
		{"expanded folder", FileEntry{IsDir: true}, true, theme.IconFolderOpen},
		{"file ignores expanded", FileEntry{IsDir: false}, true, theme.IconFile},
		{"file", FileEntry{IsDir: false}, false, theme.IconFile},
	}
	for _, c := range cases {
		if got := defaultFileIconName(c.entry, c.expanded); got != c.want {
			t.Errorf("%s: defaultFileIconName = %q, want %q", c.name, got, c.want)
		}
	}
}
