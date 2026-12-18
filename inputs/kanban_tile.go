package inputs

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanAvatarUnits is an assignee avatar's diameter in Space units (20dp).
const kanbanAvatarUnits = 5

// kanbanStripeUnits is the width of a tile's colour stripe in Space units.
const kanbanStripeUnits = 1

// buildTile composes one selectable, Elevated Card filled with the
// SurfaceHighest tone (lighter than the SurfaceLow lane, with no outline at
// rest; hover raises it and selection rings it in Primary): a head row in the media
// slot (the card's icon before its title), and a body row of the badge chip
// (in its tone's soft pair), the label chips, the field caption (or a spacer)
// and the assignee avatars, then one bar row per shown value with progress
// (fillBody). A card with none of badge, labels, assignees or shown values
// has an empty body. The card settings add the colour stripe at the leading
// edge and the compact density (syncTileLook).
// The title lives only in the head row — the card's own headline slot stays
// empty so it is drawn once.
// Unknown columns never reach here (ColumnCards filters); selection syncs
// after.
func (kb *Kanban) buildTile(col KanbanColumn, card KanbanCard) *Card {
	tile := NewCard(kb.ID() + ".card." + string(col.Key) + "." + string(card.Key))
	tile.SetCardVariant(CardElevated)
	tile.Fill = theme.TokenColor(theme.ColorSurfaceHighest)
	tile.Selectable = true
	kb.fillTile(tile, KanbanCard{}, card)
	key := card.Key
	tile.SubscribeClicked(func() {
		kb.selectCard(key)
		kb.clickPub.Publish(key)
	})
	tile.OnDoubleClick = func(ev *core.MouseEvent) {
		kb.activateCard(key)
		ev.Handled = true
	}
	tile.SetSelected(key == kb.selected && kb.selected != "")
	return tile
}

// updateTile rewrites a kept tile whose card content changed from prev to
// card. The tile itself (and so its hover state and position) is kept; only
// the slots whose content changed are rewritten: the head row is rebuilt
// only when the icon or its label changed, while a bare title change edits
// the kept title label's text in place.
func (kb *Kanban) updateTile(tile *Card, prev, card KanbanCard) {
	kb.fillTile(tile, prev, card)
}

// fillTile writes card's content into tile's slots, touching only what
// differs from prev (the zero card for a new tile). The head row lives in
// the media slot: it is rebuilt only when the icon or its label changed (or
// the row appears or vanishes), while a title-only change edits the kept
// title label's text. The card headline and supporting slots are never
// used — the title appears once, in the head row, and the badge is the body
// row's first chip. The body (fillBody) is rebuilt only when the badge, its
// tone, the labels, the assignees or the card's shown values changed.
func (kb *Kanban) fillTile(tile *Card, prev, card KanbanCard) {
	needHead := card.Icon != "" || card.Title != ""
	prevNeedHead := prev.Icon != "" || prev.Title != ""
	switch {
	case needHead && !prevNeedHead:
		tile.SetMedia(kb.tileHead(card))
	case !needHead && prevNeedHead:
		tile.SetMedia(nil)
	case needHead && prevNeedHead && (card.Icon != prev.Icon || card.IconLabel != prev.IconLabel):
		tile.SetMedia(kb.tileHead(card))
	case needHead && prevNeedHead && card.Title != prev.Title:
		if lbl, ok := core.FindByID(tile, kb.ID()+".title."+string(card.Key)).(*Label); ok {
			if lbl.Text != card.Title {
				lbl.SetText(card.Title)
			}
		} else {
			tile.SetMedia(kb.tileHead(card))
		}
	}
	if tile.Headline() != "" {
		tile.SetHeadline("")
	}
	// The badge is a chip in the body row, never supporting text.
	if tile.Supporting() != "" {
		tile.SetSupporting("")
	}
	kb.syncTileLook(tile, card)
	if prev.Key != "" && prev.Badge == card.Badge && prev.BadgeTone == card.BadgeTone &&
		slices.Equal(prev.Labels, card.Labels) && slices.Equal(prev.Assignees, card.Assignees) &&
		slices.Equal(kb.shownValues(prev), kb.shownValues(card)) {
		return
	}
	kb.fillBody(tile, card)
}

// kanbanTileLook is what the card settings decide for one tile: the values
// it shows, its stripe colour (striped false for none), the density and
// whether the person has made a field choice (a compact tile draws its
// fields only while they have).
type kanbanTileLook struct {
	vals    []kanbanShownValue
	stripe  theme.ColorValue
	striped bool
	compact bool
	chosen  bool
}

// tileLook answers card's look under the board's current card settings.
func (kb *Kanban) tileLook(card KanbanCard) kanbanTileLook {
	fill, ok := kb.stripeFill(card)
	return kanbanTileLook{vals: kb.shownValues(card), stripe: fill, striped: ok, compact: kb.cardCompact, chosen: kb.cardChoice != nil}
}

// equal reports whether two looks render the same tile. A change from no
// field choice to a choice (or back) counts even when the projected values
// are equal, because a compact tile draws its fields only under a choice.
func (a kanbanTileLook) equal(b kanbanTileLook) bool {
	return slices.Equal(a.vals, b.vals) && a.stripe == b.stripe && a.striped == b.striped && a.compact == b.compact && a.chosen == b.chosen
}

// stripeFill answers the fill of card's colour stripe, false when it has
// none: no colour-by field, one the vocabulary does not declare, or no
// value with text for it. A toned value takes its tone's solid token; an
// untoned one the colour an avatar labelled with the value's text takes
// (avatarLabelColor), so equal values share a colour. For a key given twice
// the first value wins.
func (kb *Kanban) stripeFill(card KanbanCard) (theme.ColorValue, bool) {
	f, ok := kb.colorByField()
	if !ok {
		return theme.ColorValue{}, false
	}
	for _, v := range card.Values {
		if v.Key != f.Key {
			continue
		}
		if v.Text == "" {
			return theme.ColorValue{}, false
		}
		if v.Tone != ToneNeutral {
			solid, _, _ := toneColors(theme.Active().Tokens, v.Tone)
			return theme.ColorValueForColor(solid), true
		}
		return theme.ColorValueForColor(avatarLabelColor(theme.Active().Tokens, v.Text)), true
	}
	return theme.ColorValue{}, false
}

// syncTileLook applies the card settings that are not body content to
// tile, changing only what differs: the leading stripe (kb.stripe.<card>, a
// Container Space(1) wide with the Pill shape and the stripeFill colour,
// spanning the tile's slot stack) or none, and the padding — InsetUnitMd on
// every side while compact, the card's own otherwise. The tile stays the
// same *Card.
func (kb *Kanban) syncTileLook(tile *Card, card KanbanCard) {
	tok := theme.Active().Tokens
	if fill, ok := kb.stripeFill(card); ok {
		stripe, _ := tile.Leading().(*Container)
		if stripe == nil {
			stripe = NewContainer(kb.ID() + ".stripe." + string(card.Key))
			stripe.SetShape(render.Pill)
			tile.SetLeading(stripe)
		}
		if w := tok.Space(kanbanStripeUnits); stripe.Hints.Min.W != w {
			stripe.SetMinSize(w, 0)
		}
		if stripe.Fill != fill {
			stripe.Fill = fill
			stripe.Repaint()
		}
	} else if tile.Leading() != nil {
		tile.SetLeading(nil)
	}
	if kb.cardCompact {
		p := tok.Space(theme.InsetUnitMd)
		pad := render.Box{Left: p, Top: p, Right: p, Bottom: p}
		if st := tile.Style(); st == nil || st.Padding != pad {
			tile.SetStyle(&render.Style{Padding: pad})
		}
	} else if tile.Style() != nil {
		tile.SetStyle(nil)
	}
}

// syncLookTheme re-applies every tile's look when the active theme changed
// since the last pass, so an untoned stripe follows the new theme's avatar
// colours and the compact padding its spacing. Called from Update.
func (kb *Kanban) syncLookTheme() {
	t := theme.Active()
	if t == kb.lookTheme {
		return
	}
	kb.lookTheme = t
	for key, tile := range kb.tileByKey {
		kb.syncTileLook(tile, kb.tileCards[key])
	}
}

// kanbanShownValue is one value a tile shows: the card's value for a shown
// field, with the field's label.
type kanbanShownValue struct {
	Label string
	Value KanbanCardValue
}

// shownValues projects card's values onto the shown fields, in vocabulary
// order: for each shown field the card's first value of that key, skipped
// when the card has none or when it carries no progress and no text. A
// value whose key is not declared never appears.
func (kb *Kanban) shownValues(card KanbanCard) []kanbanShownValue {
	if len(card.Values) == 0 {
		return nil
	}
	var out []kanbanShownValue
	for _, f := range kb.cardFields {
		if !kb.cardFieldShown(f) {
			continue
		}
		for _, v := range card.Values {
			if v.Key != f.Key {
				continue
			}
			if v.HasProgress || v.Text != "" {
				out = append(out, kanbanShownValue{Label: f.Label, Value: v})
			}
			break
		}
	}
	return out
}

// cardFieldShown reports whether field f shows: the person's choice when
// there is one, else f's Shown default.
func (kb *Kanban) cardFieldShown(f KanbanCardField) bool {
	if kb.cardChoice == nil {
		return f.Shown
	}
	return slices.Contains(kb.cardChoice, f.Key)
}

// fillBody rebuilds tile's body: a vertical stack of the body row and, at
// Comfortable, one bar row per shown value with progress. The body row holds
// the badge chip, the label chips (which give way), the caption — the shown
// values without progress, their texts joined with " · " in vocabulary
// order, a Caption label in OnSurfaceVariant that truncates with an ellipsis
// and whose hover text lists every shown value as "Label: text", one per
// line — or a spacer while there is no such text, then at Compact the
// progress values (each a bar row on the row itself), then the avatars. It
// is left out when it would hold nothing. A bar row is a linear ProgressBar
// in the value's tone (kanbanToneProgress) taking the spare width, then the
// value's text as a caption. While the board is compact and the person has
// made no field choice it shows neither the caption (the spacer stays) nor
// progress; a choice, empty included, shows its fields as at Comfortable,
// with progress on the body row instead of under it.
func (kb *Kanban) fillBody(tile *Card, card KanbanCard) {
	body := tile.Body()
	for _, ch := range slices.Clone(body.Children()) {
		body.RemoveChild(ch)
	}
	vals := kb.shownValues(card)
	if kb.cardCompact && kb.cardChoice == nil {
		vals = nil
	}
	var texts []string
	var tips []string
	progress := 0
	for _, sv := range vals {
		if sv.Value.Text != "" {
			tips = append(tips, sv.Label+": "+sv.Value.Text)
		}
		if !sv.Value.HasProgress && sv.Value.Text != "" {
			texts = append(texts, sv.Value.Text)
		}
		if sv.Value.HasProgress {
			progress++
		}
	}
	needRow := card.Badge != "" || len(card.Labels)+len(card.Assignees)+len(texts) > 0 ||
		(kb.cardCompact && progress > 0)
	tok := theme.Active().Tokens
	body.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitTight)))
	if needRow {
		body.AddChild(kb.bodyRow(card, texts, tips, vals))
	}
	if kb.cardCompact {
		return
	}
	for _, sv := range vals {
		if sv.Value.HasProgress {
			body.AddChild(kb.barRow(card, sv.Value))
		}
	}
}

// bodyRow builds a tile's body row (kb.row.<card>): badge, label chips, the
// field caption or a spacer, at Compact the progress values, avatars, cross-
// aligned to the centre. Its kanbanRowLayout makes the parts give way in
// order when the row is narrow: the caption first, then the compact progress
// bars (their texts stay), then the longest label chip, then the badge; the
// avatars and the progress texts never shrink. A progress value takes the
// place of the spacer, so the avatars stay at the row's trailing edge.
func (kb *Kanban) bodyRow(card KanbanCard, texts, tips []string, vals []kanbanShownValue) *Container {
	tok := theme.Active().Tokens
	row := NewContainer(kb.ID() + ".row." + string(card.Key))
	row.SetVariant(theme.ContainerPlain)
	rl := newKanbanRowLayout(tok.Space(theme.GapUnitTight))
	rl.Compact = kb.cardCompact
	row.SetLayout(rl)
	row.SetStretch(1, 0)
	if card.Badge != "" {
		row.AddChild(kb.badgeChip(card))
		rl.add(kanbanRowBadge)
	}
	for i, lb := range card.Labels {
		chip := NewChip(kb.ID()+".chip."+string(card.Key)+"."+strconv.Itoa(i), lb)
		chip.SetChipSize(ChipSizeSmall)
		chip.shrinkToFit = true
		chip.SetStretch(1, 0)
		row.AddChild(chip)
		rl.add(kanbanRowChip)
	}
	progress := 0
	if len(texts) > 0 {
		caption := NewLabel(kb.ID()+".fields."+string(card.Key), strings.Join(texts, " · "))
		caption.Typography = theme.UITextStyleCaption
		caption.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
		caption.Truncate = TruncateEllipsis
		caption.SetSelectable(false)
		caption.SetStretch(1, 0)
		caption.overflow.declare(caption, strings.Join(tips, "\n"))
		row.AddChild(caption)
		rl.add(kanbanRowCaption)
	}
	if kb.cardCompact {
		for _, sv := range vals {
			if sv.Value.HasProgress {
				row.AddChild(kb.barRow(card, sv.Value))
				rl.add(kanbanRowProgress)
				progress++
			}
		}
	}
	if len(texts) == 0 && progress == 0 {
		row.AddChild(NewSpacer(kb.ID() + ".spacer." + string(card.Key)))
		rl.add(kanbanRowSpacer)
	}
	if len(card.Assignees) == 1 {
		// A lone avatar needs no inter-avatar gap, so it stays a direct
		// row child.
		av := NewAvatar(kb.ID()+".av."+string(card.Key)+".0", kanbanInitials(card.Assignees[0]))
		av.Size = tok.Space(kanbanAvatarUnits)
		av.SetMinSize(av.Size, av.Size)
		row.AddChild(av)
		rl.add(kanbanRowFixed)
	} else if len(card.Assignees) > 1 {
		avatars := NewContainer(kb.ID() + ".avatars." + string(card.Key))
		avatars.SetVariant(theme.ContainerPlain)
		avatars.SetLayout(layout.NewHorizontalLayout(tok.Space(1.5)))
		avatars.SetLayoutCrossAlign(core.AlignCenter)
		for i, who := range card.Assignees {
			av := NewAvatar(kb.ID()+".av."+string(card.Key)+"."+strconv.Itoa(i), kanbanInitials(who))
			av.Size = tok.Space(kanbanAvatarUnits)
			av.SetMinSize(av.Size, av.Size)
			avatars.AddChild(av)
		}
		row.AddChild(avatars)
		rl.add(kanbanRowFixed)
	}
	if kb.cardCompact && len(texts) == 0 && progress > 0 && len(tips) > 0 {
		// No caption hosts the values' hover text, so the row does: it names
		// every progress value, including any the row had to leave out.
		tip := AttachToolTip(row, strings.Join(tips, "\n"))
		row.AddChild(tip)
		rl.add(kanbanRowIgnored)
	}
	return row
}

// barRow builds one progress row (kb.bar.<card>.<field>): a linear
// ProgressBar (kb.progress.<card>.<field>) in the value's tone taking the
// spare width over an OutlineVariant groove, then the value's text
// (kb.progresstext.<card>.<field>) as an OnSurfaceVariant caption, never
// narrower than its text, when it has one.
func (kb *Kanban) barRow(card KanbanCard, v KanbanCardValue) *Container {
	tok := theme.Active().Tokens
	id := string(card.Key) + "." + v.Key
	row := NewContainer(kb.ID() + ".bar." + id)
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitTight)))
	row.SetLayoutCrossAlign(core.AlignCenter)
	row.SetStretch(1, 0)
	bar := NewProgressBar(kb.ID() + ".progress." + id)
	bar.Variant = kanbanToneProgress(v.Tone)
	// The default groove is the tile's own SurfaceHighest fill, so on a
	// tile it would vanish: the groove takes the lanes' neutral accent.
	bar.TrackColor = theme.TokenColor(theme.ColorOutlineVariant)
	bar.SetValue(v.Progress)
	bar.SetStretch(1, 0)
	if kb.cardCompact {
		// On the body row the bar is the first thing to give way, and a bar
		// narrower than Space(8) reads as a stray dot: it drops out while
		// the text stays.
		bar.SetMinSize(0, 0)
		row.AddChild(kanbanProgressBar{ProgressBar: bar})
	} else {
		row.AddChild(bar)
	}
	if v.Text != "" {
		lbl := NewLabel(kb.ID()+".progresstext."+id, v.Text)
		lbl.Typography = theme.UITextStyleCaption
		lbl.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
		lbl.SetSelectable(false)
		// The text keeps its whole width; the bar gives way when the row
		// is short.
		sz := lbl.Measure(render.Constraints{})
		lbl.SetMinSize(sz.W, 0)
		row.AddChild(lbl)
	}
	return row
}

// kanbanToneProgress is the ProgressBar variant a value's tone colours its
// bar with; neutral (and any unknown tone) is the default variant.
func kanbanToneProgress(tone Tone) ProgressVariant {
	switch tone {
	case ToneInfo:
		return ProgressInfo
	case ToneSuccess:
		return ProgressSuccess
	case ToneWarning:
		return ProgressWarning
	case ToneError:
		return ProgressError
	}
	return ProgressDefault
}

// badgeChip builds a card's badge: a small chip in the soft pair of the
// card's BadgeTone (a status chip), the first child of the body row. It
// shrinks to fit like a label chip, so the body row can take width from it
// last, after the caption, the progress bars and the labels, and it
// ellipsises with its full text on hover.
func (kb *Kanban) badgeChip(card KanbanCard) *Chip {
	chip := NewStatusChip(kb.ID()+".badge."+string(card.Key), card.Badge, "", card.BadgeTone)
	chip.shrinkToFit = true
	return chip
}

// tileHead builds a tile's head row for the media slot: the card's icon in
// the Primary colour (with IconLabel as its hover text) followed by the
// title as a wrapping Subtitle label. Nil when the card has neither icon
// nor title, so the tile has no media slot at all. A card with no icon
// holds only the title, starting at the row's left edge.
func (kb *Kanban) tileHead(card KanbanCard) core.Widget {
	if card.Icon == "" && card.Title == "" {
		return nil
	}
	tok := theme.Active().Tokens
	row := NewContainer(kb.ID() + ".head." + string(card.Key))
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitTight)))
	row.SetLayoutCrossAlign(core.AlignStart)
	if card.Icon != "" {
		icon := NewLabel(kb.ID()+".icon."+string(card.Key), "")
		icon.IconName = card.Icon
		icon.IconSize = tok.Space(theme.IconUnitSm)
		icon.TextColor = theme.TokenColor(theme.ColorPrimary)
		icon.SetSelectable(false)
		if card.IconLabel != "" {
			icon.AddChild(AttachToolTip(icon, card.IconLabel))
		}
		row.AddChild(icon)
	}
	if card.Title != "" {
		title := NewLabel(kb.ID()+".title."+string(card.Key), card.Title)
		title.Typography = theme.UITextStyleSubtitle
		title.Wrap = true
		title.SetStretch(1, 0)
		row.AddChild(title)
	}
	return row
}

// kanbanCardContentEqual reports whether two cards render the same tile.
func kanbanCardContentEqual(a, b KanbanCard) bool {
	return a.Title == b.Title && a.Badge == b.Badge && a.BadgeTone == b.BadgeTone && a.Icon == b.Icon && a.IconLabel == b.IconLabel &&
		slices.Equal(a.Labels, b.Labels) && slices.Equal(a.Assignees, b.Assignees) && slices.Equal(a.Values, b.Values)
}

// tileKey recovers a tile's card key from the reconcile index.
func (kb *Kanban) tileKey(tile *Card) data.Key {
	return kb.tileKeys[tile]
}

// kanbanInitials shortens "Ada Lovelace" to "AL" for the tile avatar.
func kanbanInitials(name string) string {
	var out []rune
	prevSpace := true
	for _, r := range name {
		if r == ' ' || r == '\t' {
			prevSpace = true
			continue
		}
		if prevSpace && len(out) < 2 {
			out = append(out, r)
		}
		prevSpace = false
	}
	if len(out) == 0 {
		return name
	}
	return string(out)
}
