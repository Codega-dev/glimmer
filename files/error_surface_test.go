package files

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// failFS is a files.FS whose every mutation fails with a fixed error and
// whose listing is empty. It exists to prove FileExplorer surfaces async
// operation failures rather than swallowing them.
type failFS struct {
	changes core.Publisher[FSChange]
	err     error
}

func (f *failFS) ReadDir(string, Ref, func([]FileEntry, error)) {}
func (f *failFS) ReadFile(_ string, _ Ref, done func([]byte, error)) {
	done(nil, f.err)
}
func (f *failFS) WriteFile(_ string, _ []byte, done func(error)) { done(f.err) }
func (f *failFS) Mkdir(_ string, done func(error))               { done(f.err) }
func (f *failFS) Remove(_ string, done func(error))              { done(f.err) }
func (f *failFS) Rename(_, _ string, done func(error))           { done(f.err) }
func (f *failFS) Changes() *core.Publisher[FSChange]             { return &f.changes }

// TestFileExplorer_SurfacesMutationError guards the regression where the
// SetFS mutation hooks dropped a failed op's error on the floor, leaving a
// failed "new file" indistinguishable from a dead button. A host subscribing
// via SubscribeError must receive the failure.
func TestFileExplorer_SurfacesMutationError(t *testing.T) {
	fe := NewFileExplorer("err")
	t.Cleanup(fe.Close)
	boom := errors.New("server said no")
	fe.SetFS(&failFS{err: boom})

	var got []error
	fe.SubscribeError(func(e error) { got = append(got, e) })

	if err := fe.OnNewFile("/", "x.md"); err != nil {
		t.Fatalf("OnNewFile returned %v", err)
	}
	if len(got) != 1 || got[0] != boom {
		t.Fatalf("new-file failure: want %v published once, got %v", boom, got)
	}

	got = nil
	if err := fe.OnNewFolder("/", "sub"); err != nil {
		t.Fatalf("OnNewFolder returned %v", err)
	}
	if len(got) != 1 || got[0] != boom {
		t.Fatalf("new-folder failure: want %v published once, got %v", boom, got)
	}
}
