//go:build !js

package emoji

import (
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/ricochet2200/glimmer/canvas"
)

// System returns the emoji of the font the system has for them. Without one it
// has no emoji.
func System() canvas.EmojiSource { return system }

var system = &fileSource{find: systemFont}

// fileSource reads the font file find names when the first emoji is met.
//
// **invariant:** font is set once, by load, and is nil when there is no font it
// can read.
type fileSource struct {
	find func() string // the path, "" when there is none
	once sync.Once
	font *pictureFont
}

func (s *fileSource) load() *pictureFont {
	s.once.Do(func() {
		path := s.find()
		if path == "" {
			return
		}
		f, err := os.Open(path)
		if err != nil {
			return
		}
		if s.font, err = openPictureFont(f); err != nil {
			s.font = nil
			f.Close()
		}
	})
	return s.font
}

func (s *fileSource) HasEmoji(cluster string) bool {
	f := s.load()
	return f != nil && len(f.shape(cluster)) > 0
}

func (s *fileSource) EmojiPicture(cluster string) image.Image {
	f := s.load()
	if f == nil {
		return nil
	}
	return f.picture(cluster)
}

// systemFont is the path of the system's emoji font, or "".
func systemFont() string {
	switch runtime.GOOS {
	case "darwin":
		return "/System/Library/Fonts/Apple Color Emoji.ttc"
	case "windows":
		return ""
	}
	dirs := []string{"/usr/share/fonts", "/usr/local/share/fonts"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append([]string{filepath.Join(home, ".local/share/fonts"), filepath.Join(home, ".fonts")}, dirs...)
	}
	for _, dir := range dirs {
		if path := findFile(dir, "NotoColorEmoji.ttf"); path != "" {
			return path
		}
	}
	return ""
}

// findFile is the path of the file name in dir or a folder below it, or "". The
// distributions each keep the font in a folder of another name.
func findFile(dir, name string) string {
	found := ""
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // a folder that cannot be read has no font for us
		}
		if !d.IsDir() && d.Name() == name {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	return found
}
