package docx

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/editors"
)

// This file maps a document's Meta to Word's two property parts and back:
// docProps/core.xml (the standard fields File > Properties shows) and
// docProps/custom.xml (typed custom properties). The export policy is
// editors.MetaExport; this file only spells its result in OOXML.
//
// Custom property types: string as vt:lpwstr, whole numbers in the int32 range
// as vt:i4, other numbers as vt:r8, bool as vt:bool, date as vt:filetime.
// Lists, maps and null have no Word type, so they ride as JSON in a vt:lpwstr,
// and one extra property, _glimmer_json, names those keys. A plain string that
// looks like JSON is therefore never read back as a list.

const (
	docxPropsCore   = "docProps/core.xml"
	docxPropsCustom = "docProps/custom.xml"
	docxPropsApp    = "docProps/app.xml"

	docxNSCore    = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
	docxNSCustom  = "http://schemas.openxmlformats.org/officeDocument/2006/custom-properties"
	docxNSVTypes  = "http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes"
	docxPropFmtID = "{D5CDD505-2E9C-101B-9397-08002B2CF9AE}"

	docxRelCore   = "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties"
	docxRelCustom = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/custom-properties"
	docxRelApp    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties"

	docxTypeCore   = "application/vnd.openxmlformats-package.core-properties+xml"
	docxTypeCustom = "application/vnd.openxmlformats-officedocument.custom-properties+xml"
	docxTypeApp    = "application/vnd.openxmlformats-officedocument.extended-properties+xml"

	// docxJSONKey is the reserved custom property that lists the keys whose
	// string is JSON.
	docxJSONKey = "_glimmer_json"
)

// docxProps is the generated property parts for one save; an empty string
// means the part is not written.
type docxProps struct {
	core, custom string
}

// docxPropsFor builds the property parts for meta under schema. A nil, invalid
// or fully internal Meta yields no parts, unless the archive carried an
// original core.xml or custom.xml: then each is patched, replacing only the
// elements glimmer models and copying every other byte through (see
// patchProps).
func docxPropsFor(meta *editors.Meta, schema editors.MetaSchema, origCore, origCustom []byte) docxProps {
	exp := editors.MetaExport(meta, schema, editors.MetaExportDocx)
	custom := exp.Custom
	var core strings.Builder
	elem := func(tag, text string) {
		if text != "" {
			core.WriteString("<" + tag + ">" + xmlText(text) + "</" + tag + ">")
		}
	}
	slotText := func(slot editors.MetaStandard, join string) string {
		v, ok := exp.Standard[slot]
		if !ok {
			return ""
		}
		return propText(v, join)
	}
	elem("dc:title", slotText(editors.MetaTitle, "; "))
	subject := slotText(editors.MetaDescription, "\n")
	elem("dc:subject", subject)
	elem("dc:creator", slotText(editors.MetaAuthors, "; "))
	elem("cp:keywords", slotText(editors.MetaTags, ", "))
	elem("dc:description", subject)
	elem("dc:language", slotText(editors.MetaLanguage, "; "))
	elem("cp:version", slotText(editors.MetaVersion, "; "))
	for _, d := range []struct {
		slot editors.MetaStandard
		tag  string
	}{{editors.MetaCreated, "dcterms:created"}, {editors.MetaModified, "dcterms:modified"}} {
		v, ok := exp.Standard[d.slot]
		if !ok {
			continue
		}
		if t, ok := propTime(v); ok {
			core.WriteString("<" + d.tag + ` xsi:type="dcterms:W3CDTF">` + t.UTC().Format(time.RFC3339) + "</" + d.tag + ">")
		} else {
			// Not a date Word can hold: keep it as a custom property so it survives.
			custom = append(custom, editors.MetaPair{Key: string(d.slot), Value: v})
		}
	}
	var out docxProps
	if origCore != nil {
		if patched, ok := patchCore(origCore, core.String()); ok {
			out.core = patched
		}
	}
	if out.core == "" && core.Len() > 0 {
		out.core = docxXMLHeader() + `<cp:coreProperties xmlns:cp="` + docxNSCore +
			`" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/"` +
			` xmlns:dcmitype="http://purl.org/dc/dcmitype/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">` +
			core.String() + `</cp:coreProperties>`
	}
	if origCustom != nil {
		if patched, ok := patchCustom(origCustom, custom); ok {
			out.custom = patched
		}
	}
	if out.custom == "" {
		if frag := customPropsFragment(custom, 2); frag != "" {
			out.custom = docxXMLHeader() + `<Properties xmlns="` + docxNSCustom + `" xmlns:vt="` + docxNSVTypes + `">` +
				frag + `</Properties>`
		}
	}
	return out
}

// coreModeled are the core.xml elements glimmer writes.
var coreModeled = map[string]bool{
	"title": true, "subject": true, "creator": true, "keywords": true, "description": true,
	"language": true, "version": true, "created": true, "modified": true,
}

// patchCore replaces the modeled elements of an original core.xml with
// fragment and keeps every other element byte for byte. ok is false when the
// original has no usable root, and the caller writes a fresh part.
func patchCore(orig []byte, fragment string) (string, bool) {
	return patchXML(orig, func(k xmlKid) bool { return coreModeled[k.local] }, fragment, []string{
		`xmlns:cp="` + docxNSCore + `"`,
		`xmlns:dc="http://purl.org/dc/elements/1.1/"`,
		`xmlns:dcterms="http://purl.org/dc/terms/"`,
		`xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"`,
	})
}

// patchCustom replaces the properties glimmer read into Meta, and the
// _glimmer_json marker, with the new ones. Properties it does not model (a
// vt:vector, say) stay as they were, and new pids start above the kept ones.
func patchCustom(orig []byte, pairs []editors.MetaPair) (string, bool) {
	modeled := map[string]bool{docxJSONKey: true}
	for _, p := range parseCustomProps(orig) {
		modeled[p.Key] = true
	}
	_, _, kids, ok := scanXML(orig)
	if !ok {
		return "", false
	}
	pid := 2
	for _, k := range kids {
		if !modeled[k.name] && k.pid >= pid {
			pid = k.pid + 1
		}
	}
	return patchXML(orig, func(k xmlKid) bool { return k.local == "property" && modeled[k.name] },
		customPropsFragment(pairs, pid), []string{`xmlns:vt="` + docxNSVTypes + `"`})
}

// xmlKid is one direct child of an XML root, with its byte span.
type xmlKid struct {
	local, name string
	pid         int
	start, end  int
}

// scanXML finds the root start tag's end (just past its '>'), the offset of
// the root's closing tag, and the span of each direct child. ok is false for
// a malformed or self-closing root.
func scanXML(data []byte) (rootOpenEnd, closeAt int, kids []xmlKid, ok bool) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	depth := 0
	var cur xmlKid
	for {
		before := int(dec.InputOffset())
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			switch depth {
			case 1:
				rootOpenEnd = int(dec.InputOffset())
			case 2:
				cur = xmlKid{local: t.Name.Local, start: before}
				cur.name, _ = xmlAttr(t, "name")
				pidText, _ := xmlAttr(t, "pid")
				cur.pid, _ = strconv.Atoi(pidText)
			}
		case xml.EndElement:
			if depth == 2 {
				cur.end = int(dec.InputOffset())
				kids = append(kids, cur)
			}
			if depth == 1 {
				closeAt = before
			}
			depth--
		}
	}
	ok = rootOpenEnd > 1 && closeAt >= rootOpenEnd && data[rootOpenEnd-1] == '>' && data[rootOpenEnd-2] != '/' &&
		bytes.HasPrefix(data[closeAt:], []byte("</"))
	return rootOpenEnd, closeAt, kids, ok
}

// patchXML cuts the children drop selects, appends add before the root's
// closing tag, and declares any of decls the root start tag lacks. Every other
// byte is copied through.
func patchXML(orig []byte, drop func(xmlKid) bool, add string, decls []string) (string, bool) {
	openEnd, closeAt, kids, ok := scanXML(orig)
	if !ok {
		return "", false
	}
	var b strings.Builder
	pos := 0
	copyTo := func(to int) {
		if to > pos {
			b.Write(orig[pos:to])
			pos = to
		}
	}
	copyTo(openEnd - 1)
	if add != "" {
		for _, d := range decls {
			if !bytes.Contains(orig[:openEnd], []byte(d)) {
				b.WriteString(" " + d)
			}
		}
	}
	for _, k := range kids {
		if drop(k) {
			copyTo(k.start)
			pos = k.end
		}
	}
	copyTo(closeAt)
	b.WriteString(add)
	copyTo(len(orig))
	return b.String(), true
}

// propText flattens a value to the text a core field holds.
func propText(v editors.MetaValue, join string) string {
	switch v.Kind {
	case editors.MetaString, editors.MetaDate:
		return v.Str
	case editors.MetaNumber:
		return formatNumber(v.Num)
	case editors.MetaBool:
		return strconv.FormatBool(v.Bool)
	case editors.MetaList:
		var parts []string
		for _, it := range v.Items {
			if t := propText(it, join); t != "" {
				parts = append(parts, t)
			}
		}
		return strings.Join(parts, join)
	case editors.MetaMap:
		return jsonText(v)
	}
	return ""
}

func formatNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// propTime reads a date value (or a string spelling one) as an instant.
func propTime(v editors.MetaValue) (time.Time, bool) {
	if v.Kind != editors.MetaDate && v.Kind != editors.MetaString {
		return time.Time{}, false
	}
	if t, err := time.Parse("2006-01-02", v.Str); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339Nano, v.Str); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// customPropsFragment writes the property elements for pairs, numbered from
// pid, or "" when there is nothing to write. Word matches names
// case-insensitively, so a later key that differs only by case from an earlier
// one is dropped.
func customPropsFragment(pairs []editors.MetaPair, pid int) string {
	var b strings.Builder
	seen := map[string]bool{strings.ToLower(docxJSONKey): true}
	var jsonKeys []string
	prop := func(name, typ, text string) {
		b.WriteString(`<property fmtid="` + docxPropFmtID + `" pid="` + strconv.Itoa(pid) + `" name="` + xmlText(name) +
			`"><vt:` + typ + `>` + xmlText(text) + `</vt:` + typ + `></property>`)
		pid++
	}
	for _, p := range pairs {
		lk := strings.ToLower(p.Key)
		if p.Key == "" || seen[lk] {
			continue
		}
		seen[lk] = true
		v := p.Value
		switch v.Kind {
		case editors.MetaString:
			prop(p.Key, "lpwstr", v.Str)
		case editors.MetaNumber:
			if v.Num == math.Trunc(v.Num) && math.Abs(v.Num) <= math.MaxInt32 && !(v.Num == 0 && math.Signbit(v.Num)) {
				prop(p.Key, "i4", strconv.FormatInt(int64(v.Num), 10))
			} else {
				prop(p.Key, "r8", formatNumber(v.Num))
			}
		case editors.MetaBool:
			prop(p.Key, "bool", strconv.FormatBool(v.Bool))
		case editors.MetaDate:
			if t, ok := propTime(v); ok {
				prop(p.Key, "filetime", t.UTC().Format(time.RFC3339))
			} else {
				prop(p.Key, "lpwstr", v.Str)
			}
		default: // list, map, null
			jsonKeys = append(jsonKeys, escapeJSONKey(p.Key))
			prop(p.Key, "lpwstr", jsonText(v))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	if len(jsonKeys) > 0 {
		prop(docxJSONKey, "lpwstr", strings.Join(jsonKeys, ","))
	}
	return b.String()
}

// escapeJSONKey makes a key safe inside the comma-separated _glimmer_json list.
func escapeJSONKey(k string) string {
	k = strings.ReplaceAll(k, "%", "%25")
	return strings.ReplaceAll(k, ",", "%2C")
}

func unescapeJSONKey(k string) string {
	k = strings.ReplaceAll(k, "%2C", ",")
	return strings.ReplaceAll(k, "%25", "%")
}

// jsonText encodes v as JSON, maps in source order. Dates and non-finite
// numbers become strings, which JSON has no type for.
func jsonText(v editors.MetaValue) string {
	var b bytes.Buffer
	writeJSON(&b, v)
	return b.String()
}

func writeJSON(b *bytes.Buffer, v editors.MetaValue) {
	str := func(s string) {
		enc, _ := json.Marshal(strings.ToValidUTF8(s, "\uFFFD"))
		b.Write(enc)
	}
	switch v.Kind {
	case editors.MetaString, editors.MetaDate:
		str(v.Str)
	case editors.MetaNumber:
		if math.IsNaN(v.Num) || math.IsInf(v.Num, 0) {
			str(formatNumber(v.Num))
		} else {
			b.WriteString(strconv.FormatFloat(v.Num, 'f', -1, 64))
		}
	case editors.MetaBool:
		b.WriteString(strconv.FormatBool(v.Bool))
	case editors.MetaList:
		b.WriteByte('[')
		for i, it := range v.Items {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSON(b, it)
		}
		b.WriteByte(']')
	case editors.MetaMap:
		b.WriteByte('{')
		for i, p := range v.Pairs {
			if i > 0 {
				b.WriteByte(',')
			}
			str(p.Key)
			b.WriteByte(':')
			writeJSON(b, p.Value)
		}
		b.WriteByte('}')
	default:
		b.WriteString("null")
	}
}

// parseJSONValue decodes JSON into a MetaValue, keeping object key order.
func parseJSONValue(text string) (editors.MetaValue, bool) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	v, ok := decodeJSON(dec, 0)
	if !ok {
		return editors.MetaValue{}, false
	}
	if _, err := dec.Token(); err == nil {
		return editors.MetaValue{}, false // trailing data
	}
	return v, true
}

func decodeJSON(dec *json.Decoder, depth int) (editors.MetaValue, bool) {
	if depth > 64 {
		return editors.MetaValue{}, false
	}
	tok, err := dec.Token()
	if err != nil {
		return editors.MetaValue{}, false
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '[' {
			out := editors.MetaValue{Kind: editors.MetaList}
			for dec.More() {
				it, ok := decodeJSON(dec, depth+1)
				if !ok {
					return editors.MetaValue{}, false
				}
				out.Items = append(out.Items, it)
			}
			_, err := dec.Token()
			return out, err == nil
		}
		out := editors.MetaValue{Kind: editors.MetaMap}
		for dec.More() {
			kt, err := dec.Token()
			k, isStr := kt.(string)
			if err != nil || !isStr {
				return editors.MetaValue{}, false
			}
			it, ok := decodeJSON(dec, depth+1)
			if !ok {
				return editors.MetaValue{}, false
			}
			out.Pairs = append(out.Pairs, editors.MetaPair{Key: k, Value: it})
		}
		_, err := dec.Token()
		return out, err == nil
	case string:
		return editors.MetaValue{Kind: editors.MetaString, Str: t}, true
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		return editors.MetaValue{Kind: editors.MetaNumber, Num: f}, err == nil
	case bool:
		return editors.MetaValue{Kind: editors.MetaBool, Bool: t}, true
	case nil:
		return editors.MetaValue{}, true
	}
	return editors.MetaValue{}, false
}

// --- reading ---

// slotKey is the key a well-known slot lands under on read: the key of the
// schema field that claims it, else the slot's own name.
func slotKey(schema editors.MetaSchema, slot editors.MetaStandard) string {
	for _, f := range schema.Fields {
		if f.Standard == slot {
			return f.Key
		}
	}
	return string(slot)
}

func strValue(s string) editors.MetaValue { return editors.MetaValue{Kind: editors.MetaString, Str: s} }

func listValue(items []string) editors.MetaValue {
	out := editors.MetaValue{Kind: editors.MetaList}
	for _, s := range items {
		out.Items = append(out.Items, strValue(s))
	}
	return out
}

// splitList splits s on any rune of seps and trims the parts, dropping blanks.
func splitList(s, seps string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(seps, r) }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// timeValue reads a W3CDTF or filetime string. Midnight UTC reads back as a
// date-only value, which is how the writer spells a date-only one.
func timeValue(s string) editors.MetaValue {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return strValue(s)
	}
	t = t.UTC()
	if t.Equal(t.Truncate(24 * time.Hour)) {
		return editors.MetaValue{Kind: editors.MetaDate, Str: t.Format("2006-01-02")}
	}
	return editors.MetaValue{Kind: editors.MetaDate, Str: t.Format(time.RFC3339Nano)}
}

// readDocxProps builds a Meta from core.xml and custom.xml, or nil when they
// hold nothing. The Meta is fresh: a docx has no YAML bytes to keep.
//
// A single creator reads as a string and several as a list; keywords always
// read as a list. dc:description wins over dc:subject.
func readDocxProps(coreXML, customXML []byte, schema editors.MetaSchema) *editors.Meta {
	core := parseCoreProps(coreXML)
	m := editors.NewMeta()
	n := 0
	set := func(key string, v editors.MetaValue) {
		if m.Set(key, v) {
			n++
		}
	}
	text := func(slot editors.MetaStandard, raw string) {
		if strings.TrimSpace(raw) != "" {
			set(slotKey(schema, slot), strValue(raw))
		}
	}
	text(editors.MetaTitle, core["title"])
	desc := core["description"]
	if strings.TrimSpace(desc) == "" {
		desc = core["subject"]
	}
	text(editors.MetaDescription, desc)
	text(editors.MetaLanguage, core["language"])
	text(editors.MetaVersion, core["version"])
	if names := splitList(core["creator"], ";"); len(names) == 1 {
		set(slotKey(schema, editors.MetaAuthors), strValue(names[0]))
	} else if len(names) > 1 {
		set(slotKey(schema, editors.MetaAuthors), listValue(names))
	}
	if tags := splitList(core["keywords"], ",;"); len(tags) > 0 {
		set(slotKey(schema, editors.MetaTags), listValue(tags))
	}
	if s := strings.TrimSpace(core["created"]); s != "" {
		set(slotKey(schema, editors.MetaCreated), timeValue(s))
	}
	if s := strings.TrimSpace(core["modified"]); s != "" {
		set(slotKey(schema, editors.MetaModified), timeValue(s))
	}
	for _, p := range parseCustomProps(customXML) {
		set(p.Key, p.Value)
	}
	if n == 0 {
		return nil
	}
	return m
}

// parseCoreProps returns the text of each core.xml child, keyed by local name.
func parseCoreProps(data []byte) map[string]string {
	out := map[string]string{}
	if data == nil {
		return out
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	depth := 0
	var cur string
	var sb strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 2 {
				cur = t.Name.Local
				sb.Reset()
			}
		case xml.CharData:
			if depth == 2 {
				sb.Write(t)
			}
		case xml.EndElement:
			if depth == 2 && cur != "" {
				if _, dup := out[cur]; !dup {
					out[cur] = sb.String()
				}
				cur = ""
			}
			depth--
		}
	}
}

// parseCustomProps reads custom.xml into typed pairs in document order. Names
// listed in _glimmer_json decode from JSON; a vector or other type with no
// scalar reading is skipped.
func parseCustomProps(data []byte) []editors.MetaPair {
	if data == nil {
		return nil
	}
	type rawProp struct{ name, typ, text string }
	var props []rawProp
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	depth := 0
	var cur *rawProp
	var sb strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			switch {
			case depth == 2 && t.Name.Local == "property":
				name, _ := xmlAttr(t, "name")
				cur = &rawProp{name: name}
			case depth == 3 && cur != nil:
				cur.typ = t.Name.Local
				sb.Reset()
			case depth > 3 && cur != nil:
				cur.typ = "" // nested (vector): unsupported
			}
		case xml.CharData:
			if depth == 3 && cur != nil {
				sb.Write(t)
			}
		case xml.EndElement:
			if depth == 3 && cur != nil && cur.typ != "" {
				cur.text = sb.String()
			}
			if depth == 2 && cur != nil {
				props = append(props, *cur)
				cur = nil
			}
			depth--
		}
	}
	jsonKeys := map[string]bool{}
	for _, p := range props {
		if p.name == docxJSONKey {
			for _, k := range strings.Split(p.text, ",") {
				jsonKeys[unescapeJSONKey(strings.TrimSpace(k))] = true
			}
		}
	}
	var out []editors.MetaPair
	for _, p := range props {
		if p.name == "" || p.name == docxJSONKey || p.typ == "" {
			continue
		}
		var v editors.MetaValue
		switch p.typ {
		case "lpwstr", "lpstr", "bstr":
			v = strValue(p.text)
			if jsonKeys[p.name] {
				if jv, ok := parseJSONValue(p.text); ok {
					v = jv
				}
			}
		case "i1", "i2", "i4", "i8", "int", "ui1", "ui2", "ui4", "ui8", "uint", "r4", "r8", "decimal":
			f, err := strconv.ParseFloat(strings.TrimSpace(p.text), 64)
			if err != nil {
				continue
			}
			v = editors.MetaValue{Kind: editors.MetaNumber, Num: f}
		case "bool":
			switch strings.ToLower(strings.TrimSpace(p.text)) {
			case "true", "1", "-1":
				v = editors.MetaValue{Kind: editors.MetaBool, Bool: true}
			case "false", "0":
				v = editors.MetaValue{Kind: editors.MetaBool}
			default:
				continue
			}
		case "filetime", "date":
			v = timeValue(strings.TrimSpace(p.text))
		default:
			continue
		}
		out = append(out, editors.MetaPair{Key: p.name, Value: v})
	}
	return out
}
