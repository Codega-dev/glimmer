package files

import (
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/core"
)

// MemFS is an in-memory FS: a flat map of slash-separated paths to byte
// contents, with directories tracked explicitly so empty folders survive.
// It serves every operation synchronously (done fires before the call
// returns) and is the reference backend for tests, scratch buffers, and
// host previews that must run without a server or disk.
//
// **invariant:** every stored path is absolute and path.Clean'd; the root
// "/" always exists as a directory.
// **invariant:** writing a file records every ancestor directory, so
// ReadDir of any prefix lists it.
type MemFS struct {
	mu      sync.RWMutex
	files   map[string][]byte
	dirs    map[string]bool
	changes core.Publisher[FSChange]
}

// NewMemFS returns an empty MemFS containing only the root directory.
func NewMemFS() *MemFS {
	return &MemFS{
		files: map[string][]byte{},
		dirs:  map[string]bool{"/": true},
	}
}

// Seed bulk-loads files from a path→contents map. Convenience for tests and
// host previews; equivalent to a WriteFile per entry. Returns the first
// WriteFile error, if any; map iteration order means which entry that is
// isn't guaranteed.
func (m *MemFS) Seed(files map[string]string) error {
	for p, c := range files {
		var ferr error
		m.WriteFile(p, []byte(c), func(err error) { ferr = err })
		if ferr != nil {
			return ferr
		}
	}
	return nil
}

func (m *MemFS) Changes() *core.Publisher[FSChange] { return &m.changes }

// normPath forces p to an absolute, cleaned, slash-separated path. The
// empty path and "." both denote the root.
func normPath(p string) string {
	if p == "" || p == "." {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

// ensureParents records every ancestor directory of p (exclusive of p).
func (m *MemFS) ensureParents(p string) {
	for d := path.Dir(p); d != "/" && d != "."; d = path.Dir(d) {
		m.dirs[d] = true
	}
	m.dirs["/"] = true
}

func (m *MemFS) ReadDir(p string, _ Ref, done func([]FileEntry, error)) {
	p = normPath(p)
	m.mu.RLock()
	seen := map[string]FileEntry{}
	for fp, data := range m.files {
		if path.Dir(fp) == p {
			seen[fp] = FileEntry{Path: fp, Name: path.Base(fp), IsDir: false, Size: int64(len(data))}
		}
	}
	for dp := range m.dirs {
		if dp != "/" && path.Dir(dp) == p {
			seen[dp] = FileEntry{Path: dp, Name: path.Base(dp), IsDir: true}
		}
	}
	exists := p == "/" || m.dirs[p]
	m.mu.RUnlock()

	if !exists && len(seen) == 0 {
		done(nil, &fs.PathError{Op: "readdir", Path: p, Err: fs.ErrNotExist})
		return
	}
	out := make([]FileEntry, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	done(out, nil)
}

func (m *MemFS) ReadFile(p string, _ Ref, done func([]byte, error)) {
	p = normPath(p)
	m.mu.RLock()
	data, ok := m.files[p]
	m.mu.RUnlock()
	if !ok {
		done(nil, &fs.PathError{Op: "open", Path: p, Err: fs.ErrNotExist})
		return
	}
	done(append([]byte(nil), data...), nil)
}

// WriteFile stores data at p, recording every ancestor directory. A path that
// is already a directory (the root included) cannot be overwritten by a file:
// done receives a *fs.PathError wrapping fs.ErrInvalid and nothing changes.
func (m *MemFS) WriteFile(p string, data []byte, done func(error)) {
	p = normPath(p)
	m.mu.Lock()
	if m.dirs[p] {
		m.mu.Unlock()
		done(&fs.PathError{Op: "write", Path: p, Err: fs.ErrInvalid})
		return
	}
	m.ensureParents(p)
	m.files[p] = append([]byte(nil), data...)
	m.mu.Unlock()
	m.changes.Publish(FSChange{Kind: FSChangeWrite, Path: p})
	done(nil)
}

func (m *MemFS) Mkdir(p string, done func(error)) {
	p = normPath(p)
	m.mu.Lock()
	m.ensureParents(p)
	m.dirs[p] = true
	m.mu.Unlock()
	m.changes.Publish(FSChange{Kind: FSChangeReload, Path: path.Dir(p)})
	done(nil)
}

func (m *MemFS) Remove(p string, done func(error)) {
	p = normPath(p)
	prefix := strings.TrimSuffix(p, "/") + "/"
	m.mu.Lock()
	delete(m.files, p)
	delete(m.dirs, p)
	for fp := range m.files {
		if strings.HasPrefix(fp, prefix) {
			delete(m.files, fp)
		}
	}
	for dp := range m.dirs {
		if strings.HasPrefix(dp, prefix) {
			delete(m.dirs, dp)
		}
	}
	m.mu.Unlock()
	m.changes.Publish(FSChange{Kind: FSChangeRemove, Path: p})
	done(nil)
}

func (m *MemFS) Rename(oldPath, newPath string, done func(error)) {
	o, n := normPath(oldPath), normPath(newPath)
	oprefix := strings.TrimSuffix(o, "/") + "/"
	m.mu.Lock()
	if data, ok := m.files[o]; ok {
		delete(m.files, o)
		m.ensureParents(n)
		m.files[n] = data
	}
	if m.dirs[o] {
		delete(m.dirs, o)
		m.ensureParents(n)
		m.dirs[n] = true
	}
	for fp, data := range m.files {
		if strings.HasPrefix(fp, oprefix) {
			delete(m.files, fp)
			m.files[n+strings.TrimPrefix(fp, o)] = data
		}
	}
	for dp := range m.dirs {
		if strings.HasPrefix(dp, oprefix) {
			delete(m.dirs, dp)
			m.dirs[n+strings.TrimPrefix(dp, o)] = true
		}
	}
	m.mu.Unlock()
	// Rename can cross directories; a coarse whole-tree reload keeps every
	// affected parent consistent without computing two precise deltas.
	m.changes.Publish(FSChange{Kind: FSChangeReload, Path: ""})
	done(nil)
}
