package inputs

import (
	"errors"
	"github.com/ricochet2200/glimmer/core"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// writeLog records what the per-level writers were asked to do.
type writeLog struct {
	insertParent []Row
	insertCells  []map[string]string
	updates      []map[string]string
	updateKeys   []RowKey
	deletes      []RowKey
}

// writableChain is a three-level chain (orgs, teams, members) with
// per-level Columns, where the "members" level is read-only unless
// memberWritable is set.
func writableChain(log *writeLog, memberWritable bool) *ChainedSource {
	orgs := []Row{{Key: "o1", Record: map[string]any{"id": "o1", "name": "Acme"}}}
	teams := []Row{{Key: "t1", Record: map[string]any{"id": "t1", "org_id": "o1", "title": "Core", "size": 4}}}
	members := []Row{{Key: "m1", Record: map[string]any{"id": "m1", "team_id": "t1", "email": "a@x.io"}}}
	win := func(rows []Row) Page { return Page{Items: append([]Row(nil), rows...), Total: len(rows)} }
	write := func(next string) (func(Row, map[string]string, func(RowKey, error)), func(RowKey, map[string]string, func(error)), func(RowKey, func(error))) {
		ins := func(parent Row, cells map[string]string, done func(RowKey, error)) {
			log.insertParent = append(log.insertParent, parent)
			log.insertCells = append(log.insertCells, cells)
			done(RowKey(next), nil)
		}
		upd := func(key RowKey, cells map[string]string, done func(error)) {
			log.updateKeys = append(log.updateKeys, key)
			log.updates = append(log.updates, cells)
			done(nil)
		}
		del := func(key RowKey, done func(error)) {
			log.deletes = append(log.deletes, key)
			done(nil)
		}
		return ins, upd, del
	}
	oi, ou, od := write("o2")
	ti, tu, td := write("t2")
	mi, mu, md := write("m2")
	lv := []ChainLevel{
		{Name: "Org", Columns: []string{"name"}, Fetch: func(Row, int, int) (Page, error) { return win(orgs), nil }, Insert: oi, Update: ou, Delete: od},
		{Name: "Team", Columns: []string{"title", "size"}, Fetch: func(Row, int, int) (Page, error) { return win(teams), nil }, Insert: ti, Update: tu, Delete: td},
		{Name: "Member", Columns: []string{"", "", "email"}, Fetch: func(Row, int, int) (Page, error) { return win(members), nil }},
	}
	if memberWritable {
		lv[2].Insert, lv[2].Update, lv[2].Delete = mi, mu, md
	}
	return &ChainedSource{
		Cols:   []TreeColumn{{Title: "A", Field: "colA"}, {Title: "B", Field: "colB"}, {Title: "C", Field: "colC"}},
		Levels: lv,
	}
}

// syncChain pages a ChainedSource on the caller's goroutine: the real Page
// fetches on a worker, and a Tree test that reads its caches while a worker
// writes them would race.
type syncChain struct{ *ChainedSource }

func (s syncChain) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	type result struct {
		p   Page
		err error
	}
	ch := make(chan result, 1)
	s.ChainedSource.Page(parent, offset, limit, func(p Page, err error) { ch <- result{p, err} })
	r := <-ch
	done(r.p, r.err)
}

// chainTree binds src to a nesting, insertable tree.
func chainTree(src *ChainedSource) *Tree {
	tt := NewTree("chain")
	tt.Insertable = true
	tt.HideRoot = true
	tt.SetSource(syncChain{src})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	return tt
}

func expandAll(t *testing.T, tt *Tree, keys ...RowKey) {
	t.Helper()
	for _, k := range keys {
		if !tt.ExpandKey(k) {
			t.Fatalf("ExpandKey(%q) failed", k)
		}
		tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	}
}

func nodeByKey(t *testing.T, tt *Tree, k RowKey) *TreeNode {
	t.Helper()
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == k {
			return n
		}
	}
	t.Fatalf("no visible node with key %q", k)
	return nil
}

func TestChainedSource_PerLevelColumnsProjectOntoSharedSlots(t *testing.T) {
	s := writableChain(&writeLog{}, false)
	org := pageSync(t, s, "", 0, 0).Items[0]
	if org.Label != "Acme" || len(org.Texts) != 3 || org.Texts[0] != "Acme" || org.Texts[1] != "" {
		t.Fatalf("org row = %q %v, want Acme in slot 0 and blanks after", org.Label, org.Texts)
	}
	team := pageSync(t, s, org.Key, 0, 0).Items[0]
	if team.Texts[0] != "Core" || team.Texts[1] != "4" || team.Record["colB"] != 4 {
		t.Errorf("team texts=%v record colB=%v, want Core/4 projected", team.Texts, team.Record["colB"])
	}
	// A level with fewer fields than slots, or an unnamed slot, is blank.
	mem := pageSync(t, s, team.Key, 0, 0).Items[0]
	if mem.Texts[2] != "a@x.io" || mem.Texts[0] != "" || mem.Texts[1] != "" {
		t.Errorf("member texts=%v, want only slot 2 filled", mem.Texts)
	}
	// Raw link fields still reach the next level's Fetch.
	if team.Record["id"] != "t1" {
		t.Errorf("projection dropped the raw id: %v", team.Record)
	}
}

func TestChainedSource_InsertAtDepth2DeliversParent(t *testing.T) {
	log := &writeLog{}
	s := writableChain(log, true)
	org := pageSync(t, s, "", 0, 0).Items[0]
	team := pageSync(t, s, org.Key, 0, 0).Items[0]
	var got []Change
	s.Changes().Subscribe(func(c Change) { got = append(got, c) })
	var key RowKey
	var gerr error
	s.InsertUnder(team.Key, map[string]string{"email": "b@x.io"}, func(k RowKey, err error) { key, gerr = k, err })
	if gerr != nil || key != "L2/m2" {
		t.Fatalf("InsertUnder = %q, %v; want L2/m2", key, gerr)
	}
	if len(log.insertParent) != 1 || log.insertParent[0].Record["id"] != "t1" {
		t.Fatalf("parent not delivered: %+v", log.insertParent)
	}
	if len(got) != 1 || got[0].Kind != ChangeInsert || got[0].Parent != team.Key || got[0].Key != "L2/m2" || got[0].Item == nil {
		t.Fatalf("changes = %+v, want one ChangeInsert under the team", got)
	}
}

func TestChainedSource_ReadOnlyLevelRefuses(t *testing.T) {
	s := writableChain(&writeLog{}, false)
	org := pageSync(t, s, "", 0, 0).Items[0]
	team := pageSync(t, s, org.Key, 0, 0).Items[0]
	var got []Change
	s.Changes().Subscribe(func(c Change) { got = append(got, c) })
	var gerr error
	s.InsertUnder(team.Key, map[string]string{"email": "z"}, func(_ RowKey, err error) { gerr = err })
	if !errors.Is(gerr, ErrLevelReadOnly) {
		t.Fatalf("err = %v, want ErrLevelReadOnly", gerr)
	}
	if len(got) != 0 {
		t.Errorf("a refused insert published %+v", got)
	}
}

func TestChainedSource_UpdateAndDeletePublish(t *testing.T) {
	log := &writeLog{}
	s := writableChain(log, false)
	tt := chainTree(s)
	expandAll(t, tt, "L0/o1")
	var got []Change
	s.Changes().Subscribe(func(c Change) { got = append(got, c) })
	team := nodeByKey(t, tt, "L1/t1")
	s.UpdateCell(team, 1, "9")
	s.DeleteRow(team)
	if len(got) != 2 || got[0].Kind != ChangeUpdate || got[0].Key != "L1/t1" ||
		got[1].Kind != ChangeReload || got[1].Parent != "L0/o1" {
		t.Fatalf("changes = %+v, want Update(L1/t1) then Reload(L0/o1)", got)
	}
	if len(log.deletes) != 1 || log.deletes[0] != "t1" {
		t.Errorf("deletes = %v, want raw key t1", log.deletes)
	}
}

func TestTree_ChainInsertAtDepth2ThroughDraft(t *testing.T) {
	log := &writeLog{}
	tt := chainTree(writableChain(log, true))
	expandAll(t, tt, "L0/o1", "L1/t1")
	tt.Select(nodeByKey(t, tt, "L1/t1"))
	if !tt.addRowEnabled() {
		t.Fatal("Add affordance hidden under a writable level")
	}
	tt.beginDraft()
	setDraftCell(t, tt, 2, "c@x.io")
	tt.commitDraft()
	if len(log.insertParent) != 1 || log.insertParent[0].Record["id"] != "t1" {
		t.Fatalf("insert did not receive the team as parent: %+v", log.insertParent)
	}
	if log.insertCells[0]["email"] != "c@x.io" {
		t.Errorf("cells = %v, want email=c@x.io", log.insertCells[0])
	}
}

func TestTree_ChainReadOnlyLevelHidesAdd(t *testing.T) {
	tt := chainTree(writableChain(&writeLog{}, false))
	expandAll(t, tt, "L0/o1", "L1/t1")
	tt.Select(nodeByKey(t, tt, "L1/t1")) // children are the read-only Member level
	if tt.addRowEnabled() {
		t.Fatal("Add affordance shown under a read-only level")
	}
	tt.beginDraft()
	if tt.drafting {
		t.Error("a draft opened under a read-only level")
	}
	tt.Select(nodeByKey(t, tt, "L0/o1")) // children are the writable Team level
	if !tt.addRowEnabled() {
		t.Error("Add affordance hidden under a writable level")
	}
}

func TestTree_ChainEditCellInPlace(t *testing.T) {
	log := &writeLog{}
	tt := chainTree(writableChain(log, false))
	expandAll(t, tt, "L0/o1")
	team := nodeByKey(t, tt, "L1/t1")
	tt.activeMutator().UpdateCell(team, 0, "Platform")
	if len(log.updateKeys) != 1 || log.updateKeys[0] != "t1" || log.updates[0]["title"] != "Platform" {
		t.Fatalf("update = %v %v, want t1 {title: Platform}", log.updateKeys, log.updates)
	}
	if team.Label != "Platform" {
		t.Errorf("row label = %q after in-place update, want Platform", team.Label)
	}
	if nodeByKey(t, tt, "L1/t1") != team {
		t.Error("update replaced the node instead of editing in place")
	}
	// A read-only level ignores the edit.
	expandAll(t, tt, "L1/t1")
	mem := nodeByKey(t, tt, "L2/m1")
	tt.activeMutator().UpdateCell(mem, 2, "q")
	if len(log.updateKeys) != 1 {
		t.Errorf("read-only level was written: %v", log.updateKeys)
	}
}

func TestTree_RowKindsDefaultFromLevelNames(t *testing.T) {
	tt := chainTree(writableChain(&writeLog{}, false))
	expandAll(t, tt, "L0/o1")
	if got := tt.rowKind(nodeByKey(t, tt, "L0/o1")); got != "Org" {
		t.Errorf("depth-0 kind = %q, want Org", got)
	}
	if got := tt.rowKind(nodeByKey(t, tt, "L1/t1")); got != "Team" {
		t.Errorf("depth-1 kind = %q, want Team", got)
	}
	tt.RowKinds = []string{"Custom"}
	if got := tt.rowKind(nodeByKey(t, tt, "L0/o1")); got != "Custom" {
		t.Errorf("explicit RowKinds lost to the default: %q", got)
	}
}

func TestChainedSource_ProjectionReadsDottedFieldsAndDropsLevelCells(t *testing.T) {
	s := &ChainedSource{
		Cols: []TreeColumn{{Title: "A"}, {Title: "B"}},
		Levels: []ChainLevel{{
			Name:    "memberships",
			Columns: []string{"group.name", "role"},
			Fetch: func(Row, int, int) (Page, error) {
				return Page{Items: []Row{{
					Key:    "m1",
					Record: map[string]any{"group": map[string]any{"name": "eng"}, "role": "admin"},
					Cells:  []core.Widget{NewLabel("x", "wrong-slot")},
				}}, Total: 1}, nil
			},
		}},
	}
	row := pageSync(t, s, "", 0, 0).Items[0]
	if row.Label != "eng" || row.Texts[0] != "eng" || row.Texts[1] != "admin" {
		t.Errorf("label=%q texts=%v, want eng / [eng admin]", row.Label, row.Texts)
	}
	if row.Cells != nil {
		t.Error("level-built Cells survived the projection")
	}
}
