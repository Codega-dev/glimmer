package action

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
)

// Action declares one named action: what surfaces list and what handlers run.
// Pure data; glimmer never defines one itself.
type Action struct {
	// ID names the action (e.g. "file.save"). Unique per Registry.
	ID string
	// Label is the human-facing name a menu or palette shows.
	Label string
	// Icon is a semantic icon name resolved through theme.IconProvider.
	Icon string
	// Doc is a one-line explanation for tooltips and palettes.
	Doc string
	// Params lists the action's parameters in binding order.
	Params []Param
}

// Param declares one named parameter of an Action.
type Param struct {
	// Name is the parameter's identity; unique within its Action.
	Name string
	// Label is the human-facing name a surface shows. Empty means use Name.
	Label string
	// Type is the editor hint. Only FieldString, FieldBool, FieldInt,
	// FieldFloat and FieldEnum are accepted; Declare rejects any other.
	Type catalog.FieldType
	// Required reports whether the parameter must have a value to run.
	Required bool
	// Doc is a one-line explanation for tooltips.
	Doc string
	// Options lists the choices for a FieldEnum parameter whose values
	// are known only at run time. Nil means no dynamic choices.
	Options func() []catalog.FieldOption
}

// Result is the outcome of one action run: the one line a surface may show.
type Result struct {
	Message string
}

// Handler binds an action id at one scope.
type Handler struct {
	// Run executes the action. It runs on the UI goroutine and must not
	// block; a handler that starts slow work returns at once.
	Run func(ctx context.Context, args Args) (Result, error)
	// Enabled reports whether the handler currently applies. Nil means
	// enabled. A handler whose Enabled returns false is skipped and
	// resolution continues up the parent chain.
	Enabled func() bool
}

// UnresolvedError reports a Run for an id no handler or fallback answered.
//
// **invariant:** ID names the id that failed to resolve.
type UnresolvedError struct {
	ID string
}

// Error returns the unresolved-action message.
func (e UnresolvedError) Error() string {
	return fmt.Sprintf("action: unresolved %q", e.ID)
}

// Args holds the values for one run, in declaration order and by name.
//
// **invariant:** names and values stay parallel; byName maps every name in
// names to its index in values.
type Args struct {
	names  []string
	values []any
	byName map[string]int
}

// EmptyArgs returns the zero Args: no parameters, usable for actions that
// take no arguments and for undeclared ids handled by a fallback.
func EmptyArgs() Args {
	return Args{}
}

// Len returns the number of values present.
func (a Args) Len() int { return len(a.values) }

// Name returns the parameter name at position i.
func (a Args) Name(i int) (string, bool) {
	if i < 0 || i >= len(a.names) {
		return "", false
	}
	return a.names[i], true
}

// At returns the value at position i. This is the positional reader a
// fallback uses when the id is undeclared and has no names.
func (a Args) At(i int) (any, bool) {
	if i < 0 || i >= len(a.values) {
		return nil, false
	}
	return a.values[i], true
}

// Value returns the raw value for a named parameter.
func (a Args) Value(name string) (any, bool) {
	if a.byName == nil {
		return nil, false
	}
	i, ok := a.byName[name]
	if !ok || i >= len(a.values) {
		return nil, false
	}
	return a.values[i], true
}

// String reads a FieldString (or string-valued FieldEnum) parameter.
func (a Args) String(name string) (string, bool) {
	v, ok := a.Value(name)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// Bool reads a FieldBool parameter.
func (a Args) Bool(name string) (bool, bool) {
	v, ok := a.Value(name)
	if !ok {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

// Int reads a FieldInt parameter.
func (a Args) Int(name string) (int, bool) {
	v, ok := a.Value(name)
	if !ok {
		return 0, false
	}
	n, ok := v.(int)
	return n, ok
}

// Float reads a FieldFloat parameter.
func (a Args) Float(name string) (float64, bool) {
	v, ok := a.Value(name)
	if !ok {
		return 0, false
	}
	f, ok := v.(float64)
	return f, ok
}

// NewArgs builds the Args for Action a from a name→value map. Values bind
// by name; the result holds them in the Action's declaration order. A
// missing required parameter, an unknown name, or a value of the wrong Go
// type for its FieldType is an error naming the parameter. A nil map means
// no values (valid when nothing is required).
func NewArgs(a Action, values map[string]any) (Args, error) {
	for name := range values {
		found := false
		for _, p := range a.Params {
			if p.Name == name {
				found = true
				break
			}
		}
		if !found {
			return Args{}, fmt.Errorf("action: param %q: unknown parameter", name)
		}
	}
	out := Args{byName: map[string]int{}}
	for _, p := range a.Params {
		v, present := values[p.Name]
		if !present {
			if p.Required {
				return Args{}, fmt.Errorf("action: param %q: missing required value", p.Name)
			}
			continue
		}
		checked, err := checkValue(p, v)
		if err != nil {
			return Args{}, err
		}
		out.byName[p.Name] = len(out.names)
		out.names = append(out.names, p.Name)
		out.values = append(out.values, checked)
	}
	return out, nil
}

// checkValue validates one value against its Param declaration, converting
// numeric widths to the Args canonical forms (int, float64).
func checkValue(p Param, v any) (any, error) {
	switch p.Type {
	case catalog.FieldString:
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("action: param %q: want string", p.Name)
		}
		return s, nil
	case catalog.FieldBool:
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("action: param %q: want bool", p.Name)
		}
		return b, nil
	case catalog.FieldInt:
		switch n := v.(type) {
		case int:
			return n, nil
		case int8:
			return int(n), nil
		case int16:
			return int(n), nil
		case int32:
			return int(n), nil
		case int64:
			return int(n), nil
		case uint:
			return int(n), nil
		case uint8:
			return int(n), nil
		case uint16:
			return int(n), nil
		case uint32:
			return int(n), nil
		case uint64:
			return int(n), nil
		default:
			return nil, fmt.Errorf("action: param %q: want int", p.Name)
		}
	case catalog.FieldFloat:
		switch f := v.(type) {
		case float64:
			return f, nil
		case float32:
			return float64(f), nil
		default:
			return nil, fmt.Errorf("action: param %q: want float", p.Name)
		}
	case catalog.FieldEnum:
		if p.Options != nil {
			opts := p.Options()
			if len(opts) > 0 {
				for _, o := range opts {
					if valuesEqual(o.Value, v) {
						return o.Value, nil
					}
					if s, ok := v.(string); ok && o.Label == s {
						return o.Value, nil
					}
				}
				return nil, fmt.Errorf("action: param %q: invalid enum value %v", p.Name, v)
			}
		}
		return v, nil
	default:
		return nil, fmt.Errorf("action: param %q: unsupported type", p.Name)
	}
}

// valuesEqual compares two enum values without reflection: comparable
// values compare directly; anything else only matches an identical label
// handled by the caller.
func valuesEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	switch av := a.(type) {
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case int:
		return intEqual(av, b)
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	default:
		return false
	}
}

// intEqual reports whether b holds the same integer as av.
func intEqual(av int, b any) bool {
	switch bv := b.(type) {
	case int:
		return av == bv
	case int8:
		return av == int(bv)
	case int16:
		return av == int(bv)
	case int32:
		return av == int(bv)
	case int64:
		return av == int(bv)
	case uint:
		return av == int(bv)
	case uint8:
		return av == int(bv)
	case uint16:
		return av == int(bv)
	case uint32:
		return av == int(bv)
	case uint64:
		return av == int(bv)
	default:
		return false
	}
}

// ParseArgs builds the Args for Action a from a typed command line. Values
// bind to parameters in order. A double- or single-quoted value may contain
// spaces. When the last parameter is a FieldString it takes the rest of the
// line. A missing required value or an unparsable number is an error naming
// the parameter.
func ParseArgs(a Action, text string) (Args, error) {
	toks, err := splitArgs(text)
	if err != nil {
		return Args{}, err
	}
	if len(a.Params) == 0 {
		if len(toks) > 0 {
			return Args{}, fmt.Errorf("action: %q takes no arguments", a.ID)
		}
		return EmptyArgs(), nil
	}
	values := map[string]any{}
	idx := 0
	for i, p := range a.Params {
		isLast := i == len(a.Params)-1
		if isLast && p.Type == catalog.FieldString && idx < len(toks) {
			values[p.Name] = strings.Join(toks[idx:], " ")
			idx = len(toks)
			break
		}
		if idx >= len(toks) {
			continue
		}
		tok := toks[idx]
		idx++
		switch p.Type {
		case catalog.FieldString:
			values[p.Name] = tok
		case catalog.FieldBool:
			b, err := strconv.ParseBool(tok)
			if err != nil {
				return Args{}, fmt.Errorf("action: param %q: invalid bool %q", p.Name, tok)
			}
			values[p.Name] = b
		case catalog.FieldInt:
			n, err := strconv.Atoi(tok)
			if err != nil {
				return Args{}, fmt.Errorf("action: param %q: invalid int %q", p.Name, tok)
			}
			values[p.Name] = n
		case catalog.FieldFloat:
			f, err := strconv.ParseFloat(tok, 64)
			if err != nil {
				return Args{}, fmt.Errorf("action: param %q: invalid float %q", p.Name, tok)
			}
			values[p.Name] = f
		case catalog.FieldEnum:
			v, err := parseEnum(p, tok)
			if err != nil {
				return Args{}, err
			}
			values[p.Name] = v
		default:
			return Args{}, fmt.Errorf("action: param %q: unsupported type", p.Name)
		}
	}
	if idx < len(toks) {
		return Args{}, fmt.Errorf("action: %q takes %d arguments", a.ID, len(a.Params))
	}
	return NewArgs(a, values)
}

// parseEnum resolves one command-line token against a FieldEnum's options.
// A token matching an option label (or a string option value) yields that
// option's value; with no options the raw token is kept.
func parseEnum(p Param, tok string) (any, error) {
	if p.Options != nil {
		opts := p.Options()
		for _, o := range opts {
			if o.Label == tok {
				return o.Value, nil
			}
		}
		for _, o := range opts {
			if s, ok := o.Value.(string); ok && s == tok {
				return o.Value, nil
			}
		}
		if len(opts) > 0 {
			return nil, fmt.Errorf("action: param %q: invalid enum value %q", p.Name, tok)
		}
	}
	return tok, nil
}

// splitArgs splits a command line into tokens. Double- or single-quoted
// spans stay one token; an unclosed quote is an error.
func splitArgs(text string) ([]string, error) {
	var toks []string
	var cur strings.Builder
	inQuote := byte(0)
	escaped := false
	hasCur := false
	flush := func() {
		if hasCur {
			toks = append(toks, cur.String())
			cur.Reset()
			hasCur = false
		}
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		if escaped {
			cur.WriteByte(c)
			hasCur = true
			escaped = false
			continue
		}
		if inQuote != 0 {
			if c == '\\' {
				escaped = true
				continue
			}
			if c == inQuote {
				inQuote = 0
				continue
			}
			cur.WriteByte(c)
			hasCur = true
			continue
		}
		switch {
		case c == '"' || c == '\'':
			inQuote = c
			hasCur = true
		case c == ' ' || c == '\t' || c == '\n':
			flush()
		default:
			cur.WriteByte(c)
			hasCur = true
		}
	}
	if escaped {
		cur.WriteByte('\\')
		flush()
		return toks, nil
	}
	if inQuote != 0 {
		return nil, fmt.Errorf("action: unclosed quote")
	}
	flush()
	return toks, nil
}
