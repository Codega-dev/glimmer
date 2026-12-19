package inputs

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Gantt Record contract — the field-keyed seam a task source guarantees
// so the grid columns and the timeline bars read one truth.
//
// A ticket source serves rows whose Record carries the keys below
// (GanttRecordTitle … GanttRecordBlockedBy). The grid binds TreeColumns to
// them by Field; GanttCellFor builds GanttBars from the same map. Sources
// that serve only static demo rows may use GanttRow to build the payload.
//
// Dates are time.Time. A nil start or end means the row
// is unscheduled: it renders as an empty timeline cell and stays fully
// sortable / filterable — the Jira "27 of 50 bars plotted" case.
//
// Progress is derived, not stored: done/dropped states read 100, todo
// reads 0, in_progress reads 50, unless Record carries an explicit numeric
// "progress" (0–100) which wins. Dependency edges come only from the
// blocks list — links carry no type or lag, so the Gantt is
// blocks-only by construction (see GanttOverlayConfig).
//
// **invariant:** every Record a Gantt-bound source pages carries Title at
// minimum; Start/End are either both time.Time or absent (nil), never a
// mix of time.Time and string.
const (
	// GanttRecordTitle is the row headline ("title" → string).
	GanttRecordTitle = "title"
	// GanttRecordStart is the scheduled start ("start_date" → time.Time).
	GanttRecordStart = "start_date"
	// GanttRecordEnd is the due / target finish ("end_date" → time.Time).
	GanttRecordEnd = "end_date"
	// GanttRecordPriority is trivial|low|medium|high|urgent (string).
	GanttRecordPriority = "priority"
	// GanttRecordPoints is the estimate ("story_points" → int).
	GanttRecordPoints = "story_points"
	// GanttRecordStateType is todo|in_progress|done|dropped (string).
	GanttRecordStateType = "state_type"
	// GanttRecordState is the workflow state display name (string).
	GanttRecordState = "state"
	// GanttRecordAssignee is who is working it (string).
	GanttRecordAssignee = "assignee"
	// GanttRecordComponent is the canonical component path (string).
	GanttRecordComponent = "component"
	// GanttRecordResolved is the completion stamp ("resolved_at" → time.Time).
	GanttRecordResolved = "resolved_at"
	// GanttRecordBlocks lists the IDs this row blocks ([]string of RowKey).
	GanttRecordBlocks = "blocks"
	// GanttRecordBlockedBy lists the IDs blocking this row ([]string).
	GanttRecordBlockedBy = "blocked_by"
	// GanttRecordProgress is the optional explicit percent override
	// (numeric 0–100). Absent means derive from StateType.
	GanttRecordProgress = "progress"
	// GanttRecordCritical marks a row critical when true ("critical" → bool),
	// whatever its dependencies say.
	GanttRecordCritical = "critical"
	// GanttRecordLook is how the bar is dressed ("look" → GanttLook).
	GanttRecordLook = "look"
	// GanttRecordUnplaced is why the row has no dates ("unplaced" → string).
	GanttRecordUnplaced = "unplaced"
)

// Gantt state-type vocabulary, mirroring the ticket workflow categories.
const (
	GanttStateTodo       = "todo"
	GanttStateInProgress = "in_progress"
	GanttStateDone       = "done"
	GanttStateDropped    = "dropped"
)

// GanttTask is the in-memory ticket shape the fixture builder and tests
// use. Production sources (a GraphQL source in the host) serve the same Record
// keys straight from GraphQL — this struct is the dyadic partner that
// keeps tests honest without a server.
type GanttTask struct {
	ID         string
	Title      string
	Start      *time.Time
	End        *time.Time
	Priority   string
	Points     int
	StateType  string
	State      string
	Assignee   string
	Component  string
	ResolvedAt *time.Time
	Blocks     []string
	Children   []*GanttTask
	// Critical marks the task critical whatever its dependencies.
	Critical bool
	// Look dresses the bar beyond its dates and its state: the zero value is
	// the plain bar.
	Look GanttLook
	// Unplaced, when set, says why the task has no dates in this chart. The row
	// stays, and its timeline cell carries a visible mark and the reason on hover
	// instead of a bar; Start and End are ignored.
	Unplaced string
}

// GanttProgressOf derives the 0–100 completion for a Record: an explicit
// numeric progress wins; otherwise done/dropped read 100, todo reads 0,
// and in_progress reads 50. Unknown state types read 0.
func GanttProgressOf(record map[string]any) int {
	if record != nil {
		switch v := record[GanttRecordProgress].(type) {
		case int:
			return clampPercent(v)
		case int64:
			return clampPercent(int(v))
		case float64:
			return clampPercent(int(v))
		}
		switch record[GanttRecordStateType] {
		case GanttStateDone, GanttStateDropped:
			return 100
		case GanttStateInProgress:
			return 50
		}
	}
	return 0
}

func clampPercent(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// GanttDatesOf extracts (start, end, scheduled). Unscheduled when either
// end is missing or unparseable — the caller renders an empty cell.
func GanttDatesOf(record map[string]any) (start, end time.Time, scheduled bool) {
	if record == nil {
		return time.Time{}, time.Time{}, false
	}
	s, ok := record[GanttRecordStart].(time.Time)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	e, ok := record[GanttRecordEnd].(time.Time)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	return s, e, true
}

// GanttIsMilestone reports whether the row is a zero-duration marker:
// scheduled with start == end (the MS Project "0 days" rows and the Jira
// red diamonds share this shape — no separate collection needed).
func GanttIsMilestone(record map[string]any) bool {
	s, e, ok := GanttDatesOf(record)
	return ok && !s.After(e) && !e.After(s)
}

// GanttLateBy reports how many whole days a row finished past its end
// date: resolved_at − end when resolved, now − end when still open and
// overdue. Late is false when the row is on time or unscheduled — the
// only variance signal available without stored baselines.
func GanttLateBy(record map[string]any, now time.Time) (days int, late bool) {
	_, end, ok := GanttDatesOf(record)
	if !ok {
		return 0, false
	}
	var done time.Time
	if r, ok := record[GanttRecordResolved].(time.Time); ok {
		done = r
	} else {
		switch record[GanttRecordStateType] {
		case GanttStateDone, GanttStateDropped:
			return 0, false
		default:
			done = now
		}
	}
	if done.After(end) {
		return int(done.Sub(end).Hours() / 24), true
	}
	return 0, false
}

// GanttDurationDays renders the human duration for the grid's Duration
// column: whole days between start and end ("10 days", "0 days" for a
// milestone, "" when unscheduled). A task with a time of day reads in days,
// hours and minutes instead ("3 hours"); see GanttDurationText.
func GanttDurationDays(record map[string]any) string {
	s, e, ok := GanttDatesOf(record)
	if !ok {
		return ""
	}
	return GanttDurationText(s, e)
}

// GanttIsCritical reports whether the Record marks its row critical.
func GanttIsCritical(record map[string]any) bool {
	c, _ := record[GanttRecordCritical].(bool)
	return c
}

// GanttWBSCode renders a positional work-breakdown code from the 0-based
// index path ("3.1.2"). ltree paths carry UUID labels, so display codes
// are computed positionally at flatten time, never stored.
func GanttWBSCode(path []int) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = fmt.Sprintf("%d", p+1)
	}
	return strings.Join(parts, ".")
}

// GanttPredecessors renders the derived Predecessors cell: the blockers'
// WBS codes joined with ", " ("1.2, 3"). wbs maps RowKey → display code;
// unknown keys pass through as their raw ID so the cell never lies.
func GanttPredecessors(blockedBy []string, wbs map[string]string) string {
	out := make([]string, 0, len(blockedBy))
	for _, id := range blockedBy {
		if code, ok := wbs[id]; ok {
			out = append(out, code)
		} else {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// GanttBlocksOf extracts the blocks edge list from a Record.
func GanttBlocksOf(record map[string]any) []string {
	if record == nil {
		return nil
	}
	switch v := record[GanttRecordBlocks].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// GanttBlockedByOf extracts the blocked-by edge list from a Record.
func GanttBlockedByOf(record map[string]any) []string {
	if record == nil {
		return nil
	}
	switch v := record[GanttRecordBlockedBy].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// GanttColumns returns the canonical grid side: WBS, name, duration,
// start, finish, predecessors, progress — field-bound to the Record keys
// so one source serves grid and timeline from one payload. The host
// appends the timeline column itself (SetupGantt does this), keeping the
// grid definition reusable for non-Gantt tables.
func GanttColumns() []TreeColumn {
	return []TreeColumn{
		{Title: "WBS", Sizing: ColumnContent, Field: "wbs", ValueKind: "string"},
		{Title: "Task Name", Sizing: ColumnAuto, Flex: 2, Field: GanttRecordTitle, ValueKind: "string", Sortable: true, Resizable: true},
		{Title: "Duration", Sizing: ColumnContent, Field: "duration", ValueKind: "string"},
		{Title: "Start", Sizing: ColumnContent, Field: GanttRecordStart, ValueKind: "date", Sortable: true},
		{Title: "Finish", Sizing: ColumnContent, Field: GanttRecordEnd, ValueKind: "date", Sortable: true},
		{Title: "Predecessors", Sizing: ColumnContent, Field: "predecessors", ValueKind: "string"},
		{Title: "Progress", Sizing: ColumnContent, Field: GanttRecordProgress, ValueKind: "number"},
	}
}

// GanttRow builds the shared-currency payload for one task: positional
// Texts matching GanttColumns order plus the field-keyed Record both
// renderers read. Derived cells (wbs, duration, predecessors) travel as
// Record strings so default cells paint them with no custom widget.
func GanttRow(task *GanttTask, wbs string, wbsIndex map[string]string) Row {
	record := map[string]any{
		"id":                 task.ID,
		GanttRecordTitle:     task.Title,
		"wbs":                wbs,
		"duration":           "",
		"predecessors":       "",
		GanttRecordProgress:  GanttProgressOf(taskRecordOf(task)),
		GanttRecordStateType: task.StateType,
		GanttRecordState:     task.State,
		GanttRecordPriority:  task.Priority,
		GanttRecordPoints:    task.Points,
		GanttRecordAssignee:  task.Assignee,
		GanttRecordComponent: task.Component,
		GanttRecordBlocks:    append([]string(nil), task.Blocks...),
	}
	if task.Start != nil {
		record[GanttRecordStart] = *task.Start
	}
	if task.End != nil {
		record[GanttRecordEnd] = *task.End
	}
	if task.ResolvedAt != nil {
		record[GanttRecordResolved] = *task.ResolvedAt
	}
	if task.Critical {
		record[GanttRecordCritical] = true
	}
	if task.Look != GanttLookPlain {
		record[GanttRecordLook] = task.Look
	}
	if task.Unplaced != "" {
		record[GanttRecordUnplaced] = task.Unplaced
		delete(record, GanttRecordStart)
		delete(record, GanttRecordEnd)
	}
	var blockedBy []string
	record["duration"] = GanttDurationDays(record)
	record["predecessors"] = GanttPredecessors(blockedBy, wbsIndex)
	texts := []string{
		wbs,
		task.Title,
		record["duration"].(string),
		ganttDateCell(record[GanttRecordStart]),
		ganttDateCell(record[GanttRecordEnd]),
		record["predecessors"].(string),
		fmt.Sprintf("%d%%", record[GanttRecordProgress].(int)),
	}
	return Row{
		Key:     RowKey(task.ID),
		Label:   task.Title,
		HasKids: len(task.Children) > 0,
		Texts:   texts,
		Record:  record,
	}
}

func taskRecordOf(task *GanttTask) map[string]any {
	m := map[string]any{GanttRecordStateType: task.StateType}
	return m
}

func ganttDateCell(v any) string {
	if t, ok := v.(time.Time); ok {
		if GanttHasTime(t) {
			return t.Format("1/2/2006 15:04")
		}
		return t.Format("1/2/2006")
	}
	return ""
}
