package inputs

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func TestKanbanZeroTone(t *testing.T) {
	var card KanbanCard
	var col KanbanColumn
	if card.BadgeTone != ToneNeutral || col.Tone != ToneNeutral {
		t.Fatal("a card or a lane that names no tone is not neutral")
	}
}

// eachToneTheme runs fn once under a hand-built Light and once under a
// hand-built Dark theme, restoring the active theme afterwards. (The themes
// package can't be imported here: it would close an import cycle through
// inputs.) Each theme gives every status role its own colours, so a tone read
// from the wrong role shows.
func eachToneTheme(t *testing.T, fn func(t *testing.T)) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	rgb := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	mk := func(dark bool) *theme.Theme {
		surface, onSurface := rgb(0xfa, 0xf8, 0xfc), rgb(0x1c, 0x1b, 0x1f)
		if dark {
			surface, onSurface = rgb(0x14, 0x12, 0x18), rgb(0xe6, 0xe0, 0xe9)
		}
		return &theme.Theme{Tokens: theme.Tokens{
			SpacingBase: 4, Surface: surface, OnSurface: onSurface, OutlineVariant: rgb(0x79, 0x74, 0x7e),
			Primary: rgb(0x67, 0x50, 0xa4), OnPrimary: rgb(0xff, 0xff, 0xff),
			Info: rgb(0x01, 0x58, 0xb0), OnInfo: rgb(0xff, 0xff, 0xff),
			InfoContainer: rgb(0xd0, 0xe4, 0xff), OnInfoContainer: rgb(0x00, 0x1d, 0x36),
			Success: rgb(0x1b, 0x6e, 0x2f), OnSuccess: rgb(0xff, 0xff, 0xff),
			SuccessContainer: rgb(0xb8, 0xf0, 0xc0), OnSuccessContainer: rgb(0x00, 0x21, 0x07),
			Warning: rgb(0xf5, 0xa6, 0x23), OnWarning: rgb(0x1c, 0x10, 0x00),
			WarningContainer: rgb(0xff, 0xdd, 0xb0), OnWarningContainer: rgb(0x29, 0x18, 0x00),
			Error: rgb(0xb3, 0x26, 0x1e), OnError: rgb(0xff, 0xff, 0xff),
			ErrorContainer: rgb(0xf9, 0xde, 0xdc), OnErrorContainer: rgb(0x41, 0x0e, 0x0b),
		}}
	}
	for _, th := range []struct {
		name string
		th   *theme.Theme
	}{{"Light", mk(false)}, {"Dark", mk(true)}} {
		t.Run(th.name, func(t *testing.T) {
			theme.SetTheme(th.th)
			fn(t)
		})
	}
}

// tileBodyRow is the children of a tile's body row (the body's first
// child), or none when the body is empty.
func tileBodyRow(tile *Card) []core.Widget {
	kids := tile.Body().Children()
	if len(kids) == 0 {
		return nil
	}
	if row, ok := kids[0].(*Container); ok {
		return row.Children()
	}
	return nil
}

func TestKanbanTileBadgeChip(t *testing.T) {
	eachToneTheme(t, testKanbanTileBadgeChip)
}

func testKanbanTileBadgeChip(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "A", Badge: "Needs person", BadgeTone: ToneWarning, Labels: []string{"ui"}, Assignees: []string{"Ada Lovelace"}},
		{Key: "b", Column: "todo", Title: "B"},
		{Key: "c", Column: "todo", Title: "C", Badge: "Queued"},
	})
	a := kb.tileByKey["a"]
	if a.Supporting() != "" {
		t.Fatalf("tile supporting = %q, want none (the badge is a chip)", a.Supporting())
	}
	row := tileBodyRow(a)
	badge, ok := row[0].(*Chip)
	if !ok || badge.ID() != "kb.badge.a" || badge.Text != "Needs person" {
		t.Fatalf("body row's first child = %v, want the badge chip", row[0])
	}
	if badge.ChipSize != ChipSizeSmall {
		t.Fatal("the badge chip is not small")
	}
	if badge.ChipVariant != ChipSoft || badge.Color != WidgetColorWarning || !badge.Fill.IsZero() || !badge.TextColor.IsZero() {
		t.Fatalf("badge chip = %v %v, want a Soft status chip in the Warning role", badge.ChipVariant, badge.Color)
	}
	if lbl, ok := row[1].(*Chip); !ok || lbl.Text != "ui" {
		t.Fatalf("body row's second child = %v, want the label chip", row[1])
	}
	// A card with no badge, labels or assignees has no body row.
	if got := tileBodyRow(kb.tileByKey["b"]); len(got) != 0 {
		t.Fatalf("a bare card's body = %v, want none", got)
	}
	// A neutral badge takes the neutral soft pair.
	cb := tileBodyRow(kb.tileByKey["c"])[0].(*Chip)
	if cb.ChipVariant != ChipSoft || cb.Color != WidgetColorDefault || !cb.Fill.IsZero() {
		t.Fatalf("neutral badge = %v %v, want a Soft status chip in the default role", cb.ChipVariant, cb.Color)
	}
	// A tone change rewrites the kept tile.
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "A", Badge: "Needs person", BadgeTone: ToneSuccess, Labels: []string{"ui"}, Assignees: []string{"Ada Lovelace"}},
		{Key: "b", Column: "todo", Title: "B"},
		{Key: "c", Column: "todo", Title: "C"},
	})
	if kb.tileByKey["a"] != a {
		t.Fatal("a tone change rebuilt the tile")
	}
	if got := tileBodyRow(a)[0].(*Chip); got.Color != WidgetColorSuccess {
		t.Fatalf("after a tone change the badge role = %v, want Success", got.Color)
	}
	if got := tileBodyRow(kb.tileByKey["c"]); len(got) != 0 {
		t.Fatalf("a card that lost its badge keeps a body row: %v", got)
	}
	if kanbanCardContentEqual(KanbanCard{Badge: "x"}, KanbanCard{Badge: "x", BadgeTone: ToneInfo}) {
		t.Fatal("kanbanCardContentEqual ignores BadgeTone")
	}
}

func TestKanbanTileDepth(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{{Key: "a", Column: "todo", Title: "A"}})
	tile := kb.tileByKey["a"]
	if tile.CardVariant != CardElevated {
		t.Fatalf("tile variant = %v, want Elevated", tile.CardVariant)
	}
	if tile.Fill != theme.TokenColor(theme.ColorSurfaceHighest) {
		t.Fatalf("tile fill = %v, want SurfaceHighest", tile.Fill)
	}
	tile.apply()
	if w := tile.Container.resolveStyle().BorderWidth; w != 0 {
		t.Fatalf("tile border at rest = %d, want none", w)
	}
	rest := tile.elevation()
	if rest < 1 {
		t.Fatalf("tile rest elevation = %d, want raised", rest)
	}
	tile.hot = true
	if hover := tile.elevation(); hover <= rest {
		t.Fatalf("hover elevation %d does not raise the tile above %d", hover, rest)
	}
	tile.hot = false
	kb.selectCard("a")
	tile.apply()
	if !tile.Selected() || tile.Container.BorderColor != theme.TokenColor(theme.ColorPrimary) || tile.Container.resolveStyle().BorderWidth <= 0 {
		t.Fatal("a selected tile is not ringed in Primary")
	}
}

func TestKanbanLaneTone(t *testing.T) {
	eachToneTheme(t, testKanbanLaneTone)
}

func testKanbanLaneTone(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{
		{Key: "plain", Title: "Plain"},
		{Key: "warn", Title: "Warn", Tone: ToneWarning, WipLimit: 1},
	})
	plain, warn := kb.laneByKey["plain"], kb.laneByKey["warn"]
	if plain.Fill != theme.TokenColor(theme.ColorSurfaceLow) {
		t.Fatalf("lane fill = %v, want SurfaceLow", plain.Fill)
	}
	if plain.Children()[0] != core.Widget(plain.accent) || plain.accent.ID() != "kb.col.plain.colaccent" {
		t.Fatalf("lane's first child = %v, want the accent bar", plain.Children()[0])
	}
	tok := theme.Active().Tokens
	nSolid, nSoft, nOn := toneColors(tok, ToneNeutral)
	if plain.accent.Fill.Resolve(tok) != nSolid {
		t.Fatalf("neutral accent = %v, want toneColors solid %v", plain.accent.Fill, nSolid)
	}
	if plain.count.Fill.Resolve(tok) != nSoft || plain.count.TextColor.Resolve(tok) != nOn {
		t.Fatalf("neutral count chip = %v / %v, want the toneColors soft pair", plain.count.Fill, plain.count.TextColor)
	}
	wSolid, wSoft, wOn := toneColors(tok, ToneWarning)
	if warn.accent.Fill.Resolve(tok) != wSolid {
		t.Fatalf("warning accent = %v, want toneColors solid %v", warn.accent.Fill, wSolid)
	}
	if warn.count.Color != WidgetColorDefault || warn.count.Fill.Resolve(tok) != wSoft || warn.count.TextColor.Resolve(tok) != wOn {
		t.Fatalf("warning count chip = %v %v / %v, want the toneColors soft pair", warn.count.Color, warn.count.Fill, warn.count.TextColor)
	}
	// Over the limit the count chip takes the Error role.
	kb.SetCards(laneCards("warn", 2))
	if warn.count.Color != WidgetColorError || !warn.count.Fill.IsZero() || !warn.count.TextColor.IsZero() {
		t.Fatalf("over-limit count chip = %v %v / %v, want the Error role", warn.count.Color, warn.count.Fill, warn.count.TextColor)
	}
	// The accent bar takes the lane's width, Space(1) high.
	layoutBoard(kb, 800, 400)
	inner := warn.Bounds().W - warn.EffectivePadding().Left - warn.EffectivePadding().Right
	if b := warn.accent.Bounds(); b.W != inner || b.H != tok.Space(1) {
		t.Fatalf("accent bar = %v, want %d wide and %d high", b, inner, tok.Space(1))
	}
}

func TestKanbanLayoutTone(t *testing.T) {
	l := KanbanLayout{Lanes: []KanbanColumn{
		{Key: "n", Title: "N"},
		{Key: "i", Title: "I", Tone: ToneInfo},
		{Key: "s", Title: "S", Tone: ToneSuccess},
		{Key: "w", Title: "W", Tone: ToneWarning},
		{Key: "e", Title: "E", Tone: ToneError},
		{Key: "p", Title: "P", Tone: TonePrimary},
	}}
	text := EncodeKanbanLayout(l)
	for _, w := range []string{`"tone":"info"`, `"tone":"success"`, `"tone":"warning"`, `"tone":"error"`, `"tone":"primary"`, `"v":1`} {
		if !strings.Contains(text, w) {
			t.Fatalf("encoded %s lacks %s", text, w)
		}
	}
	if strings.Count(text, `"tone"`) != 5 || strings.Contains(text, `"tone":""`) {
		t.Fatalf("encoded %s: neutral should omit tone", text)
	}
	back, err := DecodeKanbanLayout(text)
	if err != nil {
		t.Fatal(err)
	}
	for i, col := range back.Lanes {
		if col.Tone != l.Lanes[i].Tone {
			t.Fatalf("lane %s tone = %d, want %d", col.Key, col.Tone, l.Lanes[i].Tone)
		}
	}
	odd, err := DecodeKanbanLayout(`{"v":1,"lanes":[{"key":"x","tone":"mauve"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if odd.Lanes[0].Tone != ToneNeutral {
		t.Fatalf("unknown tone word decoded as %d, want neutral", odd.Lanes[0].Tone)
	}
}

func TestKanbanLaneEditorTonePicker(t *testing.T) {
	eachToneTheme(t, testKanbanLaneEditorTonePicker)
}

func testKanbanLaneEditorTonePicker(t *testing.T) {
	kb := editorBoard()
	store := newCountingLayoutStore()
	kb.SetLayoutStore(store)
	e := openLanes(kb)
	if core.FindByID(e, e.part("reset")) != nil {
		t.Fatal("the lane editor still has a Reset button")
	}
	if e.pool.tone.IsVisible() {
		t.Fatal("the pool shows a tone picker")
	}
	col := e.lanes["doing"]
	picker := col.tone
	if picker.ID() != col.part("tone") || !picker.IsVisible() {
		t.Fatalf("lane column tone picker = %q visible %v", picker.ID(), picker.IsVisible())
	}
	pals := picker.Palettes()
	if len(pals) != 1 || len(pals[0].Swatches) != 6 {
		t.Fatalf("tone picker palettes = %v, want one of six swatches", pals)
	}
	for i, want := range []string{"Neutral", "Info", "Success", "Warning", "Error", "Primary"} {
		sw := pals[0].Swatches[i]
		solid, _, _ := toneColors(theme.Active().Tokens, Tones()[i])
		if sw.Name != want || sw.Color != solid {
			t.Fatalf("swatch %d = %s (%v), want %s (%v)", i, sw.Name, sw.Color, want, solid)
		}
	}
	if picker.SelectedRef() != kanbanToneRef(ToneNeutral) {
		t.Fatalf("selected = %q, want the lane's neutral tone", picker.SelectedRef())
	}
	title := col.title
	// Pick Warning.
	picker.tiles[3].OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if got := kb.Columns()[1].Tone; got != ToneWarning {
		t.Fatalf("after picking Warning the lane tone = %d", got)
	}
	if len(store.saves) != 1 {
		t.Fatalf("a tone pick saved %d times, want 1", len(store.saves))
	}
	if kb.laneByKey["doing"].accent.Fill != theme.TokenColor(theme.ColorWarning) {
		t.Fatal("the tone pick did not show on the lane at once")
	}
	if e.lanes["doing"] != col || col.tone != picker || col.title != title || kb.settings.lanes != e {
		t.Fatal("a tone pick rebuilt the editor's widgets")
	}
	// setLane selects the current tone without firing an edit.
	kb.editLanes(func() []KanbanColumn {
		cols := kb.Columns()
		cols[1].Tone = ToneInfo
		return cols
	}())
	saves := len(store.saves)
	if picker.SelectedRef() != kanbanToneRef(ToneInfo) {
		t.Fatalf("selected = %q after the lane became Info", picker.SelectedRef())
	}
	e.sync()
	if len(store.saves) != saves {
		t.Fatal("syncing the picker fired an edit")
	}
}

func TestKanbanSetColumnsAfterEditIgnored(t *testing.T) {
	kb := editorBoard()
	e := openLanes(kb)
	e.setTitle("todo", "Backlog")
	shown := kb.Columns()
	kb.SetColumns([]KanbanColumn{{Key: "other", Title: "Other"}})
	got := kb.Columns()
	if len(got) != len(shown) || got[0].Title != "Backlog" {
		t.Fatalf("SetColumns after an edit changed the shown lanes: %v", got)
	}
}
