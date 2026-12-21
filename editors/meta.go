package editors

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MetaKind says which field of a MetaValue is meaningful.
type MetaKind uint8

// The MetaKind values. MetaNull is the zero value so an empty MetaValue is a
// YAML null, which is also what a bare `key:` reads as.
const (
	MetaNull MetaKind = iota
	MetaString
	MetaNumber
	MetaBool
	MetaDate
	MetaList
	MetaMap
)

// MetaSyntax is the delimiter family of a metadata block.
type MetaSyntax uint8

// The MetaSyntax values. TOML blocks are only ever held raw.
const (
	MetaYAML MetaSyntax = iota
	MetaTOML
)

// MetaValue is one typed YAML value (pure data, all fields exported).
//
// MetaDate keeps its source spelling in Str ("2026-03-01") so a date is never
// reformatted through a time zone.
type MetaValue struct {
	Kind  MetaKind
	Str   string      // MetaString, MetaDate
	Num   float64     // MetaNumber
	Bool  bool        // MetaBool
	Items []MetaValue // MetaList
	Pairs []MetaPair  // MetaMap, in source order
}

// MetaPair is one key and value of a MetaMap.
type MetaPair struct {
	Key   string
	Value MetaValue
}

// Meta is a document's metadata block: the YAML (---) or TOML (+++) block at
// the top of a markdown file, with its delimiters, BOM and the blank lines
// that follow it.
//
// Reads are nil-safe; edits are not.
//
// **invariant:** Block() of an unedited Meta returns the parsed block byte for byte.
// **invariant:** Set and Remove change only the target key's segment; every other byte is unchanged.
// **invariant:** an invalid or TOML block is held as raw text only and never rewritten by a key edit.
// **invariant:** ParseFrontMatter's Block()+body always equals its input, so the block never grows or shrinks on a round trip.
type Meta struct {
	syntax MetaSyntax
	bom    string    // "\xef\xbb\xbf" or ""
	open   string    // opening delimiter line, terminator included
	close  string    // closing delimiter line, terminator included ("" never; "---" with no terminator at EOF)
	gap    string    // blank lines between the block and the body
	eol    string    // "\n" or "\r\n", sniffed from the block; new lines use it
	segs   []metaSeg // valid YAML: ordered key and trivia segments
	raw    string    // inner text, kept verbatim, when invalid or TOML
	err    string    // parser message ("" when valid)
}

// metaSeg is one slice of the inner text. Concatenating every raw gives the
// inner text back, which is what makes edits local.
type metaSeg struct {
	key string    // "" for trivia: comment lines, blank lines
	raw string    // the exact source lines, terminators included
	val MetaValue // parsed value (key segments only)
}

// NewMeta returns an empty YAML block. Its gap is one blank line so a body
// that follows is visually separated; that is the only place a gap is invented.
func NewMeta() *Meta {
	return &Meta{syntax: MetaYAML, open: "---\n", close: "---\n", gap: "\n", eol: "\n"}
}

// Syntax reports YAML or TOML. A nil Meta reads as YAML.
func (m *Meta) Syntax() MetaSyntax {
	if m == nil {
		return MetaYAML
	}
	return m.syntax
}

// Valid reports whether the block is YAML that parsed as a mapping, so keys
// can be read and edited. TOML blocks are never valid in this sense.
func (m *Meta) Valid() bool {
	return m != nil && m.syntax == MetaYAML && m.err == ""
}

// Err is the parser's first message line, or "" when the block is valid or TOML.
func (m *Meta) Err() string {
	if m == nil {
		return ""
	}
	return m.err
}

// Keys lists the top-level keys in source order; empty when the block is not Valid.
func (m *Meta) Keys() []string {
	if !m.Valid() {
		return nil
	}
	var ks []string
	for _, s := range m.segs {
		if s.key != "" {
			ks = append(ks, s.key)
		}
	}
	return ks
}

// Get returns a deep copy of the value at key.
func (m *Meta) Get(key string) (MetaValue, bool) {
	if i := m.find(key); i >= 0 {
		return cloneMetaValue(m.segs[i].val), true
	}
	return MetaValue{}, false
}

func (m *Meta) find(key string) int {
	if !m.Valid() || key == "" {
		return -1
	}
	for i, s := range m.segs {
		if s.key == key {
			return i
		}
	}
	return -1
}

// Text is the inner text between the delimiters, terminators included.
func (m *Meta) Text() string {
	if m == nil {
		return ""
	}
	if !m.Valid() {
		return m.raw
	}
	var b strings.Builder
	for _, s := range m.segs {
		b.WriteString(s.raw)
	}
	return b.String()
}

// Block is the whole block as it sits in the file: BOM, delimiters, inner text
// and the gap. A nil Meta is "".
func (m *Meta) Block() string {
	if m == nil {
		return ""
	}
	return m.bom + m.open + m.Text() + m.close + m.gap
}

// Gap is the run of blank lines Block ends with.
func (m *Meta) Gap() string {
	if m == nil {
		return ""
	}
	return m.gap
}

// SetGap replaces the blank lines after the block. Only whitespace-only line
// runs are accepted, since anything else would become body text on re-read.
func (m *Meta) SetGap(gap string) bool {
	if m == nil || !isBlankRun(gap) {
		return false
	}
	m.gap = gap
	return true
}

// Clone deep-copies m; the copy shares no memory with it.
func (m *Meta) Clone() *Meta {
	if m == nil {
		return nil
	}
	c := *m
	c.segs = make([]metaSeg, len(m.segs))
	for i, s := range m.segs {
		c.segs[i] = metaSeg{key: s.key, raw: s.raw, val: cloneMetaValue(s.val)}
	}
	return &c
}

// Set writes key to v, replacing the key's segment in place or appending a new
// one after the last non-blank segment. It reports false, changing nothing,
// when the block is not Valid or key is empty.
func (m *Meta) Set(key string, v MetaValue) bool {
	if !m.Valid() || key == "" {
		return false
	}
	seg := metaSeg{key: key, raw: renderMetaPair(key, v, m.eol), val: cloneMetaValue(v)}
	m.putSeg(seg, -1)
	return true
}

// Remove deletes key's segment, leaving comments and blank lines around it.
// It reports false when the key is absent or the block is not Valid.
func (m *Meta) Remove(key string) bool {
	i := m.find(key)
	if i < 0 {
		return false
	}
	m.segs = append(m.segs[:i], m.segs[i+1:]...)
	return true
}

// SetText replaces the inner text and re-parses it. Text that is not a YAML
// mapping is kept raw (Valid false) rather than rejected, so a half-typed edit
// in a YAML view is never lost.
func (m *Meta) SetText(text string) {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += m.eol
	}
	m.install(text)
}

// install parses inner under the block's syntax and stores the result.
func (m *Meta) install(inner string) {
	m.segs, m.raw, m.err = nil, inner, ""
	if m.syntax == MetaTOML {
		return
	}
	segs, msg := parseYAMLInner(inner)
	if msg != "" {
		m.err = msg
		return
	}
	m.segs, m.raw = segs, ""
}

// TextExcept is the inner text without the segments of the listed keys, for a
// YAML view that must not show read-only records.
func (m *Meta) TextExcept(keys []string) string {
	if !m.Valid() {
		return m.Text()
	}
	skip := make(map[string]bool, len(keys))
	for _, k := range keys {
		skip[k] = true
	}
	var b strings.Builder
	for _, s := range m.segs {
		if s.key == "" || !skip[s.key] {
			b.WriteString(s.raw)
		}
	}
	return b.String()
}

// SpliceText replaces the inner text with text and re-inserts the segments of
// the keep keys, byte for byte, at their old index (clamped). It is the way
// back from a view built with TextExcept. On an error m is unchanged: text is
// not a valid YAML mapping, or it defines a key that is also kept.
func (m *Meta) SpliceText(text string, keep []string) error {
	if !m.Valid() {
		return errors.New("metadata block is not editable YAML")
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += m.eol
	}
	segs, msg := parseYAMLInner(text)
	if msg != "" {
		return errors.New(msg)
	}
	kept := make(map[string]bool, len(keep))
	for _, k := range keep {
		kept[k] = true
	}
	type held struct {
		at  int
		seg metaSeg
	}
	var hold []held
	for i, s := range m.segs {
		if s.key != "" && kept[s.key] {
			hold = append(hold, held{i, s})
		}
	}
	for _, s := range segs {
		if s.key != "" && kept[s.key] {
			return errors.New("key " + strconv.Quote(s.key) + " is read-only")
		}
	}
	for _, h := range hold {
		at := min(h.at, len(segs))
		segs = append(segs, metaSeg{})
		copy(segs[at+1:], segs[at:])
		segs[at] = metaSeg{key: h.seg.key, raw: h.seg.raw, val: cloneMetaValue(h.seg.val)}
	}
	m.segs, m.raw, m.err = segs, "", ""
	return nil
}

func cloneMetaValue(v MetaValue) MetaValue {
	if v.Items != nil {
		items := make([]MetaValue, len(v.Items))
		for i, it := range v.Items {
			items[i] = cloneMetaValue(it)
		}
		v.Items = items
	}
	if v.Pairs != nil {
		pairs := make([]MetaPair, len(v.Pairs))
		for i, p := range v.Pairs {
			pairs[i] = MetaPair{Key: p.Key, Value: cloneMetaValue(p.Value)}
		}
		v.Pairs = pairs
	}
	return v
}

// isBlankRun reports whether s is zero or more whitespace-only lines, each
// ending in a newline.
func isBlankRun(s string) bool {
	if s == "" {
		return true
	}
	if !strings.HasSuffix(s, "\n") {
		return false
	}
	for _, l := range strings.SplitAfter(s, "\n") {
		if strings.TrimSpace(l) != "" {
			return false
		}
	}
	return true
}

// ---- writer ----------------------------------------------------------------

var (
	plainKeyRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)
	emailItemRe = regexp.MustCompile(`^[\w.+-]+@[\w.-]+$`)
	dateRe      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// renderMetaPair writes "key: value" lines, nested at 2 spaces, every line
// ended by eol. Values follow fixed quoting rules, so a value never changes type on
// re-read: strings are always quoted, so "1.10" and "yes" stay strings.
func renderMetaPair(key string, v MetaValue, eol string) string {
	var lines []string
	emitPair(&lines, 0, key, v)
	return strings.Join(lines, eol) + eol
}

func emitPair(out *[]string, indent int, key string, v MetaValue) {
	pad := strings.Repeat(" ", indent)
	k := key
	if !plainKeyRe.MatchString(k) {
		k = quoteYAML(k)
	}
	switch {
	case v.Kind == MetaList && len(v.Items) > 0:
		*out = append(*out, pad+k+":")
		for _, it := range v.Items {
			emitItem(out, indent+2, it)
		}
	case v.Kind == MetaMap && len(v.Pairs) > 0:
		*out = append(*out, pad+k+":")
		for _, p := range v.Pairs {
			emitPair(out, indent+2, p.Key, p.Value)
		}
	default:
		*out = append(*out, pad+k+": "+scalarText(v, false))
	}
}

func emitItem(out *[]string, indent int, v MetaValue) {
	pad := strings.Repeat(" ", indent)
	switch {
	case v.Kind == MetaMap && len(v.Pairs) > 0:
		var sub []string
		for _, p := range v.Pairs {
			emitPair(&sub, indent+2, p.Key, p.Value)
		}
		// The first pair rides on the dash line.
		sub[0] = pad + "- " + sub[0][indent+2:]
		*out = append(*out, sub...)
	case v.Kind == MetaList && len(v.Items) > 0:
		var sub []string
		for _, it := range v.Items {
			emitItem(&sub, indent+2, it)
		}
		sub[0] = pad + "- " + sub[0][indent+2:]
		*out = append(*out, sub...)
	default:
		*out = append(*out, pad+"- "+scalarText(v, true))
	}
}

// scalarText renders a scalar, or an empty collection, on one line.
func scalarText(v MetaValue, listItem bool) string {
	switch v.Kind {
	case MetaString:
		if listItem && emailItemRe.MatchString(v.Str) {
			return v.Str
		}
		return quoteYAML(v.Str)
	case MetaNumber:
		switch {
		case math.IsNaN(v.Num):
			return ".nan"
		case math.IsInf(v.Num, 1):
			return ".inf"
		case math.IsInf(v.Num, -1):
			return "-.inf"
		}
		return strconv.FormatFloat(v.Num, 'f', -1, 64)
	case MetaBool:
		return strconv.FormatBool(v.Bool)
	case MetaDate:
		if validDateText(v.Str) {
			return v.Str
		}
		return quoteYAML(v.Str)
	case MetaList:
		return "[]"
	case MetaMap:
		return "{}"
	}
	return "null"
}

func validDateText(s string) bool {
	if dateRe.MatchString(s) {
		_, err := time.Parse("2006-01-02", s)
		return err == nil
	}
	_, err := time.Parse(time.RFC3339Nano, s)
	return err == nil
}

// quoteYAML writes s as a double-quoted YAML scalar. Line breaks other than
// \n (NEL, LS, PS) are escaped too, since YAML would fold them.
func quoteYAML(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == '"':
			b.WriteString(`\"`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f || r == 0x85 || r == 0x2028 || r == 0x2029:
			b.WriteString(`\u`)
			h := strings.ToUpper(strconv.FormatInt(int64(r), 16))
			b.WriteString(strings.Repeat("0", 4-len(h)) + h)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// valueSpan locates the source text of a single-line scalar value of key
// inside its segment: the byte range in that segment's raw text, without
// leading spaces or a trailing comment. It fails for lists, maps, block
// scalars and quoted values.
func (m *Meta) valueSpan(key string) (int, int, bool) {
	i := m.find(key)
	if !m.Valid() || i < 0 {
		return 0, 0, false
	}
	raw := m.segs[i].raw
	line := strings.TrimRight(raw, "\r\n")
	if strings.ContainsAny(line, "\n") || len(line) != len(strings.TrimRight(raw, "\r\n")) {
		return 0, 0, false
	}
	colon := -1
	for _, q := range []string{key, `"` + key + `"`, "'" + key + "'"} {
		if strings.HasPrefix(line, q+":") {
			colon = len(q)
			break
		}
	}
	if colon < 0 {
		return 0, 0, false
	}
	a := colon + 1
	for a < len(line) && (line[a] == ' ' || line[a] == '\t') {
		a++
	}
	z := len(line)
	if c := strings.Index(line[a:], " #"); c >= 0 {
		z = a + c
	}
	for z > a && (line[z-1] == ' ' || line[z-1] == '\t') {
		z--
	}
	if a >= z || strings.ContainsRune(`"'|>[{&*!`, rune(line[a])) {
		return 0, 0, false
	}
	return a, z, true
}

// Lexeme returns the value of key exactly as written in the source, for a
// single-line bare scalar: "1.10" stays "1.10", where the parsed number is 1.1.
func (m *Meta) Lexeme(key string) (string, bool) {
	a, z, ok := m.valueSpan(key)
	if !ok {
		return "", false
	}
	return m.segs[m.find(key)].raw[a:z], true
}
