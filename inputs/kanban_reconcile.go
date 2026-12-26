package inputs

import (
	"slices"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// reconcile brings the lanes and tiles in line with the model, keyed by
// column key and card key, instead of rebuilding them. A lane whose column is
// still shown is kept (its body keeps its scroll offset) and has its
// header rewritten in place; a tile whose card is still shown is kept as the
// same *Card, updated in place when its content changed and moved to its lane
// and position when those changed. Only lanes and tiles for new keys are
// built, and only those for keys that are gone are removed.
//
// A kept tile keeps the id it was built with, so a tile that moved lanes
// still names the lane it was first built in; look tiles up by card key
// (tileByKey), not by id, once cards move.
func (kb *Kanban) reconcile() {
	shownLanes := make(map[data.Key]bool, len(kb.columns))
	for _, col := range kb.columns {
		shownLanes[col.Key] = true
	}
	// Which cards get a tile, and where: a lane shows its first LaneLimit
	// cards unless it has been expanded. A filtered-out card gets no tile:
	// it is in no lane and counts toward no header, but stays in Cards().
	shown := map[data.Key]bool{}
	byLane := make(map[data.Key][]KanbanCard, len(kb.columns))
	targetLane := make(map[data.Key]data.Key)
	for _, col := range kb.columns {
		cards := kb.visibleColumnCards(col.Key)
		byLane[col.Key] = cards
		for _, c := range kb.shownCards(col.Key, cards) {
			shown[c.Key] = true
			targetLane[c.Key] = col.Key
		}
	}
	// Tiles whose card is gone or in no shown lane leave for good.
	for key, tile := range kb.tileByKey {
		if shown[key] {
			continue
		}
		if p := tile.Parent(); p != nil {
			if host, ok := p.(interface{ RemoveChild(core.Widget) }); ok {
				host.RemoveChild(tile)
			}
		}
		delete(kb.tileByKey, key)
		delete(kb.tileKeys, tile)
		delete(kb.tileCards, key)
	}
	// A kept tile that moves to another lane is detached before any lane is
	// removed or rebuilt, so the old lane's SetChildren does not read the
	// move as a discard and unmount it.
	for tile, key := range kb.tileKeys {
		colKey, ok := targetLane[key]
		if !ok {
			continue
		}
		var dst core.Widget
		if lane := kb.laneByKey[colKey]; lane != nil {
			dst = lane.body
		}
		if p := tile.Parent(); p != nil && (dst == nil || !sameWidget(p, dst)) {
			if host, ok := p.(interface{ DetachChild(core.Widget) }); ok {
				host.DetachChild(tile)
			}
		}
	}
	// Lanes whose column is gone: their kept tiles have already been
	// detached (a tile may live on in another lane); any remaining children
	// are transient and are cleared terminally before the lane is removed.
	for key, lane := range kb.laneByKey {
		if shownLanes[key] {
			continue
		}
		lane.body.SetChildren(nil)
		kb.lanesRow.RemoveChild(lane)
		delete(kb.laneByKey, key)
		delete(kb.laneKeys, lane)
	}
	lanes := make([]core.Widget, 0, len(kb.columns))
	for _, col := range kb.columns {
		lane, ok := kb.laneByKey[col.Key]
		if !ok {
			lane = newKanbanLane(kb.ID(), col.Key)
			kb.laneByKey[col.Key] = lane
			kb.laneKeys[lane] = col.Key
		}
		lanes = append(lanes, lane)
	}
	if !slices.Equal(lanes, kb.lanesRow.Children()) {
		kb.lanesRow.SetChildren(lanes)
	}

	// A drag in progress owns the rows: a source echo that changes tiles
	// must leave them where they are, so snapshot them per lane before the
	// bodies are rebuilt and merge them back after.
	kept := map[data.Key][]*kanbanDropZone{}
	if kb.dragCard != "" {
		for _, col := range kb.columns {
			if lane := kb.laneByKey[col.Key]; lane != nil {
				kept[col.Key] = kb.zonesOf(lane)
			}
		}
	}
	for _, col := range kb.columns {
		lane := kb.laneByKey[col.Key]
		cards := byLane[col.Key]
		loading := kb.laneLoading(len(cards))
		lane.setHeader(col, len(cards), kb.LaneAgeAvailable(), loading)
		lane.syncLoading(loading)
		show := kb.shownCards(col.Key, cards)
		kids := make([]core.Widget, 0, len(show)+len(kept[col.Key])+1)
		if kb.dragCard != "" {
			if kb.dragIsGuide {
				// With a guide position means nothing: the lane's rows sit
				// at the top of the body in target order, the tiles below.
				// The kept rows are already in target order — a drag never
				// reorders them — so they mount as they are.
				for _, z := range kept[col.Key] {
					kids = append(kids, z)
				}
			} else if len(kept[col.Key]) > 0 {
				// Without a guide there is one row per lane: it keeps the
				// tile index it sits at now, so an echo never jumps it.
				at := kb.zoneTileIndex(lane, kept[col.Key][0])
				for i, card := range show {
					if i == at {
						kids = append(kids, kept[col.Key][0])
					}
					kids = append(kids, kb.tileFor(col, card))
				}
				if at >= len(show) {
					kids = append(kids, kept[col.Key][0])
				}
				if more := lane.moreButton(len(cards)-len(show), kb.expandLane); more != nil {
					kids = append(kids, more)
				}
				if !slices.Equal(kids, lane.body.Children()) {
					lane.body.SetChildren(kids)
				}
				kb.syncLaneEmpty(lane, len(cards), loading)
				continue
			}
		}
		if loading {
			for _, s := range lane.loading {
				kids = append(kids, s)
			}
		} else {
			for _, card := range show {
				kids = append(kids, kb.tileFor(col, card))
			}
		}
		if more := lane.moreButton(len(cards)-len(show), kb.expandLane); more != nil {
			kids = append(kids, more)
		}
		if !slices.Equal(kids, lane.body.Children()) {
			lane.body.SetChildren(kids)
		}
		kb.syncLaneEmpty(lane, len(cards), loading)
	}
	kb.syncSelection()
	kb.Repaint()
}

// tileFor returns card's tile: the kept one, updated in place when the card's
// content changed, or a new one.
func (kb *Kanban) tileFor(col KanbanColumn, card KanbanCard) *Card {
	tile, ok := kb.tileByKey[card.Key]
	if !ok {
		tile = kb.buildTile(col, card)
		kb.tileByKey[card.Key] = tile
		kb.tileKeys[tile] = card.Key
		kb.tileCards[card.Key] = card
		return tile
	}
	if prev := kb.tileCards[card.Key]; !kanbanCardContentEqual(prev, card) {
		kb.updateTile(tile, prev, card)
		kb.tileCards[card.Key] = card
	}
	return tile
}

// shownCards is the part of a lane's cards that gets tiles: all of them when
// LaneLimit is 0 or the lane is expanded, else the first LaneLimit.
func (kb *Kanban) shownCards(col data.Key, cards []KanbanCard) []KanbanCard {
	if kb.LaneLimit <= 0 || kb.expanded[col] || len(cards) <= kb.LaneLimit {
		return cards
	}
	return cards[:kb.LaneLimit]
}

// expandLane shows every card of lane col until the cards are next replaced
// by SetCards or a full fetch.
func (kb *Kanban) expandLane(col data.Key) {
	if kb.expanded[col] {
		return
	}
	kb.expanded[col] = true
	kb.reconcile()
}
