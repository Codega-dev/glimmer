package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ExpressionBar edits one predicate as typed text with field completion —
// the keyboard-first twin of the RuleEditor's chips. Both views parse into
// the identical tree, so chips and text never disagree and the keyboard is
// never a second-class route.
//
//   - Typing re-parses live: a tail that doesn't parse stays visible (it is
//     never silently dropped) with its problem stated underneath, plus a
//     did-you-mean fix when the parser has one.
//   - Completion offers the schema's fields at the caret (same source as a
//     chip field picker, so the two views can never offer different
//     fields); picking splices the ref in.
//   - The chips toggle hands off to the host (SubscribeSwitchToChips), which swaps
//     in whatever chip view it owns — the bar never embeds an editor.
//
// The schema is the host's to supply; nil accepts any ref (completion then
// offers nothing). Msg passes through untouched.
//
// **invariant:** the visible text is always exactly what Value reports —
// nothing the user typed is ever normalized away, including tails that do
// not parse.
// **invariant:** Node is valid exactly when Complete is true; otherwise it
// is the zero Node and consumers must keep their previous tree.
// **invariant:** the bar's minimum is one input row, wide enough for 24
// units of text beside the chips button.
type ExpressionBar struct {
	*core.BaseWidget

	schema               predicate.Schema
	node                 predicate.Node
	errs                 []predicate.ExprError
	syncing              bool
	pendingFix           predicate.ExprError
	hasFix               bool
	suppressCompleteOnce bool

	input  *TextInput
	toggle *Button
	line   *core.BaseWidget // the error row Build declares hidden
	err    *Label
	fix    *Button

	menu *Menu

	changed core.Publisher[ExprChangeEvent]

	// switchToChipsPub fires when the chips toggle is pressed. The host
	// swaps in its chip view (typically a RuleEditor over the same
	// schema). Subscribe via SubscribeSwitchToChips.
	switchToChipsPub core.Publisher[struct{}]
}

// ExprChangeEvent is what Changed publishes: the raw text, the parsed
// tree when it parses, and any problems.
type ExprChangeEvent struct {
	// Text is the raw text, exactly as shown.
	Text string
	// Node is the parsed tree; zero when the text does not parse.
	Node predicate.Node
	// Errs holds every typed-expression problem, with byte offsets.
	Errs []predicate.ExprError
	// Complete reports a non-blank text with no errors.
	Complete bool
}

// NewExpressionBar builds the bar over init, rendered as typed text.
func NewExpressionBar(id string, schema predicate.Schema, init predicate.Node) *ExpressionBar {
	b := &ExpressionBar{
		BaseWidget: core.NewBaseWidget(id),
		schema:     schema,
	}
	b.Build()
	b.wire()
	b.syncMin()
	b.SetNode(init)
	return b
}

// wire attaches the behaviour to the tree Build declares: live re-parse on
// every keystroke, the chips-toggle handoff, and the did-you-mean fix.
func (b *ExpressionBar) wire() {
	id := b.ID()
	b.input = core.FindByID(b, id+"-text").(*TextInput)
	b.toggle = core.FindByID(b, id+"-chips").(*Button)
	b.line = core.FindByID(b, id+"-errline").(*core.BaseWidget)
	b.err = core.FindByID(b, id+"-error").(*Label)
	b.fix = core.FindByID(b, id+"-fix").(*Button)
	b.input.SubscribeChanged(func(string) {
		if b.syncing {
			return
		}
		b.reparse(true)
	})
	b.toggle.SubscribeClicked(func() {
		b.switchToChipsPub.Publish(struct{}{})
	})
	b.fix.SubscribeClicked(func() {
		if b.hasFix {
			b.applyFix(b.input.Text(), b.pendingFix)
		}
	})
}

// syncMin declares the smallest size the bar's input row needs: 24 units
// of text beside the chips button, measured through the row itself.
func (b *ExpressionBar) syncMin() {
	row := core.FindByID(b, b.ID()+"-row")
	chips := core.FindByID(b, b.ID()+"-chips")
	if row == nil || chips == nil {
		return
	}
	tk := theme.Active().Tokens
	minW := tk.Space(24) + tk.Space(theme.GapUnitTight) + chips.Measure(render.Constraints{}).W
	minH := row.Measure(render.Constraints{MaxW: minW}).H
	b.SetMinSize(minW, minH)
}

// Node returns a copy of the parsed tree, or the zero Node while the text
// does not parse (see Complete).
func (b *ExpressionBar) Node() predicate.Node { return b.node }

// Complete reports a non-blank text with no errors.
func (b *ExpressionBar) Complete() bool {
	return strings.TrimSpace(b.input.Text()) != "" && len(b.errs) == 0
}

// Value returns the raw text, exactly as shown — including tails that do
// not parse, which a canonical rendering would silently drop.
func (b *ExpressionBar) Value() string { return b.input.Text() }

// SetValue loads raw text without publishing. Unparseable text stays
// visible with its problem stated, like typed text.
func (b *ExpressionBar) SetValue(text string) {
	b.syncing = true
	b.input.SetText(text)
	b.syncing = false
	b.reparse(false)
}

// SetNode renders a tree as typed text, silently.
func (b *ExpressionBar) SetNode(n predicate.Node) {
	b.SetValue(predicate.FormatExpr(n))
}

// SetSchema swaps the schema completions and validation read.
func (b *ExpressionBar) SetSchema(s predicate.Schema) {
	b.schema = s
	b.reparse(false)
}

// SubscribeChanged registers fn for every edit.
func (b *ExpressionBar) SubscribeChanged(fn func(ExprChangeEvent)) func() {
	return b.changed.Subscribe(fn)
}

// SubscribeSwitchToChips registers fn to fire when the chips toggle is
// pressed. Returns a handle that unsubscribes fn when called.
func (b *ExpressionBar) SubscribeSwitchToChips(fn func()) func() {
	return b.switchToChipsPub.Subscribe(func(struct{}) { fn() })
}

// AcceptsChildren reports false: the bar owns its row.
func (b *ExpressionBar) AcceptsChildren() bool { return false }

// reparse parses the current text, refreshes the error line and the
// completion popup, and publishes when requested.
func (b *ExpressionBar) reparse(fire bool) {
	text := b.input.Text()
	if strings.TrimSpace(text) == "" {
		b.node = predicate.Node{}
		b.errs = nil
	} else {
		n, errs := predicate.ParseExpr(text, b.schema)
		b.node, b.errs = n, errs
	}
	b.refreshError()
	if fire {
		b.changed.Publish(ExprChangeEvent{
			Text:     text,
			Node:     b.node,
			Errs:     append([]predicate.ExprError(nil), b.errs...),
			Complete: b.Complete(),
		})
	}
	b.refreshCompletion()
}

// refreshError states the first problem under the row, with its fix when
// the parser suggests one. A tail that doesn't parse stays in the text.
func (b *ExpressionBar) refreshError() {
	if len(b.errs) == 0 {
		b.hasFix = false
		b.fix.SetVisible(false)
		b.line.SetVisible(false)
		b.Repaint()
		return
	}
	first := b.errs[0]
	b.err.SetText(first.Msg)
	b.line.SetVisible(true)
	if first.Suggest != "" {
		b.pendingFix, b.hasFix = first, true
		b.fix.SetText(first.Suggest)
		b.fix.SetVisible(true)
	} else {
		b.hasFix = false
		b.fix.SetVisible(false)
	}
	b.Repaint()
}

// applyFix splices a suggestion over its byte range, then reparses.
func (b *ExpressionBar) applyFix(text string, problem predicate.ExprError) {
	if problem.Start < 0 || problem.End > len(text) || problem.Start > problem.End {
		return
	}
	next := text[:problem.Start] + problem.Suggest + text[problem.End:]
	b.suppressCompleteOnce = true
	b.input.SetText(next)
	n := len([]rune(next))
	b.input.SetSelection(n, n)
}

// refreshCompletion offers the schema's fields matching the token at the
// caret. Same source as a chip field picker, so the views agree.
func (b *ExpressionBar) refreshCompletion() {
	b.closeMenu()
	if b.suppressCompleteOnce {
		b.suppressCompleteOnce = false
		return
	}
	if b.schema == nil {
		return
	}
	text := b.input.Text()
	pos := caretByteOffset(text, b.input.CaretPosition())
	opts := predicate.CompleteAt(text, pos, b.schema)
	if len(opts) == 0 {
		return
	}
	start := tokenStart(text, pos)
	items := make([]menus.MenuItem, 0, len(opts))
	for _, f := range opts {
		f := f
		label := f.Ref
		if f.Label != "" {
			label = f.Label
		}
		items = append(items, menus.MenuItem{
			Label:    label,
			IconName: predicate.KindIconName(f.Kind),
			OnClick: func() {
				b.acceptCompletion(text, start, pos, f.Ref)
			},
		})
	}
	b.menu = NewMenu(b.ID()+"-complete", items)
	b.menu.ShowAnchored(b.input)
}

// acceptCompletion splices a picked ref over the current token, then
// reparses from the committed text.
func (b *ExpressionBar) acceptCompletion(text string, start, pos int, ref string) {
	b.closeMenu()
	next := text[:start] + ref + text[pos:]
	b.suppressCompleteOnce = true
	b.input.SetText(next)
	n := len([]rune(text[:start] + ref))
	b.input.SetSelection(n, n)
}

// closeMenu dismisses the completion popup, if any.
func (b *ExpressionBar) closeMenu() {
	if b.menu != nil {
		b.menu.Hide()
		b.menu = nil
	}
}

// caretByteOffset maps the rune caret onto byte offsets for the parser.
func caretByteOffset(text string, caret int) int {
	if caret < 0 {
		return 0
	}
	i := 0
	for n := range text {
		if i == caret {
			return n
		}
		i++
	}
	return len(text)
}

// tokenStart mirrors the parser's token scan (CompleteAt): back past the
// last space, open paren or comma, in bytes.
func tokenStart(text string, pos int) int {
	if pos > len(text) {
		pos = len(text)
	}
	if end := strings.LastIndexAny(text[:pos], " (,"); end >= 0 {
		return end + 1
	}
	return 0
}
