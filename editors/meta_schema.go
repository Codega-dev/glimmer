package editors

import (
	"encoding/json"
	"fmt"
	"strings"
)

// MetaFieldType is the kind of value a MetaField holds. The names are the
// JSON a host serves.
type MetaFieldType string

// The MetaFieldType values.
const (
	MetaFieldText     MetaFieldType = "text"
	MetaFieldLongText MetaFieldType = "longtext"
	MetaFieldNumber   MetaFieldType = "number"
	MetaFieldSwitch   MetaFieldType = "switch"
	MetaFieldDate     MetaFieldType = "date"
	MetaFieldPerson   MetaFieldType = "person"
	MetaFieldTags     MetaFieldType = "tags"
	MetaFieldChoice   MetaFieldType = "choice"
	// MetaFieldRecord is a read-only record the host writes (for example a
	// signature log): any value shape, never type-checked, never edited.
	MetaFieldRecord MetaFieldType = "record"
)

// valid reports whether t is one of the defined types.
func (t MetaFieldType) valid() bool {
	switch t {
	case MetaFieldText, MetaFieldLongText, MetaFieldNumber, MetaFieldSwitch, MetaFieldDate,
		MetaFieldPerson, MetaFieldTags, MetaFieldChoice, MetaFieldRecord:
		return true
	}
	return false
}

// MetaStandard names one of the eight well-known slots glimmer itself
// understands. The value is also the slot's own key: a document with no
// schema field claiming a slot still has its meaning under that key.
type MetaStandard string

// The well-known slots and their keys.
const (
	MetaTitle       MetaStandard = "title"
	MetaDescription MetaStandard = "description"
	MetaLanguage    MetaStandard = "language"
	MetaAuthors     MetaStandard = "authors"
	MetaCreated     MetaStandard = "created"
	MetaModified    MetaStandard = "modified"
	MetaTags        MetaStandard = "tags"
	MetaVersion     MetaStandard = "version"
)

var metaStandards = []MetaStandard{
	MetaTitle, MetaDescription, MetaLanguage, MetaAuthors, MetaCreated, MetaModified, MetaTags, MetaVersion,
}

// MetaExportFlag says whether a field may leave the document in an export.
type MetaExportFlag string

// The MetaExportFlag values. The zero value exports by the default policy.
const (
	MetaExportDefault  MetaExportFlag = ""
	MetaExportInternal MetaExportFlag = "internal"
)

// MetaChoice is one option of a choice field (pure data).
type MetaChoice struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

// MetaField describes one metadata key a host knows about (pure data). The
// host serves a MetaSchema as JSON; glimmer reads it and knows nothing about
// the host's domain. A key the schema does not define is allowed and passes
// through untouched.
type MetaField struct {
	Key         string            `json:"key"`
	Aliases     []string          `json:"aliases,omitempty"` // other spellings of the key; the panel writes whichever the file already uses
	Label       string            `json:"label"`
	Help        string            `json:"help,omitempty"`
	ContextHelp map[string]string `json:"context_help,omitempty"` // help per page context, e.g. "folder"
	Placeholder string            `json:"placeholder,omitempty"`
	Type        MetaFieldType     `json:"type"`
	Choices     []MetaChoice      `json:"choices,omitempty"` // choice only
	Required    bool              `json:"required,omitempty"`
	ReadOnly    bool              `json:"read_only,omitempty"`  // shown, never editable
	YAMLOnly    bool              `json:"yaml_only,omitempty"`  // no form control; still named and known for export
	AppliesTo   []string          `json:"applies_to,omitempty"` // page contexts; empty means all
	Group       string            `json:"group,omitempty"`      // feature group; a host shows it only where the feature is in use
	DefaultOn   bool              `json:"default_on,omitempty"` // switch: value when the key is absent
	Invert      bool              `json:"invert,omitempty"`     // switch: the control shows the opposite of the value
	Wide        bool              `json:"wide,omitempty"`       // spans both form columns
	Summary     bool              `json:"summary,omitempty"`    // appears in the collapsed header line
	Standard    MetaStandard      `json:"standard,omitempty"`   // maps this key onto a well-known slot
	Export      MetaExportFlag    `json:"export,omitempty"`
}

// MetaSchema is the set of fields a host defines (pure data). The JSON form
// is {"fields":[...]}.
type MetaSchema struct {
	Fields []MetaField `json:"fields"`
}

// ParseMetaSchema decodes a schema a host served and checks it with Check.
func ParseMetaSchema(data []byte) (MetaSchema, error) {
	var s MetaSchema
	if err := json.Unmarshal(data, &s); err != nil {
		return MetaSchema{}, fmt.Errorf("meta schema: %w", err)
	}
	if err := s.Check(); err != nil {
		return MetaSchema{}, err
	}
	return s, nil
}

// Check reports the first structural problem: an empty key, an unknown type,
// a choice field with no choices, an unknown standard slot, or a key or alias
// used twice. A schema that fails Check still works; hosts use Check to
// catch a mistake at load time.
func (s MetaSchema) Check() error {
	seen := map[string]string{}
	for _, f := range s.Fields {
		if f.Key == "" {
			return fmt.Errorf("meta schema: a field has no key")
		}
		if !f.Type.valid() {
			return fmt.Errorf("meta schema: field %q has unknown type %q", f.Key, f.Type)
		}
		if f.Type == MetaFieldChoice && len(f.Choices) == 0 {
			return fmt.Errorf("meta schema: choice field %q has no choices", f.Key)
		}
		if f.Standard != "" && !f.Standard.valid() {
			return fmt.Errorf("meta schema: field %q has unknown standard %q", f.Key, f.Standard)
		}
		for _, k := range append([]string{f.Key}, f.Aliases...) {
			if prev, dup := seen[k]; dup {
				return fmt.Errorf("meta schema: %q is used by both %q and %q", k, prev, f.Key)
			}
			seen[k] = f.Key
		}
	}
	return nil
}

func (m MetaStandard) valid() bool {
	for _, s := range metaStandards {
		if s == m {
			return true
		}
	}
	return false
}

// Field returns the field whose key or alias is exactly name.
func (s MetaSchema) Field(name string) (MetaField, bool) {
	for _, f := range s.Fields {
		if f.names(func(n string) bool { return n == name }) {
			return f, true
		}
	}
	return MetaField{}, false
}

// names reports whether match accepts the key or any alias.
func (f MetaField) names(match func(string) bool) bool {
	if match(f.Key) {
		return true
	}
	for _, a := range f.Aliases {
		if match(a) {
			return true
		}
	}
	return false
}

// AppliesIn reports whether the field applies in any of contexts. A field
// with no AppliesTo applies everywhere.
func (f MetaField) AppliesIn(contexts ...string) bool {
	if len(f.AppliesTo) == 0 {
		return true
	}
	for _, a := range f.AppliesTo {
		for _, c := range contexts {
			if a == c {
				return true
			}
		}
	}
	return false
}

// caseMatch resolves a file key that matches no field exactly but matches a
// key or alias ignoring letter case; spelling is the defined spelling.
func (s MetaSchema) caseMatch(name string, contexts []string) (f MetaField, spelling string, ok bool) {
	for _, f := range s.Fields {
		if !f.AppliesIn(contexts...) {
			continue
		}
		for _, n := range append([]string{f.Key}, f.Aliases...) {
			if n != name && strings.EqualFold(n, name) {
				return f, n, true
			}
		}
	}
	return MetaField{}, "", false
}

// StandardValue returns the value of a well-known slot. The schema field that
// claims the slot (by Standard) wins, under its key or any alias; otherwise
// the slot's own key is read. Authors and tags accept a list or a string
// split on "," and ";".
func StandardValue(meta *Meta, schema MetaSchema, slot MetaStandard) (MetaValue, bool) {
	_, v, ok := standardSource(meta, schema, slot, false)
	return v, ok
}

// standardSource finds the key supplying slot. With skipInternal a claiming
// field flagged internal is passed over.
func standardSource(meta *Meta, schema MetaSchema, slot MetaStandard, skipInternal bool) (string, MetaValue, bool) {
	if !meta.Valid() {
		return "", MetaValue{}, false
	}
	try := func(key string) (MetaValue, bool) {
		v, ok := meta.Get(key)
		if !ok || v.Kind == MetaNull {
			return MetaValue{}, false
		}
		return normalizeSlot(slot, textLexeme(meta, key, slot, v)), true
	}
	for _, f := range schema.Fields {
		if f.Standard != slot || (skipInternal && f.Export == MetaExportInternal) {
			continue
		}
		for _, k := range append([]string{f.Key}, f.Aliases...) {
			if v, ok := try(k); ok {
				return k, v, true
			}
		}
	}
	if f, ok := schema.Field(string(slot)); ok && skipInternal && f.Export == MetaExportInternal {
		return "", MetaValue{}, false
	}
	if v, ok := try(string(slot)); ok {
		return string(slot), v, true
	}
	return "", MetaValue{}, false
}

// normalizeSlot turns a string into a list for the list-valued slots.
func normalizeSlot(slot MetaStandard, v MetaValue) MetaValue {
	if (slot != MetaAuthors && slot != MetaTags) || v.Kind != MetaString {
		return v
	}
	out := MetaValue{Kind: MetaList}
	for _, part := range strings.FieldsFunc(v.Str, func(r rune) bool { return r == ',' || r == ';' }) {
		if p := strings.TrimSpace(part); p != "" {
			out.Items = append(out.Items, MetaValue{Kind: MetaString, Str: p})
		}
	}
	return out
}

// textLexeme returns a bare number, bool or date supplying a text slot as a
// string holding its source text, so 1.10 is never shown as 1.1.
func textLexeme(meta *Meta, key string, slot MetaStandard, v MetaValue) MetaValue {
	switch slot {
	case MetaTitle, MetaDescription, MetaLanguage, MetaVersion:
	default:
		return v
	}
	if v.Kind != MetaNumber && v.Kind != MetaBool && v.Kind != MetaDate {
		return v
	}
	if lex, ok := meta.Lexeme(key); ok {
		return MetaValue{Kind: MetaString, Str: lex}
	}
	return v
}
