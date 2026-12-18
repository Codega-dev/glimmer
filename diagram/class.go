package diagram

import (
	"regexp"
	"strings"
)

// ShapeInterface is the shape of the invisible node a lollipop relation hangs
// from: `Foo ()-- Bar` draws a ball labelled Foo on the line to Bar, and the
// ball is a node of this shape so the edge has an end. It is not a class and
// has no ClassData.
const ShapeInterface Shape = "interface"

// ClassifierStatic and ClassifierAbstract are the values of
// [ClassMember.Classifier]: `$` marks a static member and `*` an abstract one.
const (
	ClassifierStatic   = "$"
	ClassifierAbstract = "*"
)

// ClassData is the class-diagram payload of a node: what a class box shows
// besides its name. The name is [Node.ID], the label [Node.Label] (the name
// unless the diagram gave another), and the namespace [Node.Group].
type ClassData struct {
	// Generic is the type parameter of the class's declared name: "T" for
	// `Square~T~`. Empty when the name has none. The view shows it as `<T>`
	// after the label.
	Generic string
	// Annotations are the `<<interface>>`-style stereotypes, without the
	// brackets, in the order they were given.
	Annotations []string
	// Members are the attributes and methods in the order they were written;
	// the view draws the attributes first, then the methods.
	Members []ClassMember
}

func (c *ClassData) clone() ClassData {
	if c == nil {
		return ClassData{}
	}
	v := *c
	v.Annotations = cloneStrings(c.Annotations)
	if c.Members != nil {
		v.Members = append([]ClassMember{}, c.Members...)
	}
	return v
}

// ClassMember is one attribute or method of a class. It keeps the text as
// written and the parts read from it, so a writer can say it back exactly and
// a view need not parse it. The parts follow Mermaid's reading: a member with
// a `)` after its first character is a method.
type ClassMember struct {
	// Key is the stable identity the parser assigns ("m0", "m1", ...); empty
	// for a member added in code. A source map's refs name a member by it.
	Key string
	// Text is the member as written, trimmed: `+deposit(amount) bool`.
	Text string
	// Method says Text is a method.
	Method bool
	// Visibility is "+", "-", "#" or "~"; empty when the text gives none.
	Visibility string
	// Name is the attribute's text, or the method's name, without the
	// visibility mark and the classifier. It may still hold `~T~` generics.
	Name string
	// Params is the text between a method's parentheses, trimmed.
	Params string
	// ReturnType is what follows a method's `)`, trimmed, without the
	// classifier.
	ReturnType string
	// Classifier is [ClassifierStatic], [ClassifierAbstract] or empty.
	Classifier string
}

var memberMethodRe = regexp.MustCompile(`^([#+~-])?(.+)\((.*)\)([\s$*\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}])?(.*)([$*])?$`)

// ParseClassMember reads a member as Mermaid's ClassMember does, and says
// whether Mermaid can: a text that names a method but has no parenthesis pair
// is an error there.
//
// **Requires:** text is the member trimmed, method says whether it holds a `)`
// after its first character.
// **Ensures:** Text is kept as given; the parts are those of classTypes.ts.
// **On a method with no `(...)`:** ok is false and the member is empty.
func ParseClassMember(text string, method bool) (ClassMember, bool) {
	m := ClassMember{Text: text, Method: method}
	potential := ""
	if method {
		match := memberMethodRe.FindStringSubmatch(text)
		if match == nil {
			return ClassMember{}, false
		}
		vis := jsTrim(match[1])
		if strings.Contains("#+~-", vis) && vis != "" {
			m.Visibility = vis
		}
		m.Name = match[2]
		m.Params = jsTrim(match[3])
		potential = jsTrim(match[4])
		m.ReturnType = jsTrim(match[5])
		if potential == "" && m.ReturnType != "" {
			if last := m.ReturnType[len(m.ReturnType)-1]; last == '$' || last == '*' {
				potential = string(last)
				m.ReturnType = m.ReturnType[:len(m.ReturnType)-1]
			}
		}
	} else {
		first, last := "", ""
		if text != "" {
			first, last = text[:1], text[len(text)-1:]
		}
		if first != "" && strings.Contains("#+~-", first) {
			m.Visibility = first
		}
		if last == "$" || last == "*" {
			potential = last
		}
		from, to := 0, len(text)
		if m.Visibility != "" {
			from = 1
		}
		if potential != "" {
			to--
		}
		if from > to {
			from = to
		}
		m.Name = text[from:to]
	}
	m.Classifier = potential
	if strings.HasPrefix(m.Name, " ") {
		m.Name = " " + jsTrim(m.Name)
	} else {
		m.Name = jsTrim(m.Name)
	}
	return m, true
}

// Display is the text a class box shows for the member: the visibility mark,
// the name, a method's parameters and its return type, with generics written
// `<T>` (Mermaid's getDisplayDetails). Italic for an abstract member and
// underlined for a static one is the view's to apply from Classifier.
func (m ClassMember) Display() string {
	s := m.Visibility + GenericText(m.Name)
	if m.Method {
		s += "(" + GenericText(jsTrim(m.Params)) + ")"
		if m.ReturnType != "" {
			s += " : " + GenericText(m.ReturnType)
		}
	}
	return jsTrim(s)
}

// GenericText turns `~T~` generics into `<T>` as Mermaid's parseGenericTypes
// does: `Array~Array~string~~` is `Array<Array<string>>`. A comma that sits
// between two halves of one generic (`Map~K, V~`) keeps them together.
func GenericText(input string) string {
	sets := splitKeepComma(input)
	var out []string
	for i := 0; i < len(sets); i++ {
		set := sets[i]
		if set == "," && i > 0 && i+1 < len(sets) {
			prev, next := sets[i-1], sets[i+1]
			if strings.Count(prev, "~") == 1 && strings.Count(next, "~") == 1 {
				set = prev + "," + next
				i++
				out = out[:len(out)-1]
			}
		}
		out = append(out, genericSet(set))
	}
	return strings.Join(out, "")
}

// splitKeepComma is input.split(/(,)/): the pieces and the commas between them.
func splitKeepComma(s string) []string {
	var out []string
	for {
		i := strings.IndexByte(s, ',')
		if i < 0 {
			return append(out, s)
		}
		out = append(out, s[:i], ",")
		s = s[i+1:]
	}
}

func genericSet(in string) string {
	n := strings.Count(in, "~")
	if n <= 1 {
		return in
	}
	starting := false
	if n%2 != 0 && strings.HasPrefix(in, "~") {
		in = in[1:]
		starting = true
	}
	chars := []rune(in)
	index := func(last bool) int {
		for k := range chars {
			j := k
			if last {
				j = len(chars) - 1 - k
			}
			if chars[j] == '~' {
				return j
			}
		}
		return -1
	}
	first, last := index(false), index(true)
	for first != -1 && last != -1 && first != last {
		chars[first], chars[last] = '<', '>'
		first, last = index(false), index(true)
	}
	if starting {
		chars = append([]rune{'~'}, chars...)
	}
	return string(chars)
}

// jsTrim is String.prototype.trim: JavaScript's whitespace, not Go's.
func jsTrim(s string) string {
	isSpace := func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\v', '\f', '\r', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
			return true
		}
		return r >= 0x2000 && r <= 0x200a
	}
	return strings.TrimFunc(s, isSpace)
}
