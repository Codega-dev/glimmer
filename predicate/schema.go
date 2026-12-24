package predicate

// Kind names the value family a field compares. The kind decides which
// operators the picker offers and which value editor opens.
type Kind int

const (
	KindText Kind = iota
	KindNumber
	KindChoice
	KindDate
	KindFlag
)

// Option is one choosable value for a KindChoice field.
type Option struct {
	Value string
	Label string
	// Icon is the option's leading icon name; empty for none.
	Icon string
	// Tone is the option's status tone as its wire word ("" neutral, "info",
	// "success", "warning", "error", "primary"). A word, not a type, so
	// predicate stays a leaf package.
	Tone string
	// Chip asks the editor to draw the option as a status chip.
	Chip bool
}

// Field describes one comparable ref in a Schema.
type Field struct {
	Ref     string
	Label   string
	Kind    Kind
	Options []Option
	Group   string
	// AsValue reports whether this field may stand on the value side of
	// another field's comparison (a ref value naming this field).
	AsValue bool
}

// Schema answers what can be compared here. Every surface shares one.
//
// **invariant:** Fields is stable for one edit session; Field reports
// true exactly for refs in Fields; nil means any ref is acceptable.
type Schema interface {
	Fields() []Field
	Field(ref string) (Field, bool)
}

// SliceSchema is a static Schema for tests and fixed sets.
//
// **invariant:** fields are stable for one edit session; Field reports
// true exactly for refs in Fields; nil Schema means any ref is accepted.
type SliceSchema []Field

// Fields returns the static field list.
func (s SliceSchema) Fields() []Field { return []Field(s) }

// Field returns the field for ref.
func (s SliceSchema) Field(ref string) (Field, bool) {
	for _, f := range s {
		if f.Ref == ref {
			return f, true
		}
	}
	return Field{}, false
}

// OpsFor returns canonical op words for kind in display order.
func OpsFor(k Kind) []string {
	switch k {
	case KindNumber:
		return []string{OpEq, OpNe, OpGt, OpGte, OpLt, OpLte, OpEmpty, OpNotEmpty}
	case KindChoice:
		return []string{OpEq, OpNe, OpIn, OpNotIn, OpEmpty, OpNotEmpty}
	case KindDate:
		return []string{OpEq, OpNe, OpBefore, OpAfter, OpEmpty, OpNotEmpty}
	case KindFlag:
		return []string{OpEq, OpNe, OpEmpty, OpNotEmpty}
	default:
		return []string{OpEq, OpNe, OpContains, OpStartsWith, OpIn, OpNotIn, OpEmpty, OpNotEmpty}
	}
}

// ValidRef adapts a Schema to Parse validation so picker and parser agree.
func ValidRef(s Schema) func(string) bool {
	if s == nil {
		return nil
	}
	return func(ref string) bool {
		_, ok := s.Field(ref)
		return ok
	}
}

// KindIconName returns the theme icon name for a kind. Names resolve
// through theme.Active().Icons; every name here ships in the material
// set (numbers was added for KindNumber).
func KindIconName(k Kind) string {
	switch k {
	case KindNumber:
		return "numbers"
	case KindChoice:
		return "check_box"
	case KindDate:
		return "calendar_today"
	case KindFlag:
		return "flag"
	default:
		return "title"
	}
}
