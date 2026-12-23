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
// combination sweep flips every boolean FieldSpec off its default and sets
// each enum option off its default.
//
// Rendering goes straight to a pure-Go CPU surface (canvas.NewCPUSurface), so
// the tool is cgo-free and runs on headless Linux. Pages are regenerated
// wholesale — do not hand-edit the <variant>.md files; authored prose belongs
// in the widget's index.md.
//
// Determinism: the tool pins glimmer's clock to 2026-02-15 12:00 UTC
// (shots.PinEnvironment), sets time.Local to UTC, fixes the en-US locale and
// the Light theme, and settles Calendar view-switch cross-fades. February 2026
// runs Sunday through Saturday under the en-US locale, so its month view shows
// a full first and last week. A fresh widget is built per combo, so
// frame-counter animations start at phase 0.
//
// A full run also writes docs/kb/widgets/shots.manifest and prunes screenshots
// the catalog no longer produces. `go run ./cmd/variant-shots -check` compares
// the manifest and committed screenshots with the catalog without rendering.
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
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/cmd/variant-shots/shots"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/datetime"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/uml"
)

const (
	shotW = 360
	shotH = 200
	inset = 8
)

func main() {
	log.SetFlags(0)
	out := flag.String("out", filepath.Join("docs", "kb", "widgets"), "wiki widgets root to write pages into")
	filter := flag.String("filter", "", "only render pages whose <widget>/<variant> contains this substring")
	list := flag.Bool("list", false, "print the page plan without rendering")
	check := flag.Bool("check", false, "verify shots.manifest and the committed screenshots against the catalog, without rendering")
	flag.Parse()

	restore := shots.PinEnvironment()
	defer restore()

	if *check {
		problems, err := shots.Check(*out)
		if err != nil {
			log.Printf("variant-shots -check: %v", err)
			os.Exit(1)
		}
		for _, p := range problems {
			log.Printf("%s: %s (%s)", p.Kind, p.Path, p.Detail)
		}
		if len(problems) > 0 {
			log.Printf("variant-shots: %d stale screenshot(s); regenerate with `go run ./cmd/variant-shots`", len(problems))
			os.Exit(1)
		}
		log.Printf("variant-shots: screenshots match %s", shots.ManifestName)
		return
	}

	pages := shots.BuildPages(*filter)
	if *list {
		for _, p := range pages {
			fmt.Printf("%s/%s/%s.md  (%d shots)\n", p.Widget.Category, shots.Kebab(p.Widget.Name), shots.VariantSlug(p.Variant), len(p.Combos))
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
		for _, r := range p.Results {
			if r.Err == "" {
				ok++
			} else {
				failed++
				log.Printf("FAIL %s/%s %s: %s", shots.Kebab(p.Widget.Name), shots.VariantSlug(p.Variant), r.Combo.Name, r.Err)
			}
		}
		if ok == 0 {
			log.Printf("skip %s/%s: no combination rendered", shots.Kebab(p.Widget.Name), shots.VariantSlug(p.Variant))
			continue
		}
		if err := writePage(*out, p); err != nil {
			log.Fatal(err)
		}
		written++
	}
	if *filter == "" {
		if err := shots.Prune(*out, pages); err != nil {
			log.Fatalf("variant-shots: prune: %v", err)
		}
		manifest := shots.ManifestForPages(pages)
		if err := shots.WriteManifest(filepath.Join(*out, shots.ManifestName), manifest); err != nil {
			log.Fatalf("variant-shots: write manifest: %v", err)
		}
		log.Printf("variant-shots: wrote %s (%d entries)", shots.ManifestName, len(manifest))
	}
	log.Printf("variant-shots: %d page(s) written, %d shot failure(s)", written, failed)
}

// renderPages draws every page's combos straight onto a pure-Go CPU surface —
// no ebiten, no window, no GPU command queue to flush. The tool builds and runs
// with CGO_ENABLED=0, so the wiki corpus can be regenerated on headless Linux.
func renderPages(outDir string, pages []shots.Page) {
	for i := range pages {
		p := &pages[i]
		assets := shots.VariantSlug(p.Variant) + ".assets"
		dir := filepath.Join(outDir, filepath.FromSlash(p.AssetDir()))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
		var baseBytes []byte
		for _, c := range p.Combos {
			outPath := filepath.Join(dir, c.Name+".png")
			res := shots.ComboResult{Combo: c, PngRel: assets + "/" + c.Name + ".png"}
			if err := renderCombo(p, c, outPath); err != nil {
				res.Err = err.Error()
				p.Results = append(p.Results, res)
				continue
			}
			switch {
			case c.Name == "base":
				baseBytes, _ = os.ReadFile(outPath)
			case c.State != catalog.ShotNormal && baseBytes != nil && sameFile(outPath, baseBytes):
				// A forced interaction state that renders byte-identical to the
				// resting shot shows no distinct chrome (e.g. a slider's focus,
				// whose only cue is a value label this variant keeps hidden).
				// Drop it so a page never implies a state looks different when it
				// doesn't — the image-level backstop to ShotStater's own bool.
				os.Remove(outPath)
				fmt.Printf("skip %s/%s/%s (identical to base)\n", shots.Kebab(p.Widget.Name), shots.VariantSlug(p.Variant), c.Name)
				continue
			}
			fmt.Printf("ok  %s/%s/%s\n", shots.Kebab(p.Widget.Name), shots.VariantSlug(p.Variant), c.Name)
			p.Results = append(p.Results, res)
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
func renderCombo(p *shots.Page, c shots.Combo, outPath string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	w := p.Widget.New("shot")
	if p.Variant != "" {
		if aerr := catalog.ApplyVariant(w, p.Widget.Name, p.Variant); aerr != nil {
			return aerr
		}
	}
	seedText(p.Widget, w)
	seedKanban(w)
	seedFigure(w)
	seedDiagnosticsPill(w)
	if c.Field != "" {
		if !setField(p.Widget, w, c.Field, c.Value) {
			return fmt.Errorf("set %s=%v failed", c.Field, c.Value)
		}
		// A field combo that turns ReadOnly on makes an empty class diagram a
		// figure only now, after the seed above skipped it.
		if d, ok := w.(*uml.Diagram); ok {
			seedClassFigure(d)
		}
	}
	if c.State != catalog.ShotNormal {
		sw, ok := w.(catalog.ShotStater)
		if !ok || !sw.SetShotState(c.State) {
			return fmt.Errorf("state %s not applicable", c.State)
		}
	}
	settleAnimations(w)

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

// settleAnimations finishes any cross-fade a variant field started (a
// Calendar switching its view begins a fade at fraction 0) so the shot shows
// the resting view rather than the animation's initial frame. Other widgets'
// animations are frame-counter driven and a fresh instance per combo starts
// them at phase 0; the pinned clock keeps time-driven state fixed too.
func settleAnimations(w core.Widget) {
	if c, ok := w.(*datetime.Calendar); ok {
		for i := 0; i < 64; i++ {
			c.Update()
		}
	}
	for _, ch := range w.Children() {
		settleAnimations(ch)
	}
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
func writePage(outDir string, p *shots.Page) error {
	name := shots.VariantDisplay(p.Variant)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — %s\n\n", p.Widget.Name, name)

	summary, overrides := p.Widget.Summary, ""
	if p.Variant != "" {
		if v, ok := catalog.LookupVariant(p.Widget.Name, p.Variant); ok {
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
	if link, own := widgetOverviewLink(outDir, p.Widget); link != "" {
		if own {
			fmt.Fprintf(&b, "Widget overview: [index.md](%s).\n\n", link)
		} else {
			fmt.Fprintf(&b, "Package overview: [index.md](%s).\n\n", link)
		}
	}
	b.WriteString("<!-- Generated by glimmer cmd/variant-shots — regenerate, don't hand-edit. Authored prose belongs in index.md. -->\n\n")

	for _, r := range p.Results {
		if r.Err != "" {
			continue
		}
		c := r.Combo
		fmt.Fprintf(&b, "## %s\n\n", c.Name)
		fmt.Fprintf(&b, "![%s](%s)\n\n", c.Name, r.PngRel)
		switch {
		case c.State != catalog.ShotNormal:
			fmt.Fprintf(&b, "**Config:** %s variant, forced into the %s interaction state.\n\n", name, c.State)
			fmt.Fprintf(&b, "**Expect:** As the base shot, showing the %s state layer / chrome.\n\n", c.State)
		case c.Field == "":
			cfg := name + " variant defaults"
			if overrides != "" {
				cfg += " (" + overrides + ")"
			}
			fmt.Fprintf(&b, "**Config:** %s.\n\n", cfg)
			fmt.Fprintf(&b, "**Expect:** %s\n\n", strings.TrimSpace(summary))
		default:
			fmt.Fprintf(&b, "**Config:** %s variant with %s = %v.\n\n", name, c.Field, c.Value)
			expect := strings.TrimSpace(c.Doc)
			if expect == "" {
				if bv, isBool := c.Value.(bool); isBool {
					expect = fmt.Sprintf("As the base shot, with the %s setting %s.", c.Field, onOff(bv))
				} else {
					expect = fmt.Sprintf("As the base shot, with %s set to %v.", c.Field, c.Value)
				}
			}
			fmt.Fprintf(&b, "**Expect:** %s\n\n", expect)
		}
	}

	path := filepath.Join(outDir, filepath.FromSlash(p.PagePath()))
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
	pageDir := filepath.Join(outDir, w.Category, shots.Kebab(w.Name))
	if _, err := os.Stat(filepath.Join(pageDir, "index.md")); err == nil {
		return "index.md", true
	}
	slug := shots.Kebab(w.Name)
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// kebab converts a CamelCase name to its file form: "ToggleButtonGroup" →
// "toggle-button-group", "FAB" → "fab". Mirrors mci-catalog's contextgen so
// widget folders and component paths agree.
