package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

// Compile-time proof the Kanban is a full drag source and drop target. It is
// the board's one DropTarget: the drop target rows it shows while a drag is
// active are display only and declare no drop-target methods.
var (
	_ dnd.DragSource = (*Kanban)(nil)
	_ dnd.DropTarget = (*Kanban)(nil)
)

// KanbanCardDrag is the payload Data behind KanbanCardPayloadType.
// Source is the originating board — a drop handler compares it against
// itself to tell an intra-board move from a cross-board one.
type KanbanCardDrag struct {
	Source *Kanban
	Key    data.Key
}

// KanbanCardPayloadType is the drag payload MIME for a card drag that
// stays in the glimmer world — intra-board moves and Kanban↔Kanban
// transfers. Its Data is a KanbanCardDrag.
const KanbanCardPayloadType = "application/x-glimmer-kanban-card"

// KanbanMoveTarget is one place a card may go. ID is the caller's identity
// for this move — the board never reads it. Value is the card value the
// move leads to; its target shows in the lane collecting it. Label is the
// target's text; "" shows the dragged card's title.
type KanbanMoveTarget struct {
	ID    data.Key
	Value data.Key
	Label string
}

// KanbanMoveSource is the optional persistence seam a board uses to save
// a card move. With one registered the board never permutes on drop; the
// card moves when the card source echoes the change (fire-and-reconcile,
// unchanged). A refused move simply never echoes, so the card stays put
// with no rollback code. Without a move source (tests, unbound boards)
// drops permute the local model immediately.
//
// **invariant:** MoveCard calls done exactly once (with ok=false on
// failure), so the board can release any in-flight bookkeeping.
type KanbanMoveSource interface {
	MoveCard(card data.Key, target KanbanMoveTarget, index int, done func(ok bool))
}

// KanbanMoveGuide is a KanbanMoveSource that knows which moves are legal
// for a card. MoveTargets lists where card may go now. It is called on the
// UI goroutine when a drag of card starts and must not block; a guide that
// does not know yet returns nil, and then nothing accepts the drag.
//
// **invariant:** MoveTargets runs on the UI goroutine, returns the moves
// legal for the card now in display order, and returns nil while it does
// not know yet (then nothing accepts the drag).
type KanbanMoveGuide interface {
	KanbanMoveSource
	MoveTargets(card data.Key) []KanbanMoveTarget
}

// KanbanMoveFailure is one refused move: the card and the target the move
// source declined. Published when a move source reports done(false); the
// board shows nothing itself.
type KanbanMoveFailure struct {
	Card   data.Key
	Target KanbanMoveTarget
}

// lanes returns the lanes in column order.
func (kb *Kanban) lanes() []*kanbanLane {
	var out []*kanbanLane
	for _, ch := range kb.lanesRow.Children() {
		if lane, ok := ch.(*kanbanLane); ok {
			out = append(out, lane)
		}
	}
	return out
}

// cardAt resolves the card key under point by walking laid-out tile
// bounds inside each lane body's viewport, so a tile scrolled out of view is
// never hit. Reports false before first Layout (zero bounds never contain).
func (kb *Kanban) cardAt(pos render.Point) (data.Key, bool) {
	for _, lane := range kb.lanes() {
		if !lane.body.Bounds().ContainsPoint(pos) {
			continue
		}
		for _, tile := range lane.tiles() {
			if tile.Bounds().ContainsPoint(pos) {
				if key := kb.tileKey(tile); key != "" {
					return key, true
				}
			}
		}
	}
	return "", false
}

// laneAt resolves the lane under point, or false outside all lanes.
func (kb *Kanban) laneAt(pos render.Point) (*kanbanLane, data.Key, bool) {
	for _, lane := range kb.lanes() {
		if lane.Bounds().ContainsPoint(pos) {
			return lane, kb.laneKeys[lane], true
		}
	}
	return nil, "", false
}

// dropSlot resolves the lane under point plus the card index within it
// (tiles above the point). Reports false outside all lanes. Drop target
// rows are not tiles, so they never count toward the index.
func (kb *Kanban) dropSlot(pos render.Point) (data.Key, int, bool) {
	lane, key, ok := kb.laneAt(pos)
	if !ok {
		return "", 0, false
	}
	return key, kb.insertionIndex(lane, pos), true
}

// applyMove permutes the local model: the card takes value (a value the
// target lane collects) when it arrives from another lane and keeps its
// value on a reorder within its lane, then the board reconciles. The
// no-move (same slot) path still reconciles so headers recount.
func (kb *Kanban) applyMove(key, value data.Key, index int) {
	at := -1
	for i, c := range kb.cards {
		if c.Key == key {
			at = i
			break
		}
	}
	if at < 0 {
		return
	}
	newLane, ok := kb.laneOf(value)
	if !ok {
		return
	}
	moved := kb.cards[at]
	if lane, ok := kb.laneOf(moved.Column); !ok || lane != newLane {
		moved.Column = value
	}
	rest := append(append([]KanbanCard(nil), kb.cards[:at]...), kb.cards[at+1:]...)
	// Target position: after the index-th card of the new lane.
	seen := 0
	pos := len(rest)
	for i, c := range rest {
		if lane, ok := kb.laneOf(c.Column); ok && lane == newLane {
			if seen == index {
				pos = i
				break
			}
			seen++
		}
	}
	kb.cards = append(append([]KanbanCard(nil), rest[:pos]...), append([]KanbanCard{moved}, rest[pos:]...)...)
	kb.reconcile()
}

// wipBlocked reports whether moving key into newLane would breach the lane's
// WipLimit (0 = uncapped). A card already in the lane never breaches by
// staying, so reorders within a full lane still work — only arrivals count.
func (kb *Kanban) wipBlocked(key, newLane data.Key) bool {
	limit := 0
	for _, col := range kb.columns {
		if col.Key == newLane {
			limit = col.WipLimit
			break
		}
	}
	if limit <= 0 {
		return false
	}
	for _, c := range kb.cards {
		if lane, ok := kb.laneOf(c.Column); ok && c.Key == key && lane == newLane {
			return false
		}
	}
	return kb.WipCount(newLane) >= limit
}

// requestMove routes a drop of card onto target at index: declined when the
// target's value is collected by no lane or the lane is at its WIP cap,
// through the move source when registered (fire-and-reconcile — no local
// permute, a done(false) publishes one MoveFailed), directly otherwise.
func (kb *Kanban) requestMove(card data.Key, target KanbanMoveTarget, index int) {
	if kb.accessRead() || !kb.cardDraggable(card) {
		return
	}
	lane, ok := kb.laneOf(target.Value)
	if !ok || kb.wipBlocked(card, lane) {
		kb.Repaint()
		return
	}
	if kb.moveSource == nil {
		kb.applyMove(card, target.Value, index)
		return
	}
	if kb.inflight[card] {
		return
	}
	kb.inflight[card] = true
	src := kb.moveSource
	src.MoveCard(card, target, index, func(ok bool) {
		delete(kb.inflight, card)
		if !ok {
			kb.moveFailPub.Publish(KanbanMoveFailure{Card: card, Target: target})
		}
		kb.Repaint()
	})
}

// targetsFor lists the targets a drag of card gets, in order: none while
// the board is not movable; the guide's own list with a KanbanMoveGuide;
// otherwise one per lane holding the lane's first collected value. From any
// of these, a target whose value no lane collects — and a target in a lane
// at its WIP limit that the card is not already in — is dropped.
func (kb *Kanban) targetsFor(card data.Key) ([]KanbanMoveTarget, bool) {
	if !kb.Movable || kb.accessRead() || !kb.cardDraggable(card) {
		return nil, false
	}
	if guide, ok := kb.moveSource.(KanbanMoveGuide); ok {
		kb.dragIsGuide = true
		return kb.filterTargets(card, guide.MoveTargets(card)), true
	}
	kb.dragIsGuide = false
	var out []KanbanMoveTarget
	for _, col := range kb.columns {
		if vals := collectedValues(col); len(vals) > 0 {
			out = append(out, KanbanMoveTarget{Value: vals[0]})
		}
	}
	return kb.filterTargets(card, out), false
}

// filterTargets drops what can never land: values no lane collects and
// arrivals into a lane at its WIP limit. Order is kept.
func (kb *Kanban) filterTargets(card data.Key, in []KanbanMoveTarget) []KanbanMoveTarget {
	var out []KanbanMoveTarget
	for _, t := range in {
		lane, ok := kb.laneOf(t.Value)
		if !ok || kb.wipBlocked(card, lane) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// syncDragTargets shows one drop target row per target while a card drag is
// active (found through dnd.ActivePayload) and removes them all when the
// drag ends. A staged drag for shots keeps its rows while no real drag runs;
// a real drag takes over from a staged one. Nothing is rebuilt on frames
// where the drag did not change.
func (kb *Kanban) syncDragTargets() {
	p := dnd.ActivePayload()
	var key data.Key
	active := false
	if p != nil && p.Type == KanbanCardPayloadType {
		if drag, ok := p.Data.(KanbanCardDrag); ok && drag.Key != "" {
			key, active = drag.Key, true
		}
	}
	if active {
		if kb.dragCard != key || kb.dragStaged || kb.lastPayload != p {
			kb.showDragTargets(key, false)
			kb.lastPayload = p
		}
		return
	}
	kb.lastPayload = nil
	if kb.dragStaged {
		return
	}
	if kb.dragCard != "" {
		kb.clearDragTargets()
	}
}

// showDragTargets builds the rows a drag of card gets and mounts them: at
// the top of their lane in target order with a guide (position means
// nothing — the card source decides the order), at the end of each lane
// without one. Every row is armed; none is hovered yet. Tiles move down to
// make room.
func (kb *Kanban) showDragTargets(card data.Key, staged bool) {
	kb.clearDragTargets()
	targets, _ := kb.targetsFor(card)
	kb.dragCard, kb.dragTargets, kb.dragStaged = card, targets, staged
	kb.hoveredZone = nil
	perLane := map[data.Key][]KanbanMoveTarget{}
	var laneOrder []data.Key
	for _, t := range targets {
		laneKey, ok := kb.laneOf(t.Value)
		if !ok {
			continue
		}
		if _, seen := perLane[laneKey]; !seen {
			laneOrder = append(laneOrder, laneKey)
		}
		perLane[laneKey] = append(perLane[laneKey], t)
	}
	for _, laneKey := range laneOrder {
		lane := kb.laneByKey[laneKey]
		if lane == nil {
			continue
		}
		kids := make([]core.Widget, 0, len(perLane[laneKey])+len(lane.body.Children())+1)
		if kb.dragIsGuide {
			for i, t := range perLane[laneKey] {
				z := newKanbanDropZone(kb.dropZoneID(laneKey, i), kb, t, laneKey, card)
				z.setArmed(true)
				kids = append(kids, z)
			}
		}
		for _, ch := range lane.body.Children() {
			kids = append(kids, ch)
		}
		if !kb.dragIsGuide {
			for i, t := range perLane[laneKey] {
				z := newKanbanDropZone(kb.dropZoneID(laneKey, i), kb, t, laneKey, card)
				z.setArmed(true)
				kids = appendZoneBeforeMore(kids, lane, z)
			}
		}
		lane.body.SetChildren(kids)
	}
	kb.setBodyBreathing(true)
	kb.relayoutDrag()
	kb.Repaint()
}

// appendZoneBeforeMore appends zone to kids ahead of the lane's show-more
// button, so the button stays last.
func appendZoneBeforeMore(kids []core.Widget, lane *kanbanLane, zone *kanbanDropZone) []core.Widget {
	if lane.more == nil {
		return append(kids, zone)
	}
	for i, ch := range kids {
		if ch == core.Widget(lane.more) {
			return append(append(kids[:i:i], zone), kids[i:]...)
		}
	}
	return append(kids, zone)
}

// dropZoneID names a drop target row: the board, the lane and the target's
// index among the drag's targets, so two targets in one lane stay apart.
func (kb *Kanban) dropZoneID(lane data.Key, i int) string {
	return kb.ID() + ".drop." + string(lane) + "." + strconv.Itoa(i)
}

// clearDragTargets removes every drop target row and drops the drag state.
// Hover and arming die with the rows; the lane bodies' breathing room is
// restored.
func (kb *Kanban) clearDragTargets() {
	if kb.dragCard == "" && kb.hoveredZone == nil {
		return
	}
	for _, lane := range kb.lanes() {
		var keep []core.Widget
		for _, ch := range lane.body.Children() {
			if _, ok := ch.(*kanbanDropZone); !ok {
				keep = append(keep, ch)
			}
		}
		if len(keep) != len(lane.body.Children()) {
			lane.body.SetChildren(keep)
		}
	}
	kb.dragCard, kb.dragTargets = "", nil
	kb.dragIsGuide, kb.dragStaged = false, false
	kb.hoveredZone = nil
	kb.lastPayload = nil
	kb.setBodyBreathing(false)
	kb.relayoutDrag()
	kb.Repaint()
}

// insertZone mounts zone in lane's body: at idx among the tiles (clamped,
// -1 appends at the end) with the show-more button kept last.
func (kb *Kanban) insertZone(lane *kanbanLane, zone *kanbanDropZone, idx int) {
	tiles := lane.tiles()
	if idx < 0 || idx > len(tiles) {
		idx = len(tiles)
	}
	kids := make([]core.Widget, 0, len(tiles)+2)
	for i, t := range tiles {
		if i == idx {
			kids = append(kids, zone)
		}
		kids = append(kids, t)
	}
	if idx == len(tiles) {
		kids = append(kids, zone)
	}
	if lane.more != nil {
		kids = append(kids, lane.more)
	}
	lane.body.SetChildren(kids)
}

// zoneTileIndex counts the lane's tiles ahead of zone — the tile index the
// row sits at now, so a reconcile during a drag can keep it there.
func (kb *Kanban) zoneTileIndex(lane *kanbanLane, zone *kanbanDropZone) int {
	idx := 0
	for _, ch := range lane.body.Children() {
		if ch == core.Widget(zone) {
			return idx
		}
		if _, ok := ch.(*Card); ok {
			idx++
		}
	}
	return idx
}

// zonesOf returns lane's drop target rows in body order.
func (kb *Kanban) zonesOf(lane *kanbanLane) []*kanbanDropZone {
	var out []*kanbanDropZone
	for _, ch := range lane.body.Children() {
		if z, ok := ch.(*kanbanDropZone); ok {
			out = append(out, z)
		}
	}
	return out
}

// zoneAt resolves the drop target row under point, if any.
func (kb *Kanban) zoneAt(pos render.Point) *kanbanDropZone {
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			if z.Bounds().ContainsPoint(pos) {
				return z
			}
		}
	}
	return nil
}

// setHoveredZone resolves hover: the resolved row is hovered, every other
// row stays merely armed. Repaints only on change.
func (kb *Kanban) setHoveredZone(z *kanbanDropZone) {
	if kb.hoveredZone == z {
		return
	}
	if kb.hoveredZone != nil {
		kb.hoveredZone.setHovered(false)
	}
	kb.hoveredZone = z
	if z != nil {
		z.setHovered(true)
	}
}

// setBodyBreathing gives every lane body holding rows Space(1) of padding
// while a drag is active, so the rings — drawn outside the rows' bounds —
// stay inside the body's clip, and restores the bodies after. Tiles shift
// slightly inward only for the drag.
func (kb *Kanban) setBodyBreathing(on bool) {
	for _, lane := range kb.lanes() {
		st := lane.body.Style()
		if on {
			if len(kb.zonesOf(lane)) == 0 {
				continue
			}
			pad := bodyBreathingPad()
			if st == nil {
				lane.body.SetStyle(&render.Style{Padding: pad})
			} else if st.Padding != pad {
				st.Padding = pad
				lane.body.Repaint()
			}
		} else if st != nil && st.Padding == bodyBreathingPad() {
			lane.body.SetStyle(nil)
		}
	}
}

// relayoutDrag re-runs layout from the root while it has geometry, so rows
// mounted or moved mid-drag take effect this frame instead of waiting for
// the next layout pass. Mirrors the Tree's drop-gap relayout.
func (kb *Kanban) relayoutDrag() {
	top := core.RootOf(kb)
	if b := top.Bounds(); b.W > 0 && b.H > 0 {
		top.Layout(b)
	}
}

// accessRead reports whether the board's effective access is AccessRead.
func (kb *Kanban) accessRead() bool {
	return core.EffectiveAccess(kb) == core.AccessRead
}

// cardAccess returns the access of the card with key, or AccessWrite
// for an unknown key.
func (kb *Kanban) cardAccess(key data.Key) core.Access {
	for _, c := range kb.cards {
		if c.Key == key {
			return c.Access
		}
	}
	return core.AccessWrite
}

// cardDraggable reports whether the card with key may be dragged:
// its access is write.
func (kb *Kanban) cardDraggable(key data.Key) bool {
	return kb.cardAccess(key) == core.AccessWrite
}

// StartDrag implements dnd.DragSource: a press on a tile arms a card
// drag; anywhere else, or while the board is not movable, cancels. The
// payload carries a picture of the pressed tile, drawn fresh — not a
// cached image of the whole board — so the cursor carries the card.
func (kb *Kanban) StartDrag(at render.Point) *dnd.Payload {
	if !kb.Movable || kb.accessRead() {
		return nil
	}
	key, ok := kb.cardAt(at)
	if !ok || !kb.cardDraggable(key) {
		return nil
	}
	return &dnd.Payload{Type: KanbanCardPayloadType, Data: KanbanCardDrag{Source: kb, Key: key}, Ghost: kb.CardDragGhost(key)}
}

// CardDragGhost renders the preview a drag of key carries, without starting
// a drag: a picked-up copy of the pressed tile. Built fresh — not from a
// paint cache — the way the Tree draws its row ghost, so every card drag
// has a visible follower. Nil before first layout or for an unknown key.
func (kb *Kanban) CardDragGhost(key data.Key) canvas.Surface {
	tile := kb.tileByKey[key]
	if tile == nil {
		return nil
	}
	b := tile.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return nil
	}
	surf := core.NewOffscreenSurface(b.W, b.H)
	tile.Layout(render.Rect{X: 0, Y: 0, W: b.W, H: b.H})
	tile.Draw(surf)
	tile.Layout(b)
	return surf
}

// AcceptedTypes implements dnd.DropTarget: kanban card payloads only.
func (kb *Kanban) AcceptedTypes() []string { return []string{KanbanCardPayloadType} }

// OnDragEnter implements dnd.DropTarget: no per-enter state; Over resolves.
func (kb *Kanban) OnDragEnter(*core.DragEvent) {}

// OnDragOver implements dnd.DropTarget. The point inside a row resolves to
// that row's target; a point elsewhere in a lane that has exactly one row
// resolves to it (the whole lane is the grab area); anything else is
// refused. The resolved row is hovered, every row armed, and
// PreviewPainted stays false so the cursor keeps its ghost.
func (kb *Kanban) OnDragOver(ev *core.DragEvent) {
	if ev.PayloadType != KanbanCardPayloadType {
		return
	}
	drag, ok := ev.Payload.(KanbanCardDrag)
	if !ok || drag.Key == "" {
		return
	}
	kb.ensureDragTargets(drag.Key)
	if !kb.Movable || kb.accessRead() || !kb.cardDraggable(drag.Key) {
		ev.Accept = false
		kb.setHoveredZone(nil)
		return
	}
	if z := kb.zoneAt(ev.Pos); z != nil {
		ev.Accept = true
		kb.setHoveredZone(z)
		return
	}
	if lane, _, ok := kb.laneAt(ev.Pos); ok {
		if zones := kb.zonesOf(lane); len(zones) == 1 {
			ev.Accept = true
			kb.setHoveredZone(zones[0])
			if !kb.dragIsGuide {
				kb.placeZone(lane, zones[0], kb.insertionIndex(lane, ev.Pos))
			}
			return
		}
	}
	ev.Accept = false
	kb.setHoveredZone(nil)
}

// ensureDragTargets builds the rows for a drag the Update hook has not seen
// yet (a gesture harness driving events without frames, a cross-board drag
// whose first event lands here). A no-op while the drag did not change.
func (kb *Kanban) ensureDragTargets(card data.Key) {
	if kb.dragCard != card || kb.dragStaged {
		kb.showDragTargets(card, false)
	}
}

// insertionIndex counts the lane's tiles above point — the drop index,
// computed as dropSlot does. Zones never count.
func (kb *Kanban) insertionIndex(lane *kanbanLane, pos render.Point) int {
	idx := 0
	for _, tile := range lane.tiles() {
		if tile.Bounds().Y+tile.Bounds().H/2 < pos.Y {
			idx++
		}
	}
	return idx
}

// zoneIndex counts the lane's tiles above zone — the index a drop on the
// row itself resolves to.
func (kb *Kanban) zoneIndex(zone *kanbanDropZone) int {
	lane := kb.laneByKey[zone.lane]
	if lane == nil {
		return 0
	}
	zy := zone.Bounds().Y + zone.Bounds().H/2
	idx := 0
	for _, tile := range lane.tiles() {
		if tile.Bounds().Y+tile.Bounds().H/2 < zy {
			idx++
		}
	}
	return idx
}

// placeZone moves zone to idx among its lane's tiles (clamped) and
// relayouts, so the tiles part around the row while the cursor is over the
// lane. A no-op while it would not move.
func (kb *Kanban) placeZone(lane *kanbanLane, zone *kanbanDropZone, idx int) {
	tiles := lane.tiles()
	if idx < 0 {
		idx = 0
	}
	if idx > len(tiles) {
		idx = len(tiles)
	}
	at := -1
	kids := lane.body.Children()
	for i, ch := range kids {
		if ch == core.Widget(zone) {
			at = i
			break
		}
	}
	// The zone's tile index now: tiles before it.
	now := 0
	for _, ch := range kids {
		if ch == core.Widget(zone) {
			break
		}
		if _, ok := ch.(*Card); ok {
			now++
		}
	}
	if now == idx && at >= 0 {
		return
	}
	kb.insertZone(lane, zone, idx)
	kb.relayoutDrag()
	kb.Repaint()
}

// OnDragLeave implements dnd.DropTarget: clears the hover. Arming stays
// while the drag runs; the rows leave with the drag.
func (kb *Kanban) OnDragLeave(*core.DragEvent) { kb.setHoveredZone(nil) }

// OnDrop implements dnd.DropTarget: resolves the same way as OnDragOver
// and routes through requestMove (source-persisted, or a local permute
// with no move source). With no resolved target it declines.
func (kb *Kanban) OnDrop(ev *core.DropEvent) bool {
	if kb.accessRead() {
		return false
	}
	if d, ok := ev.Payload.(KanbanCardDrag); ok && !kb.cardDraggable(d.Key) {
		return false
	}
	if ev.PayloadType != KanbanCardPayloadType {
		return false
	}
	drag, ok := ev.Payload.(KanbanCardDrag)
	if !ok || drag.Key == "" {
		return false
	}
	kb.ensureDragTargets(drag.Key)
	if !kb.Movable || kb.accessRead() || !kb.cardDraggable(drag.Key) {
		return false
	}
	if z := kb.zoneAt(ev.Pos); z != nil {
		idx := 0
		if !kb.dragIsGuide {
			idx = kb.zoneIndex(z)
		}
		kb.setHoveredZone(nil)
		kb.requestMove(drag.Key, z.target, idx)
		ev.Handled = true
		return true
	}
	if _, key, ok := kb.laneAt(ev.Pos); ok {
		if lane := kb.laneByKey[key]; lane != nil {
			if zones := kb.zonesOf(lane); len(zones) == 1 {
				idx := 0
				if !kb.dragIsGuide {
					idx = kb.insertionIndex(lane, ev.Pos)
				}
				kb.setHoveredZone(nil)
				kb.requestMove(drag.Key, zones[0].target, idx)
				ev.Handled = true
				return true
			}
		}
	}
	return false
}

// StageCardDrag builds the rows a drag of card would get and marks row
// hovered (-1 for none) as under the cursor, for shots and tests — the way
// the Tree stages its filter menu. A real drag takes over from a staged
// one; EndStagedDrag removes the rows.
func (kb *Kanban) StageCardDrag(card data.Key, hovered int) {
	kb.showDragTargets(card, true)
	n := 0
	for _, lane := range kb.lanes() {
		for _, z := range kb.zonesOf(lane) {
			if n == hovered {
				kb.setHoveredZone(z)
			}
			n++
		}
	}
}

// EndStagedDrag removes the rows a staged drag built. A no-op without a
// staged drag; a live drag's rows are left alone.
func (kb *Kanban) EndStagedDrag() {
	if kb.dragStaged {
		kb.clearDragTargets()
	}
}
