package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// stateRejects lists the corpus files Mermaid 12.4.1 itself rejects, and
// stateRaw the statements the reader leaves raw in the files it accepts: valid
// to the grammar, and nothing to the database.
var stateRejects = map[string]string{
	"024.mmd": "`state` takes one word before the brace",
	"025.mmd": "`state` takes one word before the brace",
	"075.mmd": "a state diagram of another notation",
}

var stateRaw = map[string]int{
	"029.mmd": 2, "055.mmd": 1, "056.mmd": 1, "082.mmd": 1, "083.mmd": 1, "073.mmd": 2, "100.mmd": 2,
	"054.mmd": 1, "081.mmd": 1, "072.mmd": 1, "099.mmd": 1,
	"058.mmd": 1, "059.mmd": 1, "060.mmd": 1, "063.mmd": 1, "066.mmd": 1,
	"085.mmd": 1, "086.mmd": 1, "087.mmd": 1, "090.mmd": 1, "093.mmd": 1,
}

func TestStateCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/state")
	if len(files) != 119 {
		t.Errorf("%d state corpus files, want 119", len(files))
	}
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		base := filepath.Base(f)
		if d.Kind != diagram.KindState {
			t.Errorf("%s: kind %s", base, d.Kind)
		}
		switch _, bad := stateRejects[base]; {
		case bad:
			if len(d.Raw) == 0 {
				t.Errorf("%s: Mermaid rejects it but ours reads it whole", base)
			}
		case stateRaw[base] > 0:
			if len(d.Raw) != stateRaw[base] {
				t.Errorf("%s: raw %q, want %d statements", base, rawTexts(d), stateRaw[base])
			}
		case len(d.Raw) != 0:
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
}

func stateEdgePairs(d *diagram.Doc) string { return edgePairs(d) }

func TestStateRead_States(t *testing.T) {
	d := mustParse(t, "stateDiagram-v2\n  A\n  B : first\n  B : second\n  state \"Long text\" as C\n  state fork_x <<fork>>\n  state j <<join>>\n  state c <<choice>>\n")
	if got := strings.Join(nodeIDs(d), " "); got != "A B C fork_x j c" {
		t.Errorf("nodes %s", got)
	}
	if b := nodeOf(t, d, "B"); b.Label.Raw != "first" || b.Extras["mermaid"]["descr"] != "second" {
		t.Errorf("B = %q %v", b.Label.Raw, b.Extras)
	}
	if c := nodeOf(t, d, "C"); c.Label.Raw != "Long text" {
		t.Errorf("C label %q", c.Label.Raw)
	}
	if nodeOf(t, d, "fork_x").Shape != diagram.ShapeFork || nodeOf(t, d, "c").Shape != diagram.ShapeChoice {
		t.Error("fork or choice shape")
	}
	if j := nodeOf(t, d, "j"); j.Shape != diagram.ShapeFork || j.Extras["mermaid"]["fork-kind"] != "join" {
		t.Errorf("join = %v %v", j.Shape, j.Extras)
	}
	// The other spelling of the types, and any case, as the lexer is case-insensitive.
	d = mustParse(t, "stateDiagram-v2\n  State f [[fork]]\n  STATE c <<CHOICE>>\n  Direction LR\n")
	if len(d.Graph.Nodes) != 2 || nodeOf(t, d, "c").Shape != diagram.ShapeChoice || d.Direction != diagram.DirLR {
		t.Errorf("case-insensitive keywords: %v dir %v", nodeIDs(d), d.Direction)
	}
}

func TestStateRead_Transitions(t *testing.T) {
	d := mustParse(t, "stateDiagram\n  [*] --> A\n  A --> B : go\n  B --> [*]\n  A --> A: loop\n")
	if got := stateEdgePairs(d); got != "root_start>A A>B B>root_end A>A" {
		t.Errorf("edges %s", got)
	}
	if st := nodeOf(t, d, "root_start"); st.Shape != diagram.ShapeStateStart {
		t.Errorf("start shape %q", st.Shape)
	}
	if nodeOf(t, d, "root_end").Shape != diagram.ShapeStateEnd {
		t.Error("end shape")
	}
	if d.Graph.Edges[1].Label.Raw != "go" || d.Graph.Edges[3].Label.Raw != "loop" {
		t.Errorf("labels %q %q", d.Graph.Edges[1].Label.Raw, d.Graph.Edges[3].Label.Raw)
	}
	// Several statements share a line: the grammar needs no separator.
	d = mustParse(t, "stateDiagram-v2\n  A --> B C --> D\n")
	if got := stateEdgePairs(d); got != "A>B C>D" {
		t.Errorf("one line, two transitions: %s", got)
	}
	// A description with colons in it.
	d = mustParse(t, "stateDiagram-v2\n  A --> B : info: key: value\n")
	if got := d.Graph.Edges[0].Label.Raw; got != "info: key: value" {
		t.Errorf("label %q", got)
	}
}

func TestStateRead_Composites(t *testing.T) {
	d := mustParse(t, "stateDiagram-v2\n  [*] --> Outer\n  state Outer {\n    [*] --> In\n    state Deep {\n      X\n    }\n    In --> Deep\n  }\n  state \"Nice\" as N {\n    direction LR\n    Y\n  }\n")
	if o := groupOf(t, d, "Outer"); o.Role != diagram.GroupStateComposite || o.Parent != "" {
		t.Errorf("Outer %+v", o)
	}
	if dp := groupOf(t, d, "Deep"); dp.Parent != "Outer" {
		t.Errorf("Deep parent %q", dp.Parent)
	}
	if nodeOf(t, d, "Outer_start").Group != "Outer" || nodeOf(t, d, "X").Group != "Deep" || nodeOf(t, d, "root_start").Group != "" {
		t.Error("membership")
	}
	if n := groupOf(t, d, "N"); n.Label.Raw != "Nice" || n.Direction != diagram.DirLR {
		t.Errorf("N %+v", n)
	}
	if nodeOf(t, d, "Y").Group != "N" {
		t.Error("Y not in N")
	}
	// A state belongs to the last composite that mentions it.
	d = mustParse(t, "stateDiagram-v2\n  state P { S }\n  state Q { S }\n")
	if nodeOf(t, d, "S").Group != "Q" {
		t.Errorf("S in %q", nodeOf(t, d, "S").Group)
	}
	// A state cannot sit inside itself.
	d = mustParse(t, "stateDiagram-v2\n  state T {\n    T\n  }\n")
	if groupOf(t, d, "T").Parent != "" || len(d.Graph.Nodes) != 0 {
		t.Errorf("T %+v nodes %v", groupOf(t, d, "T"), nodeIDs(d))
	}
}

func TestStateRead_Regions(t *testing.T) {
	d := mustParse(t, "stateDiagram-v2\n  state Active {\n    [*] --> A\n    --\n    [*] --> B\n    --\n    C\n  }\n")
	var regions []string
	for _, g := range d.Graph.Groups {
		if g.Role == diagram.GroupStateRegion {
			regions = append(regions, g.ID+"<"+g.Parent)
		}
	}
	if got := strings.Join(regions, " "); got != "divider-id-1<Active divider-id-2<Active divider-tail:Active<Active" {
		t.Errorf("regions %s", got)
	}
	if nodeOf(t, d, "divider-id-1_start").Group != "divider-id-1" || nodeOf(t, d, "C").Group != "divider-tail:Active" {
		t.Error("region membership")
	}
	// A `--` with nothing after it makes no region: it stays raw.
	d = mustParse(t, "stateDiagram-v2\n  state S {\n    A --> B\n    --\n  }\n")
	if len(d.Raw) != 1 || len(d.Graph.Groups) != 1 {
		t.Errorf("raw %q groups %d", rawTexts(d), len(d.Graph.Groups))
	}
	// Outside a composite `--` is not a token at all.
	d = mustParse(t, "stateDiagram-v2\n  A --> B\n  --\n")
	if len(d.Raw) != 1 {
		t.Errorf("raw %q", rawTexts(d))
	}
}

func TestStateRead_Notes(t *testing.T) {
	d := mustParse(t, "stateDiagram-v2\n  A --> B\n  note right of A : one\n  note left of B\n    two\n    lines\n  end note\n  note \"floating\" as F\n")
	var notes []string
	for _, n := range d.Graph.Nodes {
		if n.Shape == diagram.ShapeNote {
			notes = append(notes, n.Extras["mermaid"]["note-pos"]+"|"+n.Extras["mermaid"]["note-of"]+"|"+n.Label.Raw)
		}
	}
	if got := strings.Join(notes, ";"); got != "right of|A|one;left of|B|two\n    lines" {
		t.Errorf("notes %q", got)
	}
	if len(d.Raw) != 1 {
		t.Errorf("a floating note is read and ignored: raw %q", rawTexts(d))
	}
	var note []*diagram.Edge
	for _, e := range d.Graph.Edges {
		if isNoteEdge(e) {
			note = append(note, e)
		}
	}
	if len(note) != 2 || note[0].From != "A" || note[1].To != "B" || note[0].Line != diagram.LineDotted {
		t.Errorf("note edges %+v", note)
	}
}

func TestStateRead_Styles(t *testing.T) {
	d := mustParse(t, "stateDiagram-v2\n  classDef hot fill:#f00,stroke:#333;\n  [*] --> A:::hot\n  A --> B\n  class B cold extra\n  style A stroke-width:4px\n  style A fill:#0f0\n")
	if len(d.ClassOrder) != 1 || d.Classes["hot"].Style.Decls[1].Value != "#333" {
		t.Errorf("classes %v %+v", d.ClassOrder, d.Classes["hot"])
	}
	if a := nodeOf(t, d, "A"); strings.Join(a.Classes, ",") != "hot" || styleSrc(a.Style.Decls) != "fill:#0f0" {
		t.Errorf("A classes %v style %q", a.Classes, styleSrc(a.Style.Decls))
	}
	if b := nodeOf(t, d, "B"); strings.Join(b.Classes, ",") != "cold,extra" {
		t.Errorf("B classes %v", b.Classes)
	}
	// Mermaid reads these only at the top of the diagram.
	d = mustParse(t, "stateDiagram-v2\n  classDef c fill:red\n  state S {\n    classDef inner fill:blue\n    A:::c --> B\n    class A c\n    style A fill:blue\n  }\n")
	if len(d.ClassOrder) != 1 || len(nodeOf(t, d, "A").Classes) != 0 || len(nodeOf(t, d, "A").Style.Decls) != 0 {
		t.Errorf("nested class and style: %v %v", d.ClassOrder, nodeOf(t, d, "A"))
	}
	// A class or style statement makes no node.
	d = mustParse(t, "stateDiagram-v2\n  class Ghost hot\n  style Ghost fill:red\n")
	if len(d.Graph.Nodes) != 0 {
		t.Errorf("nodes %v", nodeIDs(d))
	}
}

func TestStateRead_DocLines(t *testing.T) {
	d := mustParse(t, "---\ntitle: Machine\n---\nstateDiagram-v2\n  accTitle: The title\n  accDescr {\n     first\n     second\n  }\n  direction RL\n  %% a comment\n  A --> B %% trailing\n")
	if d.Title != "Machine" || d.AccTitle != "The title" || d.AccDescr != "first\nsecond" || d.Direction != diagram.DirRL {
		t.Errorf("title %q acc %q %q dir %v", d.Title, d.AccTitle, d.AccDescr, d.Direction)
	}
	if d.Source.Stmts[len(d.Source.Stmts)-1].Kind != "edge" {
		t.Errorf("trailing comment is not part of the transition: %v", stmtTexts(d))
	}
	d = mustParse(t, "stateDiagram\n  A\n")
	if d.Direction != diagram.DirUnset {
		t.Errorf("no direction statement: %v", d.Direction)
	}
}

func TestStateRead_Garbage(t *testing.T) {
	for _, src := range []string{"stateDiagram-v2\n  state X {\n", "stateDiagram-v2\n  }\n  A --> \n  B", "stateDiagramX\n  A", "stateDiagram-v2\n  note right of A\n  never ends\n", "stateDiagram-v2\n  state \"open as B\n"} {
		mustParse(t, src)
	}
}

// --- writing ----------------------------------------------------------------------

var stateEditCases = []editCase{
	{"label", "basic", func(d *diagram.Doc) { node(d, "Idle").Label.Raw = "Resting" },
		[]string{"Idle : Waiting"}, []string{"Idle : Resting"}},
	{"label-quoted", "basic", func(d *diagram.Doc) { node(d, "Idle").Label.Raw = "Wait; then go" },
		[]string{"Idle : Waiting"}, []string{`state "Wait; then go" as Idle`}},
	{"descr-added", "basic", func(d *diagram.Doc) { node(d, "Busy").Label.Raw = "Working" },
		nil, []string{"Busy : Working"}},
	{"descr-extra", "basic", func(d *diagram.Doc) { n := node(d, "Idle"); n.Extras = n.Extras.Set("mermaid", "descr", "second") },
		nil, []string{"Idle : second"}},
	{"edge-label", "basic", func(d *diagram.Doc) { edgeBetween(d, "Idle", "Busy").Label.Raw = "go" },
		[]string{"Idle --> Busy : start"}, []string{"Idle --> Busy : go"}},
	{"edge-label-added", "basic", func(d *diagram.Doc) { edgeBetween(d, "Busy", "root_end").Label.Raw = "stop" },
		[]string{"Busy --> [*]"}, []string{"Busy --> [*] : stop"}},
	{"edge-label-removed", "basic", func(d *diagram.Doc) { edgeBetween(d, "Busy", "Idle").Label.Raw = "" },
		[]string{"Busy --> Idle : done"}, []string{"Busy --> Idle"}},
	{"edge-added", "basic", func(d *diagram.Doc) { addEdge(d, "Busy", "Busy").Label.Raw = "retry" },
		nil, []string{"Busy --> Busy : retry"}},
	{"edge-removed", "basic", func(d *diagram.Doc) { removeEdge(d, "Busy", "Idle") },
		[]string{"Busy --> Idle : done"}, nil},
	{"node-added", "basic", func(d *diagram.Doc) { addNode(d, "Done", "Finished", "") },
		nil, []string{"Done : Finished"}},
	{"node-added-bare", "basic", func(d *diagram.Doc) { addNode(d, "Done", "Done", "") },
		nil, []string{"Done"}},
	{"node-removed", "basic", func(d *diagram.Doc) { removeNode(d, "Busy") },
		[]string{"Idle --> Busy : start", "Busy --> Idle : done", "Busy --> [*]"}, nil},
	{"direction", "basic", func(d *diagram.Doc) { d.Direction = diagram.DirTB },
		[]string{"direction LR"}, []string{"direction TB"}},
	{"direction-cleared", "basic", func(d *diagram.Doc) { d.Direction = diagram.DirUnset },
		[]string{"direction LR"}, nil},
	{"acc-title-added", "basic", func(d *diagram.Doc) { d.AccTitle = "Machine" },
		nil, []string{"accTitle: Machine"}},
	{"group-label", "composite", func(d *diagram.Doc) { group(d, "Named").Label.Raw = "Fancy" },
		[]string{`state "Pretty name" as Named {`}, []string{`state "Fancy" as Named {`}},
	{"group-direction", "composite", func(d *diagram.Doc) { group(d, "Named").Direction = diagram.DirLR },
		nil, []string{"direction LR"}},
	{"group-node-added", "composite", func(d *diagram.Doc) { addNode(d, "extra", "extra", "Named") },
		nil, []string{"extra"}},
	{"region-node-added", "composite", func(d *diagram.Doc) { addNode(d, "Third", "Third", "divider-tail:Active") },
		nil, []string{"Third"}},
	{"region-first-node-added", "composite", func(d *diagram.Doc) { addNode(d, "Zero", "Zero", "divider-id-1") },
		nil, []string{"Zero"}},
	{"group-added", "composite", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "Fresh", Label: diagram.Text{Raw: "Fresh"}, Role: diagram.GroupStateComposite})
		addNode(d, "F1", "F1", "Fresh")
	}, nil, []string{"state Fresh {", "F1", "}"}},
	{"fork-removed", "composite", func(d *diagram.Doc) { removeNode(d, "fork_state") },
		[]string{"state fork_state <<fork>>", "Active --> fork_state", "fork_state --> Named"}, nil},
	{"note-text", "composite", func(d *diagram.Doc) {
		for _, n := range d.Graph.Nodes {
			if n.Shape == diagram.ShapeNote && n.Label.Raw == "hello" {
				n.Label.Raw = "howdy"
			}
		}
	}, []string{"note right of Active : hello"}, []string{"note right of Active : howdy"}},
	{"note-multiline-text", "composite", func(d *diagram.Doc) {
		for _, n := range d.Graph.Nodes {
			if n.Shape == diagram.ShapeNote && strings.Contains(n.Label.Raw, "two") {
				n.Label.Raw = "other\nwords"
			}
		}
	}, []string{"two", "lines"}, []string{"other", "words"}},
	{"class-added", "styles", func(d *diagram.Doc) { n := node(d, "B"); n.Classes = append(n.Classes, "hot") },
		nil, []string{"class B hot"}},
	{"class-removed-inline", "styles", func(d *diagram.Doc) { node(d, "A").Classes = nil },
		[]string{"[*] --> A:::hot"}, []string{"[*] --> A"}},
	{"class-removed-statement", "styles", func(d *diagram.Doc) { node(d, "B").Classes = nil },
		[]string{"class B cold"}, nil},
	{"class-replaced", "styles", func(d *diagram.Doc) { node(d, "B").Classes = []string{"hot"} },
		[]string{"class B cold"}, []string{"class B hot"}},
	{"classdef-changed", "styles", func(d *diagram.Doc) { d.Classes["hot"].Style = setStyle("fill:#f00,stroke:#333") },
		[]string{"classDef hot fill:#f96,stroke:#333"}, []string{"classDef hot fill:#f00,stroke:#333"}},
	{"classdef-added", "styles", func(d *diagram.Doc) {
		d.Classes["warn"] = &diagram.ClassDef{Name: "warn", Style: setStyle("fill:#ff0")}
		d.ClassOrder = append(d.ClassOrder, "warn")
	}, nil, []string{"classDef warn fill:#ff0"}},
	{"style-changed", "styles", func(d *diagram.Doc) { node(d, "A").Style = setStyle("stroke-width:6px") },
		[]string{"style A stroke-width:4px"}, []string{"style A stroke-width:6px"}},
	{"style-added", "styles", func(d *diagram.Doc) { node(d, "B").Style = setStyle("fill:#fff") },
		nil, []string{"style B fill:#fff"}},
	{"style-removed", "styles", func(d *diagram.Doc) { node(d, "A").Style = diagram.Style{} },
		[]string{"style A stroke-width:4px"}, nil},
	{"acc-title", "styles", func(d *diagram.Doc) { d.AccTitle = "Other" },
		[]string{"accTitle: Machine"}, []string{"accTitle: Other"}},
	{"positions-new", "basic", func(d *diagram.Doc) { node(d, "Idle").Pos = &diagram.Point{X: 1, Y: 2} },
		nil, []string{"%% glimmer: pos Idle 1,2"}},
	{"positions-changed", "positions", func(d *diagram.Doc) { node(d, "A").Pos = &diagram.Point{X: 11, Y: 21} },
		[]string{"%% glimmer: pos A 10,20", "%% glimmer: pos GONE 1,1"}, []string{"%% glimmer: pos A 11,21"}},
}

func TestEdit_State(t *testing.T) {
	for _, c := range stateEditCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", "state")
			src := readFile(t, filepath.Join(dir, c.input+".mmd"))
			d := Parse(src)
			c.edit(d)
			out := writeAndCheck(t, d)
			golden := filepath.Join(dir, c.name+".edited.mmd")
			if *update {
				if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if want := readFile(t, golden); out != want {
				t.Errorf("output differs from %s:\n--- got\n%s\n--- want\n%s", golden, out, want)
			}
			removed, added := lineDiff(src, out)
			if !equalLines(removed, sorted(c.removed)) || !equalLines(added, sorted(c.added)) {
				t.Errorf("changed lines:\n removed %q\n   want %q\n  added %q\n   want %q", removed, sorted(c.removed), added, sorted(c.added))
			}
		})
	}
}

func TestEdit_StateStableAndCRLF(t *testing.T) {
	for _, c := range stateEditCases {
		dir := filepath.Join("testdata", "edits", "state")
		lf := readFile(t, filepath.Join(dir, c.input+".mmd"))
		d := Parse(lf)
		c.edit(d)
		out, _ := write(d)
		if again, _ := write(Parse(out)); again != out {
			t.Errorf("%s: writing the output again changes it:\n%s\n--- then\n%s", c.name, out, again)
		}
		crlf := Parse(strings.ReplaceAll(lf, "\n", "\r\n"))
		c.edit(crlf)
		got := writeAndCheck(t, crlf)
		if bare := strings.Count(got, "\n") - strings.Count(got, "\r\n"); bare != 0 {
			t.Errorf("%s: %d line breaks are not CRLF", c.name, bare)
		}
		if strings.ReplaceAll(got, "\r\n", "\n") != out {
			t.Errorf("%s: CRLF output differs from the LF one", c.name)
		}
	}
}

func TestEdit_StateNoFinalNewline(t *testing.T) {
	src := "stateDiagram-v2\n    A --> B\n    B --> C"
	for name, edit := range map[string]func(d *diagram.Doc){
		"label of the last line": func(d *diagram.Doc) { edgeBetween(d, "B", "C").Label.Raw = "x" },
		"new node":               func(d *diagram.Doc) { addNode(d, "E", "Extra", "") },
		"new edge":               func(d *diagram.Doc) { addEdge(d, "A", "C") },
		"last edge removed":      func(d *diagram.Doc) { removeEdge(d, "B", "C") },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "stateDiagram-v2\n    A --> B\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

// A statement the reader could not read is never dropped: not by an edit that
// splices around it, and not by the canonical fall-back.
func TestEdit_StateRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "state", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 3 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	node(d, "A").Label.Raw = "Start"
	out, fell := write(d)
	if fell {
		t.Errorf("an edit away from the raw statements fell back:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("raw statement %q is gone:\n%s", r, out)
		}
	}
	d = Parse(src)
	group(d, "C").Parent = "Elsewhere"
	d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "Elsewhere", Label: diagram.Text{Raw: "E"}, Role: diagram.GroupStateComposite})
	out, _ = write(d)
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
}

// A document written from code reads back as the same model.
func TestWrite_StateCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindState, Direction: diagram.DirLR, Title: "Demo", AccTitle: "Acc", Graph: &diagram.GraphData{}}
	d.Graph.Groups = []*diagram.Group{
		{ID: "Outer", Label: diagram.Text{Raw: "Outer name"}, Role: diagram.GroupStateComposite, Direction: diagram.DirTB},
		{ID: "Reg", Label: diagram.Text{Raw: "Reg"}, Role: diagram.GroupStateComposite},
		{ID: "R1", Parent: "Reg", Role: diagram.GroupStateRegion},
		{ID: "R2", Parent: "Reg", Role: diagram.GroupStateRegion},
	}
	n := func(id, label string, g string) *diagram.Node {
		x := &diagram.Node{ID: id, Label: diagram.Text{Raw: label}, Group: g}
		d.Graph.Nodes = append(d.Graph.Nodes, x)
		return x
	}
	n("root_start", "", "").Shape = diagram.ShapeStateStart
	n("A", "A", "")
	n("B", "Second; one", "Outer")
	b := n("C", "C", "R1")
	b.Classes = []string{"hot"}
	b.Style = setStyle("fill:#fff")
	n("D", "D", "R2")
	n("F", "F", "").Shape = diagram.ShapeChoice
	j := n("J", "J", "")
	j.Shape = diagram.ShapeFork
	j.Extras = j.Extras.Set("mermaid", "fork-kind", "join")
	nt := n("A----note-0", "a note", "")
	nt.Shape = diagram.ShapeNote
	nt.Extras = nt.Extras.Set("mermaid", "note-pos", "right of").Set("mermaid", "note-of", "A")
	ed := func(from, to, label string) {
		d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: from, To: to, MinLen: 1, ToMarker: diagram.MarkerArrow, Label: diagram.Text{Raw: label}})
	}
	ed("root_start", "A", "")
	ed("A", "Outer", "in")
	ed("B", "F", "")
	ed("F", "J", "x")
	d.Classes = map[string]*diagram.ClassDef{"hot": {Name: "hot", Style: setStyle("fill:#f96")}}
	d.ClassOrder = []string{"hot"}

	out, fell := write(d)
	if fell {
		t.Fatal("canonical writing reports a fall-back")
	}
	re := Parse(out)
	if err := re.Validate(); err != nil {
		t.Fatalf("Validate: %v\n%s", err, out)
	}
	if len(re.Raw) != 0 {
		t.Errorf("canonical text has raw statements %q:\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[d.Kind], d, out) {
		t.Errorf("canonical text does not read back as the model:\n%s\n%v\n%v", out, kindWriters[d.Kind].signature(d), kindWriters[d.Kind].signature(re))
	}
	if again, _ := write(re); again != out {
		t.Errorf("writing the reparsed text again changes it:\n%s\n--- then\n%s", out, again)
	}
}

// --- mutation -----------------------------------------------------------------------

var stateMutLabels = []string{"Plain words", "Two  spaces", "Check (it) now", "a <br> b", "unicode café", "x", "1", "100%", "a-b", "colon: here", "end of line"}

func stateMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Graph
	var plain []*diagram.Node
	for _, n := range g.Nodes {
		if n.Shape == "" {
			plain = append(plain, n)
		}
	}
	pickNode := func() *diagram.Node {
		if len(plain) == 0 {
			return nil
		}
		return plain[r.Intn(len(plain))]
	}
	var edges []*diagram.Edge
	for _, e := range g.Edges {
		if !isNoteEdge(e) {
			edges = append(edges, e)
		}
	}
	pickGroup := func() string {
		var cands []string
		for _, x := range g.Groups {
			if x.Role == diagram.GroupStateComposite && !hasRegions(g, x.ID) {
				cands = append(cands, x.ID)
			}
		}
		if len(cands) == 0 || r.Intn(3) == 0 {
			return ""
		}
		return cands[r.Intn(len(cands))]
	}
	switch k := r.Intn(11); k {
	case 0:
		if n := pickNode(); n != nil && len(descrParts(n.Extras)) == 0 {
			n.Label.Raw = stateMutLabels[r.Intn(len(stateMutLabels))]
			return "label " + n.ID
		}
	case 1, 2:
		*next++
		id := fmt.Sprintf("Mx%d", *next)
		addNode(d, id, stateMutLabels[r.Intn(len(stateMutLabels))], pickGroup())
		return "add node " + id
	case 3:
		if n := pickNode(); n != nil {
			removeNode(d, n.ID)
			// Its notes go with it.
			for _, x := range append([]*diagram.Node(nil), g.Nodes...) {
				if x.Shape == diagram.ShapeNote && x.Extras["mermaid"]["note-of"] == n.ID {
					removeNode(d, x.ID)
				}
			}
			return "remove node " + n.ID
		}
	case 4, 5:
		if len(plain) > 0 {
			a, b := plain[r.Intn(len(plain))], plain[r.Intn(len(plain))]
			if a.Group == b.Group {
				e := addEdge(d, a.ID, b.ID)
				if r.Intn(2) == 0 {
					e.Label.Raw = stateMutLabels[r.Intn(len(stateMutLabels))]
				}
				return "add edge"
			}
		}
	case 6:
		if len(edges) > 0 {
			e := edges[r.Intn(len(edges))]
			removeEdge(d, e.From, e.To)
			return "remove edge"
		}
	case 7:
		if len(edges) > 0 {
			edges[r.Intn(len(edges))].Label.Raw = stateMutLabels[r.Intn(len(stateMutLabels))]
			return "edge label"
		}
	case 8:
		d.Direction = []diagram.Direction{diagram.DirUnset, diagram.DirTB, diagram.DirLR, diagram.DirRL}[r.Intn(4)]
		return "direction"
	case 9:
		if n := pickNode(); n != nil {
			name := "mx"
			if d.Classes[name] == nil {
				if d.Classes == nil {
					d.Classes = map[string]*diagram.ClassDef{}
				}
				d.Classes[name] = &diagram.ClassDef{Name: name, Style: setStyle("fill:#cfc")}
				d.ClassOrder = append(d.ClassOrder, name)
			}
			if len(n.Classes) > 0 && r.Intn(2) == 0 {
				n.Classes = nil
			} else if len(n.Classes) == 0 {
				n.Classes = append(n.Classes, name)
			}
			return "classes " + n.ID
		}
	case 10:
		if n := pickNode(); n != nil {
			if r.Intn(3) == 0 {
				n.Style = diagram.Style{}
			} else {
				n.Style = setStyle("fill:#f96,stroke:#333")
			}
			return "style " + n.ID
		}
	}
	return "nothing"
}

// stateMutantOK reports whether the model can be written: a last region with
// nothing in it has no text, because a `--` with nothing after it makes no
// region.
func stateMutantOK(d *diagram.Doc) bool {
	g := d.Graph
	used := map[string]bool{}
	for _, e := range g.Edges {
		used[e.From], used[e.To] = true, true
	}
	for _, x := range g.Groups {
		if x.Role != diagram.GroupStateRegion || !strings.HasPrefix(x.ID, "divider-tail:") {
			continue
		}
		empty := true
		for _, n := range g.Nodes {
			if n.Group == x.ID && (used[n.ID] || n.Shape != diagram.ShapeStateStart && n.Shape != diagram.ShapeStateEnd) {
				empty = false
			}
		}
		for _, y := range g.Groups {
			if y.Parent == x.ID {
				empty = false
			}
		}
		if empty {
			return false
		}
	}
	return true
}

func hasRegions(g *diagram.GraphData, id string) bool {
	for _, x := range g.Groups {
		if x.Parent == id && x.Role == diagram.GroupStateRegion {
			return true
		}
	}
	return false
}

// Random model edits to every state diagram in both corpora never leave a text
// whose source map has a gap, and the text always reads back as the edited
// model, by splicing or, as a last resort, by writing the document
// canonically. The count of last resorts is held to a small share.
func TestMutation_StateNeverBreaksSource(t *testing.T) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	for _, dir := range []string{"wiki", "mermaid-12.4.1/state"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			base := Parse(src)
			if base.Kind != diagram.KindState || len(base.Raw) > 0 || base.Graph == nil {
				continue
			}
			if strings.Contains(src, "as as") {
				// The lexer reads `as` after a line break as the keyword, so an
				// edit that adds a line after such a state cannot be said.
				continue
			}
			files++
			for seed := 0; seed < seeds; seed++ {
				r := rand.New(rand.NewSource(int64(seed*7919 + files)))
				text := []string{src, strings.ReplaceAll(src, "\n", "\r\n"), strings.TrimRight(src, "\r\n")}[seed%3]
				d := Parse(text)
				next := 0
				var log []string
				for i := 1 + r.Intn(6); i > 0; i-- {
					log = append(log, stateMutate(r, d, &next))
				}
				if err := d.Validate(); err != nil || !stateMutantOK(d) {
					continue
				}
				out, fb := write(d)
				total++
				if fb {
					fell++
					if os.Getenv("MUT_DEBUG") != "" {
						t.Logf("FALLBACK %s seed %d %v\n--- source\n%s\n--- output\n%s", f, seed, log, text, out)
					}
				}
				re := Parse(out)
				if err := re.Source.Check(); err != nil {
					t.Fatalf("%s seed %d %v: source map: %v\n%s", f, seed, log, err, out)
				}
				if err := re.Validate(); err != nil {
					t.Fatalf("%s seed %d %v: Validate: %v\n%s", f, seed, log, err, out)
				}
				if !sameModel(kindWriters[d.Kind], d, out) {
					t.Errorf("%s seed %d %v: output does not read back as the edited model\n--- source\n%s\n--- output\n%s", f, seed, log, text, out)
				}
			}
		}
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*10 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}

// FuzzState: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzState(f *testing.F) {
	addFuzzCorpus(f, "wiki", "mermaid-12.4.1/state")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindState, src)
	})
}
