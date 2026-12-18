package inputs

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// lookBoard is one lane of cards with values for the colour-by tests: a and
// b share an untoned parent, c has a toned parent, d an empty one and e
// none at all.
func lookBoard() *Kanban {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCardFields(fieldVocabulary())
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "A", Badge: "Open", Values: []KanbanCardValue{
			{Key: "parent", Text: "Ticket board"},
			{Key: "changed", Text: "12m"},
			{Key: "steps", Text: "3 of 7", Progress: 3.0 / 7, HasProgress: true},
		}},
		{Key: "b", Column: "todo", Title: "B", Values: []KanbanCardValue{{Key: "parent", Text: "Ticket board"}}},
		{Key: "c", Column: "todo", Title: "C", Values: []KanbanCardValue{{Key: "parent", Text: "Lanes", Tone: ToneWarning}}},
		{Key: "d", Column: "todo", Title: "D", Values: []KanbanCardValue{{Key: "parent", Text: ""}}},
		{Key: "e", Column: "todo", Title: "E"},
	})
	return kb
}

// tileStripe is card key's leading stripe, or nil when it has none.
func tileStripe(t *testing.T, kb *Kanban, key string) *Container {
	t.Helper()
	tile := kb.tileByKey[data.Key(key)]
	if tile == nil {
		t.Fatalf("no tile for %s", key)
	}
	if tile.Leading() == nil {
		return nil
	}
	s, ok := tile.Leading().(*Container)
	if !ok {
		t.Fatalf("card %s's leading widget is %T, want a *Container", key, tile.Leading())
	}
	return s
}

func TestKanbanLayoutCardLookWire(t *testing.T) {
	lanes := []KanbanColumn{{Key: "todo", Title: "To Do"}}
	// Zero colour-by and density are omitted, and with no field choice the
	// card part is omitted whole.
	if text := EncodeKanbanLayout(KanbanLayout{Lanes: lanes}); strings.Contains(text, `"card"`) ||
		strings.Contains(text, "colorBy") || strings.Contains(text, "compact") {
		t.Fatalf("a zero card layout encoded card parts: %s", text)
	}
	fieldsOnly := EncodeKanbanLayout(KanbanLayout{Lanes: lanes, Card: KanbanCardLayout{Fields: []string{"changed"}}})
	if strings.Contains(fieldsOnly, "colorBy") || strings.Contains(fieldsOnly, "compact") {
		t.Fatalf("zero colorBy / compact encoded: %s", fieldsOnly)
	}
	// Set, they travel as card.colorBy and card.compact at version 1, and
	// a nil field choice stays nil.
	l := KanbanLayout{Lanes: lanes, Card: KanbanCardLayout{ColorBy: "parent", Compact: true}}
	text := EncodeKanbanLayout(l)
	if !strings.Contains(text, `"card":{"colorBy":"parent","compact":true}`) || !strings.Contains(text, `"v":1`) {
		t.Fatalf("encoded %s, want card.colorBy and card.compact at v 1", text)
	}
	got, err := DecodeKanbanLayout(text)
	if err != nil || !reflect.DeepEqual(got, l) {
		t.Fatalf("round trip = %#v (%v), want %#v", got, err, l)
	}
	all := KanbanLayout{Lanes: lanes, Card: KanbanCardLayout{Fields: []string{}, ColorBy: "parent", Compact: true}}
	if got, err := DecodeKanbanLayout(EncodeKanbanLayout(all)); err != nil || !reflect.DeepEqual(got, all) || got.Card.Fields == nil {
		t.Fatalf("round trip with an empty choice = %#v (%v), want %#v", got, err, all)
	}
	// Text from before colour-by and density decodes to zero.
	old, err := DecodeKanbanLayout(`{"v":1,"lanes":[{"key":"todo","title":"To Do"}],"card":{"fields":["changed"]}}`)
	if err != nil || old.Card.ColorBy != "" || old.Card.Compact || !reflect.DeepEqual(old.Card.Fields, []string{"changed"}) {
		t.Fatalf("old text decoded to %#v (%v), want the fields and zero colour-by and density", old.Card, err)
	}
}

func TestKanbanSetCardColorBySavesOncePublishesOnce(t *testing.T) {
	store := newCountingLayoutStore()
	kb := lookBoard()
	kb.SetLayoutStore(store)
	var pubs []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })
	a := kb.tileByKey["a"]

	kb.SetCardColorBy("parent")
	if len(store.saves) != 1 || len(pubs) != 1 {
		t.Fatalf("saves = %d, publishes = %d, want one each", len(store.saves), len(pubs))
	}
	if store.saves[0].Card.ColorBy != "parent" || pubs[0].Card.ColorBy != "parent" {
		t.Fatalf("saved %q, published %q, want parent", store.saves[0].Card.ColorBy, pubs[0].Card.ColorBy)
	}
	if kb.tileByKey["a"] != a {
		t.Fatal("a colour-by change rebuilt the tile")
	}
	if tileStripe(t, kb, "a") == nil {
		t.Fatal("colour by parent shows no stripe at once")
	}
	kb.SetCardColorBy("parent")
	if len(store.saves) != 1 || len(pubs) != 1 {
		t.Fatalf("an unchanged colour-by saved or published: saves %d, publishes %d", len(store.saves), len(pubs))
	}
	// A fresh board over the same store loads it.
	again := lookBoard()
	again.SetLayoutStore(store)
	if tileStripe(t, again, "a") == nil {
		t.Fatal("a reloaded colour-by shows no stripe")
	}
	kb.SetCardColorBy("")
	if len(store.saves) != 2 || len(pubs) != 2 || tileStripe(t, kb, "a") != nil {
		t.Fatalf("clearing colour-by: saves %d, publishes %d, stripe %v", len(store.saves), len(pubs), tileStripe(t, kb, "a"))
	}
}

func TestKanbanSetCardCompactSavesOncePublishesOnce(t *testing.T) {
	store := newCountingLayoutStore()
	kb := lookBoard()
	kb.SetLayoutStore(store)
	var pubs []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })

	kb.SetCardCompact(true)
	if len(store.saves) != 1 || len(pubs) != 1 || !store.saves[0].Card.Compact || !pubs[0].Card.Compact {
		t.Fatalf("saves = %v, publishes = %v, want one compact each", store.saves, pubs)
	}
	kb.SetCardCompact(true)
	if len(store.saves) != 1 || len(pubs) != 1 {
		t.Fatalf("an unchanged density saved or published: saves %d, publishes %d", len(store.saves), len(pubs))
	}
	again := lookBoard()
	again.SetLayoutStore(store)
	if !again.cardCompact || tileCaption(again, "a") != nil {
		t.Fatal("a reloaded compact density does not show")
	}
}

func TestKanbanColorByUndeclaredShowsNoStripe(t *testing.T) {
	kb := lookBoard()
	kb.SetCardColorBy("ghost")
	for _, key := range []string{"a", "b", "c", "d", "e"} {
		if s := tileStripe(t, kb, key); s != nil {
			t.Fatalf("an undeclared colour-by gave card %s a stripe", key)
		}
	}
	// It is kept as chosen, and shows once the vocabulary declares it.
	if got := kb.currentLayout().Card.ColorBy; got != "ghost" {
		t.Fatalf("stored colour-by = %q, want ghost", got)
	}
	// A field the vocabulary stops declaring stops colouring.
	kb.SetCardColorBy("parent")
	if tileStripe(t, kb, "a") == nil {
		t.Fatal("colour by parent shows no stripe")
	}
	kb.SetCardFields(fieldVocabulary()[:1])
	if tileStripe(t, kb, "a") != nil {
		t.Fatal("a colour-by field the vocabulary dropped still colours")
	}
}

func TestKanbanTileStripeColour(t *testing.T) {
	kb := lookBoard()
	kb.SetCardColorBy("parent")
	tok := theme.Active().Tokens

	// A toned value takes its tone's solid token.
	c := tileStripe(t, kb, "c")
	solid, _, _ := toneColors(tok, ToneWarning)
	if c == nil || c.Fill.Resolve(tok) != solid {
		t.Fatalf("toned stripe = %v, want the Warning solid colour %v", c, solid)
	}
	// An untoned value takes the colour an avatar labelled with its text has.
	a := tileStripe(t, kb, "a")
	if a == nil {
		t.Fatal("untoned value shows no stripe")
	}
	av := NewAvatar("av", "Ticket board")
	if got, want := a.Fill.Resolve(tok), av.effFill().Resolve(tok); got != want {
		t.Fatalf("untoned stripe = %v, want the avatar's %v", got, want)
	}
	// Equal text shares the colour.
	b := tileStripe(t, kb, "b")
	if b == nil || b.Fill.Resolve(tok) != a.Fill.Resolve(tok) {
		t.Fatalf("cards with equal text differ: %v vs %v", b, a)
	}
	// An empty value, or none, has no stripe.
	if tileStripe(t, kb, "d") != nil || tileStripe(t, kb, "e") != nil {
		t.Fatal("an empty or missing value shows a stripe")
	}
	// The stripe is a Space(1) Pill.
	if a.Hints.Min.W != tok.Space(kanbanStripeUnits) || a.Shape() != render.Pill {
		t.Fatalf("stripe min width %d shape %v, want %d and Pill", a.Hints.Min.W, a.Shape(), tok.Space(kanbanStripeUnits))
	}
	// A value change keeps the stripe widget and follows the text.
	cards := kb.Cards()
	cards[1].Values = []KanbanCardValue{{Key: "parent", Text: "Lanes", Tone: ToneWarning}}
	kb.SetCards(cards)
	if got := tileStripe(t, kb, "b"); got != b || got.Fill.Resolve(tok) != solid {
		t.Fatalf("after a value change the stripe is %v, want the kept stripe in the Warning token", got)
	}
}

// TestKanbanTileStripeSpansTheTile lays a striped tile out: the stripe sits
// at the tile's leading edge inside its padding, as tall as the slot stack.
func TestKanbanTileStripeSpansTheTile(t *testing.T) {
	kb := lookBoard()
	kb.SetCardColorBy("parent")
	layoutBoard(kb, 600, 600)
	tile := kb.tileByKey["a"]
	s := tileStripe(t, kb, "a")
	stack := core.FindByID(tile, tile.ID()+"-stack")
	if s == nil || stack == nil {
		t.Fatal("no stripe or no slot stack")
	}
	tb, sb, kbx := tile.Bounds(), s.Bounds(), stack.Bounds()
	pad := tile.EffectivePadding()
	if sb.X != tb.X+pad.Left {
		t.Fatalf("stripe x = %d, want the tile's leading edge %d", sb.X, tb.X+pad.Left)
	}
	if sb.Y != kbx.Y || sb.H != kbx.H || sb.H == 0 {
		t.Fatalf("stripe y=%d h=%d, want the stack's y=%d h=%d", sb.Y, sb.H, kbx.Y, kbx.H)
	}
	if sb.W != theme.Active().Tokens.Space(kanbanStripeUnits) {
		t.Fatalf("stripe is %d wide, want Space(1)", sb.W)
	}
}

func TestKanbanTileCompact(t *testing.T) {
	kb := lookBoard()
	a := kb.tileByKey["a"]
	tok := theme.Active().Tokens
	comfy := a.EffectivePadding()
	if tileCaption(kb, "a") == nil || core.FindByID(a, "kb.bar.a.steps") == nil {
		t.Fatal("comfortable tile lacks its caption or bar row")
	}

	kb.SetCardCompact(true)
	if kb.tileByKey["a"] != a {
		t.Fatal("compact rebuilt the tile")
	}
	if tileCaption(kb, "a") != nil {
		t.Fatal("compact tile still shows the field caption")
	}
	if core.FindByID(a, "kb.bar.a.steps") != nil {
		t.Fatal("compact tile still shows the progress row")
	}
	if _, ok := core.FindByID(a, "kb.spacer.a").(*Spacer); !ok {
		t.Fatal("compact tile's body row lost its spacer")
	}
	p := tok.Space(theme.InsetUnitMd)
	if got := a.EffectivePadding(); got != (render.Box{Left: p, Top: p, Right: p, Bottom: p}) {
		t.Fatalf("compact padding = %+v, want InsetUnitMd (%d) on every side", got, p)
	}
	if p == comfy.Left {
		t.Fatalf("compact padding %d equals the comfortable %d", p, comfy.Left)
	}

	kb.SetCardCompact(false)
	if kb.tileByKey["a"] != a {
		t.Fatal("leaving compact rebuilt the tile")
	}
	if c := tileCaption(kb, "a"); c == nil || c.Text != "12m · Ticket board" {
		t.Fatalf("comfortable caption after compact = %v", c)
	}
	if core.FindByID(a, "kb.bar.a.steps") == nil {
		t.Fatal("leaving compact did not restore the bar row")
	}
	if got := a.EffectivePadding(); got != comfy {
		t.Fatalf("padding after compact = %+v, want the card's own %+v", got, comfy)
	}

	// The tile stays the same *Card across every card setting, and a choice
	// shows its field at Compact.
	kb.SetCardColorBy("parent")
	kb.SetShownCardFields([]string{"parent"})
	kb.SetCardCompact(true)
	if c := tileCaption(kb, "a"); c == nil || c.Text != "Ticket board" {
		t.Fatalf("compact with a choice caption = %v, want Ticket board", c)
	}
	kb.SetCardColorBy("")
	if kb.tileByKey["a"] != a {
		t.Fatal("a card setting rebuilt the tile")
	}
}

// TestKanbanCompactTilesAreShorter lays the same board out comfortable and
// compact: a tile comes out shorter even with a chosen progress field, whose
// bar moves onto the body row.
func TestKanbanCompactTilesAreShorter(t *testing.T) {
	kb := lookBoard()
	kb.SetShownCardFields([]string{"changed", "parent", "steps"})
	layoutBoard(kb, 600, 900)
	before := kb.tileByKey["a"].Bounds().H
	kb.SetCardCompact(true)
	layoutBoard(kb, 600, 900)
	if after := kb.tileByKey["a"].Bounds().H; after >= before {
		t.Fatalf("compact tile is %d tall, comfortable %d", after, before)
	}
}
