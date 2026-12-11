package inputs

// GanttFixture builds an in-memory ticket source over tasks for tests:
// hierarchical via Kids, columns via GanttColumns, live deltas via the
// SliceSource mutators. Predecessor cells resolve against
// the positional WBS index built from the same task list.
func GanttFixture(tasks []*GanttTask) *SliceSource[*GanttTask] {
	index := map[string]string{}
	var walk func(list []*GanttTask, path []int)
	walk = func(list []*GanttTask, path []int) {
		for i, task := range list {
			p := append(append([]int(nil), path...), i)
			index[task.ID] = GanttWBSCode(p)
			walk(task.Children, p)
		}
	}
	walk(tasks, nil)
	// Invert each task's blocks into blocked_by for the predecessor column.
	blockedBy := map[string][]string{}
	var collect func(list []*GanttTask)
	collect = func(list []*GanttTask) {
		for _, task := range list {
			for _, b := range task.Blocks {
				blockedBy[b] = append(blockedBy[b], task.ID)
			}
			collect(task.Children)
		}
	}
	collect(tasks)
	rowOf := func(task *GanttTask) Row {
		r := GanttRow(task, index[task.ID], index)
		if bb := blockedBy[task.ID]; len(bb) > 0 {
			r.Record[GanttRecordBlockedBy] = append([]string(nil), bb...)
			r.Record["predecessors"] = GanttPredecessors(bb, index)
			r.Texts[5] = r.Record["predecessors"].(string)
		}
		return r
	}
	return &SliceSource[*GanttTask]{
		Items: tasks,
		Cols:  GanttColumns(),
		Key:   func(t *GanttTask) RowKey { return RowKey(t.ID) },
		Row:   rowOf,
		Kids:  func(t *GanttTask) []*GanttTask { return t.Children },
	}
}
