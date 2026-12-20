package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the class diagram reader against Mermaid 12.4.1, on the
// same plan as the other kinds: the fixtures under testdata/conformance/class
// hold what Mermaid's own database holds after parsing (classes with their
// members, relations, notes, interfaces, namespaces and classDefs), written by
// testdata/conformance/gen/gen.mjs; the test projects our reading of the file
// to the same shape and compares.

type clFixture struct {
	OK         bool        `json:"ok"`
	Error      string      `json:"error"`
	Direction  string      `json:"direction"`
	AccTitle   string      `json:"accTitle"`
	AccDescr   string      `json:"accDescr"`
	Classes    []clFxClass `json:"classes"`
	Relations  []clFxRel   `json:"relations"`
	Notes      []clFxNote  `json:"notes"`
	Interfaces []clFxIface `json:"interfaces"`
	Namespaces []clFxNS    `json:"namespaces"`
	ClassDefs  []clFxDef   `json:"classDefs"`
}

type clFxMember struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Visibility string `json:"visibility"`
	Parameters string `json:"parameters"`
	ReturnType string `json:"returnType"`
	Classifier string `json:"classifier"`
	Display    string `json:"display"`
	CSS        string `json:"css"`
}

type clFxClass struct {
	ID          string       `json:"id"`
	Generic     string       `json:"generic"`
	Label       string       `json:"label"`
	CSSClasses  []string     `json:"cssClasses"`
	Annotations []string     `json:"annotations"`
	Members     []clFxMember `json:"members"`
	Methods     []clFxMember `json:"methods"`
	Parent      *string      `json:"parent"`
	Link        *string      `json:"link"`
	LinkTarget  *string      `json:"linkTarget"`
	HaveCB      bool         `json:"haveCallback"`
	Tooltip     *string      `json:"tooltip"`
	OwnStyles   []string     `json:"ownStyles"`
}

type clFxRel struct {
	ID1    string  `json:"id1"`
	ID2    string  `json:"id2"`
	Title1 string  `json:"title1"`
	Title2 string  `json:"title2"`
	Title  *string `json:"title"`
	Type1  any     `json:"type1"`
	Type2  any     `json:"type2"`
	Line   int     `json:"line"`
}

type clFxNote struct {
	ID     string  `json:"id"`
	Class  *string `json:"class"`
	Text   string  `json:"text"`
	Parent *string `json:"parent"`
}

type clFxIface struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	ClassID string `json:"classId"`
}

type clFxNS struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Parent   *string  `json:"parent"`
	Explicit bool     `json:"explicit"`
	Classes  []string `json:"classes"`
}

type clFxDef struct {
	ID     string   `json:"id"`
	Styles []string `json:"styles"`
}

// classConformanceKnown lists the files whose reading differs from Mermaid's
// on purpose, with the reason; the test fails on one that no longer differs.
var classConformanceKnown = map[string]string{}

// clMarkers is what Mermaid's relation type numbers mean in the model, written
// out here and not read from the reader's own table.
var clMarkers = map[int]diagram.Marker{
	0: diagram.MarkerDiamondOpen, 1: diagram.MarkerTriangleOpen, 2: diagram.MarkerDiamondFilled,
	3: diagram.MarkerArrow, 4: diagram.MarkerLollipop,
}

func clRelTypeOf(v any) int {
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return -1
}

func compareClass(fx *clFixture, d *diagram.Doc) []string {
	var diffs []string
	add := func(format string, a ...any) { diffs = append(diffs, fmt.Sprintf(format, a...)) }
	eq := func(what string, want, got any) {
		if !reflect.DeepEqual(want, got) {
			add("%s: Mermaid %#v, ours %#v", what, want, got)
		}
	}
	g := d.Graph
	if g == nil {
		return []string{"no graph"}
	}
	dir := "TB"
	if d.Direction != diagram.DirUnset && d.Direction != diagram.DirTB {
		dir = dirWord(d.Direction)
	}
	eq("direction", fx.Direction, dir)
	eq("accTitle", fx.AccTitle, d.AccTitle)
	eq("accDescr", fx.AccDescr, d.AccDescr)

	// DOMPurify rewrites every `<br/>` form to `<br>` and escapes markup.
	br := regexp.MustCompile(`(?i)<br[\s/]*>`)
	norm := func(s string) string { return br.ReplaceAllString(sameText(mermaidText(s)), "<br>") }

	nodes := map[string]*diagram.Node{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	qualified := map[string]string{} // group id -> the name the statement gave it
	for _, gr := range g.Groups {
		q, ok := gr.Extras.Get("mermaid", "ns")
		if !ok {
			q = gr.ID
		}
		qualified[gr.ID] = q
	}
	parentOf := func(group string) string {
		if group == "" {
			return ""
		}
		return qualified[group]
	}

	seen := map[string]bool{}
	for _, x := range fx.Classes {
		seen[x.ID] = true
		w := "class " + x.ID
		n := nodes[x.ID]
		if n == nil || n.Class == nil {
			add("%s: missing", w)
			continue
		}
		eq(w+" generic", x.Generic, n.Class.Generic)
		eq(w+" label", norm(x.Label), norm(n.Label.Raw))
		var css []string
		clickable := false
		for _, c := range x.CSSClasses {
			switch c {
			case "default":
			case "clickable":
				clickable = true
			default:
				css = append(css, c)
			}
		}
		eq(w+" classes", append([]string{}, css...), append([]string{}, n.Classes...))
		// Mermaid marks a class clickable when a link or callback reaches it,
		// except a name that starts with a digit, which `setCssClass` cannot find.
		digitFirst := x.ID != "" && x.ID[0] >= '0' && x.ID[0] <= '9'
		eq(w+" clickable", clickable, n.Link != nil && !digitFirst)
		eq(w+" annotations", normAll(x.Annotations, norm), normAll(n.Class.Annotations, norm))
		var attrs, methods []diagram.ClassMember
		for _, m := range n.Class.Members {
			if m.Method {
				methods = append(methods, m)
			} else {
				attrs = append(attrs, m)
			}
		}
		cmpMembers := func(kind string, want []clFxMember, got []diagram.ClassMember) {
			if len(want) != len(got) {
				add("%s %s: Mermaid has %d, ours %d", w, kind, len(want), len(got))
				return
			}
			for i, m := range want {
				o := got[i]
				mw := fmt.Sprintf("%s %s %d", w, kind, i)
				eq(mw+" name", norm(m.ID), norm(o.Name))
				eq(mw+" visibility", m.Visibility, o.Visibility)
				eq(mw+" parameters", norm(m.Parameters), norm(o.Params))
				eq(mw+" return type", norm(m.ReturnType), norm(o.ReturnType))
				eq(mw+" classifier", m.Classifier, o.Classifier)
				eq(mw+" display", norm(m.Display), norm(o.Display()))
			}
		}
		cmpMembers("attribute", x.Members, attrs)
		cmpMembers("method", x.Methods, methods)
		eq(w+" namespace", str(x.Parent), parentOf(n.Group))
		var href, target, cb string
		if n.Link != nil {
			href, target, cb = n.Link.Href, n.Link.Target, n.Link.Callback
		}
		if x.Link != nil && *x.Link != "about:blank" {
			// Mermaid's URL sanitiser drops line breaks and replaces an
			// address it does not trust with about:blank; the model keeps
			// the text as written.
			href = strings.NewReplacer("\n", "", "\r", "", "\t", "").Replace(href)
			if !sameURL(*x.Link, href) {
				add("%s link: Mermaid %q, ours %q", w, *x.Link, href)
			}
			if target == "" {
				target = "_blank"
			}
			eq(w+" link target", str(x.LinkTarget), target)
		} else if x.Link == nil {
			eq(w+" link", "", href)
		}
		eq(w+" callback", x.HaveCB, cb != "")
		eq(w+" tooltip", norm(str(x.Tooltip)), norm(n.Tooltip))
		eq(w+" styles", declStrings(x.OwnStyles), styleStrings(n.Style))
	}
	for _, n := range g.Nodes {
		if n.Class != nil && !seen[n.ID] {
			add("class %q: not in Mermaid's data", n.ID)
		}
	}

	// Relations, in Mermaid's order.
	var rels []*diagram.Edge
	for _, e := range g.Edges {
		if _, note := e.Extras.Get("mermaid", "note"); !note {
			rels = append(rels, e)
		}
	}
	if len(fx.Relations) != len(rels) {
		add("relations: Mermaid has %d, ours %d", len(fx.Relations), len(rels))
	}
	for i, r := range fx.Relations {
		if i >= len(rels) {
			break
		}
		e := rels[i]
		w := fmt.Sprintf("relation %d (%s->%s)", i, r.ID1, r.ID2)
		eq(w+" ends", [2]string{r.ID1, r.ID2}, [2]string{e.From, e.To})
		eq(w+" from label", norm(strings.TrimSpace(clNoneText(r.Title1))), norm(strings.TrimSpace(e.FromLabel.Raw)))
		eq(w+" to label", norm(strings.TrimSpace(clNoneText(r.Title2))), norm(strings.TrimSpace(e.ToLabel.Raw)))
		eq(w+" label", norm(str(r.Title)), norm(e.Label.Raw))
		want := func(v any) diagram.Marker {
			if m, ok := clMarkers[clRelTypeOf(v)]; ok {
				return m
			}
			return diagram.MarkerNone
		}
		eq(w+" start", want(r.Type1), e.FromMarker)
		eq(w+" end", want(r.Type2), e.ToMarker)
		line := diagram.LineSolid
		if r.Line == 1 {
			line = diagram.LineDotted
		}
		eq(w+" line", line, e.Line)
	}

	// Notes and interfaces.
	var notes []*diagram.Node
	for _, n := range g.Nodes {
		if n.Shape == diagram.ShapeNote {
			notes = append(notes, n)
		}
	}
	if len(fx.Notes) != len(notes) {
		add("notes: Mermaid has %d, ours %d", len(fx.Notes), len(notes))
	}
	for i, x := range fx.Notes {
		if i >= len(notes) {
			break
		}
		n := notes[i]
		of, _ := n.Extras.Get("mermaid", "note-of")
		w := "note " + x.ID
		eq(w+" id", x.ID, n.ID)
		eq(w+" class", str(x.Class), of)
		eq(w+" text", norm(x.Text), norm(n.Label.Raw))
		eq(w+" namespace", str(x.Parent), parentOf(n.Group))
	}
	var ifaces []*diagram.Node
	for _, n := range g.Nodes {
		if n.Shape == diagram.ShapeInterface {
			ifaces = append(ifaces, n)
		}
	}
	if len(fx.Interfaces) != len(ifaces) {
		add("interfaces: Mermaid has %d, ours %d", len(fx.Interfaces), len(ifaces))
	}
	for i, x := range fx.Interfaces {
		if i >= len(ifaces) {
			break
		}
		eq("interface "+x.ID, [2]string{x.ID, norm(x.Label)}, [2]string{ifaces[i].ID, norm(ifaces[i].Label.Raw)})
	}

	// Namespaces.
	if len(fx.Namespaces) != len(g.Groups) {
		add("namespaces: Mermaid has %d, ours %d", len(fx.Namespaces), len(g.Groups))
	}
	for i, x := range fx.Namespaces {
		if i >= len(g.Groups) {
			break
		}
		gr := g.Groups[i]
		w := "namespace " + x.ID
		eq(w+" id", x.ID, qualified[gr.ID])
		eq(w+" label", norm(x.Label), norm(gr.Label.Raw))
		eq(w+" parent", str(x.Parent), parentOf(gr.Parent))
		_, implicit := gr.Extras.Get("mermaid", "implicit")
		eq(w+" explicit", x.Explicit, !implicit)
		eq(w+" role", diagram.GroupNamespace, gr.Role)
		var members []string
		for _, n := range g.Nodes {
			if n.Group == gr.ID && n.Class != nil {
				members = append(members, n.ID)
			}
		}
		// A class named by several namespaces is listed in each by Mermaid and
		// belongs to the last in the model, which holds one parent.
		for _, m := range members {
			if !strings.Contains("\x00"+strings.Join(x.Classes, "\x00")+"\x00", "\x00"+m+"\x00") {
				add("%s: class %q is ours but not Mermaid's", w, m)
			}
		}
	}

	// classDefs.
	var wantDefs, gotDefs []string
	for _, c := range fx.ClassDefs {
		var entries []string
		for _, s := range c.Styles {
			entries = append(entries, strings.Split(s, ",")...)
		}
		// The model keeps a declaration that has a property name.
		var decls []string
		for _, d := range declStrings(entries) {
			if !strings.HasPrefix(d, ":") {
				decls = append(decls, d)
			}
		}
		wantDefs = append(wantDefs, c.ID+" "+strings.Join(decls, ";"))
	}
	for _, name := range d.ClassOrder {
		gotDefs = append(gotDefs, name+" "+strings.Join(styleStrings(d.Classes[name].Style), ";"))
	}
	eq("classDefs", wantDefs, gotDefs)
	return diffs
}

func TestConformance_Class(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "class")
	n, rejected := 0, 0
	for _, dir := range []string{"wiki", "mermaid-12.4.1/class"} {
		files, _ := filepath.Glob(filepath.Join(root, dir, "*.json"))
		if len(files) == 0 {
			t.Fatalf("no fixtures in %s", dir)
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx clFixture
			b, err := os.ReadFile(f)
			if err == nil {
				err = json.Unmarshal(b, &fx)
			}
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			src := readFile(t, filepath.Join("testdata", "corpus", dir, strings.TrimSuffix(filepath.Base(f), ".json")+".mmd"))
			d := mustParse(t, src)
			n++
			if !fx.OK {
				// Mermaid rejects the input; the reader keeps the statement
				// it cannot read raw.
				rejected++
				if len(d.Raw) == 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindClass {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			diffs := compareClass(&fx, d)
			if why, known := classConformanceKnown[name]; known {
				if len(diffs) == 0 {
					t.Errorf("%s: listed as differing (%s) but now matches", name, why)
				}
				continue
			}
			for _, x := range diffs {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	if n != 428 {
		t.Errorf("%d fixtures, want 428", n)
	}
	if rejected != 50 {
		t.Errorf("%d rejected fixtures, want 50", rejected)
	}
}

// The wiki fixture comes from the anonymised wiki corpus and holds no name it
// does not.
func TestConformance_ClassWikiFixturesAnonymised(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "class", "wiki", "*.json"))
	if len(files) != 1 {
		t.Errorf("%d wiki fixtures, want the 1 class diagram", len(files))
	}
	for _, f := range files {
		src := readFile(t, f)
		if at, bad := deniedIn(src); bad {
			t.Errorf("%s holds a denied name at byte %d", f, at)
		}
	}
}
