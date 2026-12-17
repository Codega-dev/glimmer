package editors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// MetaDiagnosticSource is the Diagnostic.Source of every finding
// MetaValidator reports.
const MetaDiagnosticSource = "meta"

// MetaValidator returns a Validator that checks a document's front matter
// against schema. contexts name the kind of page being edited (for example
// "folder"); a field whose AppliesTo does not include one is ignored.
//
// It reports:
//   - invalid YAML, as one whole-file error carrying the parser's message and
//     nothing else (no "missing" findings on top of it);
//   - a required key that is missing or empty;
//   - a value of the wrong type, and a choice outside its options;
//   - a key that matches a defined key or alias only by letter case, as a
//     warning with a quick fix that renames it.
//
// A key the schema does not define is never reported. Every diagnostic
// carries MetaKey (or WholeFile) and a zero Range, so none is painted in the
// body. A document whose flavor reads no front matter has none to check, so
// install this only on editors that do.
func MetaValidator(schema MetaSchema, contexts ...string) Validator {
	schema = cloneMetaSchema(schema)
	contexts = append([]string(nil), contexts...)
	return func(ctx context.Context, root Node) []Diagnostic {
		m := MetaOf(root)
		if m != nil && !m.Valid() {
			if m.Syntax() != MetaYAML {
				return nil
			}
			return []Diagnostic{{
				Severity: SeverityError, Source: MetaDiagnosticSource, WholeFile: true,
				Message: "The page settings aren't valid YAML: " + m.Err(),
			}}
		}
		var out []Diagnostic
		present := map[string]bool{} // field key -> some spelling present and non-empty
		for _, key := range m.Keys() {
			if ctx.Err() != nil {
				return nil
			}
			v, _ := m.Get(key)
			f, ok := schema.Field(key)
			if ok && !f.AppliesIn(contexts...) {
				continue
			}
			if !ok {
				var spelling string
				f, spelling, ok = schema.caseMatch(key, contexts)
				if !ok {
					continue
				}
				out = append(out, caseTypoDiagnostic(f, key, spelling, m))
			}
			if !metaEmpty(v) {
				present[f.Key] = true
			}
			if isTextType(f.Type) && (v.Kind == MetaNumber || v.Kind == MetaBool || v.Kind == MetaDate) {
				out = append(out, unquotedScalarDiagnostic(f, key, v, m))
			} else if msg := checkMetaValue(f, v); msg != "" {
				out = append(out, metaDiag(f.Key, SeverityError, fmt.Sprintf("%s: %s", f.Label, msg)))
			}
		}
		for _, f := range schema.Fields {
			if f.Required && f.AppliesIn(contexts...) && !present[f.Key] {
				out = append(out, metaDiag(f.Key, SeverityError, fmt.Sprintf("%s is required.", labelOf(f))))
			}
		}
		return out
	}
}

func labelOf(f MetaField) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Key
}

func metaDiag(key string, sev Severity, msg string) Diagnostic {
	return Diagnostic{Severity: sev, Source: MetaDiagnosticSource, MetaKey: key, Message: msg}
}

func cloneMetaSchema(s MetaSchema) MetaSchema {
	out := MetaSchema{Fields: make([]MetaField, len(s.Fields))}
	copy(out.Fields, s.Fields)
	return out
}

// metaEmpty reports a value that counts as not filled in.
func metaEmpty(v MetaValue) bool {
	switch v.Kind {
	case MetaNull:
		return true
	case MetaString:
		return strings.TrimSpace(v.Str) == ""
	case MetaList:
		return len(v.Items) == 0
	case MetaMap:
		return len(v.Pairs) == 0
	}
	return false
}

// metaScalar is the text of a scalar value, "" and false for a list or map.
func metaScalar(v MetaValue) (string, bool) {
	switch v.Kind {
	case MetaString, MetaDate:
		return v.Str, true
	case MetaNumber:
		return strconv.FormatFloat(v.Num, 'f', -1, 64), true
	case MetaBool:
		return strconv.FormatBool(v.Bool), true
	}
	return "", false
}

// checkMetaValue returns a message when v does not fit f's type, or "".
// An empty value is the required check's business, not this one's.
func checkMetaValue(f MetaField, v MetaValue) string {
	if v.Kind == MetaNull || f.Type == MetaFieldRecord {
		return ""
	}
	switch f.Type {
	case MetaFieldText, MetaFieldLongText, MetaFieldPerson:
		switch v.Kind {
		case MetaString, MetaNumber, MetaBool, MetaDate: // bare scalars are warned about by the caller
		default:
			return "should be text, not a " + kindName(v.Kind) + "."
		}
	case MetaFieldNumber:
		if v.Kind != MetaNumber {
			return "should be a number."
		}
	case MetaFieldSwitch:
		if v.Kind != MetaBool {
			return "should be true or false."
		}
	case MetaFieldDate:
		if v.Kind != MetaDate {
			return "should be a date such as 2026-03-01."
		}
	case MetaFieldTags:
		if v.Kind == MetaString {
			return ""
		}
		if v.Kind != MetaList {
			return "should be a list."
		}
		for _, it := range v.Items {
			if _, ok := metaScalar(it); !ok {
				return "should be a flat list of words or names."
			}
		}
	case MetaFieldChoice:
		s, ok := metaScalar(v)
		if !ok {
			return "should be one of the listed choices."
		}
		for _, c := range f.Choices {
			if c.Value == s {
				return ""
			}
		}
		var opts []string
		for _, c := range f.Choices {
			opts = append(opts, c.Value)
		}
		return fmt.Sprintf("%q isn't one of the choices (%s).", s, strings.Join(opts, ", "))
	}
	return ""
}

func kindName(k MetaKind) string {
	switch k {
	case MetaNumber:
		return "a number"
	case MetaBool:
		return "true or false"
	case MetaDate:
		return "a date"
	case MetaList:
		return "list"
	case MetaMap:
		return "group of settings"
	}
	return "a value"
}

// caseTypoDiagnostic builds the warning for a key that differs from its
// defined spelling only by letter case, with a fix that renames it in place.
func caseTypoDiagnostic(f MetaField, actual, spelling string, m *Meta) Diagnostic {
	d := metaDiag(f.Key, SeverityWarning,
		fmt.Sprintf("%q should be written %q. Keys are case sensitive, so this one may be ignored.", actual, spelling))
	if _, clash := m.Get(spelling); !clash {
		d.Fixes = []Fix{{
			Label: fmt.Sprintf("Rename to %q", spelling),
			Apply: func(e *Editor) { renameMetaKey(e, actual, spelling) },
		}}
	}
	return d
}

// renameMetaKey renames a top-level key in one op, keeping its place, value
// and comments. A key written with quotes is renamed by removing and setting
// instead, which moves it to the end.
func renameMetaKey(e *Editor, from, to string) {
	m := e.Meta()
	if !m.Valid() || m.find(from) < 0 || m.find(to) >= 0 {
		return
	}
	var b strings.Builder
	renamed := false
	for _, s := range m.segs {
		if s.key == from && strings.HasPrefix(s.raw, from+":") {
			b.WriteString(to + s.raw[len(from):])
			renamed = true
			continue
		}
		b.WriteString(s.raw)
	}
	if renamed {
		e.SetMetaText(b.String())
		return
	}
	v, _ := m.Get(from)
	if e.RemoveMetaKey(from) {
		e.SetMetaValue(to, v)
	}
}

func isTextType(t MetaFieldType) bool {
	return t == MetaFieldText || t == MetaFieldLongText || t == MetaFieldPerson
}

// unquotedScalarDiagnostic warns that a text field was written as a bare
// number, bool or date, which YAML reads as that type (1.10 reads as 1.1).
// The fix quotes the value exactly as written in the source.
func unquotedScalarDiagnostic(f MetaField, key string, v MetaValue, m *Meta) Diagnostic {
	lex, ok := m.Lexeme(key)
	if !ok {
		s, _ := metaScalar(v)
		lex = s
	}
	msg := fmt.Sprintf("%s: unquoted, %s is read as %s, not text.", f.Label, lex, kindName(v.Kind))
	if v.Kind == MetaNumber {
		if s, _ := metaScalar(v); s != lex {
			msg = fmt.Sprintf("%s: unquoted, %s reads as %s, not as the text you wrote.", f.Label, lex, s)
		}
	}
	d := metaDiag(f.Key, SeverityWarning, msg)
	if _, _, ok := m.valueSpan(key); ok {
		d.Fixes = []Fix{{
			Label: fmt.Sprintf("Quote as %s", quoteYAML(lex)),
			Apply: func(e *Editor) { quoteMetaValue(e, key) },
		}}
	}
	return d
}

// quoteMetaValue wraps the key's scalar in quotes, keeping its source text and
// any trailing comment.
func quoteMetaValue(e *Editor, key string) {
	m := e.Meta()
	if !m.Valid() {
		return
	}
	var b strings.Builder
	done := false
	for _, s := range m.segs {
		if s.key == key && !done {
			if a, z, ok := m.valueSpan(key); ok {
				b.WriteString(s.raw[:a] + quoteYAML(s.raw[a:z]) + s.raw[z:])
				done = true
				continue
			}
		}
		b.WriteString(s.raw)
	}
	if done {
		e.SetMetaText(b.String())
	}
}
