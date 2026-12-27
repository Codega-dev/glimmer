// Package shots holds the catalog-driven shot plan and the screenshot
// staleness manifest shared by cmd/variant-shots and the root conformance
// test. Building the plan reads the catalog registry; it never renders.
package shots

import (
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// Combo is one rendered configuration of a (widget, variant) page. The base
// combo renders the variant's defaults; a field combo overrides exactly one
// field (a boolean flipped off its default, or an enum set to one option); an
// interaction-state combo forces the widget into a hover/focus/pressed/disabled
// state for one render.
type Combo struct {
	Name  string // "base", "show-icon-true", "size-large", "hover", ...
	Field string // "" for base and state combos
	Value any    // bool for a boolean field, a Go-typed enum value for an enum field
	Doc   string
	State catalog.ShotState // non-zero (ShotNormal is 0) selects an interaction-state combo
}

// ComboResult is one combination's render outcome.
type ComboResult struct {
	Combo  Combo
	PngRel string // "filled.assets/base.png", relative to the widget folder
	Err    string
}

// Page is one output markdown file: a widget in one variant.
type Page struct {
	Widget  catalog.Widget
	Variant string // "" when the widget has no registered variants
	Combos  []Combo
	Results []ComboResult
}

// BuildPages enumerates (widget × variant) pages and their combination sweeps
// from the catalog registry.
func BuildPages(filter string) []Page {
	var pages []Page
	for _, w := range catalog.All() {
		if w.New == nil || w.Category == "" {
			continue
		}
		variants := catalog.Variants(w.Name)
		if len(variants) == 0 {
			variants = []string{""}
		}
		for _, v := range variants {
			key := Kebab(w.Name) + "/" + VariantSlug(v)
			if filter != "" && !strings.Contains(key, filter) {
				continue
			}
			pages = append(pages, Page{Widget: w, Variant: v, Combos: BuildCombos(w, v)})
		}
	}
	sort.Slice(pages, func(i, j int) bool {
		a, b := pages[i], pages[j]
		if a.Widget.Category != b.Widget.Category {
			return a.Widget.Category < b.Widget.Category
		}
		if a.Widget.Name != b.Widget.Name {
			return a.Widget.Name < b.Widget.Name
		}
		return a.Variant < b.Variant
	})
	return pages
}

// BuildCombos returns the combination sweep for one widget variant.
func BuildCombos(w catalog.Widget, variant string) []Combo {
	// A ShotOpener's Open field is left out of the sweep below: the base
	// picture already shows it open, and open-false is a blank picture.
	_, isOpener := newInstance(w, variant).(catalog.ShotOpener)
	combos := []Combo{{Name: "base"}}
	allow := map[string]bool{}
	if variant != "" {
		if fields, ok := catalog.InspectorFields(w.Name, variant); ok {
			for _, f := range fields {
				allow[f] = true
			}
		}
	}
	gated := func(name string) bool { return len(allow) > 0 && !allow[name] }

	// Boolean sweep: flip each boolean field off its default.
	hasDisabledField := false
	for _, f := range w.AllFields() {
		if f.Type != catalog.FieldBool || f.Set == nil || f.Get == nil {
			continue
		}
		if gated(f.Name) {
			continue
		}
		if isOpener && f.Name == "Open" {
			// The base picture already shows the widget open, and
			// open-false is a blank picture.
			continue
		}
		if f.Name == "Enabled" || f.Name == "Disabled" {
			hasDisabledField = true
		}
		def, _ := f.Default.(bool)
		combos = append(combos, Combo{
			Name:  Kebab(f.Name) + "-" + strconv.FormatBool(!def),
			Field: f.Name,
			Value: !def,
			Doc:   f.Doc,
		})
	}

	// Enum sweep: one shot per option, skipping the option equal to the field's
	// current/default value (that duplicates the base shot).
	for _, f := range w.AllFields() {
		if f.Type != catalog.FieldEnum || f.Set == nil || len(f.Options) == 0 {
			continue
		}
		if gated(f.Name) {
			continue
		}
		for _, opt := range f.Options {
			if opt.Value == f.Default {
				continue
			}
			combos = append(combos, Combo{
				Name:  Kebab(f.Name) + "-" + FileSlug(opt.Label),
				Field: f.Name,
				Value: opt.Value,
				Doc:   f.Doc,
			})
		}
	}

	// Interaction-state sweep: one shot per state the widget models. Only
	// widgets implementing catalog.ShotStater participate; a fresh probe reports
	// which states are applicable (SetShotState returns false for a state the
	// widget has no distinct chrome for). Disabled is skipped when a bool
	// Enabled/Disabled field already covers it above.
	if probe, ok := newInstance(w, variant).(catalog.ShotStater); ok {
		for _, st := range []catalog.ShotState{catalog.ShotHover, catalog.ShotFocus, catalog.ShotPressed, catalog.ShotDisabled} {
			if st == catalog.ShotDisabled && hasDisabledField {
				continue
			}
			if !probeState(probe, st) {
				continue
			}
			combos = append(combos, Combo{Name: st.String(), State: st})
		}
	}
	return combos
}

// newInstance builds a fresh widget in the given variant, or nil on failure —
// used to probe optional capability interfaces (e.g. catalog.ShotStater).
func newInstance(w catalog.Widget, variant string) (inst core.Widget) {
	defer func() { recover() }()
	inst = w.New("probe")
	_ = catalog.ApplyStarter(inst, w.Name)
	if variant != "" {
		_ = catalog.ApplyVariant(inst, w.Name, variant)
	}
	catalog.ApplyExample(inst, w.Name)
	return inst
}

// probeState reports whether s applies to the widget, guarding the call so a
// widget whose SetShotState panics is simply treated as not supporting s.
func probeState(sw catalog.ShotStater, s catalog.ShotState) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	ok = sw.SetShotState(s)
	sw.SetShotState(catalog.ShotNormal)
	return ok
}

// Dir is the page's directory relative to the widgets root:
// "<category>/<kebab-widget>".
func (p Page) Dir() string {
	return p.Widget.Category + "/" + Kebab(p.Widget.Name)
}

// AssetDir is the page's screenshot directory relative to the widgets root.
func (p Page) AssetDir() string {
	return p.Dir() + "/" + VariantSlug(p.Variant) + ".assets"
}

// PagePath is the page's generated markdown file relative to the widgets root.
func (p Page) PagePath() string {
	return p.Dir() + "/" + VariantSlug(p.Variant) + ".md"
}

// ShotPath is one screenshot path relative to the widgets root.
func (p Page) ShotPath(c Combo) string {
	return p.AssetDir() + "/" + c.Name + ".png"
}

// VariantSlug is the file form of a variant name ("default" for no variant).
func VariantSlug(v string) string {
	if v == "" {
		return "default"
	}
	// Strip spaces before kebab-casing: a multi-word variant ("Error Filled")
	// slugs to "error-filled", not "error -filled". Names without spaces are
	// unaffected.
	return Kebab(strings.ReplaceAll(v, " ", ""))
}

// VariantDisplay is the human heading form of a variant name.
func VariantDisplay(v string) string {
	if v == "" {
		return "Default"
	}
	return v
}

// FileSlug turns a human label (an enum option's display name, which may carry
// spaces or punctuation — "Full width", "Files or dirs") into a filename-safe
// slug: lowercase, with every run of non-alphanumeric characters collapsed to a
// single dash and the ends trimmed. Kebab handles CamelCase identifiers; this
// handles free-text labels so a shot filename never contains a space.
func FileSlug(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// Kebab converts a CamelCase name to its file form: "ToggleButtonGroup" →
// "toggle-button-group", "FAB" → "fab". Mirrors mci-catalog's contextgen so
// widget folders and component paths agree.
func Kebab(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			prevLower := i > 0 && unicode.IsLower(runes[i-1])
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if i > 0 && (prevLower || nextLower) {
				b.WriteRune('-')
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
