package inputs

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// fieldVocabulary is a host's card-field vocabulary for the tests: two text
// fields shown by default, a hidden text field and a progress field.
func fieldVocabulary() []KanbanCardField {
	return []KanbanCardField{
		{Key: "changed", Label: "Changed", Shown: true},
		{Key: "parent", Label: "Parent", Shown: true},
		{Key: "created", Label: "Created"},
		{Key: "steps", Label: "Steps", Shown: true},
	}
}

// fieldsBoard is one lane with card a carrying every kind of value, card b
// none.
func fieldsBoard() *Kanban {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCardFields(fieldVocabulary())
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "A", Badge: "Open", Assignees: []string{"Ada Lovelace"}, Values: []KanbanCardValue{
			// Out of vocabulary order on purpose: the tile follows the
			// vocabulary, not the card.
			{Key: "parent", Text: "Ticket board"},
			{Key: "changed", Text: "12m"},
			{Key: "created", Text: "3d"},
			{Key: "steps", Text: "3 of 7", Progress: 3.0 / 7, HasProgress: true, Tone: ToneSuccess},
			{Key: "ghost", Text: "undeclared"},
		}},
		{Key: "b", Column: "todo", Title: "B", Badge: "Open"},
	})
	return kb
}

// tileCaption is card key's field caption label, or nil.
func tileCaption(kb *Kanban, key string) *Label {
	l, _ := core.FindByID(kb.tileByKey[data.Key(key)], kb.ID()+".fields."+key).(*Label)
	return l
}

func TestKanbanCardFieldsDedupe(t *testing.T) {
	kb := NewKanban("kb")
	in := []KanbanCardField{{Key: "x", Label: "First"}, {Key: "y", Label: "Y"}, {Key: "x", Label: "Second", Shown: true}}
	kb.SetCardFields(in)
	want := []KanbanCardField{{Key: "x", Label: "First"}, {Key: "y", Label: "Y"}}
	got := kb.CardFields()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CardFields = %v, want %v (a duplicate keeps the first)", got, want)
	}
	got[0].Label = "edited"
	if kb.CardFields()[0].Label != "First" {
		t.Fatal("CardFields is not a copy")
	}
}

func TestKanbanShownCardFieldsDefaultAndChoice(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetCardFields(fieldVocabulary())
	if got, want := kb.ShownCardFields(), []string{"changed", "parent", "steps"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("default ShownCardFields = %v, want the Shown fields %v", got, want)
	}
	// A choice shows in vocabulary order and drops undeclared keys.
	kb.SetShownCardFields([]string{"created", "gone", "changed"})
	if got, want := kb.ShownCardFields(), []string{"changed", "created"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("chosen ShownCardFields = %v, want %v", got, want)
	}
	// A field the vocabulary stops declaring stops showing.
	kb.SetCardFields(fieldVocabulary()[:2])
	if got, want := kb.ShownCardFields(), []string{"changed"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after the vocabulary dropped created, ShownCardFields = %v, want %v", got, want)
	}
	// An empty choice shows nothing.
	kb.SetShownCardFields([]string{})
	if got := kb.ShownCardFields(); len(got) != 0 {
		t.Fatalf("empty choice shows %v", got)
	}
}

func TestKanbanSetShownCardFieldsSavesOncePublishesOnce(t *testing.T) {
	store := newCountingLayoutStore()
	kb := fieldsBoard()
	kb.SetLayoutStore(store)
	var pubs []KanbanLayout
	kb.SubscribeLayoutChanged(func(l KanbanLayout) { pubs = append(pubs, l) })
	a := kb.tileByKey["a"]

	kb.SetShownCardFields([]string{"created"})
	if len(store.saves) != 1 || len(pubs) != 1 {
		t.Fatalf("saves = %d, publishes = %d, want one each", len(store.saves), len(pubs))
	}
	if got := pubs[0].Card.Fields; !reflect.DeepEqual(got, []string{"created"}) {
		t.Fatalf("published Card.Fields = %v", got)
	}
	// Shown at once, on the same tile.
	if kb.tileByKey["a"] != a {
		t.Fatal("a shown-fields change rebuilt the tile")
	}
	if c := tileCaption(kb, "a"); c == nil || c.Text != "3d" {
		t.Fatalf("caption after the choice = %v, want 3d", c)
	}
	// The same choice again changes nothing.
	kb.SetShownCardFields([]string{"created"})
	if len(store.saves) != 1 || len(pubs) != 1 {
		t.Fatalf("an unchanged choice saved or published: saves %d, publishes %d", len(store.saves), len(pubs))
	}
	// A fresh board over the same store loads the choice, replacing the
	// default.
	again := fieldsBoard()
	again.SetLayoutStore(store)
	if got := again.ShownCardFields(); !reflect.DeepEqual(got, []string{"created"}) {
		t.Fatalf("reloaded ShownCardFields = %v, want [created]", got)
	}
	if c := tileCaption(again, "a"); c == nil || c.Text != "3d" {
		t.Fatalf("reloaded caption = %v, want 3d", c)
	}
}

// countingSource counts its page fetches.
type countingSource struct {
	*KanbanSliceSource
	pages int
}

func (s *countingSource) Page(parent data.Key, offset, limit int, done func(data.Page[KanbanCard], error)) {
	s.pages++
	s.KanbanSliceSource.Page(parent, offset, limit, done)
}

func TestKanbanShownCardFieldsMakeNoFetch(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCardFields(fieldVocabulary())
	src := &countingSource{KanbanSliceSource: NewKanbanSliceSource()}
	src.SetAll([]KanbanCard{{Key: "a", Column: "todo", Title: "A", Values: []KanbanCardValue{{Key: "changed", Text: "12m"}, {Key: "created", Text: "3d"}}}})
	kb.SetSource(src)
	kb.Update()
	tile := kb.tileByKey["a"]
	if tile == nil {
		t.Fatal("the bound source built no tile")
	}
	before := src.pages
	kb.SetShownCardFields([]string{"created"})
	kb.Update()
	if src.pages != before {
		t.Fatalf("a shown-fields change fetched %d pages", src.pages-before)
	}
	if kb.tileByKey["a"] != tile {
		t.Fatal("a shown-fields change rebuilt the tile")
	}
	if c := tileCaption(kb, "a"); c == nil || c.Text != "3d" {
		t.Fatalf("caption = %v, want 3d", c)
	}
}

func TestKanbanLayoutCardFieldsWire(t *testing.T) {
	lanes := []KanbanColumn{{Key: "todo", Title: "To Do"}}
	text := EncodeKanbanLayout(KanbanLayout{Lanes: lanes})
	if strings.Contains(text, `"card"`) {
		t.Fatalf("a nil choice encoded a card part: %s", text)
	}
	empty := EncodeKanbanLayout(KanbanLayout{Lanes: lanes, Card: KanbanCardLayout{Fields: []string{}}})
	if !strings.Contains(empty, `"card":{"fields":[]}`) || !strings.Contains(empty, `"v":1`) {
		t.Fatalf("an empty choice encoded as %s, want card.fields [] at v 1", empty)
	}
	got, err := DecodeKanbanLayout(empty)
	if err != nil || got.Card.Fields == nil || len(got.Card.Fields) != 0 {
		t.Fatalf("empty choice decoded to %#v (%v), want an empty non-nil list", got.Card.Fields, err)
	}
	some := KanbanLayout{Lanes: lanes, Card: KanbanCardLayout{Fields: []string{"changed", "parent"}}}
	got, err = DecodeKanbanLayout(EncodeKanbanLayout(some))
	if err != nil || !reflect.DeepEqual(got, some) {
		t.Fatalf("round trip = %#v (%v), want %#v", got, err, some)
	}
	// Text from before card fields decodes to no choice.
	old, err := DecodeKanbanLayout(`{"v":1,"lanes":[{"key":"todo","title":"To Do"}]}`)
	if err != nil || old.Card.Fields != nil {
		t.Fatalf("old text decoded Card.Fields = %#v (%v), want nil", old.Card.Fields, err)
	}
}

func TestKanbanTileFieldCaption(t *testing.T) {
	kb := fieldsBoard()
	row := tileBodyRow(kb.tileByKey["a"])
	// badge, caption, avatar.
	if len(row) != 3 {
		t.Fatalf("body row = %v, want badge, caption, avatar", row)
	}
	if b, ok := row[0].(*Chip); !ok || b.ID() != "kb.badge.a" {
		t.Fatalf("row[0] = %v, want the badge", row[0])
	}
	c, ok := row[1].(*Label)
	if !ok || c.ID() != "kb.fields.a" {
		t.Fatalf("row[1] = %v, want the field caption", row[1])
	}
	if _, ok := row[2].(*Avatar); !ok {
		t.Fatalf("row[2] = %v, want the avatar", row[2])
	}
	// Vocabulary order; created is not shown, steps carries progress so its
	// text stays out, and the undeclared ghost never shows.
	if c.Text != "12m · Ticket board" {
		t.Fatalf("caption = %q, want %q", c.Text, "12m · Ticket board")
	}
	if c.Truncate != TruncateEllipsis {
		t.Fatal("the caption does not truncate with an ellipsis")
	}
	if c.overflow.tip == nil {
		t.Fatal("the caption has no hover text")
	}
	wantTip := "Changed: 12m\nParent: Ticket board\nSteps: 3 of 7"
	if got := c.overflow.tip.Text; got != wantTip {
		t.Fatalf("caption hover text = %q, want %q", got, wantTip)
	}
	// No shown values: the spacer stays.
	rowB := tileBodyRow(kb.tileByKey["b"])
	if len(rowB) != 2 {
		t.Fatalf("card b's row = %v, want badge and spacer", rowB)
	}
	if _, ok := rowB[1].(*Spacer); !ok {
		t.Fatalf("card b's row[1] = %v, want the spacer", rowB[1])
	}
}

func TestKanbanTileFieldCaptionSkipsEmpty(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCardFields(fieldVocabulary())
	kb.SetCards([]KanbanCard{{Key: "a", Column: "todo", Title: "A", Values: []KanbanCardValue{
		{Key: "changed", Text: ""},
		{Key: "parent", Text: "Epic"},
	}}})
	c := tileCaption(kb, "a")
	if c == nil || c.Text != "Epic" {
		t.Fatalf("caption = %v, want just Epic", c)
	}
	if got := c.overflow.tip.Text; got != "Parent: Epic" {
		t.Fatalf("hover text = %q, want Parent: Epic", got)
	}
}

func TestKanbanTileProgressRow(t *testing.T) {
	kb := fieldsBoard()
	body := kb.tileByKey["a"].Body().Children()
	if len(body) != 2 {
		t.Fatalf("body = %v, want the body row and one bar row", body)
	}
	bar, ok := body[1].(*Container)
	if !ok || bar.ID() != "kb.bar.a.steps" {
		t.Fatalf("body[1] = %v, want the steps bar row", body[1])
	}
	kids := bar.Children()
	if len(kids) != 2 {
		t.Fatalf("bar row = %v, want the bar and its text", kids)
	}
	pb, ok := kids[0].(*ProgressBar)
	if !ok || pb.Form != ProgressLinear || pb.Variant != ProgressSuccess || pb.Value != 3.0/7 {
		t.Fatalf("bar = %+v, want a linear Success bar at 3/7", kids[0])
	}
	if l, ok := kids[1].(*Label); !ok || l.Text != "3 of 7" {
		t.Fatalf("bar text = %v, want 3 of 7", kids[1])
	}
	if c := tileCaption(kb, "a"); strings.Contains(c.Text, "3 of 7") {
		t.Fatalf("the progress text is repeated in the caption %q", c.Text)
	}
	// A neutral tone takes the default variant.
	if kanbanToneProgress(ToneNeutral) != ProgressDefault || kanbanToneProgress(ToneError) != ProgressError ||
		kanbanToneProgress(ToneWarning) != ProgressWarning || kanbanToneProgress(ToneInfo) != ProgressInfo {
		t.Fatal("tone to progress variant mapping is wrong")
	}
}

func TestKanbanTileValuesChangeKeepsTile(t *testing.T) {
	kb := fieldsBoard()
	a := kb.tileByKey["a"]
	head := core.FindByID(a, "kb.head.a")
	cards := kb.Cards()
	cards[0].Values = []KanbanCardValue{{Key: "changed", Text: "13m"}}
	kb.SetCards(cards)
	if kb.tileByKey["a"] != a {
		t.Fatal("a values change rebuilt the tile")
	}
	if core.FindByID(a, "kb.head.a") != head {
		t.Fatal("a values change rebuilt the head row")
	}
	if c := tileCaption(kb, "a"); c == nil || c.Text != "13m" {
		t.Fatalf("caption = %v, want 13m", c)
	}
	if core.FindByID(a, "kb.bar.a.steps") != nil {
		t.Fatal("the dropped progress value left its bar row")
	}
}

// TestKanbanTileCaptionTruncatesBeforeAvatars lays a narrow lane out with a
// long caption and two assignees: the caption drops text and ends before
// the avatars start.
func TestKanbanTileCaptionTruncatesBeforeAvatars(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCardFields(fieldVocabulary())
	kb.SetCards([]KanbanCard{{Key: "a", Column: "todo", Title: "A", Badge: "Open",
		Assignees: []string{"Ada Lovelace", "Grace Hopper"},
		Values: []KanbanCardValue{
			{Key: "changed", Text: "12 minutes ago"},
			{Key: "parent", Text: "Plan 448 — review the lanes of the ticket board"},
		}}})
	w, h := 280, 400
	layoutBoard(kb, w, h)
	s := canvas.NewCPUSurface(w, h)
	kb.Draw(s)
	c := tileCaption(kb, "a")
	if !c.overflow.droppedNow() {
		t.Fatalf("a long caption in a narrow lane dropped nothing (width %d)", c.Bounds().W)
	}
	av := core.FindByID(kb.tileByKey["a"], "kb.avatars.a")
	if av == nil {
		t.Fatal("no avatars container")
	}
	if c.Bounds().Right() > av.Bounds().X {
		t.Fatalf("caption %v runs into the avatars %v", c.Bounds(), av.Bounds())
	}
	if tb := kb.tileByKey["a"].Bounds(); av.Bounds().Right() > tb.Right() {
		t.Fatalf("avatars %v leave the tile %v", av.Bounds(), tb)
	}
}
