package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestLinkCatalog_TextIsADataField proves the Link entry registers Text as a
// data field, the way Label and Button do, so a declared CellTemplate can map
// a row field onto it.
func TestLinkCatalog_TextIsADataField(t *testing.T) {
	spec, ok := catalog.FieldSpecFor("Link", "Text")
	if !ok {
		t.Fatal(`catalog.FieldSpecFor("Link", "Text") not found`)
	}
	l := NewLink("l", "a")
	spec.Set(l, "b")
	if l.Text != "b" {
		t.Errorf("Text after Set = %q, want %q", l.Text, "b")
	}
	if got := spec.Get(l); got != "b" {
		t.Errorf("Get = %v, want %q", got, "b")
	}
}
