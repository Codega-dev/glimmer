package mermaid

import (
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

func TestCommon_Statements(t *testing.T) {
	if v, ok := accTitleLine("  accTitle :  A title "); !ok || v != "A title" {
		t.Errorf("accTitle: %q %v", v, ok)
	}
	if _, ok := accTitleLine("accTitles: x"); ok {
		t.Error("accTitles is not accTitle")
	}
	if v, ok := accDescrLine("accDescr: Words here"); !ok || v != "Words here" {
		t.Errorf("accDescr: %q %v", v, ok)
	}
	if rest, ok := accDescrBlockStart("  accDescr {"); !ok || rest != "" {
		t.Errorf("block start: %q %v", rest, ok)
	}
	if rest, ok := accDescrBlockStart("accDescr { inline"); !ok || rest != " inline" {
		t.Errorf("block start with text: %q %v", rest, ok)
	}
	if _, ok := accDescrBlockStart("accDescr: x"); ok {
		t.Error("the one-line form is not a block")
	}
	for line, want := range map[string]string{"title Sales": "Sales", "  title: With colon": "With colon", "title": ""} {
		if v, ok := titleLine(line); !ok || v != want {
			t.Errorf("titleLine(%q) = %q %v, want %q", line, v, ok, want)
		}
	}
	if _, ok := titleLine("titled x"); ok {
		t.Error("titled is not title")
	}
}

func TestCommon_DirectionOf(t *testing.T) {
	for word, want := range map[string]diagram.Direction{
		"TB": diagram.DirTB, "TD": diagram.DirTB, "BT": diagram.DirBT, "LR": diagram.DirLR, "RL": diagram.DirRL,
		" LR ": diagram.DirLR, "<": diagram.DirRL, ">": diagram.DirLR, "^": diagram.DirBT, "v": diagram.DirTB,
		"": diagram.DirUnset, "BR": diagram.DirUnset, "vertical": diagram.DirTB, "sideways": diagram.DirUnset,
	} {
		if got := directionOf(word); got != want {
			t.Errorf("directionOf(%q) = %v, want %v", word, got, want)
		}
	}
}
