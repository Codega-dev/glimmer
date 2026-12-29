package editors

import (
	"path/filepath"

	"github.com/ricochet2200/glimmer/browser"
)

// chooseImage has the platform's file chooser ask for one image, and gives its bytes
// and extension to use in the Update after it is chosen, when the editor is still
// editable. A file the editor would not take from a drop is dropped here too.
//
// It reports false, and asks for nothing, where no chooser is installed or no host
// stores the image: a chooser answers with bytes, never with a path to embed.
func (e *Editor) chooseImage(use func(data []byte, ext string)) bool {
	if e.OnInsertImage == nil || !browser.HasFileChooser() {
		return false
	}
	exts, _ := e.imageFormats()
	accept := make([]string, len(exts))
	for i, ext := range exts {
		accept[i] = "." + ext
	}
	browser.ChooseFiles(browser.FileRequest{Accept: accept, MaxBytes: maxImageFileBytes}, func(chosen []browser.File) {
		f := chosen[0]
		ext := filepath.Ext(f.Name)
		if f.Err != nil || !e.takesImage(ext) {
			return
		}
		e.PostRemote(func() {
			if e.effectiveEditable() {
				use(f.Data, ext)
			}
		})
	})
	return true
}
