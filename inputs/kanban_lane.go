package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanLaneMinWidthUnits is a lane's minimum width in Space units: wide
// enough for a tile's title, badge and a row of chips without squeezing.
const kanbanLaneMinWidthUnits = 60

// kanbanMinHeightUnits is the board's minimum height in Space units: a lane's
// padding (2 + 2), its accent bar and the gap under it (1 + 1), its header
// row (a small chip, 6), the gap under it (1) and two tiles of a title and a
// badge (2 × 20, with the 1 gap between them).
const kanbanMinHeightUnits = 2 + 2 + 1 + 1 + 6 + 1 + 2*20 + 1

// kanbanLane is one board column: a SurfaceLow surface holding the tone accent
// bar and a header row (title, age caption and count chip) above a body of tiles that scrolls on its own.
// Its fixed part is declared in kanban_lane.glimmer.go; the tiles, the show-more
// button and the empty label are the board's to place (kanban_reconcile.go).
//
// **invariant:** children are the accent bar, the header row and the body, then the empty
// label only while the lane's column has no cards and the lane is not a
// loading lane; the body holds the lane's shown tiles in card order, then
// the show-more button only while cards are held back (LaneLimit) — plus
// the board's drop target rows only while a card drag is active (at the
// top with a guide, at the drop index without one). A loading lane — no
// cards while the board awaits its first answer from a bound source —
// holds exactly two Skeleton placeholders in its body instead of tiles,
// no empty label, and a hidden count chip.
// **invariant:** the accent bar takes the column tone's solid token and the
// count chip its soft pair (toneColors); the count chip reads the
// column's true card count ("n", or "n / limit" under a WIP limit) and takes
// the Error colour role instead only while the count is over the limit.
// The count chip is hidden (never disabled) while the lane is a loading
// lane, and shows again when the first answer arrives or the lane gains
// a card.
// **invariant:** the age caption reads "last N days" ("last day" for 1) while
// the column has a cap and the board's source is age-scoped, hidden otherwise
// (hidden, never disabled); the title still truncates first when the header
// is tight.
type kanbanLane struct {
	*Container

	key data.Key

	// accent is the tone accent bar, the lane's first child.
	accent *Container
	head   *Container
	title  *Label
	age    *Label
	count  *Chip
	body   *Container
	// empty is the "No cards" label, mounted only while the column is
	// empty and the lane is not a loading lane.
	empty *Label
	// loading holds the two Skeleton placeholders of a loading lane,
	// in body order; nil when the lane is not loading.
	loading []*Skeleton
	// more is the "Show N more" button, placed under the tiles only while
	// the board holds cards back (see moreButton).
	more *Button
}

// newKanbanLane builds the lane for column key on the board with id boardID.
// The lane is <board>.col.<key>; its parts take the lane's id plus a suffix
// (<lane>.colhead, .coltitle, .colcount, .colbody, .colmore, .colempty) — the
// id form a .glimmer.go Build may declare (a literal, or <recv>.ID()+suffix).
func newKanbanLane(boardID string, key data.Key) *kanbanLane {
	l := &kanbanLane{
		Container: NewContainer(boardID + ".col." + string(key)),
		key:       key,
	}
	l.SetSelf(l)
	l.Build()
	l.wire()
	return l
}

// part is the id of the lane's named part: <lane>.<name>.
func (l *kanbanLane) part(name string) string {
	return l.ID() + "." + name
}

// wire resolves the parts Build declared and sets the lane's surface tone, a
// style field Build may not assign on its receiver, and the age caption's
// OnSurfaceVariant text colour, which the designer form does not carry. The
// lane is the quieter SurfaceLow tone so the SurfaceHighest tiles on it read
// as raised, not sunken.
func (l *kanbanLane) wire() {
	l.Fill = theme.TokenColor(theme.ColorSurfaceLow)
	l.accent = core.FindByID(l, l.part("colaccent")).(*Container)
	l.head = core.FindByID(l, l.part("colhead")).(*Container)
	l.title = core.FindByID(l, l.part("coltitle")).(*Label)
	l.age = core.FindByID(l, l.part("colage")).(*Label)
	l.age.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
	l.count = core.FindByID(l, l.part("colcount")).(*Chip)
	l.body = core.FindByID(l, l.part("colbody")).(*Container)
}

// Measure reports the lane at its minimum width, never its content's natural
// width, so every lane starts from the same width and the lanes row's stretch
// shares the spare width out equally.
func (l *kanbanLane) Measure(c render.Constraints) render.Size {
	sz := l.Container.Measure(c)
	sz.W = max(l.Hints.Min.W, theme.Active().Tokens.Space(kanbanLaneMinWidthUnits))
	return sz
}

// setHeader writes the accent bar, the title, the age caption and the count chip for col
// holding n cards. The caption reads "last N days" ("last day" for 1) while
// the lane has a cap and ageAvailable (the board's source is age-scoped), and
// is hidden otherwise. The count chip is hidden (never disabled) while
// loading (the lane holds no card and the board awaits its first answer)
// and visible otherwise.
func (l *kanbanLane) setHeader(col KanbanColumn, n int, ageAvailable, loading bool) {
	if l.title.Text != col.Title {
		l.title.SetText(col.Title)
	}
	if col.MaxAgeDays > 0 && ageAvailable {
		text := "last " + strconv.Itoa(col.MaxAgeDays) + " days"
		if col.MaxAgeDays == 1 {
			text = "last day"
		}
		if l.age.Text != text {
			l.age.SetText(text)
		}
		setVisibleIfChanged(l.age, true)
	} else {
		setVisibleIfChanged(l.age, false)
	}
	text := strconv.Itoa(n)
	if col.WipLimit > 0 {
		text += " / " + strconv.Itoa(col.WipLimit)
	}
	if l.count.Text != text {
		l.count.SetText(text)
	}
	// The accent bar takes the tone's solid colour and the count chip its
	// soft pair; over the limit the chip takes the Error role instead (its
	// fill and text then follow the role).
	solid, fill, txt := toneColors(theme.Active().Tokens, col.Tone)
	if accent := theme.ColorValueForColor(solid); l.accent.Fill != accent {
		l.accent.Fill = accent
		l.accent.Repaint()
	}
	role, chipFill, chipText := WidgetColorDefault, theme.ColorValueForColor(fill), theme.ColorValueForColor(txt)
	if col.WipLimit > 0 && n > col.WipLimit {
		role, chipFill, chipText = WidgetColorError, theme.ColorValue{}, theme.ColorValue{}
	}
	if l.count.Color != role || l.count.Fill != chipFill || l.count.TextColor != chipText {
		l.count.Color = role
		l.count.Fill = chipFill
		l.count.TextColor = chipText
		l.count.Repaint()
	}
	setVisibleIfChanged(l.count, !loading)
}

// syncLoading mounts the lane's two Skeleton placeholders while it is a
// loading lane (no cards while the board awaits its first answer) and
// removes them when it stops being one. The body takes the lane's spare
// height while it holds them.
func (l *kanbanLane) syncLoading(loading bool) {
	if loading {
		l.body.SetStretch(1, 1)
		if l.loading == nil {
			l.loading = make([]*Skeleton, 0, 2)
			for i := 0; i < 2; i++ {
				s := NewSkeleton(l.part("colload." + strconv.Itoa(i)))
				s.Variant = SkeletonRounded
				s.HeightUnits = 20
				l.loading = append(l.loading, s)
			}
		}
		return
	}
	l.loading = nil
}

// syncEmpty mounts the "No cards" label while the column has no cards and
// removes it once it has some. An empty body gives up the lane's spare
// height, so the label sits right under the header. A loading lane mounts
// no empty label; its body takes the spare height for the placeholders.
func (l *kanbanLane) syncEmpty(n int, loading bool) {
	if loading {
		l.body.SetStretch(1, 1)
		l.hideEmpty()
		return
	}
	if n == 0 {
		l.body.SetStretch(1, 0)
	} else {
		l.body.SetStretch(1, 1)
	}
	if n == 0 && l.empty == nil {
		l.empty = NewLabel(l.part("colempty"), "No cards")
		l.empty.Typography = theme.UITextStyleCaption
		l.empty.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
		l.AddChild(l.empty)
		return
	}
	if n > 0 && l.empty != nil {
		l.RemoveChild(l.empty)
		l.empty = nil
	}
}

// hideEmpty removes the "No cards" label if mounted, for a board whose own
// empty state fills the body and speaks for every lane.
func (l *kanbanLane) hideEmpty() {
	if l.empty != nil {
		l.RemoveChild(l.empty)
		l.empty = nil
	}
}

// moreButton returns the "Show N more" button while held cards are held back, or
// nil (dropping the old one) when none are. The button stays the same widget
// while it is needed; only its text follows N. Clicking it calls expand with
// the lane's key.
func (l *kanbanLane) moreButton(held int, expand func(data.Key)) *Button {
	if held <= 0 {
		if l.more != nil {
			l.body.RemoveChild(l.more)
			l.more = nil
		}
		return nil
	}
	text := "Show " + strconv.Itoa(held) + " more"
	if l.more == nil {
		l.more = NewButton(l.part("colmore"), text)
		l.more.SetVariant(theme.ButtonText)
		l.more.SetFullWidth(true)
		key := l.key
		l.more.SubscribeClicked(func() { expand(key) })
	} else if l.more.Text != text {
		l.more.SetText(text)
	}
	return l.more
}

// tiles returns the body's tiles in order (the show-more button excluded).
func (l *kanbanLane) tiles() []*Card {
	var out []*Card
	for _, ch := range l.body.Children() {
		if tile, ok := ch.(*Card); ok {
			out = append(out, tile)
		}
	}
	return out
}
