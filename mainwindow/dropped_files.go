package mainwindow

import (
	"io/fs"

	"github.com/ricochet2200/glimmer/core"
)

// readDroppedFS reads the files at the root of a dropped-file filesystem in
// name order. Directories and other non-regular entries are skipped; files
// above max are reported with ErrDroppedFileTooLarge and no bytes.
func readDroppedFS(fsys fs.FS, max int64) []core.DroppedFile {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil
	}
	var out []core.DroppedFile
	for _, entry := range entries {
		if entry.IsDir() || !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		info, err := entry.Info()
		if err != nil {
			out = append(out, core.DroppedFile{Name: name, Err: err})
			continue
		}
		if info.Size() > max {
			out = append(out, core.DroppedFile{Name: name, Err: core.ErrDroppedFileTooLarge})
			continue
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			data = nil
		}
		out = append(out, core.DroppedFile{Name: name, Data: data, Err: err})
	}
	return out
}
