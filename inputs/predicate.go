package inputs

import (
	"fmt"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/catalog"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The flat predicate bridge (PredicateContext, the Predicate unit, the
// capability matrix, and the filter/tree lift) is gone: one Node model,
// one RuleEditor with density variants, and the ColumnRule shim cover
// those surfaces. FilterEditor keeps its own operator list for the
// Configure Data wizard, which stays on the flat model.

// CondRule is one declarative conditional-format rule: when the predicate
// tree holds for a cell, the cell wears Style. Rules evaluate in slice
// order with first match winning; a rule with an empty tree never matches
// and SetCondRules drops it at compile (kept as data). Style follows the
// TreeCellStyle contract — every slot optional, zero keeps the uniform
// treatment — and its fills must derive from theme tokens
// (render.WithOpacity over a container role), never literals, so a theme
// edit cascades through formatting like everywhere else.
//
// The tree reads the rule column's own text for refs that name no column
// or state, and live row state for state.* refs (selected, hovered,
// disabled as "true"/"false"); refs naming another column read that
// column's text, so one rule can compare across a row.
type CondRule struct {
	// Column is the body-column index the rule reads, resolved against the
	// Tree's column slice like filters (not the header).
	Column int
	// When is the comparison tree. Refs naming a column read that column's
	// display text (cellDisplayText — a field-keyed row matches on its
	// Record value, like the funnel); state.* refs read live row state;
	// any other ref reads this rule's own column text, which is what every
	// legacy rule compared.
	When predicate.Node
	// Style is the chrome a matching cell wears, before the CellStyleFor
	// hook's per-cell override.
	Style TreeCellStyle
}

// compiledCondRule pairs a rule's column and style with its compiled
// program for the paint loop.
type compiledCondRule struct {
	col   int
	prog  *predicate.Program
	style TreeCellStyle
}

// compileCondRules prepares rules for paint, dropping empties: rules with
// an empty tree or an uncompilable one never reach the frame loop. Order
// is preserved — first match still wins.
func compileCondRules(rules []CondRule) []compiledCondRule {
	out := make([]compiledCondRule, 0, len(rules))
	for _, r := range rules {
		if nodeEmpty(r.When) {
			continue
		}
		p, err := predicate.CompileIn(r.When, time.Local)
		if err != nil {
			continue
		}
		out = append(out, compiledCondRule{col: r.Column, prog: p, style: r.Style})
	}
	return out
}

// nodeEmpty reports whether n carries no operand for its operator: value
// operators with blank values or empty lists, groups whose every child is
// empty. Presence operators are never empty. Mirrors the funnel's "empty
// filter clears" so half-built rules never paint.
func nodeEmpty(n predicate.Node) bool {
	switch n.Op {
	case predicate.OpAnd, predicate.OpOr:
		if len(n.Args) == 0 {
			return true
		}
		for _, a := range n.Args {
			if !nodeEmpty(a) {
				return false
			}
		}
		return true
	case predicate.OpNot:
		if n.Arg == nil {
			return true
		}
		return nodeEmpty(*n.Arg)
	case predicate.OpEmpty, predicate.OpNotEmpty:
		return false
	case predicate.OpIn, predicate.OpNotIn:
		switch t := n.Val.(type) {
		case nil:
			return true
		case string:
			return strings.TrimSpace(t) == ""
		case []string:
			return len(t) == 0
		case []any:
			return len(t) == 0
		default:
			return false
		}
	default:
		if n.Op == "" {
			return true
		}
		if n.ValRef != "" {
			return false
		}
		if s, ok := n.Val.(string); ok {
			return strings.TrimSpace(s) == ""
		}
		return n.Val == nil
	}
}

// overlayCellStyle layers over onto base, slot by slot: a non-zero Fill /
// Border wins, NoBorder true wins (it opts the cell out of the ring while
// keeping the fill). A zero over keeps the base — so a hook that returns
// TreeCellStyle{} for "no opinion" never erases what the rules decided.
func overlayCellStyle(base, over TreeCellStyle) TreeCellStyle {
	if over.Fill.A != 0 {
		base.Fill = over.Fill
	}
	if over.Border.A != 0 {
		base.Border = over.Border
	}
	if over.NoBorder {
		base.NoBorder = true
	}
	return base
}

// filterOpWords are the canonical persistence words for FilterOp, shared by
// variant-declared rules, query pushdown, and validity checks: one operator,
// one word, every consumer. The words are descriptive (matching FilterOpLabel
// lowercased); the overlap with the server's validate kinds (contains, oneof…)
// is deliberate. New operators extend this table alongside their const.
var filterOpWords = map[FilterOp]string{
	FilterContains:    "contains",
	FilterEquals:      "equals",
	FilterStartsWith:  "starts_with",
	FilterGreaterThan: "greater_than",
	FilterLessThan:    "less_than",
	FilterIsOneOf:     "is_one_of",
	FilterIsNotOneOf:  "is_not_one_of",
	FilterNotEquals:   "not_equals",
}

// String returns op's canonical persistence word, "" for an unknown ordinal.
func (op FilterOp) String() string { return filterOpWords[op] }

// ParseFilterOp reads a canonical word back to its operator. ok is false for
// unknown words — callers drop the rule rather than running a comparison
// they can't name.
func ParseFilterOp(word string) (FilterOp, bool) {
	for op, w := range filterOpWords {
		if w == word {
			return op, true
		}
	}
	return FilterEquals, false
}

// ChildRulesFromCatalog converts variant-declared rules to paint rules,
// resolving token fills against tk (with the rule's wash Opacity over Fill).
// Tagged palette entries never auto-evaluate and are skipped here — read
// them with ChildRuleStyle; rules with an unknown operator or an empty
// operand are dropped. It returns the paint rules plus the source indices
// it dropped, so callers report rather than silently half-dress.
func ChildRulesFromCatalog(rules []catalog.CondRule, tk theme.Tokens) (out []CondRule, dropped []int) {
	for i, r := range rules {
		if r.Tag != "" {
			continue
		}
		node, ok := catalogRuleToNode(r)
		if !ok {
			dropped = append(dropped, i)
			continue
		}
		fill := r.Fill.Resolve(tk)
		if r.Opacity > 0 {
			fill = render.WithOpacity(fill, r.Opacity)
		}
		out = append(out, CondRule{
			Column: r.Column,
			When:   node,
			Style:  TreeCellStyle{Fill: fill, Border: r.Border.Resolve(tk), NoBorder: r.NoBorder},
		})
	}
	return out, dropped
}

// catalogRuleToNode upgrades one stored rule to a predicate tree. The
// predicate leaf reads the rule column's own text (Ref ""), which is what
// the legacy matcher compared, so upgraded rules paint byte-identically;
// state words fold in as state.* leaves ANDed with the predicate. ok is
// false for unknown operators, unknown state words, and rules with
// neither operand nor states.
func catalogRuleToNode(r catalog.CondRule) (predicate.Node, bool) {
	hasPred := strings.TrimSpace(r.Value) != "" || len(r.Values) > 0
	var leaves []predicate.Node
	if hasPred {
		op, ok := predicate.Canonicalize(r.Op)
		if !ok {
			return predicate.Node{}, false
		}
		leaf := predicate.Node{Op: op, Ref: ""}
		if len(r.Values) > 0 {
			vals := make([]any, len(r.Values))
			for i, v := range r.Values {
				vals[i] = v
			}
			leaf.Val = vals
		} else {
			leaf.Val = r.Value
		}
		leaves = append(leaves, leaf)
	} else if len(r.States) == 0 {
		return predicate.Node{}, false
	}
	for _, w := range r.States {
		var ref string
		switch w {
		case "selected":
			ref = "state.selected"
		case "hovered":
			ref = "state.hovered"
		case "disabled":
			ref = "state.disabled"
		default:
			return predicate.Node{}, false
		}
		leaves = append(leaves, predicate.Node{Op: predicate.OpEq, Ref: ref, Val: "true"})
	}
	if len(leaves) == 1 {
		return leaves[0], true
	}
	return predicate.Node{Op: predicate.OpAnd, Args: leaves}, true
}

// ApplyVariantRules installs a variant's declarative conditional formatting
// on the tree: its untagged ChildRules convert and replace the CondRules
// set (host-set rules included — a variant application is a full look, not
// a merge). Tagged palette entries are left for host lookup. It returns an
// error naming dropped rule indices, or nil when every rule converted;
// paint still proceeds on the converted prefix rather than failing the
// whole application.
func (tt *Tree) ApplyVariantRules(v catalog.Variant) error {
	rules, dropped := ChildRulesFromCatalog(v.ChildRules, theme.Active().Tokens)
	tt.SetCondRules(rules)
	if len(dropped) > 0 {
		return fmt.Errorf("ApplyVariantRules %q/%q: dropped rule indices %v (unknown operator or empty operand)", v.Base, v.Name, dropped)
	}
	return nil
}

// ChildRuleStyle reads one palette entry by tag, resolving its fills
// against the live tokens on every call — theme edits cascade with no
// re-apply. Hosts that decide matches dynamically (control-driven
// thresholds, baked cell text the text matcher can't parse) paint with
// this instead of auto-evaluated rules. ok is false when no entry carries
// the tag.
func ChildRuleStyle(rules []catalog.CondRule, tag string) (TreeCellStyle, bool) {
	for _, r := range rules {
		if r.Tag != tag {
			continue
		}
		tk := theme.Active().Tokens
		fill := r.Fill.Resolve(tk)
		if r.Opacity > 0 {
			fill = render.WithOpacity(fill, r.Opacity)
		}
		return TreeCellStyle{Fill: fill, Border: r.Border.Resolve(tk), NoBorder: r.NoBorder}, true
	}
	return TreeCellStyle{}, false
}
