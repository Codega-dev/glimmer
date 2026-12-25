package predicate

import (
	"strconv"
	"strings"
	"unicode"
)

// ExprError is one typed-expression problem with byte offsets.
type ExprError struct {
	Start   int
	End     int
	Msg     string
	Suggest string
}

// ParseExpr parses typed expression text into a Node.
func ParseExpr(src string, s Schema) (Node, []ExprError) {
	p := &exprParser{src: src, schema: s}
	n, errs := p.parseOr()
	if len(errs) > 0 {
		return Node{}, errs
	}
	return n, nil
}

// FormatExpr renders a Node as typed expression text.
func FormatExpr(n Node) string {
	switch n.Op {
	case OpAnd:
		parts := make([]string, len(n.Args))
		for i, a := range n.Args {
			parts[i] = FormatExpr(a)
		}
		return strings.Join(parts, " AND ")
	case OpOr:
		parts := make([]string, len(n.Args))
		for i, a := range n.Args {
			parts[i] = FormatExpr(a)
		}
		return strings.Join(parts, " OR ")
	case OpNot:
		if inner, ok := AsNone(n); ok {
			parts := make([]string, len(inner))
			for i, a := range inner {
				parts[i] = FormatExpr(a)
			}
			return "NOT (" + strings.Join(parts, " OR ") + ")"
		}
		if n.Arg != nil {
			return "NOT (" + FormatExpr(*n.Arg) + ")"
		}
		return "NOT ()"
	default:
		return formatLeaf(n)
	}
}

func formatLeaf(n Node) string {
	ref := n.Ref
	v := exprVal(n.Val)
	if n.ValRef != "" {
		v = "@" + n.ValRef
	}
	switch n.Op {
	case OpEq:
		return ref + ":" + v
	case OpNe:
		return ref + "!:" + v
	case OpContains:
		return ref + ":~" + v
	case OpStartsWith:
		return ref + ":^" + v
	case OpGt:
		return ref + ">" + v
	case OpLt:
		return ref + "<" + v
	case OpGte:
		return ref + ">=" + v
	case OpLte:
		return ref + "<=" + v
	case OpIn:
		parts := make([]string, len(toSlice(n.Val)))
		for i, v := range toSlice(n.Val) {
			parts[i] = exprVal(v)
		}
		return ref + ":" + strings.Join(parts, ",")
	case OpNotIn:
		parts := make([]string, len(toSlice(n.Val)))
		for i, v := range toSlice(n.Val) {
			parts[i] = exprVal(v)
		}
		return ref + "!:" + strings.Join(parts, ",")
	case OpNotEmpty:
		return ref + ":*"
	case OpEmpty:
		return ref + ":-"
	case OpBefore:
		return ref + "<" + v
	case OpAfter:
		return ref + ">" + v
	case OpRegex:
		return ref + ":~" + v
	default:
		return ref + ":" + v
	}
}

func exprVal(v any) string {
	if ref, ok := ValueRef(v); ok {
		return "@" + ref
	}
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		if strings.HasPrefix(t, "@") {
			return strconv.Quote(t)
		}
		if strings.ContainsAny(t, " ,():") {
			return strconv.Quote(t)
		}
		return t
	default:
		return normStr(v)
	}
}

// exprValueToken reads one value token from ParseExpr: an unquoted
// "@ref" is a ref value; a quoted "@ref" (and any other token) is a
// literal string.
func exprValueToken(s string) any {
	if strings.HasPrefix(s, "@") && len(s) > 1 {
		return RefValue(s[1:])
	}
	return strings.Trim(s, `"`)
}

// CompleteAt returns fields matching the token at pos.
func CompleteAt(src string, pos int, s Schema) []Field {
	if s == nil || pos < 0 || pos > len(src) {
		return nil
	}
	frag := src[:pos]
	end := strings.LastIndexAny(frag, " (,")
	start := 0
	if end >= 0 {
		start = end + 1
	}
	token := frag[start:]
	token = strings.TrimLeft(token, " ")
	var out []Field
	for _, f := range s.Fields() {
		if token == "" || strings.HasPrefix(strings.ToLower(f.Ref), strings.ToLower(token)) {
			out = append(out, f)
		}
	}
	return out
}

type exprParser struct {
	src    string
	pos    int
	schema Schema
}

func (p *exprParser) parseOr() (Node, []ExprError) {
	left, errs := p.parseAnd()
	if len(errs) > 0 {
		return Node{}, errs
	}
	for {
		if !p.consumeWord("OR") {
			return left, nil
		}
		right, errs := p.parseAnd()
		if len(errs) > 0 {
			return Node{}, errs
		}
		left = Node{Op: OpOr, Args: []Node{left, right}}
	}
}

func (p *exprParser) parseAnd() (Node, []ExprError) {
	left, errs := p.parsePrimary()
	if len(errs) > 0 {
		return Node{}, errs
	}
	for {
		if !p.consumeWord("AND") {
			return left, nil
		}
		right, errs := p.parsePrimary()
		if len(errs) > 0 {
			return Node{}, errs
		}
		if left.Op == OpAnd {
			left.Args = append(left.Args, right)
		} else {
			left = Node{Op: OpAnd, Args: []Node{left, right}}
		}
	}
}

func (p *exprParser) parsePrimary() (Node, []ExprError) {
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == '(' {
		p.pos++
		n, errs := p.parseOr()
		if len(errs) > 0 {
			return Node{}, errs
		}
		p.skipSpace()
		if p.pos < len(p.src) && p.src[p.pos] == ')' {
			p.pos++
		}
		return n, nil
	}
	return p.parseLeaf()
}

func (p *exprParser) parseLeaf() (Node, []ExprError) {
	p.skipSpace()
	start := p.pos
	for p.pos < len(p.src) && !unicode.IsSpace(rune(p.src[p.pos])) && p.src[p.pos] != '(' && p.src[p.pos] != ')' {
		p.pos++
	}
	token := p.src[start:p.pos]
	if token == "" {
		return Node{}, []ExprError{{Start: start, End: start, Msg: "expected condition"}}
	}
	n, err := parseLeafToken(token, p.schema)
	if err != nil {
		err.Start += start
		err.End += start
		return Node{}, []ExprError{*err}
	}
	return n, nil
}

func parseLeafToken(token string, s Schema) (Node, *ExprError) {
	findSep := func() (ref, rest string, neg bool, sep string) {
		for i := 0; i < len(token); i++ {
			c := token[i]
			if c == '>' || c == '<' {
				neg = false
				if i+1 < len(token) && token[i+1] == '=' {
					return token[:i], token[i+2:], false, string([]byte{c, '='})
				}
				return token[:i], token[i+1:], false, string([]byte{c})
			}
			if c == ':' {
				if i > 0 && token[i-1] == '!' {
					return token[:i-1], token[i+1:], true, ":"
				}
				return token[:i], token[i+1:], false, ":"
			}
		}
		return "", "", false, ""
	}
	ref, rest, neg, sep := findSep()
	if sep == "" {
		return Node{}, &ExprError{Start: 0, End: len(token), Msg: "expected field:value"}
	}
	if s != nil {
		if _, ok := s.Field(ref); !ok {
			return Node{}, &ExprError{Start: 0, End: len(ref), Msg: "no field " + ref, Suggest: nearestField(ref, s)}
		}
	}
	switch sep {
	case ">", "<", ">=", "<=":
		op := map[string]string{">": OpGt, "<": OpLt, ">=": OpGte, "<=": OpLte}[sep]
		if rest == "" {
			return Node{}, &ExprError{Start: len(token), End: len(token), Msg: "expected number"}
		}
		if strings.HasPrefix(rest, "@") {
			vr := strings.TrimPrefix(rest, "@")
			if vr == "" {
				return Node{}, &ExprError{Start: len(token), End: len(token), Msg: "expected field"}
			}
			if s != nil {
				if _, ok := s.Field(vr); !ok {
					return Node{}, &ExprError{Start: len(ref) + len(sep), End: len(token), Msg: "no field " + vr, Suggest: nearestField(vr, s)}
				}
			}
			if s != nil {
				if f, ok := s.Field(vr); ok && f.AsValue {
					return Node{Op: op, Ref: ref, Val: RefValue(vr)}, nil
				}
			}
			return Node{Op: op, Ref: ref, ValRef: vr}, nil
		}
		if v := exprValueToken(rest); v != nil {
			return Node{Op: op, Ref: ref, Val: v}, nil
		}
		return Node{Op: op, Ref: ref, Val: rest}, nil
	default:
		if rest == "*" {
			return Node{Op: OpNotEmpty, Ref: ref}, nil
		}
		if rest == "-" {
			return Node{Op: OpEmpty, Ref: ref}, nil
		}
		if strings.HasPrefix(rest, "~") {
			inner := strings.TrimPrefix(rest, "~")
			if strings.HasPrefix(inner, "@") {
				vr := strings.TrimPrefix(inner, "@")
				if vr == "" {
					return Node{}, &ExprError{Start: len(token), End: len(token), Msg: "expected field"}
				}
				if s != nil {
					if _, ok := s.Field(vr); !ok {
						return Node{}, &ExprError{Start: len(ref) + 2, End: len(token), Msg: "no field " + vr, Suggest: nearestField(vr, s)}
					}
				}
				if s != nil {
					if f, ok := s.Field(vr); ok && f.AsValue {
						return Node{Op: OpContains, Ref: ref, Val: RefValue(vr)}, nil
					}
				}
				return Node{Op: OpContains, Ref: ref, ValRef: vr}, nil
			}
			return Node{Op: OpContains, Ref: ref, Val: exprValueToken(inner)}, nil
		}
		if strings.HasPrefix(rest, "^") {
			inner := strings.TrimPrefix(rest, "^")
			if strings.HasPrefix(inner, "@") {
				vr := strings.TrimPrefix(inner, "@")
				if vr == "" {
					return Node{}, &ExprError{Start: len(token), End: len(token), Msg: "expected field"}
				}
				if s != nil {
					if _, ok := s.Field(vr); !ok {
						return Node{}, &ExprError{Start: len(ref) + 2, End: len(token), Msg: "no field " + vr, Suggest: nearestField(vr, s)}
					}
				}
				if s != nil {
					if f, ok := s.Field(vr); ok && f.AsValue {
						return Node{Op: OpStartsWith, Ref: ref, Val: RefValue(vr)}, nil
					}
				}
				return Node{Op: OpStartsWith, Ref: ref, ValRef: vr}, nil
			}
			return Node{Op: OpStartsWith, Ref: ref, Val: exprValueToken(inner)}, nil
		}
		if strings.HasPrefix(rest, "@") {
			vr := strings.TrimPrefix(rest, "@")
			if vr == "" {
				return Node{}, &ExprError{Start: len(token), End: len(token), Msg: "expected field"}
			}
			if s != nil {
				if _, ok := s.Field(vr); !ok {
					return Node{}, &ExprError{Start: len(ref) + 1, End: len(token), Msg: "no field " + vr, Suggest: nearestField(vr, s)}
				}
			}
			if s != nil {
				if f, ok := s.Field(vr); ok && f.AsValue {
					if neg {
						return Node{Op: OpNe, Ref: ref, Val: RefValue(vr)}, nil
					}
					return Node{Op: OpEq, Ref: ref, Val: RefValue(vr)}, nil
				}
			}
			if neg {
				return Node{Op: OpNe, Ref: ref, ValRef: vr}, nil
			}
			return Node{Op: OpEq, Ref: ref, ValRef: vr}, nil
		}
		if strings.Contains(rest, ",") {
			parts := strings.Split(rest, ",")
			vals := make([]any, len(parts))
			for i, q := range parts {
				vals[i] = exprValueToken(q)
			}
			if neg {
				return Node{Op: OpNotIn, Ref: ref, Val: vals}, nil
			}
			return Node{Op: OpIn, Ref: ref, Val: vals}, nil
		}
		if neg {
			return Node{Op: OpNe, Ref: ref, Val: exprValueToken(rest)}, nil
		}
		return Node{Op: OpEq, Ref: ref, Val: exprValueToken(rest)}, nil
	}
}

func nearestField(ref string, s Schema) string {
	best, bestD := "", 3
	for _, f := range s.Fields() {
		if d := editDist(ref, f.Ref); d < bestD {
			best, bestD = f.Ref, d
		}
	}
	return best
}

func editDist(a, b string) int {
	la, lb := len(a), len(b)
	dp := make([][]int, la+1)
	for i := range dp {
		dp[i] = make([]int, lb+1)
		dp[i][0] = i
	}
	for j := range dp[0] {
		dp[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			dp[i][j] = min(dp[i-1][j]+1, dp[i][j-1]+1, dp[i-1][j-1]+cost)
		}
	}
	return dp[la][lb]
}

func (p *exprParser) skipSpace() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

func (p *exprParser) consumeWord(w string) bool {
	save := p.pos
	p.skipSpace()
	if strings.HasPrefix(strings.ToUpper(p.src[p.pos:]), w) {
		end := p.pos + len(w)
		if end == len(p.src) || unicode.IsSpace(rune(p.src[end])) || p.src[end] == '(' {
			p.pos = end
			return true
		}
	}
	p.pos = save
	return false
}
