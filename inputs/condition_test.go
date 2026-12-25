package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func condTestSchema() predicate.SliceSchema {
	return predicate.SliceSchema{
		{Ref: "ticket.status", Label: "Status", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "open", Label: "Open"}, {Value: "review", Label: "Review"}}},
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
		{Ref: "assignee", Label: "Assignee", Kind: predicate.KindText, Options: []predicate.Option{{Value: "ana"}, {Value: "bo"}}},
		{Ref: "due", Label: "Due", Kind: predicate.KindDate},
		{Ref: "state.selected", Label: "Selected", Kind: predicate.KindFlag},
	}
}

func condSegments(c *Condition) []core.Widget { return c.shell.Children() }

func condOpCombo(t *testing.T, c *Condition) *ComboBox {
	t.Helper()
	segs := condSegments(c)
	if len(segs) < 2 {
		t.Fatalf("want an operator segment, got %d segments", len(segs))
	}
	cb, ok := segs[1].(*ComboBox)
	if !ok {
		t.Fatalf("operator segment is %T, want *ComboBox", segs[1])
	}
	return cb
}

func condPickOp(t *testing.T, c *Condition, label string) {
	t.Helper()
	cb := condOpCombo(t, c)
	for i, o := range cb.Options() {
		if o == label {
			cb.commitIndex(i)
			return
		}
	}
	t.Fatalf("operator %q not offered; have %v", label, cb.Options())
}

func condPickField(t *testing.T, c *Condition, ref string) {
	t.Helper()
	cb, ok := condSegments(c)[0].(*ComboBox)
	if !ok {
		t.Fatalf("field segment is %T, want *ComboBox", condSegments(c)[0])
	}
	for i := range cb.Options() {
		if cb.optionValueAt(i) == ref {
			cb.commitIndex(i)
			return
		}
	}
	t.Fatalf("field %q not offered", ref)
}

// TestConditionValueSegmentFollowsKindAndOperator pins the value-widget matrix:
// the kind, the operator's arity, and whether the field lists Options decide
// the editor — and free solo appears only where the domain is open (Text).
func TestConditionValueSegmentFollowsKindAndOperator(t *testing.T) {
	installCardTheme(t)
	type want struct {
		segs     int
		value    string // "", "text", "number", "combo"
		variant  ComboVariant
		multiple bool
	}
	cases := []struct {
		name string
		n    predicate.Node
		want want
	}{
		{"number compare", predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "1000"}, want{3, "number", 0, false}},
		{"choice is: closed list", predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"}, want{3, "combo", ComboAutocomplete, false}},
		{"choice any of: closed chips", predicate.Node{Op: predicate.OpIn, Ref: "ticket.status", Val: []string{"open"}}, want{3, "combo", ComboAutocomplete, true}},
		{"text without options: free solo with other text fields", predicate.Node{Op: predicate.OpContains, Ref: "title", Val: "auth"}, want{3, "combo", ComboFreeSolo, false}},
		{"text with options: free solo", predicate.Node{Op: predicate.OpEq, Ref: "assignee", Val: "ana"}, want{3, "combo", ComboFreeSolo, false}},
		{"text any of: free-solo chips", predicate.Node{Op: predicate.OpIn, Ref: "title", Val: []string{"a"}}, want{3, "combo", ComboFreeSolo, true}},
		{"is set: no value", predicate.Node{Op: predicate.OpNotEmpty, Ref: "title"}, want{2, "", 0, false}},
		{"flag: value folded into operator", predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"}, want{2, "", 0, false}},
		{"date without a registered editor: ISO text", predicate.Node{Op: predicate.OpBefore, Ref: "due", Val: "2026-10-02"}, want{3, "text", 0, false}},
		{"matches: text even with options", predicate.Node{Op: predicate.OpRegex, Ref: "assignee", Val: "^a"}, want{3, "text", 0, false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCondition("c", condTestSchema(), tc.n)
			segs := condSegments(c)
			if len(segs) != tc.want.segs {
				t.Fatalf("segments = %d, want %d", len(segs), tc.want.segs)
			}
			if tc.want.value == "" {
				return
			}
			val := segs[len(segs)-1]
			switch tc.want.value {
			case "number":
				if ed, ok := val.(*TextInput); !ok || ed.Type != theme.TextInputTypeNumber {
					t.Fatalf("value is %T, want a numeric *TextInput", val)
				}
			case "text":
				if _, ok := val.(*TextInput); !ok {
					t.Fatalf("value is %T, want *TextInput", val)
				}
			case "combo":
				cb, ok := val.(*ComboBox)
				if !ok {
					t.Fatalf("value is %T, want *ComboBox", val)
				}
				if cb.ComboVariant() != tc.want.variant || cb.Multiple != tc.want.multiple {
					t.Errorf("combo variant=%v multiple=%v, want %v/%v", cb.ComboVariant(), cb.Multiple, tc.want.variant, tc.want.multiple)
				}
			}
		})
	}
}

func TestConditionFieldPickerIsClosedAutocomplete(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "x"})
	cb, ok := condSegments(c)[0].(*ComboBox)
	if !ok || cb.ComboVariant() != ComboAutocomplete {
		t.Fatalf("field segment = %T, want a ComboAutocomplete ComboBox", condSegments(c)[0])
	}
	glyph, ok := cb.Trigger().StartAdornment.(*Label)
	if !ok || glyph.IconName != predicate.KindIconName(predicate.KindText) {
		t.Errorf("field glyph = %#v, want the Text kind icon", cb.Trigger().StartAdornment)
	}
	// The glyph must count toward the segment's width, or the label clips.
	bare := bareCombo("bare", ComboAutocomplete)
	bare.SetOptionPairs([]ComboOption{{Value: "title", Label: "Title"}})
	bare.SetValue("title")
	if with, without := cb.Measure(render.Constraints{}).W, bare.Measure(render.Constraints{}).W; with <= without {
		t.Errorf("field with glyph measures %d, without %d; the glyph must add width", with, without)
	}
}

func TestConditionUnpickedShowsOnlyTheField(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{})
	if n := len(condSegments(c)); n != 1 {
		t.Fatalf("unpicked condition shows %d segments, want 1 (the field)", n)
	}
	if !c.shell.Dashed {
		t.Error("unpicked shell must be dashed")
	}
	if c.Complete() {
		t.Error("an unpicked condition is not complete")
	}
	if c.Node().Op != predicate.OpEq {
		t.Errorf("blank condition op = %q, want %q", c.Node().Op, predicate.OpEq)
	}
}

func TestConditionSoleFieldIsAdoptedAndHidden(t *testing.T) {
	installCardTheme(t)
	one := predicate.SliceSchema{{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber}}
	c := NewCondition("c", one, predicate.Node{})
	if c.Node().Ref != "amount" {
		t.Fatalf("Ref = %q, want the sole field adopted", c.Node().Ref)
	}
	segs := condSegments(c)
	if len(segs) != 2 {
		t.Fatalf("segments = %d, want operator + value (no one-option field picker)", len(segs))
	}
	if ed, ok := segs[1].(*TextInput); !ok || ed.Type != theme.TextInputTypeNumber {
		t.Errorf("value is %T, want a numeric *TextInput", segs[1])
	}
}

// TestConditionSoleFieldKeepsAnUnknownRef: hiding the picker is for a choice
// that is already made, never for a stored ref the schema rejects.
func TestConditionSoleFieldKeepsAnUnknownRef(t *testing.T) {
	installCardTheme(t)
	one := predicate.SliceSchema{{Ref: "amount", Kind: predicate.KindNumber}}
	c := NewCondition("c", one, predicate.Node{Op: predicate.OpEq, Ref: "amont", Val: "3"})
	if c.Problem() != ConditionUnknownField {
		t.Fatalf("Problem = %v, want ConditionUnknownField", c.Problem())
	}
	if _, ok := condSegments(c)[0].(*ComboBox); !ok {
		t.Fatal("an unknown ref must keep its field segment visible")
	}
	if c.Node().Ref != "amont" {
		t.Error("an invalid stored ref must not be rewritten")
	}
}

func TestConditionProblems(t *testing.T) {
	installCardTheme(t)
	cases := []struct {
		name string
		n    predicate.Node
		want ConditionProblem
	}{
		{"unknown field", predicate.Node{Op: predicate.OpNotEmpty, Ref: "ticket.ownr"}, ConditionUnknownField},
		{"operator the kind lacks", predicate.Node{Op: predicate.OpContains, Ref: "amount", Val: "1"}, ConditionBadOperator},
		{"number that isn't", predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "lots"}, ConditionBadValue},
		{"choice off the list", predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "closed"}, ConditionNotAnOption},
		{"choice set off the list", predicate.Node{Op: predicate.OpIn, Ref: "ticket.status", Val: []any{"open", "gone"}}, ConditionNotAnOption},
		{"bad date", predicate.Node{Op: predicate.OpBefore, Ref: "due", Val: "tomorrow"}, ConditionBadValue},
		{"flag that isn't on or off", predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "maybe"}, ConditionBadValue},
		{"empty value is unfilled, not wrong", predicate.Node{Op: predicate.OpGt, Ref: "amount"}, ConditionOK},
	}
	errTone := theme.TokenColor(theme.ColorError)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCondition("c", condTestSchema(), tc.n)
			if got := c.Problem(); got != tc.want {
				t.Fatalf("Problem = %v, want %v", got, tc.want)
			}
			if tc.want == ConditionOK {
				if c.caption.IsVisible() {
					t.Error("caption must be hidden when nothing is wrong")
				}
				return
			}
			if !c.caption.IsVisible() || c.caption.Text != tc.want.Message() {
				t.Errorf("caption visible=%v text=%q, want %q", c.caption.IsVisible(), c.caption.Text, tc.want.Message())
			}
			if c.shell.BorderColor != errTone {
				t.Errorf("outline = %v, want the Error token", c.shell.BorderColor)
			}
			if c.Node().Ref != tc.n.Ref || c.Node().Op != tc.n.Op {
				t.Error("an invalid stored leaf must be shown, never rewritten")
			}
		})
	}
}

func TestConditionFieldChangeCarriesWhatFits(t *testing.T) {
	installCardTheme(t)
	cases := []struct {
		name   string
		from   predicate.Node
		to     string
		wantOp string
		wantV  any
	}{
		{"text 42 → number keeps both", predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "42"}, "amount", predicate.OpEq, "42"},
		{"text word → number drops the value", predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "abc"}, "amount", predicate.OpEq, nil},
		{"contains → number resets the operator", predicate.Node{Op: predicate.OpContains, Ref: "title", Val: "7"}, "amount", predicate.OpEq, "7"},
		{"text open → choice keeps a listed value", predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "open"}, "ticket.status", predicate.OpEq, "open"},
		{"text zzz → choice drops an unlisted value", predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "zzz"}, "ticket.status", predicate.OpEq, nil},
		{"choice any-of → number drops the list", predicate.Node{Op: predicate.OpIn, Ref: "ticket.status", Val: []string{"open"}}, "amount", predicate.OpEq, nil},
		{"anything → flag is on", predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "x"}, "state.selected", predicate.OpEq, "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCondition("c", condTestSchema(), tc.from)
			fired := 0
			c.SubscribeChanged(func(ConditionChangeEvent) { fired++ })
			condPickField(t, c, tc.to)
			got := c.Node()
			if got.Ref != tc.to || got.Op != tc.wantOp || !reflect.DeepEqual(got.Val, tc.wantV) {
				t.Errorf("after picking %s: %+v, want op=%s val=%v", tc.to, got, tc.wantOp, tc.wantV)
			}
			if fired != 1 {
				t.Errorf("published %d times, want 1", fired)
			}
		})
	}
}

func TestConditionOperatorChangeCarriesTheValue(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "a"})

	condPickOp(t, c, predicate.OpLabel(predicate.OpIn))
	if got := c.Node().Val; !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("is → is any of: Val = %#v, want [a]", got)
	}
	c.node.Val = []string{"b", "c"}
	condPickOp(t, c, predicate.OpLabel(predicate.OpEq))
	if got := c.Node().Val; got != "b" {
		t.Fatalf("is any of → is: Val = %#v, want the first member", got)
	}
	condPickOp(t, c, predicate.OpLabel(predicate.OpNotEmpty))
	if got := c.Node().Val; got != nil {
		t.Fatalf("→ is set: Val = %#v, want nil (parked)", got)
	}
	if n := len(condSegments(c)); n != 2 {
		t.Fatalf("is set shows %d segments, want 2", n)
	}
	condPickOp(t, c, predicate.OpLabel(predicate.OpContains))
	if got := c.Node().Val; got != "b" {
		t.Fatalf("is set → contains: Val = %#v, want the parked value restored", got)
	}
}

func TestConditionFlagFoldsValueIntoOperator(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: true})
	op := condOpCombo(t, c)
	if got := op.Options(); !reflect.DeepEqual(got, []string{"is on", "is off"}) {
		t.Fatalf("flag operators = %v, want [is on, is off]", got)
	}
	if op.Selected != 0 {
		t.Errorf("eq true reads as choice %d, want 0 (is on)", op.Selected)
	}
	condPickOp(t, c, "is off")
	if got := c.Node(); got.Op != predicate.OpNe || got.Val != "true" {
		t.Fatalf("is off = %+v, want ne true", got)
	}
	// "is off" is ne true so a flag that was never set counts as off.
	if ok, _ := predicate.Evaluate(c.Node(), func(string) any { return nil }); !ok {
		t.Error("is off must hold for an absent flag")
	}
	stored := NewCondition("c2", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "false"})
	if condOpCombo(t, stored).Selected != 1 {
		t.Error("a stored eq false must read as is off")
	}
}

// TestConditionValueEditsInPlace: typing must not rebuild the segment (focus
// would jump), but must publish and re-check validity.
func TestConditionValueEditsInPlace(t *testing.T) {
	installCardTheme(t)
	// A nil schema accepts any comparison, so a stored "matches" is valid
	// and only its pattern can be wrong.
	c := NewCondition("c", nil, predicate.Node{Op: predicate.OpRegex, Ref: "title", Val: "a"})
	ed := condSegments(c)[2].(*TextInput)
	var last predicate.Node
	c.SubscribeChanged(func(ev ConditionChangeEvent) { last = ev.Node })

	ed.SetText("(")
	if condSegments(c)[2] != ed {
		t.Fatal("a value edit rebuilt the value segment")
	}
	if last.Val != "(" {
		t.Errorf("published Val = %#v, want (", last.Val)
	}
	errText := theme.TokenColor(theme.ColorError)
	if c.Problem() != ConditionBadValue || ed.TextColor != errText || !c.caption.IsVisible() {
		t.Errorf("an invalid regex must flag the value segment and caption (problem %v, text %v)", c.Problem(), ed.TextColor)
	}
	ed.SetText("(a)")
	if c.Problem() != ConditionOK || !ed.TextColor.IsZero() || c.caption.IsVisible() {
		t.Error("fixing the value must clear the error state")
	}
}

func TestConditionSetNodeAndSchemaDoNotPublish(t *testing.T) {
	installCardTheme(t)
	for _, schema := range []predicate.Schema{condTestSchema(), nil} {
		c := NewCondition("c", schema, predicate.Node{})
		c.SubscribeChanged(func(ConditionChangeEvent) { t.Errorf("schema %v: programmatic set published", schema != nil) })
		c.SetNode(predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "x"})
		c.SetSchema(schema)
		if c.Node().Ref != "title" {
			t.Errorf("schema %v: SetNode lost the ref", schema != nil)
		}
	}
}

// TestConditionNilSchemaTypedField: with no schema the field is typed, and
// the first keystroke reveals the operator and value without replacing the
// field the caret is in.
func TestConditionNilSchemaTypedField(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", nil, predicate.Node{})
	field, ok := condSegments(c)[0].(*TextInput)
	if !ok || len(condSegments(c)) != 1 {
		t.Fatalf("nil-schema blank condition = %d segments, first %T; want one typed field", len(condSegments(c)), condSegments(c)[0])
	}
	field.SetText("x")
	segs := condSegments(c)
	if len(segs) != 3 || segs[0] != field {
		t.Fatalf("after typing: %d segments, field kept=%v; want 3 with the same field", len(segs), segs[0] == field)
	}
	if c.shell.Dashed {
		t.Error("a picked field must leave the dashed state")
	}
	if c.Problem() != ConditionOK {
		t.Errorf("nil schema accepts any ref; Problem = %v", c.Problem())
	}
}

// TestConditionNumberShowsWhatIsStored: an empty number value must read as
// empty (not 0), and a stored non-number must be shown as stored.
func TestConditionNumberShowsWhatIsStored(t *testing.T) {
	installCardTheme(t)
	empty := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpGt, Ref: "amount"})
	if got := condSegments(empty)[2].(*TextInput).Text(); got != "" {
		t.Errorf("empty number value displays %q, want empty", got)
	}
	if empty.Complete() {
		t.Error("a number comparison with no value is not complete")
	}
	bad := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "lots"})
	if got := condSegments(bad)[2].(*TextInput).Text(); got != "lots" {
		t.Errorf("stored non-number displays %q, want it as stored", got)
	}
}

func TestConditionCompleteLeafRoundTrips(t *testing.T) {
	installCardTheme(t)
	schema := condTestSchema()
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "1000"})
	if !c.Complete() {
		t.Fatal("a filled, valid leaf must be complete")
	}
	n, err := predicate.Parse(c.Node().Canonical(), predicate.ValidRef(schema))
	if err != nil {
		t.Fatalf("complete leaf must parse back: %v", err)
	}
	if ok, _ := predicate.Evaluate(n, func(string) any { return "1500" }); !ok {
		t.Error("amount > 1000 must hold for 1500")
	}
}

func TestConditionRefusesChildren(t *testing.T) {
	installCardTheme(t)
	if NewCondition("c", nil, predicate.Node{}).AcceptsChildren() {
		t.Error("Condition's segments mirror its model; it must refuse designer children")
	}
}

func TestConditionNodeIsACopy(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpIn, Ref: "title", Val: []string{"a"}})
	n := c.Node()
	n.Val.([]string)[0] = "mutated"
	if c.Node().Val.([]string)[0] != "a" {
		t.Error("Node() leaked the edited value list")
	}
}

// ── SegmentedRow ────────────────────────────────────────────────────────

func TestSegmentedRowDividesVisibleChildrenOnly(t *testing.T) {
	installCardTheme(t)
	r := NewSegmentedRow("r")
	a, b, hidden, d := NewLabel("a", "alpha"), NewLabel("b", "beta"), NewLabel("h", "hidden"), NewLabel("d", "delta")
	hidden.SetVisible(false)
	for _, w := range []core.Widget{a, b, hidden, d} {
		r.AddChild(w)
	}
	sz := r.Measure(render.Constraints{})
	r.Layout(render.Rect{X: 10, Y: 20, W: sz.W, H: sz.H})
	if len(r.dividerXs) != 2 {
		t.Fatalf("dividers = %d, want 2 for three visible children", len(r.dividerXs))
	}
	b0, b1, b3 := a.Bounds(), b.Bounds(), d.Bounds()
	if !(b0.X+b0.W < r.dividerXs[0] && r.dividerXs[0] < b1.X && b1.X+b1.W < r.dividerXs[1] && r.dividerXs[1] < b3.X) {
		t.Errorf("dividers %v must fall between children %v %v %v", r.dividerXs, b0, b1, b3)
	}
	shell := r.Bounds()
	for _, ch := range []core.Widget{a, b, d} {
		cb := ch.Base().Bounds()
		if cb.X <= shell.X || cb.Y <= shell.Y || cb.X+cb.W >= shell.X+shell.W || cb.Y+cb.H >= shell.Y+shell.H {
			t.Errorf("child %s %v escapes the shell's border %v", ch.Base().ID(), cb, shell)
		}
	}
	if floor := theme.Active().Tokens.Space(r.HeightMult); sz.H < floor {
		t.Errorf("height %d below the HeightMult floor %d", sz.H, floor)
	}
}

func TestSegmentedRowLastCellAbsorbsSlack(t *testing.T) {
	installCardTheme(t)
	r := NewSegmentedRow("r")
	a, b := NewLabel("a", "alpha"), NewLabel("b", "beta")
	r.AddChild(a)
	r.AddChild(b)
	sz := r.Measure(render.Constraints{})
	wa := a.Measure(render.Constraints{}).W
	wb := b.Measure(render.Constraints{}).W
	r.Layout(render.Rect{W: sz.W + 40, H: sz.H})
	if a.Bounds().W != wa || b.Bounds().W != wb+40 {
		t.Errorf("widths a=%d b=%d, want %d and %d (last absorbs the slack)", a.Bounds().W, b.Bounds().W, wa, wb+40)
	}
}

// TestSegmentedRowSqueezedKeepsChildrenInside: a host narrower than the
// content must not push segments past the shell (conformance "clipping").
func TestSegmentedRowSqueezedKeepsChildrenInside(t *testing.T) {
	installCardTheme(t)
	r := NewSegmentedRow("r")
	r.AddChild(NewLabel("a", "alpha"))
	r.AddChild(NewLabel("b", "beta"))
	sz := r.Measure(render.Constraints{})
	if r.Hints.Min.W != sz.W {
		t.Errorf("Min.W = %d, want the natural width %d as the floor", r.Hints.Min.W, sz.W)
	}
	r.Layout(render.Rect{X: 5, Y: 5, W: 30, H: sz.H})
	shell := r.Bounds()
	for _, ch := range r.Children() {
		b := ch.Base().Bounds()
		if b.X < shell.X || b.X+b.W > shell.X+shell.W {
			t.Errorf("child %s %v escapes the squeezed shell %v", ch.Base().ID(), b, shell)
		}
	}
}

// TestSegmentedRowSqueezeRespectsChildFloors: a squeezed shell takes width
// from the trailing cell backwards but never below a child's Min floor —
// a fitted value segment is the last thing to clip, not the first.
func TestSegmentedRowSqueezeRespectsChildFloors(t *testing.T) {
	installCardTheme(t)
	r := NewSegmentedRow("r")
	a, b := NewLabel("a", "alpha"), NewLabel("b", "beta")
	r.AddChild(a)
	r.AddChild(b)
	sz := r.Measure(render.Constraints{})
	bMin := b.Measure(render.Constraints{}).W
	b.Base().Hints.Min.W = bMin
	// Squeeze 10px out of a row whose trailing child is floored: the
	// leader absorbs it all and the trailer keeps its floor.
	r.Layout(render.Rect{X: 0, Y: 0, W: sz.W - 10, H: sz.H})
	if got := b.Bounds().W; got != bMin {
		t.Errorf("trailing width = %d, want its floor %d", got, bMin)
	}
	if got, want := a.Bounds().W, a.Measure(render.Constraints{}).W-10; got != want {
		t.Errorf("leading width = %d, want %d (absorbed the squeeze)", got, want)
	}
}

func TestConditionOwnsItsMinimumSize(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"})
	nat := c.Measure(render.Constraints{})
	tight := c.Measure(render.Constraints{MaxW: 1, MaxH: 1})
	if tight.W < nat.W || tight.H < nat.H {
		t.Errorf("tight measure %v fell below the natural size %v", tight, nat)
	}
}

// ── Value, Changed, variants, catalog ───────────────────────────────────

func TestConditionValueRoundTripsCanonicalText(t *testing.T) {
	installCardTheme(t)
	src := NewCondition("a", condTestSchema(), predicate.Node{Op: predicate.OpIn, Ref: "ticket.status", Val: []string{"open", "review"}})
	text := src.Value()
	if text == "" {
		t.Fatal("a picked condition must have a value")
	}
	dst := NewCondition("b", condTestSchema(), predicate.Node{})
	dst.SetValue(text)
	if dst.Value() != text {
		t.Errorf("SetValue(Value()) = %q, want %q", dst.Value(), text)
	}
	if !reflect.DeepEqual(conditionVals(dst.Node().Val), []string{"open", "review"}) || dst.Node().Ref != "ticket.status" {
		t.Errorf("loaded node = %+v", dst.Node())
	}
	if NewCondition("c", condTestSchema(), predicate.Node{}).Value() != "" {
		t.Error("an unpicked condition has no value")
	}
}

// TestConditionSetValueRefusesWhatItCannotShow: a group or garbage clears the
// condition rather than half-showing it.
func TestConditionSetValueRefusesWhatItCannotShow(t *testing.T) {
	installCardTheme(t)
	group := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{{Op: predicate.OpEq, Ref: "title", Val: "a"}}}
	for name, text := range map[string]string{"group": group.Canonical(), "garbage": "{not json", "empty": ""} {
		c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "x"})
		c.SetValue(text)
		if c.Value() != "" || c.Node().Ref != "" {
			t.Errorf("%s: SetValue left %+v, want a cleared condition", name, c.Node())
		}
	}
}

func TestConditionChangedCarriesValueAndCompleteness(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", predicate.SliceSchema{{Ref: "title", Label: "Title", Kind: predicate.KindText}}, predicate.Node{Op: predicate.OpEq, Ref: "title"})
	var got []ConditionChangeEvent
	c.SubscribeChanged(func(ev ConditionChangeEvent) { got = append(got, ev) })
	ed := condSegments(c)[1].(*TextInput)
	ed.SetText("auth")
	ed.SetText("")
	if len(got) != 2 {
		t.Fatalf("published %d events, want 2", len(got))
	}
	if got[0].Value == "" || !got[0].Complete || got[0].Node.Val != "auth" {
		t.Errorf("filled event = %+v, want value + complete", got[0])
	}
	if got[1].Complete {
		t.Error("clearing the value must publish an incomplete condition")
	}
}

func TestConditionVariantsSetLookAndSize(t *testing.T) {
	installCardTheme(t)
	cases := []struct {
		name       string
		look       ConditionVariant
		height     float64
		borderless bool
	}{
		{"Filled Small", ConditionFilled, conditionSmall.height, true},
		{"Outlined", ConditionOutlined, conditionRegular.height, false},
		{"Filled", ConditionFilled, conditionRegular.height, true},
		{"Outlined Small", ConditionOutlined, conditionSmall.height, false},
	}
	// One instance walks every variant in turn: each must fully restate its
	// look and size, since ApplyVariant overlays rather than resets.
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "x"})
	for _, tc := range cases {
		if err := catalog.ApplyVariant(c, "Condition", tc.name); err != nil {
			t.Fatalf("ApplyVariant %s: %v", tc.name, err)
		}
		if c.variant != tc.look || c.HeightMult != tc.height || c.shell.HeightMult != tc.height {
			t.Errorf("%s: variant=%v height=%v shell=%v", tc.name, c.variant, c.HeightMult, c.shell.HeightMult)
		}
		if c.shell.Borderless != tc.borderless {
			t.Errorf("%s: borderless=%v, want %v", tc.name, c.shell.Borderless, tc.borderless)
		}
		h := c.Measure(render.Constraints{}).H
		if want := theme.Active().Tokens.Space(tc.height); h < want {
			t.Errorf("%s: measured height %d below its %d floor", tc.name, h, want)
		}
	}
}

// TestConditionPromptAndErrorAlwaysOutlined: a Filled condition still draws
// the outline when it is prompting for a field or reporting a problem.
func TestConditionPromptAndErrorAlwaysOutlined(t *testing.T) {
	installCardTheme(t)
	for name, n := range map[string]predicate.Node{
		"unpicked": {},
		"invalid":  {Op: predicate.OpGt, Ref: "amount", Val: "lots"},
	} {
		c := NewCondition("c", condTestSchema(), n)
		c.SetVariant(ConditionFilled)
		if c.shell.Borderless {
			t.Errorf("%s Filled condition dropped its outline", name)
		}
	}
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "x"})
	c.SetVariant(ConditionFilled)
	c.BorderColor = theme.TokenColor(theme.ColorPrimary)
	c.restyle()
	if c.shell.Borderless {
		t.Error("an explicit BorderColor must add an outline to a Filled condition")
	}
}

func TestConditionCatalogDeclaration(t *testing.T) {
	installCardTheme(t)
	w, ok := catalog.Get("Condition")
	if !ok {
		t.Fatal("Condition is not registered")
	}
	if w.DataShape != catalog.DataShapeSchema {
		t.Errorf("DataShape = %v, want schema", w.DataShape)
	}
	if len(w.Outputs) != 1 || w.Outputs[0].Accessor != "Value" || len(w.Inputs) != 1 || w.Inputs[0].Setter != "SetValue" {
		t.Errorf("value binding = %+v / %+v", w.Outputs, w.Inputs)
	}
	names := map[string]bool{}
	for _, v := range catalog.Variants("Condition") {
		names[v] = true
	}
	for _, want := range []string{"Outlined", "Filled", "Outlined Small", "Filled Small"} {
		if !names[want] {
			t.Errorf("variant %q missing; have %v", want, names)
		}
	}
	// The Value field must round-trip through its FieldSpec, the path a
	// designed file's SetValue line and a data binding both take.
	c := w.New("c").(*Condition)
	c.SetSchema(condTestSchema())
	text := predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "5"}.Canonical()
	for _, f := range w.AllFields() {
		if f.Name == "Value" {
			f.Set(c, text)
			if f.Get(c) != text {
				t.Errorf("Value field round-trip = %v, want %s", f.Get(c), text)
			}
		}
	}
}

// TestConditionEmptyValueFitsPlaceholder: an empty bare value editor paints
// its placeholder, so its natural width must hold the whole prompt — laid out
// at that width, the fresh "value" shows in full instead of clipping at the
// shell edge or ellipsizing. The field measures its placeholder itself (no
// floor bolted on by the Condition).
func TestConditionEmptyValueFitsPlaceholder(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", predicate.SliceSchema{{Ref: "title", Label: "Title", Kind: predicate.KindText}}, predicate.Node{Op: predicate.OpEq, Ref: "title"})
	segs := condSegments(c)
	if len(segs) != 2 {
		t.Fatalf("want 2 segments, got %d", len(segs))
	}
	if _, ok := segs[1].(*TextInput); !ok {
		t.Fatalf("value segment is %T, want *TextInput", segs[1])
	}
	layoutAtNatural(c)
	if got := droppedText(c); len(got) > 0 {
		t.Errorf("condition at natural width hid text: %v", got)
	}
}

// TestConditionEmptyComboValueFitsPlaceholder: the same for the suggestion
// combo — the funnel case, where loaded rows give a text field options and
// the value renders as a free-solo combo. Its natural width must cover the
// trigger chrome (chevron and the gaps around it) plus the prompt.
func TestConditionEmptyComboValueFitsPlaceholder(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "assignee"})
	segs := condSegments(c)
	if len(segs) != 3 {
		t.Fatalf("want 3 segments, got %d", len(segs))
	}
	if _, ok := segs[2].(*ComboBox); !ok {
		t.Fatalf("value segment is %T, want *ComboBox (suggestions)", segs[2])
	}
	layoutAtNatural(c)
	if got := droppedText(c); len(got) > 0 {
		t.Errorf("condition at natural width hid text: %v", got)
	}
}
