package browser

import "testing"

func TestFileChooserSeam(t *testing.T) {
	t.Cleanup(func() { SetFileChooser(nil) })
	if HasFileChooser() {
		t.Error("the desktop build has a file chooser")
	}
	done := func(got []File) { t.Errorf("done ran with %v and no chooser", got) }
	ChooseFiles(FileRequest{}, done) // nobody to ask, and no panic

	var asked FileRequest
	SetFileChooser(func(req FileRequest, done func([]File)) {
		asked = req
		done([]File{{Name: "a.png"}})
	})
	if !HasFileChooser() {
		t.Error("HasFileChooser is false with one installed")
	}
	var got []File
	ChooseFiles(FileRequest{Accept: []string{".png"}, Multiple: true, MaxBytes: 5}, func(f []File) { got = f })
	if len(asked.Accept) != 1 || !asked.Multiple || asked.MaxBytes != 5 {
		t.Errorf("the chooser was asked for %+v", asked)
	}
	if len(got) != 1 || got[0].Name != "a.png" {
		t.Errorf("done got %v", got)
	}
}
