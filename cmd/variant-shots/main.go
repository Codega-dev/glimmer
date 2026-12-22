// variant-shots renders every registered catalog widget, variant by variant,
// across a small sweep of its settings, and writes the wiki-style variant
// pages: docs/kb/widgets/<category>/<widget>/<variant>.md with one screenshot
// per combination in <widget>/<variant>.assets/, each followed by a Config
// line (the exact settings) and an Expect line (what the shot should look
// like, from the variant/field docs). The output doubles as a visual test
// corpus: (image, expected-appearance) pairs keyed to real widget state.
//
// Unlike cmd/widget-shots (hand-authored scene factories), everything here is
// driven from the catalog registry: catalog.All() enumerates widgets,
// catalog.Variants + catalog.ApplyVariant produce each variant, and the
// combination sweep flips every boolean FieldSpec off its default. Enum
// fields are not swept yet — FieldSpec cannot enumerate enum options; lifting
// options into the catalog is the known follow-up.
//
// Rendering goes straight to a pure-Go CPU surface (canvas.NewCPUSurface), so
// the tool is cgo-free and runs on headless Linux. Pages are regenerated
// wholesale — do not
// hand-edit the <variant>.md files; authored prose belongs in the widget's
// index.md.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"

	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	"github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/editors/docx"
	_ "github.com/ricochet2200/glimmer/editors/golang"
	_ "github.com/ricochet2200/glimmer/editors/lsp"
	_ "github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/uml"
)

const (
	shotW = 360
	shotH = 200
	inset = 8
)

// combo is one rendered configuration of a (widget, variant) page. The base
// combo renders the variant's defaults; a field combo overrides exactly one
// field (a boolean flipped off its default, or an enum set to one option); an
// interaction-state combo forces the widget into a hover/focus/pressed/disabled
// state for one render.
type combo struct {
	name  string // "base", "show-icon-true", "size-large", "hover", ...
	field string // "" for base and state combos
	value any    // bool for a boolean field, a Go-typed enum value for an enum field
	doc   string
	state catalog.ShotState // non-zero (ShotNormal is 0) selects an interaction-state combo
}

type comboResult struct {
	combo  combo
	pngRel string // "filled.assets/base.png", relative to the widget folder
	err    string
}

// page is one output markdown file: a widget in one variant.
type page struct {
	widget  catalog.Widget
	variant string // "" when the widget has no registered variants
	combos  []combo
	results []comboResult
}

func main() {
	log.SetFlags(0)
	out := flag.String("out", filepath.Join("docs", "kb", "widgets"), "wiki widgets root to write pages into")
	filter := flag.String("filter", "", "only render pages whose <widget>/<variant> contains this substring")
	list := flag.Bool("list", false, "print the page plan without rendering")
	flag.Parse()

	theme.SetTheme(themes.Light())

	pages := buildPages(*filter)
	if *list {
		for _, p := range pages {
			fmt.Printf("%s/%s/%s.md  (%d shots)\n", p.widget.Category, kebab(p.widget.Name), variantSlug(p.variant), len(p.combos))
		}
		return
	}
	if len(pages) == 0 {
		log.Fatal("variant-shots: no pages match")
	}

	renderPages(*out, pages)

	written, failed := 0, 0
	for i := range pages {
		p := &pages[i]
		ok := 0
		for _, r := range p.results {
			if r.err == "" {
				ok++
			} else {
				failed++
				log.Printf("FAIL %s/%s %s: %s", kebab(p.widget.Name), variantSlug(p.variant), r.combo.name, r.err)
			}
		}
		if ok == 0 {
			log.Printf("skip %s/%s: no combination rendered", kebab(p.widget.Name), variantSlug(p.variant))
			continue
		}
		if err := writePage(*out, p); err != nil {
			log.Fatal(err)
		}
		written++
	}
	log.Printf("variant-shots: %d page(s) written, %d shot failure(s)", written, failed)
}

// buildPages enumerates (widget × variant) pages and their combination sweeps
// from the catalog registry.
func buildPages(filter string) []page {
	var pages []page
	for _, w := range catalog.All() {
		if w.New == nil || w.Category == "" {
			continue
		}
		variants := catalog.Variants(w.Name)
		if len(variants) == 0 {
			variants = []string{""}
		}
		for _, v := range variants {
			key := kebab(w.Name) + "/" + variantSlug(v)
			if filter != "" && !strings.Contains(key, filter) {
				continue
			}
			pages = append(pages, page{widget: w, variant: v, combos: buildCombos(w, v)})
		}
	}
	sort.Slice(pages, func(i, j int) bool {
		a, b := pages[i], pages[j]
		if a.widget.Category != b.widget.Category {
			return a.widget.Category < b.widget.Category
		}
		if a.widget.Name != b.widget.Name {
			return a.widget.Name < b.widget.Name
		}
		return a.variant < b.variant
	})
	return pages
}

func buildCombos(w catalog.Widget, variant string) []combo {
	combos := []combo{{name: "base"}}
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
		if f.Name == "Enabled" || f.Name == "Disabled" {
			hasDisabledField = true
		}
		def, _ := f.Default.(bool)
		combos = append(combos, combo{
			name:  kebab(f.Name) + "-" + strconv.FormatBool(!def),
			field: f.Name,
			value: !def,
			doc:   f.Doc,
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
			combos = append(combos, combo{
				name:  kebab(f.Name) + "-" + fileSlug(opt.Label),
				field: f.Name,
				value: opt.Value,
				doc:   f.Doc,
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
			combos = append(combos, combo{name: st.String(), state: st})
		}
	}
	return combos
}

// newInstance builds a fresh widget in the given variant, or nil on failure —
// used to probe optional capability interfaces (e.g. catalog.ShotStater).
func newInstance(w catalog.Widget, variant string) (inst core.Widget) {
	defer func() { recover() }()
	inst = w.New("probe")
	if variant != "" {
		_ = catalog.ApplyVariant(inst, w.Name, variant)
	}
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

// renderPages draws every page's combos straight onto a pure-Go CPU surface —
// no ebiten, no window, no GPU command queue to flush. The tool builds and runs
// with CGO_ENABLED=0, so the wiki corpus can be regenerated on headless Linux.
func renderPages(outDir string, pages []page) {
	for i := range pages {
		p := &pages[i]
		assets := variantSlug(p.variant) + ".assets"
		dir := filepath.Join(outDir, p.widget.Category, kebab(p.widget.Name), assets)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
		var baseBytes []byte
		for _, c := range p.combos {
			outPath := filepath.Join(dir, c.name+".png")
			res := comboResult{combo: c, pngRel: assets + "/" + c.name + ".png"}
			if err := renderCombo(p, c, outPath); err != nil {
				res.err = err.Error()
				p.results = append(p.results, res)
				continue
			}
			switch {
			case c.name == "base":
				baseBytes, _ = os.ReadFile(outPath)
			case c.state != catalog.ShotNormal && baseBytes != nil && sameFile(outPath, baseBytes):
				// A forced interaction state that renders byte-identical to the
				// resting shot shows no distinct chrome (e.g. a slider's focus,
				// whose only cue is a value label this variant keeps hidden).
				// Drop it so a page never implies a state looks different when it
				// doesn't — the image-level backstop to ShotStater's own bool.
				os.Remove(outPath)
				fmt.Printf("skip %s/%s/%s (identical to base)\n", kebab(p.widget.Name), variantSlug(p.variant), c.name)
				continue
			}
			fmt.Printf("ok  %s/%s/%s\n", kebab(p.widget.Name), variantSlug(p.variant), c.name)
			p.results = append(p.results, res)
		}
	}
}

// sameFile reports whether the file at path has exactly want's bytes. Rendering
// is deterministic and the PNG encoder is stable, so identical images produce
// identical files — a byte compare is a sufficient "no visible difference" test.
func sameFile(path string, want []byte) bool {
	got, err := os.ReadFile(path)
	return err == nil && bytes.Equal(got, want)
}

// renderCombo constructs a fresh instance for one combination and renders it
// to a PNG. A fresh instance per combo is the cheap way to be correct:
// ApplyVariant does not reset previously-applied fields.
func renderCombo(p *page, c combo, outPath string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	w := p.widget.New("shot")
	if p.variant != "" {
		if aerr := catalog.ApplyVariant(w, p.widget.Name, p.variant); aerr != nil {
			return aerr
		}
	}
	seedText(p.widget, w)
	seedKanban(w)
	seedFigure(w)
	seedDiagnosticsPill(w)
	if c.field != "" {
		if !setField(p.widget, w, c.field, c.value) {
			return fmt.Errorf("set %s=%v failed", c.field, c.value)
		}
		// A field combo that turns ReadOnly on makes an empty class diagram a
		// figure only now, after the seed above skipped it.
		if d, ok := w.(*uml.Diagram); ok {
			seedClassFigure(d)
		}
	}
	if c.state != catalog.ShotNormal {
		sw, ok := w.(catalog.ShotStater)
		if !ok || !sw.SetShotState(c.state) {
			return fmt.Errorf("state %s not applicable", c.state)
		}
	}

	surf := canvas.NewCPUSurface(shotW, shotH)
	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	surf.FillRect(image.Rect(0, 0, shotW, shotH), bg)

	natural := w.Measure(render.Constraints{MaxW: shotW - inset*2, MaxH: shotH - inset*2})
	rw, rh := min(natural.W, shotW-inset*2), min(natural.H, shotH-inset*2)
	w.Layout(render.Rect{X: (shotW - rw) / 2, Y: (shotH - rh) / 2, W: rw, H: rh})
	w.Draw(surf)
	if ov, ok := w.(overlay.Overlay); ok {
		ov.DrawOverlay(surf)
	}

	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, surf.Image())
}

// seedFigure gives an empty read-only Graph (the Figure variant) a three-node
// diagram, since a figure measures to its content and would otherwise render
// blank. The editable variants keep their empty canvas. The seed is part of
// every combo's config, like seedText.
func seedFigure(w core.Widget) {
	if d, ok := w.(*uml.Diagram); ok {
		seedClassFigure(d)
		return
	}
	g, ok := w.(*graphs.Graph)
	if !ok || !g.ReadOnly || len(g.Nodes()) > 0 {
		return
	}
	for i, label := range []string{"Start", "Check", "Done"} {
		c := inputs.NewCard("seed-" + label)
		c.CardVariant = inputs.CardFilled
		c.SetHeadline(label)
		_ = g.AddNode(&graphs.GraphNode{NodeID: label, X: i * 120, Y: (i % 2) * 70, Widget: c})
	}
	_ = g.AddEdge(&graphs.GraphEdge{FromID: "Start", ToID: "Check", Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow})
	_ = g.AddEdge(&graphs.GraphEdge{FromID: "Check", ToID: "Done", Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow})
}

// seedClassFigure gives an empty read-only uml.Diagram (the Figure variant) two
// classes and a relation between them, for the same reason as seedFigure.
func seedClassFigure(d *uml.Diagram) {
	if !d.ReadOnly || len(d.Graph().Nodes()) > 0 {
		return
	}
	_ = d.AddClass(uml.ClassNode{
		NodeID: "Animal", Name: "Animal",
		Fields:  []uml.Field{{Visibility: uml.VisProtected, Name: "name", Type: "string"}},
		Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "speak", Classifier: uml.ClassifierAbstract}},
	})
	_ = d.AddClass(uml.ClassNode{
		NodeID: "Dog", Name: "Dog",
		Methods: []uml.Method{{Visibility: uml.VisPublic, Name: "speak"}},
	})
	d.Graph().Node("Dog").X, d.Graph().Node("Dog").Y = 190, 0
	_ = d.AddRelation(uml.Relation{From: "Dog", To: "Animal", ToEnd: uml.EndInheritance})
}

// seedKanban gives a Kanban with no columns a small board — three lanes and
// five cards, one with an icon and an icon label, one with label chips, an
// assignee and two card-field values (a Changed text and a Steps bar), one
// with a Changed text — since a fresh board has no lanes and would render blank. The
// seed is part of every combo's config, like seedText.
func seedKanban(w core.Widget) {
	kb, ok := w.(*inputs.Kanban)
	if !ok || len(kb.Columns()) > 0 {
		return
	}
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "todo", Title: "To Do"},
		{Key: "doing", Title: "Doing", WipLimit: 3},
		{Key: "done", Title: "Done"},
	})
	kb.SetCardFields([]inputs.KanbanCardField{
		{Key: "changed", Label: "Changed", Shown: true},
		{Key: "steps", Label: "Steps", Shown: true},
	})
	kb.SetCards([]inputs.KanbanCard{
		{Key: "1", Column: "todo", Title: "Fix login redirect", Icon: theme.IconFilter, IconLabel: "Bug"},
		{Key: "2", Column: "todo", Title: "Write release notes"},
		{Key: "3", Column: "doing", Title: "Board keyboard support", Badge: "P1", Labels: []string{"ui"}, Assignees: []string{"Ada Lovelace"}, Values: []inputs.KanbanCardValue{
			{Key: "changed", Text: "12m"},
			{Key: "steps", Text: "2 of 5", Progress: 0.4, HasProgress: true, Tone: inputs.ToneInfo},
		}},
		{Key: "4", Column: "doing", Title: "Lane limit", Values: []inputs.KanbanCardValue{{Key: "changed", Text: "3h"}}},
		{Key: "5", Column: "done", Title: "Split kanban.go"},
	})
}

// seedDiagnosticsPill gives a DiagnosticsPill two errors and a warning, since a
// pill with no problems is hidden and would render blank. It is part of every
// combo's config, like seedText.
func seedDiagnosticsPill(w core.Widget) {
	p, ok := w.(*editors.DiagnosticsPill)
	if !ok || len(p.Entries()) > 0 {
		return
	}
	p.SetDiagnostics([]editors.Diagnostic{
		{Severity: editors.SeverityError, Message: "Title is required.", MetaKey: "title"},
		{Severity: editors.SeverityError, Message: "Link is broken."},
		{Severity: editors.SeverityWarning, Message: "Image has no description."},
	})
}

// seedText fills empty Text/Label/Title string fields with the widget's name
// so text-bearing widgets render legibly instead of as an empty frame. The
// seed is part of every combo's config and is stated on the page.
func seedText(spec catalog.Widget, w core.Widget) {
	hasTitle := false
	for _, f := range spec.Fields {
		if f.Type == catalog.FieldString && (f.Name == "Title" || f.Name == "Label") {
			hasTitle = true
		}
	}
	for _, f := range spec.Fields {
		if f.Type != catalog.FieldString || f.Set == nil || f.Get == nil {
			continue
		}
		seed := ""
		switch f.Name {
		case "Label", "Title":
			seed = spec.Name
		case "Body", "Message":
			seed = "Sample body text"
		case "Text":
			// When the widget also carries a Title/Label, the body text reads
			// distinctly so shots don't repeat one string; for single-string
			// widgets (Button) the name IS the text.
			if hasTitle {
				seed = "Sample body text"
			} else {
				seed = spec.Name
			}
		}
		if seed != "" {
			if s, _ := f.Get(w).(string); s == "" {
				f.Set(w, seed)
			}
		}
	}

	// Collection widgets (Checkbox, RadioButton) expose their items as an
	// "Options" []string field. Seed a few when empty so the control renders
	// real rows — otherwise its shots (base and every interaction state) are a
	// blank canvas, and the state sweep skips them as identical-to-base.
	for _, f := range spec.Fields {
		if f.Name != "Options" || f.Set == nil || f.Get == nil {
			continue
		}
		if cur, ok := f.Get(w).([]string); ok && len(cur) == 0 {
			f.Set(w, []string{"Option one", "Option two", "Option three"})
		}
	}
}

// setField writes v (a bool for a boolean field, or a Go-typed enum value for
// an enum field) to the named field, guarding the Set call so a bad type
// assertion is reported as a failed combo rather than crashing the run.
func setField(spec catalog.Widget, w core.Widget, field string, v any) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	for _, f := range spec.AllFields() {
		if f.Name == field {
			f.Set(w, v)
			return true
		}
	}
	return false
}

// writePage emits <category>/<widget>/<variant>.md next to the widget's
// index.md, one section per rendered combination.
func writePage(outDir string, p *page) error {
	name := variantDisplay(p.variant)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — %s\n\n", p.widget.Name, name)

	summary, overrides := p.widget.Summary, ""
	if p.variant != "" {
		if v, ok := catalog.LookupVariant(p.widget.Name, p.variant); ok {
			if v.Summary != "" {
				summary = v.Summary
			}
			var parts []string
			for _, o := range v.FieldOverrides {
				parts = append(parts, fmt.Sprintf("%s=%v", o.Field, o.Value))
			}
			overrides = strings.Join(parts, ", ")
		}
	}
	b.WriteString(strings.TrimSpace(summary) + "\n\n")
	if link, own := widgetOverviewLink(outDir, p.widget); link != "" {
		if own {
			fmt.Fprintf(&b, "Widget overview: [index.md](%s).\n\n", link)
		} else {
			fmt.Fprintf(&b, "Package overview: [index.md](%s).\n\n", link)
		}
	}
	b.WriteString("<!-- Generated by glimmer cmd/variant-shots — regenerate, don't hand-edit. Authored prose belongs in index.md. -->\n\n")

	for _, r := range p.results {
		if r.err != "" {
			continue
		}
		c := r.combo
		fmt.Fprintf(&b, "## %s\n\n", c.name)
		fmt.Fprintf(&b, "![%s](%s)\n\n", c.name, r.pngRel)
		switch {
		case c.state != catalog.ShotNormal:
			fmt.Fprintf(&b, "**Config:** %s variant, forced into the %s interaction state.\n\n", name, c.state)
			fmt.Fprintf(&b, "**Expect:** As the base shot, showing the %s state layer / chrome.\n\n", c.state)
		case c.field == "":
			cfg := name + " variant defaults"
			if overrides != "" {
				cfg += " (" + overrides + ")"
			}
			fmt.Fprintf(&b, "**Config:** %s.\n\n", cfg)
			fmt.Fprintf(&b, "**Expect:** %s\n\n", strings.TrimSpace(summary))
		default:
			fmt.Fprintf(&b, "**Config:** %s variant with %s = %v.\n\n", name, c.field, c.value)
			expect := strings.TrimSpace(c.doc)
			if expect == "" {
				if bv, isBool := c.value.(bool); isBool {
					expect = fmt.Sprintf("As the base shot, with the %s setting %s.", c.field, onOff(bv))
				} else {
					expect = fmt.Sprintf("As the base shot, with %s set to %v.", c.field, c.value)
				}
			}
			fmt.Fprintf(&b, "**Expect:** %s\n\n", expect)
		}
	}

	path := filepath.Join(outDir, p.widget.Category, kebab(p.widget.Name), variantSlug(p.variant)+".md")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// widgetOverviewLink finds the page a variant page should link to. A widget's
// catalog category does not always match the docs package its overview page
// lives in (GoEditor's page is under editors/, not inputs/), so it looks for
// the widget's index.md: first the page in the variant's own directory, then
// any index.md titled with the widget's name (preferring one in a directory
// named after it), then an index page that mentions it, falling back to the
// category overview. own is false only for that category fallback.
func widgetOverviewLink(outDir string, w catalog.Widget) (link string, own bool) {
	pageDir := filepath.Join(outDir, w.Category, kebab(w.Name))
	if _, err := os.Stat(filepath.Join(pageDir, "index.md")); err == nil {
		return "index.md", true
	}
	slug := kebab(w.Name)
	var titledSlug, titled, headingMention, mentions string
	_ = filepath.Walk(outDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || info.Name() != "index.md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		text := string(data)
		first := strings.TrimSpace(strings.SplitN(strings.TrimSpace(text), "\n", 2)[0])
		if first == "# "+w.Name {
			if filepath.Base(filepath.Dir(path)) == slug {
				titledSlug = path
			} else if titled == "" {
				titled = path
			}
		}
		if headingMention == "" && indexHeadingMentions(text, w.Name) {
			headingMention = path
		}
		if mentions == "" && strings.Contains(text, w.Name) {
			mentions = path
		}
		return nil
	})
	target := titledSlug
	switch {
	case target != "":
	case titled != "":
		target = titled
	case headingMention != "":
		target = headingMention
	case mentions != "":
		target = mentions
	default:
		catIndex := filepath.Join(outDir, w.Category, "index.md")
		if _, err := os.Stat(catIndex); err == nil {
			rel, err := filepath.Rel(pageDir, catIndex)
			if err != nil {
				return "", false
			}
			return filepath.ToSlash(rel), false
		}
		return "", false
	}
	rel, err := filepath.Rel(pageDir, target)
	if err != nil {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// indexHeadingMentions reports whether any markdown heading in text names
// widget, so a widget documented as a section (BadgeOverlay in badge/index.md)
// links to that section's page rather than an unrelated mention.
func indexHeadingMentions(text, widget string) bool {
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimLeft(line, " \t")
		if !strings.HasPrefix(t, "#") {
			continue
		}
		level := 0
		for level < len(t) && t[level] == '#' {
			level++
		}
		if level > 0 && level <= 6 && strings.Contains(t[level:], widget) {
			return true
		}
	}
	return false
}

func onOff(v bool) string {
	if v {
		return "enabled"
	}
	return "disabled"
}

func variantSlug(v string) string {
	if v == "" {
		return "default"
	}
	// Strip spaces before kebab-casing: a multi-word variant ("Error Filled")
	// slugs to "error-filled", not "error -filled". Names without spaces are
	// unaffected.
	return kebab(strings.ReplaceAll(v, " ", ""))
}

func variantDisplay(v string) string {
	if v == "" {
		return "Default"
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// kebab converts a CamelCase name to its file form: "ToggleButtonGroup" →
// "toggle-button-group", "FAB" → "fab". Mirrors mci-catalog's contextgen so
// widget folders and component paths agree.
// fileSlug turns a human label (an enum option's display name, which may carry
// spaces or punctuation — "Full width", "Files or dirs") into a filename-safe
// slug: lowercase, with every run of non-alphanumeric characters collapsed to a
// single dash and the ends trimmed. kebab handles CamelCase identifiers; this
// handles free-text labels so a shot filename never contains a space.
func fileSlug(s string) string {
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

func kebab(name string) string {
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
