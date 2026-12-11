package glimmer_test

import (
	"fmt"
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/icons/material"

	// The packages that register catalog widgets and their built-in variants.
	// The registry is only as complete as this list (mirrors
	// variant_conformance_test.go).
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/uml"
)

// TestCatalogIconValuesResolve enforces the bundled-icon rule over catalog
// registration data: every FieldIcon Default, every variant FieldOverride on
// an icon field, and every DescendantRule override on an icon field must name
// a glyph in the bundled Material Symbols set. Data values are not
// assignments, so the literal scan (TestIconNameConformance) never sees them —
// an unknown name here would draw the missing-icon glyph with no other
// signal.
func TestCatalogIconValuesResolve(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	names := map[string]bool{}
	for _, n := range material.Names() {
		names[n] = true
	}
	hits := catalogIconValueHits(catalog.All(), catalog.AllVariants(), names)
	live := map[string]bool{}
	for _, h := range hits {
		live[catalogIconKey(h)] = true
		key := catalogIconKey(h)
		if _, ok := catalogIconBacklog[key]; ok {
			continue
		}
		t.Errorf("catalog %s = %q: not in the bundled icon set (it would draw the missing-icon glyph)", h.describe(), h.name)
	}
	for entry, reason := range catalogIconBacklog {
		if !live[entry] {
			t.Errorf("stale catalogIconBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// catalogIconBacklog exempts the icon values that legitimately name no glyph
// in the bundled set. It is shrink-only: burn entries down by authoring the
// glyph or picking an existing one, never add. An entry that stops firing
// fails the test (see above), so the list cannot outlive the work.
var catalogIconBacklog = map[string]string{}

// TestCatalogIconBacklogEntriesAreLive names the catalog icon backlog's
// staleness check so the rule appears in CI output: every catalogIconBacklog
// entry must still match a scan hit, or the entry is dead weight and must be
// removed.
func TestCatalogIconBacklogEntriesAreLive(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	names := map[string]bool{}
	for _, n := range material.Names() {
		names[n] = true
	}
	hits := catalogIconValueHits(catalog.All(), catalog.AllVariants(), names)
	live := map[string]bool{}
	for _, h := range hits {
		live[catalogIconKey(h)] = true
	}
	for entry, reason := range catalogIconBacklog {
		if !live[entry] {
			t.Errorf("stale catalogIconBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// TestCatalogIconScanFlagsUnknown unit-tests the catalog icon scan itself
// without touching the registry: a fake widget with a FieldIcon Default of
// "no_such_icon_xyz" and a variant override to "also_missing" reports both,
// while "inbox" reports nothing.
func TestCatalogIconScanFlagsUnknown(t *testing.T) {
	names := map[string]bool{}
	for _, n := range material.Names() {
		names[n] = true
	}
	widgets := []catalog.Widget{
		{
			Name:   "Fake",
			Fields: []catalog.FieldSpec{{Name: "Icon", Type: catalog.FieldIcon, Default: "no_such_icon_xyz"}},
		},
	}
	variants := []catalog.Variant{
		{
			Base:           "Fake",
			Name:           "V",
			FieldOverrides: []catalog.FieldOverride{{Field: "Icon", Value: "also_missing"}},
		},
	}
	hits := catalogIconValueHits(widgets, variants, names)
	if len(hits) != 2 {
		t.Fatalf("got %d hits, want exactly 2: %v", len(hits), hits)
	}
	got := map[string]bool{}
	for _, h := range hits {
		got[h.field+"="+h.name] = true
	}
	if !got["Icon=no_such_icon_xyz"] || !got["Icon=also_missing"] {
		t.Fatalf("hits = %v, want the planted default and override", hits)
	}

	clean := []catalog.Widget{
		{
			Name:   "Fake",
			Fields: []catalog.FieldSpec{{Name: "Icon", Type: catalog.FieldIcon, Default: "inbox"}},
		},
	}
	cleanVariants := []catalog.Variant{
		{
			Base:           "Fake",
			Name:           "V",
			FieldOverrides: []catalog.FieldOverride{{Field: "Icon", Value: "inbox"}},
		},
	}
	if hits := catalogIconValueHits(clean, cleanVariants, names); len(hits) != 0 {
		t.Fatalf("known names should report nothing, got %v", hits)
	}
}

// catalogIconHit is one catalog icon value the bundled icon set does not
// contain. widget names the variant's Base (or the widget carrying the
// Default), variant is "" for a FieldSpec Default, field the icon field, and
// name the unknown value. role/base carry the DescendantRule provenance for
// key uniqueness; describe renders the failure's Widget[.variant].Field part.
type catalogIconHit struct {
	widget  string
	variant string
	field   string
	name    string
	role    string
	base    string
}

// describe renders the Widget[.variant].Field part of the failure message.
func (h catalogIconHit) describe() string {
	if h.variant == "" {
		return fmt.Sprintf("%s.%s", h.widget, h.field)
	}
	return fmt.Sprintf("%s.%s.%s", h.widget, h.variant, h.field)
}

// catalogIconKey is the catalogIconBacklog key for a hit.
func catalogIconKey(h catalogIconHit) string {
	if h.role != "" {
		return fmt.Sprintf("%s.%s>%s.%s.%s=%s", h.widget, h.variant, h.role, h.base, h.field, h.name)
	}
	if h.variant == "" {
		return fmt.Sprintf("%s.%s=%s", h.widget, h.field, h.name)
	}
	return fmt.Sprintf("%s.%s.%s=%s", h.widget, h.variant, h.field, h.name)
}

// catalogIconValueHits scans widgets and variants for icon values the bundled
// set does not contain: every FieldSpec with Type FieldIcon whose Default is a
// non-empty string; every FieldOverride whose Field names a FieldIcon spec of
// the variant's Base and whose Value is a non-empty string; and every
// DescendantRule override resolved the same way against its rule's Base
// (a widget name or a virtual child kind of the scanned set).
func catalogIconValueHits(widgets []catalog.Widget, variants []catalog.Variant, names map[string]bool) []catalogIconHit {
	byName := make(map[string]catalog.Widget, len(widgets))
	for _, w := range widgets {
		byName[w.Name] = w
	}
	kindIcons := map[string]map[string]bool{}
	for _, w := range widgets {
		for _, k := range w.ChildKinds {
			m := make(map[string]bool, len(k.Specs))
			for _, f := range k.Specs {
				if f.Type == catalog.FieldIcon {
					m[f.Name] = true
				}
			}
			kindIcons[k.Name] = m
		}
	}
	iconFieldsOf := func(base string) map[string]bool {
		if w, ok := byName[base]; ok {
			m := make(map[string]bool)
			for _, f := range w.AllFields() {
				if f.Type == catalog.FieldIcon {
					m[f.Name] = true
				}
			}
			return m
		}
		if m, ok := kindIcons[base]; ok {
			return m
		}
		return nil
	}
	var out []catalogIconHit
	for _, w := range widgets {
		for _, f := range w.AllFields() {
			if f.Type != catalog.FieldIcon {
				continue
			}
			s, ok := f.Default.(string)
			if !ok || s == "" {
				continue
			}
			if !names[s] {
				out = append(out, catalogIconHit{widget: w.Name, field: f.Name, name: s})
			}
		}
	}
	for _, v := range variants {
		baseIcons := iconFieldsOf(v.Base)
		if baseIcons == nil {
			continue
		}
		for _, ov := range v.FieldOverrides {
			if !baseIcons[ov.Field] {
				continue
			}
			s, ok := ov.Value.(string)
			if !ok || s == "" {
				continue
			}
			if !names[s] {
				out = append(out, catalogIconHit{widget: v.Base, variant: v.Name, field: ov.Field, name: s})
			}
		}
		for _, d := range v.Descendants {
			ruleIcons := iconFieldsOf(d.Base)
			if ruleIcons == nil {
				continue
			}
			for _, ov := range d.Overrides {
				if !ruleIcons[ov.Field] {
					continue
				}
				s, ok := ov.Value.(string)
				if !ok || s == "" {
					continue
				}
				if !names[s] {
					out = append(out, catalogIconHit{widget: v.Base, variant: v.Name, field: ov.Field, name: s, role: d.Role, base: d.Base})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].widget != out[j].widget {
			return out[i].widget < out[j].widget
		}
		if out[i].variant != out[j].variant {
			return out[i].variant < out[j].variant
		}
		if out[i].field != out[j].field {
			return out[i].field < out[j].field
		}
		return out[i].name < out[j].name
	})
	return out
}
