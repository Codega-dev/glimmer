package diagram

import (
	"strings"
	"testing"
)

// The member cases of Mermaid 12.4.1's own classTypes.spec.ts: the text a
// member shows, and the classifier (`$` static, `*` abstract) where the spec
// asserts its style.
var classMemberSpec = []struct {
	input      string
	method     bool
	display    string // "\x00" when the spec does not assert it
	classifier string
}{
	{"getTime()", true, "getTime()", ""},
	{"+getTime()", true, "+getTime()", ""},
	{"-getTime()", true, "-getTime()", ""},
	{"#getTime()", true, "#getTime()", ""},
	{"~getTime()", true, "~getTime()", ""},
	{"getTime()$", true, "getTime()", "$"},
	{"getTime()*", true, "getTime()", "*"},
	{"getTime(int)", true, "getTime(int)", ""},
	{"+getTime(int)", true, "+getTime(int)", ""},
	{"-getTime(int)", true, "-getTime(int)", ""},
	{"#getTime(int)", true, "#getTime(int)", ""},
	{"~getTime(int)", true, "~getTime(int)", ""},
	{"getTime(int)$", true, "getTime(int)", "$"},
	{"getTime(int)*", true, "getTime(int)", "*"},
	{"getTime(int count)", true, "getTime(int count)", ""},
	{"+getTime(int count)", true, "+getTime(int count)", ""},
	{"-getTime(int count)", true, "-getTime(int count)", ""},
	{"#getTime(int count)", true, "#getTime(int count)", ""},
	{"~getTime(int count)", true, "~getTime(int count)", ""},
	{"getTime(int count)$", true, "getTime(int count)", "$"},
	{"getTime(int count)*", true, "getTime(int count)", "*"},
	{"getTime(count int)", true, "getTime(count int)", ""},
	{"+getTime(count int)", true, "+getTime(count int)", ""},
	{"-getTime(count int)", true, "-getTime(count int)", ""},
	{"#getTime(count int)", true, "#getTime(count int)", ""},
	{"~getTime(count int)", true, "~getTime(count int)", ""},
	{"getTime(count int)$", true, "getTime(count int)", "$"},
	{"getTime(count int)*", true, "getTime(count int)", "*"},
	{"getTime(string text, int count)", true, "getTime(string text, int count)", ""},
	{"+getTime(string text, int count)", true, "+getTime(string text, int count)", ""},
	{"-getTime(string text, int count)", true, "-getTime(string text, int count)", ""},
	{"#getTime(string text, int count)", true, "#getTime(string text, int count)", ""},
	{"~getTime(string text, int count)", true, "~getTime(string text, int count)", ""},
	{"getTime(string text, int count)$", true, "getTime(string text, int count)", "$"},
	{"getTime(string text, int count)*", true, "getTime(string text, int count)", "*"},
	{"getTime() DateTime", true, "getTime() : DateTime", ""},
	{"+getTime() DateTime", true, "+getTime() : DateTime", ""},
	{"-getTime() DateTime", true, "-getTime() : DateTime", ""},
	{"#getTime() DateTime", true, "#getTime() : DateTime", ""},
	{"~getTime() DateTime", true, "~getTime() : DateTime", ""},
	{"getTime() DateTime$", true, "getTime() : DateTime", "$"},
	{"getTime()  DateTime*", true, "getTime() : DateTime", "*"},
	{"getTimes(List~T~)", true, "getTimes(List<T>)", ""},
	{"+getTimes(List~T~)", true, "+getTimes(List<T>)", ""},
	{"-getTimes(List~T~)", true, "-getTimes(List<T>)", ""},
	{"#getTimes(List~T~)", true, "#getTimes(List<T>)", ""},
	{"~getTimes(List~T~)", true, "~getTimes(List<T>)", ""},
	{"getTimes(List~T~)$", true, "getTimes(List<T>)", "$"},
	{"getTimes(List~T~)*", true, "getTimes(List<T>)", "*"},
	{"getTimes(List~T~, List~OT~)", true, "getTimes(List<T>, List<OT>)", ""},
	{"+getTimes(List~T~, List~OT~)", true, "+getTimes(List<T>, List<OT>)", ""},
	{"-getTimes(List~T~, List~OT~)", true, "-getTimes(List<T>, List<OT>)", ""},
	{"#getTimes(List~T~, List~OT~)", true, "#getTimes(List<T>, List<OT>)", ""},
	{"~getTimes(List~T~, List~OT~)", true, "~getTimes(List<T>, List<OT>)", ""},
	{"getTimes(List~T~, List~OT~)$", true, "getTimes(List<T>, List<OT>)", "$"},
	{"getTimes(List~T~, List~OT~)*", true, "getTimes(List<T>, List<OT>)", "*"},
	{"getTimetableList(List~List~T~~)", true, "getTimetableList(List<List<T>>)", ""},
	{"+getTimetableList(List~List~T~~)", true, "+getTimetableList(List<List<T>>)", ""},
	{"-getTimetableList(List~List~T~~)", true, "-getTimetableList(List<List<T>>)", ""},
	{"#getTimetableList(List~List~T~~)", true, "#getTimetableList(List<List<T>>)", ""},
	{"~getTimetableList(List~List~T~~)", true, "~getTimetableList(List<List<T>>)", ""},
	{"getTimetableList(List~List~T~~)$", true, "getTimetableList(List<List<T>>)", "$"},
	{"getTimetableList(List~List~T~~)*", true, "getTimetableList(List<List<T>>)", "*"},
	{"getTimes() List~T~", true, "getTimes() : List<T>", ""},
	{"+getTimes() List~T~", true, "+getTimes() : List<T>", ""},
	{"-getTimes() List~T~", true, "-getTimes() : List<T>", ""},
	{"#getTimes() List~T~", true, "#getTimes() : List<T>", ""},
	{"~getTimes() List~T~", true, "~getTimes() : List<T>", ""},
	{"getTimes() List~T~$", true, "getTimes() : List<T>", "$"},
	{"getTimes() List~T~*", true, "getTimes() : List<T>", "*"},
	{"getTimetableList() List~List~T~~", true, "\x00", ""},
	{"+getTimetableList() List~List~T~~", true, "\x00", ""},
	{"-getTimetableList() List~List~T~~", true, "\x00", ""},
	{"#getTimetableList() List~List~T~~", true, "\x00", ""},
	{"~getTimetableList() List~List~T~~", true, "\x00", ""},
	{"getTimetableList() List~List~T~~$", true, "\x00", "$"},
	{"getTimetableList() List~List~T~~*", true, "\x00", "*"},
	{"std::map ~int,string~ pMap;", false, "std::map <int,string> pMap;", ""},
	{"getTime~T~(this T, int seconds)$ DateTime", true, "\x00", "$"},
	{"name String", false, "name String", ""},
	{"+name String", false, "+name String", ""},
	{"#name String", false, "#name String", ""},
	{"-name String", false, "-name String", ""},
	{"~name String", false, "~name String", ""},
	{"name String$", false, "name String", "$"},
	{"name String*", false, "name String", "*"},
}

func TestParseClassMember_MermaidSpec(t *testing.T) {
	for _, c := range classMemberSpec {
		m, ok := ParseClassMember(c.input, c.method)
		if !ok {
			t.Errorf("%q: not read", c.input)
			continue
		}
		if c.display != "\x00" && m.Display() != c.display {
			t.Errorf("%q: display %q, want %q", c.input, m.Display(), c.display)
		}
		if c.classifier != "" && m.Classifier != c.classifier {
			t.Errorf("%q: classifier %q, want %q", c.input, m.Classifier, c.classifier)
		}
		if m.Text != c.input || m.Method != c.method {
			t.Errorf("%q: Text %q method %v", c.input, m.Text, m.Method)
		}
	}
}

// parseGenericTypes' own spec in common.spec.ts.
func TestGenericText_MermaidSpec(t *testing.T) {
	for in, want := range map[string]string{
		"test~T~":                       "test<T>",
		"test~Array~Array~string~~~":    "test<Array<Array<string>>>",
		"test~Array~Array~string[]~~~":  "test<Array<Array<string[]>>>",
		"test ~Array~Array~string[]~~~": "test <Array<Array<string[]>>>",
		"~test":                         "~test",
		"~test~T~":                      "~test<T>",
		"Map~K, V~":                     "Map<K, V>",
		"":                              "",
		"a, b":                          "a, b",
	} {
		if got := GenericText(in); got != want {
			t.Errorf("GenericText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseClassMember_Parts(t *testing.T) {
	m, ok := ParseClassMember("#run(speed int, x) bool*", true)
	if !ok || m.Visibility != "#" || m.Name != "run" || m.Params != "speed int, x" || m.ReturnType != "bool" || m.Classifier != ClassifierAbstract {
		t.Errorf("%+v", m)
	}
	m, _ = ParseClassMember("-count$", false)
	if m.Visibility != "-" || m.Name != "count" || m.Classifier != ClassifierStatic || m.Method {
		t.Errorf("%+v", m)
	}
	m, _ = ParseClassMember("+", false)
	if m.Visibility != "+" || m.Name != "" {
		t.Errorf("%+v", m)
	}
	// A text that names a method but has no parenthesis pair is an error in Mermaid.
	if _, ok := ParseClassMember("x)", true); ok {
		t.Error("x) read as a method")
	}
	if m, _ := ParseClassMember(" odd", false); m.Name != " odd" {
		t.Errorf("one leading space is kept: %q", m.Name)
	}
}

func TestClassData_CloneIsDeep(t *testing.T) {
	d := &Doc{Kind: KindClass, Graph: &GraphData{Nodes: []*Node{{
		ID:    "A",
		Class: &ClassData{Generic: "T", Annotations: []string{"x"}, Members: []ClassMember{{Key: "m0", Text: "+a"}}},
	}}}}
	c := d.Clone()
	c.Graph.Nodes[0].Class.Annotations[0] = "y"
	c.Graph.Nodes[0].Class.Members[0].Text = "-b"
	c.Graph.Nodes[0].Class.Generic = "U"
	got := d.Graph.Nodes[0].Class
	if got.Annotations[0] != "x" || got.Members[0].Text != "+a" || got.Generic != "T" {
		t.Errorf("clone shares with the original: %+v", got)
	}
	if !strings.Contains(string(ShapeInterface), "interface") {
		t.Error("ShapeInterface")
	}
}

// TestDecodeEntities: HTML and Mermaid entities become their characters, and
// text with neither is returned as given.
func TestDecodeEntities(t *testing.T) {
	for in, want := range map[string]string{
		"a #quot;b#quot;": `a "b"`, "x #35; y": "x # y", "R&amp;D": "R&D", "&#35;": "#", "plain <T> text": "plain <T> text", "#unknown;": "#unknown;", "": "",
	} {
		if got := DecodeEntities(in); got != want {
			t.Errorf("DecodeEntities(%q) = %q, want %q", in, got, want)
		}
	}
}
