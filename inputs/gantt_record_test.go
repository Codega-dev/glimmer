package inputs

import (
	"testing"
	"time"
)

func ganttPtr(t time.Time) *time.Time { return &t }

func ganttTestTasks() []*GanttTask {
	kickoff := ganttDayAt(2024, 6, 3)
	designEnd := ganttDayAt(2024, 6, 10)
	buildEnd := ganttDayAt(2024, 6, 20)
	launch := ganttDayAt(2024, 6, 20)
	return []*GanttTask{
		{ID: "kickoff", Title: "Kickoff", Start: ganttPtr(kickoff), End: ganttPtr(kickoff), StateType: GanttStateDone},
		{ID: "design", Title: "Design", Start: ganttPtr(kickoff), End: ganttPtr(designEnd), StateType: GanttStateInProgress, Blocks: []string{"build"}},
		{ID: "build", Title: "Build", Start: ganttPtr(designEnd), End: ganttPtr(buildEnd), StateType: GanttStateTodo},
		{ID: "launch", Title: "Launch", Start: ganttPtr(launch), End: ganttPtr(launch), StateType: GanttStateTodo},
		{ID: "idea", Title: "Unscheduled idea", StateType: GanttStateTodo},
	}
}

func TestGanttProgressDerivation(t *testing.T) {
	cases := []struct {
		record map[string]any
		want   int
	}{
		{map[string]any{GanttRecordStateType: GanttStateDone}, 100},
		{map[string]any{GanttRecordStateType: GanttStateDropped}, 100},
		{map[string]any{GanttRecordStateType: GanttStateTodo}, 0},
		{map[string]any{GanttRecordStateType: GanttStateInProgress}, 50},
		{map[string]any{GanttRecordStateType: "bogus"}, 0},
		{nil, 0},
		{map[string]any{GanttRecordStateType: GanttStateTodo, GanttRecordProgress: 37}, 37},
		{map[string]any{GanttRecordProgress: 140}, 100},
	}
	for i, c := range cases {
		if got := GanttProgressOf(c.record); got != c.want {
			t.Errorf("case %d: progress = %d, want %d", i, got, c.want)
		}
	}
}

func TestGanttMilestoneAndDuration(t *testing.T) {
	day := ganttDayAt(2024, 6, 3)
	rec := map[string]any{GanttRecordStart: day, GanttRecordEnd: day}
	if !GanttIsMilestone(rec) {
		t.Error("start == end should read as a milestone")
	}
	if got := GanttDurationDays(rec); got != "0 days" {
		t.Errorf("milestone duration = %q, want 0 days", got)
	}
	span := map[string]any{GanttRecordStart: day, GanttRecordEnd: day.AddDate(0, 0, 10)}
	if GanttIsMilestone(span) {
		t.Error("10-day span should not read as a milestone")
	}
	if got := GanttDurationDays(span); got != "10 days" {
		t.Errorf("span duration = %q, want 10 days", got)
	}
	if got := GanttDurationDays(nil); got != "" {
		t.Errorf("dateless duration = %q, want empty", got)
	}
}

func TestGanttLateBy(t *testing.T) {
	end := ganttDayAt(2024, 6, 10)
	resolved := ganttDayAt(2024, 6, 13)
	rec := map[string]any{
		GanttRecordStart:     ganttDayAt(2024, 6, 3),
		GanttRecordEnd:       end,
		GanttRecordResolved:  resolved,
		GanttRecordStateType: GanttStateDone,
	}
	if days, late := GanttLateBy(rec, ganttDayAt(2024, 7, 1)); !late || days != 3 {
		t.Errorf("late = (%d, %v), want (3, true)", days, late)
	}
	ontime := map[string]any{
		GanttRecordStart:     ganttDayAt(2024, 6, 3),
		GanttRecordEnd:       end,
		GanttRecordResolved:  ganttDayAt(2024, 6, 9),
		GanttRecordStateType: GanttStateDone,
	}
	if _, late := GanttLateBy(ontime, ganttDayAt(2024, 7, 1)); late {
		t.Error("early resolve should not read as late")
	}
	overdue := map[string]any{
		GanttRecordStart:     ganttDayAt(2024, 6, 3),
		GanttRecordEnd:       end,
		GanttRecordStateType: GanttStateInProgress,
	}
	if _, late := GanttLateBy(overdue, ganttDayAt(2024, 6, 20)); !late {
		t.Error("open row past its end should read as late")
	}
}

func TestGanttWBSAndPredecessors(t *testing.T) {
	if got := GanttWBSCode([]int{2, 0, 1}); got != "3.1.2" {
		t.Errorf("WBS = %q, want 3.1.2", got)
	}
	wbs := map[string]string{"a": "1", "b": "1.1"}
	if got := GanttPredecessors([]string{"b", "a"}, wbs); got != "1, 1.1" {
		t.Errorf("predecessors = %q, want sorted codes", got)
	}
}

func TestGanttFixturePaging(t *testing.T) {
	src := GanttFixture(ganttTestTasks())
	if cols := src.Columns(); len(cols) != 7 {
		t.Fatalf("fixture columns = %d, want 7 grid columns", len(cols))
	}
	var page Page
	src.Page("", 0, 64, func(p Page, err error) {
		page, _ = p, err
	})
	if page.Total != 5 {
		t.Fatalf("fixture root total = %d, want 5", page.Total)
	}
	byKey := map[RowKey]Row{}
	for _, r := range page.Items {
		byKey[r.Key] = r
	}
	design := byKey["design"]
	if design.Record[GanttRecordProgress] != 50 {
		t.Errorf("design progress = %v, want 50 (in_progress)", design.Record[GanttRecordProgress])
	}
	if design.Texts[2] != "7 days" {
		t.Errorf("design duration cell = %q, want 7 days", design.Texts[2])
	}
	build := byKey["build"]
	if got := build.Record["predecessors"]; got != "2" {
		t.Errorf("build predecessors = %v, want design's WBS 2", got)
	}
	var blocked []string
	if bb, ok := build.Record[GanttRecordBlockedBy].([]string); ok {
		blocked = bb
	}
	if len(blocked) != 1 || blocked[0] != "design" {
		t.Errorf("build blocked_by = %v, want [design]", blocked)
	}
	idea := byKey["idea"]
	if _, _, ok := GanttDatesOf(idea.Record); ok {
		t.Error("dateless row should not report scheduled dates")
	}
}

func TestGanttFixtureLiveUpdate(t *testing.T) {
	tasks := ganttTestTasks()
	src := GanttFixture(tasks)
	tt := NewTree("gantt-live")
	tt.SetSource(src)
	tt.Layout(newGanttTestBounds())
	updated := *tasks[1]
	updated.Title = "Design v2"
	src.Update("design", &updated)
	found := false
	for _, n := range tt.visible {
		if n != nil && n.Label == "Design v2" {
			found = true
		}
	}
	if !found {
		t.Error("ChangeUpdate through the fixture did not reach the visible rows")
	}
}
