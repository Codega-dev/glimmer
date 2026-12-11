package inputs

import "testing"

func collectRows(tt *Tree) *[]RowsChanged {
	var got []RowsChanged
	tt.SubscribeRowsChanged(func(e RowsChanged) { got = append(got, e) })
	return &got
}

func TestTree_RowsChanged_StaticDraftCommitInserts(t *testing.T) {
	parent := &TreeNode{Label: "P", Expanded: true}
	tt := hierarchicalInsertableTree(parent)
	got := collectRows(tt)
	tt.Select(parent)
	setDraftCell(t, tt, 0, "B")
	tt.commitDraft()
	if len(*got) != 1 {
		t.Fatalf("events = %+v, want exactly one", *got)
	}
	e := (*got)[0]
	if e.Kind != RowsInserted || e.Node == nil || e.Node.Label != "B" || e.Level != 1 {
		t.Errorf("event = %+v, want RowsInserted of B at level 1", e)
	}
}

func TestTree_RowsChanged_StaticCellEditUpdates(t *testing.T) {
	row := &TreeNode{Label: "A"}
	tt := hierarchicalInsertableTree(row)
	got := collectRows(tt)
	tt.activeMutator().UpdateCell(row, 0, "A2")
	if len(*got) != 1 || (*got)[0].Kind != RowsUpdated || (*got)[0].Node != row {
		t.Fatalf("events = %+v, want one RowsUpdated for the edited row", *got)
	}
}

func TestTree_RowsChanged_StaticDeleteDeletes(t *testing.T) {
	row := &TreeNode{Label: "A"}
	tt := hierarchicalInsertableTree(row)
	got := collectRows(tt)
	if !tt.DeleteNode(row) {
		t.Fatal("DeleteNode refused")
	}
	if len(*got) != 1 || (*got)[0].Kind != RowsDeleted || (*got)[0].Node != row || (*got)[0].Level != 0 {
		t.Fatalf("events = %+v, want one RowsDeleted at level 0", *got)
	}
}

func TestTree_RowsChanged_StaticMutatorDelete(t *testing.T) {
	row := &TreeNode{Label: "A"}
	tt := hierarchicalInsertableTree(row)
	got := collectRows(tt)
	tt.activeMutator().DeleteRow(row)
	if len(*got) != 1 || (*got)[0].Kind != RowsDeleted {
		t.Fatalf("events = %+v, want one RowsDeleted", *got)
	}
}

func TestTree_RowsChanged_ChainDraftInsertAtDepth2(t *testing.T) {
	tt := chainTree(writableChain(&writeLog{}, true))
	expandAll(t, tt, "L0/o1", "L1/t1")
	got := collectRows(tt)
	tt.Select(nodeByKey(t, tt, "L1/t1"))
	tt.beginDraft()
	setDraftCell(t, tt, 2, "c@x.io")
	tt.commitDraft()
	var ins []RowsChanged
	for _, e := range *got {
		if e.Kind == RowsInserted {
			ins = append(ins, e)
		}
	}
	if len(ins) != 1 || ins[0].Key != "L2/m2" || ins[0].Level != 2 {
		t.Fatalf("inserted events = %+v, want one for L2/m2 at level 2", ins)
	}
}

func TestTree_RowsChanged_ChainUpdateDeleteReload(t *testing.T) {
	tt := chainTree(writableChain(&writeLog{}, false))
	expandAll(t, tt, "L0/o1")
	got := collectRows(tt)
	team := nodeByKey(t, tt, "L1/t1")

	tt.activeMutator().UpdateCell(team, 0, "Platform")
	if len(*got) != 1 || (*got)[0].Kind != RowsUpdated || (*got)[0].Key != "L1/t1" || (*got)[0].Level != 1 || (*got)[0].Node != team {
		t.Fatalf("after update: %+v, want RowsUpdated L1/t1 level 1", *got)
	}

	*got = nil
	tt.activeMutator().DeleteRow(team)
	if len(*got) != 1 || (*got)[0].Kind != RowsReloaded || (*got)[0].Key != "L0/o1" || (*got)[0].Level != 1 {
		t.Fatalf("after delete: %+v, want RowsReloaded of L0/o1", *got)
	}
}

func TestTree_RowsChanged_SourceRemove(t *testing.T) {
	tt := chainTree(writableChain(&writeLog{}, false))
	expandAll(t, tt, "L0/o1")
	got := collectRows(tt)
	team := nodeByKey(t, tt, "L1/t1")
	tt.source.Changes().Publish(Change{Kind: ChangeRemove, Key: "L1/t1"})
	if len(*got) != 1 || (*got)[0].Kind != RowsDeleted || (*got)[0].Node != team || (*got)[0].Level != 1 {
		t.Fatalf("events = %+v, want one RowsDeleted for the team", *got)
	}
}

func TestTree_RowsChanged_RefusedWritePublishesNothing(t *testing.T) {
	tt := chainTree(writableChain(&writeLog{}, false))
	expandAll(t, tt, "L0/o1", "L1/t1")
	got := collectRows(tt)
	mem := nodeByKey(t, tt, "L2/m1")
	tt.activeMutator().UpdateCell(mem, 2, "q")
	tt.activeMutator().DeleteRow(mem)
	if len(*got) != 0 {
		t.Errorf("read-only level published %+v", *got)
	}
}
