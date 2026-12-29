package browser

import "errors"

// File is one file the person chose. Err set means Data is nil.
type File struct {
	Name string // without a folder: a web page is not told where the file is
	Data []byte
	Err  error
}

// ErrFileTooLarge is the File.Err of a file larger than FileRequest.MaxBytes; its
// bytes are not read.
var ErrFileTooLarge = errors.New("glimmer: the file is larger than FileRequest.MaxBytes")

// FileRequest says what a file chooser asks for. The zero value asks for one file
// of any type and size.
type FileRequest struct {
	// Accept lists the types to offer, as extensions (".png") or media types
	// ("image/png", "image/*"); none offers every file. It is a hint: a person can
	// choose another file all the same, so check what arrives.
	Accept []string
	// Multiple lets the person choose more than one file.
	Multiple bool
	// MaxBytes, when above 0, is the size above which a file arrives with
	// ErrFileTooLarge and is not read.
	MaxBytes int64
}

// FileChooser has the platform ask the person for files. It returns at once, calls
// done once with at least one file when they have chosen, and never when they cancel.
// done runs on any goroutine: a widget hands the files to its next Update.
type FileChooser func(req FileRequest, done func([]File))

var fileChooser FileChooser

// SetFileChooser installs the platform's file chooser. Pass nil to remove it.
// The wasm build installs the browser's from init. The desktop build installs
// none and widgets show files.OpenFileDialog; an application that wants the
// operating system's own dialog there installs one.
func SetFileChooser(c FileChooser) { fileChooser = c }

// HasFileChooser reports whether a file chooser is installed: a widget without one
// asks with files.OpenFileDialog, which reads the disk itself.
func HasFileChooser() bool { return fileChooser != nil }

// ChooseFiles asks the person for files with the installed chooser; see FileChooser
// for how done is called. Without one it does nothing.
//
// Call it straight from the handler of a click or a key: a browser opens a chooser
// only shortly after one, and otherwise does nothing.
func ChooseFiles(req FileRequest, done func([]File)) {
	if fileChooser != nil {
		fileChooser(req, done)
	}
}
