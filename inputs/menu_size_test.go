package inputs

import (
	"testing"
)

// TestMenu_SizeDefaultsToRegular pins the zero value: existing callers that
// never touch Size keep the legacy 28px rows.
func TestMenu_SizeDefaultsToRegular(t *testing.T) {
	m := NewMenu("m", nil)
	if m.Size != MenuRegular {
		t.Errorf("new Menu Size should be MenuRegular, got %d", m.Size)
	}
	if got := m.effectiveSize(); got != MenuRegular {
		t.Errorf("effectiveSize should be MenuRegular, got %d", got)
	}
	if got := m.rowHeight(); got != popupMenuRowH() {
		t.Errorf("rowHeight should be %d, got %d", popupMenuRowH(), got)
	}
}

// TestMenu_DenseSizesRows pins the dense variant: Size == MenuDense shrinks
// rows to the dense height.
func TestMenu_DenseSizesRows(t *testing.T) {
	m := NewMenu("m", nil)
	m.Size = MenuDense
	if got := m.effectiveSize(); got != MenuDense {
		t.Errorf("Size=Dense should hold, got %d", got)
	}
	if got := m.rowHeight(); got != popupMenuRowHDense() {
		t.Errorf("rowHeight should be %d, got %d", popupMenuRowHDense(), got)
	}
}

// TestMenu_SetSizeSwitchesDensity covers the setter.
func TestMenu_SetSizeSwitchesDensity(t *testing.T) {
	m := NewMenu("m", nil)
	m.SetSize(MenuRegular)
	if got := m.rowHeight(); got != popupMenuRowH() {
		t.Errorf("rowHeight should be %d after SetSize(Regular), got %d", popupMenuRowH(), got)
	}
	m.SetSize(MenuDense)
	if got := m.rowHeight(); got != popupMenuRowHDense() {
		t.Errorf("rowHeight should be %d after SetSize(Dense), got %d", popupMenuRowHDense(), got)
	}
}
