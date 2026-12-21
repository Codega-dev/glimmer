package diagram

import (
	"reflect"
	"testing"
)

type stubCodec struct{ name string }

func (c stubCodec) Name() string    { return c.name }
func (stubCodec) Sniff(string) bool { return false }
func (stubCodec) Parse(string) *Doc { return &Doc{Kind: KindUnsupported} }
func (stubCodec) Write(*Doc) string { return "" }
func (stubCodec) Capabilities() Capabilities {
	return Capabilities{Kinds: []Kind{KindFlowchart}}
}

func withStubs(t *testing.T, names ...string) {
	t.Helper()
	for _, n := range names {
		Register(stubCodec{n})
	}
	t.Cleanup(func() {
		regMu.Lock()
		defer regMu.Unlock()
		for _, n := range names {
			delete(codecs, n)
		}
	})
}

func TestRegistry_Copies(t *testing.T) {
	withStubs(t, "zz-b", "zz-a")
	all := All()
	var names []string
	for _, c := range all {
		names = append(names, c.Name())
	}
	if !reflect.DeepEqual(names, []string{"zz-a", "zz-b"}) {
		t.Fatalf("All() = %v, want sorted", names)
	}
	for i := range all {
		all[i] = nil
	}
	if got := All(); len(got) != 2 || got[0] == nil {
		t.Error("writing through All() changed the registry")
	}
	if c, ok := Lookup("zz-a"); !ok || c.Name() != "zz-a" {
		t.Error("Lookup failed")
	}
	if _, ok := Lookup("absent"); ok {
		t.Error("Lookup found an absent codec")
	}
}

func TestRegistry_Panics(t *testing.T) {
	withStubs(t, "zz-dup")
	for name, f := range map[string]func(){
		"duplicate": func() { Register(stubCodec{"zz-dup"}) },
		"nil":       func() { Register(nil) },
		"empty":     func() { Register(stubCodec{""}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}
