package inputs

import (
	"github.com/ricochet2200/glimmer/render"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
)

func exprTestSchema() predicate.Schema {
	return predicate.SliceSchema([]predicate.Field{
		{Ref: "status", Label: "Status", Kind: predicate.KindText},
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
		{Ref: "owner", Label: "Owner", Kind: predicate.KindText},
	})
}

// TestExpressionBarParsesTypedRule: typing a valid rule parses to the
// identical tree chips would hold, and publishes it complete.
func TestExpressionBarParsesTypedRule(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	var got ExprChangeEvent
	fires := 0
	b.SubscribeChanged(func(ev ExprChangeEvent) { got, fires = ev, fires+1 })
	b.input.SetText("status:overdue")
	if fires != 1 {
		t.Fatalf("fires = %d, want 1", fires)
	}
	if !got.Complete || len(got.Errs) != 0 {
		t.Errorf("event = %+v, want complete", got)
	}
	if got.Node.Op != predicate.OpEq || got.Node.Ref != "status" {
		t.Errorf("node = %+v, want eq status", got.Node)
	}
	if !b.Complete() || b.Node().Ref != "status" {
		t.Errorf("bar state incomplete: %+v", b.Node())
	}
}

// TestExpressionBarTailStaysVisible: an unparseable tail is never silently
// dropped — it stays in the text with its problem stated.
func TestExpressionBarTailStaysVisible(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	b.input.SetText("status:overdue AND amuont>")
	if b.Value() != "status:overdue AND amuont>" {
		t.Errorf("text = %q, want the tail kept verbatim", b.Value())
	}
	if b.Complete() {
		t.Error("bar with an unparseable tail must not read complete")
	}
	if len(b.errs) == 0 {
		t.Fatal("want a problem reported for the bad tail")
	}
}

// TestExpressionBarSuggestFix: a near-miss field offers did-you-mean and
// applying it repairs the text.
func TestExpressionBarSuggestFix(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	b.input.SetText("amuont>100")
	if len(b.errs) == 0 || b.errs[0].Suggest != "amount" {
		t.Fatalf("errs = %+v, want a suggest-amount problem", b.errs)
	}
	b.applyFix(b.input.Text(), b.errs[0])
	if b.input.Text() != "amount>100" {
		t.Errorf("text = %q, want the fix spliced in", b.input.Text())
	}
	if !b.Complete() {
		t.Errorf("fixed text should parse clean: %+v", b.errs)
	}
}

// TestExpressionBarSetNodeRendersText: loading a tree renders its typed
// form, silently.
func TestExpressionBarSetNodeRendersText(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	fires := 0
	b.SubscribeChanged(func(ExprChangeEvent) { fires++ })
	b.SetNode(predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "1000"})
	if b.Value() != "amount>1000" {
		t.Errorf("text = %q, want amount>1000", b.Value())
	}
	if fires != 0 {
		t.Errorf("fires = %d, want silent reseed", fires)
	}
}

// TestExpressionBarValueKeepsRawText: Value round-trips exactly what shows,
// including tails that do not parse (a canonical rendering would drop them).
func TestExpressionBarValueKeepsRawText(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	b.SetValue("status:overdue AND ???")
	if b.Value() != "status:overdue AND ???" {
		t.Errorf("value = %q, want raw text kept", b.Value())
	}
}

// TestExpressionBarAcceptCompletionSplicesRef: picking a completion
// replaces the current token and parks the caret after it.
func TestExpressionBarAcceptCompletionSplicesRef(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	b.input.SetText("status:overdue AND own")
	b.acceptCompletion("status:overdue AND own", len("status:overdue AND "), len("status:overdue AND own"), "owner")
	if b.input.Text() != "status:overdue AND owner" {
		t.Errorf("text = %q, want the ref spliced", b.input.Text())
	}
}

// TestExpressionBarChipsToggleHandsOff: the chips button fires the host
// callback instead of embedding an editor.
func TestExpressionBarChipsToggleHandsOff(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	fired := false
	b.SubscribeSwitchToChips(func() { fired = true })
	var toggle *Button
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if btn, ok := w.(*Button); ok && btn.Text == "chips" {
			toggle = btn
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(b)
	if toggle == nil {
		t.Fatal("no chips toggle rendered")
	}
	toggle.TriggerClick()
	if !fired {
		t.Error("chips toggle must fire OnSwitchToChips")
	}
}

// TestTokenStartMirrorsParser: token boundaries match CompleteAt's scan,
// including multibyte text before the token.
func TestTokenStartMirrorsParser(t *testing.T) {
	cases := []struct {
		text      string
		pos, want int
	}{
		{"own", 3, 0},
		{"status:overdue AND own", 22, 19},
		{"(a OR b)", 2, 1},
		{"a,b", 3, 2},
		{"héllo wörld", 11, 7},
	}
	for _, c := range cases {
		if got := tokenStart(c.text, c.pos); got != c.want {
			t.Errorf("tokenStart(%q, %d) = %d, want %d", c.text, c.pos, got, c.want)
		}
	}
}

// TestExpressionBar_ChildrenFoundByID pins the .glimmer.go contract: Build
// declares every child with a fixed id and wire() resolves the same widgets.
func TestExpressionBar_ChildrenFoundByID(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	for _, c := range []struct {
		id   string
		want core.Widget
	}{
		{"e-text", b.input}, {"e-chips", b.toggle}, {"e-error", b.err},
		{"e-fix", b.fix}, {"e-errline", b.line},
	} {
		if got := core.FindByID(b, c.id); got == nil || got != c.want {
			t.Errorf("%s: id-resolved widget = %v, want the wired field", c.id, got)
		}
	}
}

// TestExpressionBar_ErrorRowHiddenUntilError: the error row is declared in
// Build but hidden, so the resting height is one row (40 at the card
// theme); an error shows the row with the did-you-mean fix, and fixing the
// text hides it again.
func TestExpressionBar_ErrorRowHiddenUntilError(t *testing.T) {
	installCardTheme(t)
	b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
	c := render.Constraints{MaxW: 400, MaxH: 600}
	// One row at rest, two with an error showing. The row is the bar's
	// unlabelled Medium TextInput beside the Medium chips Button. Plan 690
	// gives every Medium field one height, the Medium button's Space(10) =
	// 40 (the field is Outlined by default now, and an unlabelled Filled
	// field is the same box), so the row is 40 where Plan 653's Filled
	// default (top padding = Caption line + Space(2)) gave 48. The error
	// row below is unchanged (36), so 76 with it showing.
	const restingH, errorH = 40, 76
	b.SetValue("status:overdue")
	if b.line.IsVisible() {
		t.Error("error row visible at rest")
	}
	if h := b.Measure(c).H; h != restingH {
		t.Errorf("resting height = %d, want %d", h, restingH)
	}

	b.input.SetText("statsu:overdue")
	if !b.line.IsVisible() || !b.err.IsVisible() {
		t.Fatal("error row not shown on an error")
	}
	if !b.fix.IsVisible() || b.fix.Text == "" {
		t.Error("did-you-mean fix not shown")
	}
	if h := b.Measure(c).H; h != errorH {
		t.Errorf("height with error = %d, want %d", h, errorH)
	}

	b.input.SetText("status:overdue")
	if b.line.IsVisible() {
		t.Error("error row still visible after the text parses")
	}
	if h := b.Measure(c).H; h != restingH {
		t.Errorf("height after recovery = %d, want %d", h, restingH)
	}
}

// TestExpressionBarDeclaresItsRowAsMinimum: the bar's minimum is one input
// row, wide enough for 24 units of text beside the chips button, so the
// chips button stays inside the row even at the minimum size.
func TestExpressionBarDeclaresItsRowAsMinimum(t *testing.T) {
	installCardTheme(t)
	// exprTestSchema stands in for the plan's predicate.Schema{} (Schema is
	// an interface and does not compose as a value).
	eb := NewExpressionBar("eb", exprTestSchema(), predicate.Node{})
	if eb.Hints.Min.W <= 0 {
		t.Fatalf("Hints.Min.W = %d, want > 0", eb.Hints.Min.W)
	}
	if eb.Hints.Min.H <= 0 {
		t.Fatalf("Hints.Min.H = %d, want > 0", eb.Hints.Min.H)
	}
	eb.Layout(render.Rect{X: 10, Y: 10, W: eb.Hints.Min.W, H: eb.Hints.Min.H})
	row := core.FindByID(eb, "eb-row")
	chips := core.FindByID(eb, "eb-chips")
	if row == nil || chips == nil {
		t.Fatalf("row = %v, chips = %v, want both found", row, chips)
	}
	rb, cb := row.Bounds(), chips.Bounds()
	if cb.X < rb.X || cb.Right() > rb.Right() {
		t.Errorf("chips bounds %v not inside row bounds %v on the x axis", cb, rb)
	}
	if cb.Y < rb.Y || cb.Bottom() > rb.Bottom() {
		t.Errorf("chips bounds %v not inside row bounds %v on the y axis", cb, rb)
	}
}
