package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanDropZone is one drop target row: the visible form of one
// KanbanMoveTarget while a card drag is active. A Plain container with the
// Soft shape holding one caption label, it draws its children, then the
// shared drop ring while it is armed or hovered, and nothing otherwise —
// the ring is the one signal, as on the lane editor's columns.
//
// **invariant:** target is the move this row stands for, lane the lane
// collecting its value, card the dragged card (whose title shows while the
// target names no label). armed is lit for every row while a drag is
// active; hovered only for the resolved row under the cursor.
type kanbanDropZone struct {
	*Container

	target KanbanMoveTarget
	lane   data.Key
	card   data.Key

	label *Label

	armed   bool
	hovered bool
}

// newKanbanDropZone builds the row <id> for target in lane while card is
// dragged. An empty target label shows the dragged card's title.
func newKanbanDropZone(id string, kb *Kanban, target KanbanMoveTarget, lane, card data.Key) *kanbanDropZone {
	z := &kanbanDropZone{Container: NewContainer(id), target: target, lane: lane, card: card}
	z.SetSelf(z)
	z.Build()
	z.wire(kb)
	return z
}

// wire resolves the part Build declared and writes the row's text: the
// target's label, or the dragged card's title while it names none.
func (z *kanbanDropZone) wire(kb *Kanban) {
	z.label = core.FindByID(z, z.ID()+".label").(*Label)
	text := z.target.Label
	if text == "" {
		for _, c := range kb.cards {
			if c.Key == z.card {
				text = c.Title
				break
			}
		}
	}
	z.label.SetText(text)
}

// dropZoneMinHeight is the row's minimum height: one tile's headline and
// supporting lines plus the row's own padding, read live from the theme.
func dropZoneMinHeight() int {
	tok := theme.Active().Tokens
	head := tok.UITextStyles[theme.UITextStyleSubtitle].LineHeight
	if head <= 0 {
		head = tok.UITextStyles[theme.UITextStyleSubtitle].FontSize
	}
	sup := tok.UITextStyles[theme.UITextStyleBody].LineHeight
	if sup <= 0 {
		sup = tok.UITextStyles[theme.UITextStyleBody].FontSize
	}
	return 2*tok.Space(theme.InsetUnitSm) + head + sup
}

// bodyBreathingPad is the padding a lane body holding rows takes while a
// drag is active: Space(1) on every side, room for the 2px ring the rows
// draw outside their bounds without the body's clip cutting it.
func bodyBreathingPad() render.Box {
	p := theme.Active().Tokens.Space(1)
	return render.Box{Left: p, Top: p, Right: p, Bottom: p}
}

// setArmed flips the faint ring, repainting only on change.
func (z *kanbanDropZone) setArmed(armed bool) {
	if z.armed == armed {
		return
	}
	z.armed = armed
	z.Repaint()
}

// setHovered flips the solid ring, repainting only on change.
func (z *kanbanDropZone) setHovered(hovered bool) {
	if z.hovered == hovered {
		return
	}
	z.hovered = hovered
	z.Repaint()
}

// Armed reports whether the faint drop ring is lit; a test seam.
func (z *kanbanDropZone) Armed() bool { return z.armed }

// Hovered reports whether the solid drop ring is lit; a test seam.
func (z *kanbanDropZone) Hovered() bool { return z.hovered }

// Draw paints the row, then the drop ring while armed or hovered: solid
// while this row is the resolved one, faint while merely accepting. The
// only painting call added for drag and drop.
func (z *kanbanDropZone) Draw(s canvas.Surface) {
	z.Container.Draw(s)
	if z.hovered || z.armed {
		dnd.DrawDropRing(s, z, z.Bounds(), z.hovered)
	}
}
