package inputs

import (
	"errors"
	"testing"
	"time"
)

// chainFixture builds the Settings-shaped three-level chain:
// users → memberships (scoped by parent Record["id"]) → role leaf.
// Records carry the link fields Fetch scopes against, per the
// ChainedSource contract.
func chainFixture() *ChainedSource {
	users := []Row{
		{Key: "u1", Label: "rick@x.com", Record: map[string]any{"id": "u1"}},
		{Key: "u2", Label: "ada@x.com", Record: map[string]any{"id": "u2"}},
	}
	memberships := map[string][]Row{
		"u1": {
			{Key: "m1", Label: "eng", Record: map[string]any{"group_id": "g1", "role": "admin"}},
			{Key: "m2", Label: "ops", Record: map[string]any{"group_id": "g2", "role": "viewer"}},
		},
		// u2 has no memberships — the empty-branch case.
	}
	window := func(rows []Row, offset, limit int) Page {
		total := len(rows)
		if offset < 0 {
			offset = 0
		}
		if offset > total {
			offset = total
		}
		end := total
		if limit > 0 && offset+limit < end {
			end = offset + limit
		}
		return Page{Items: append([]Row(nil), rows[offset:end]...), Total: total}
	}
	return &ChainedSource{
		Cols: []TreeColumn{{Title: "Email"}, {Title: "Group"}, {Title: "Role"}},
		Levels: []ChainLevel{
			{
				Name: "users",
				Fetch: func(parent Row, offset, limit int) (Page, error) {
					if parent.Key != "" {
						return Page{}, errors.New("users: root level only")
					}
					return window(users, offset, limit), nil
				},
			},
			{
				Name: "memberships",
				Fetch: func(parent Row, offset, limit int) (Page, error) {
					id, _ := parent.Record["id"].(string)
					return window(memberships[id], offset, limit), nil
				},
			},
			{
				Name: "role",
				Fetch: func(parent Row, offset, limit int) (Page, error) {
					role, _ := parent.Record["role"].(string)
					if role == "" {
						return window(nil, offset, limit), nil
					}
					return window([]Row{{Key: "role", Label: role}}, offset, limit), nil
				},
			},
		},
	}
}

// pollSource polls s, as a bound widget does each frame, until ready holds.
func pollSource(t *testing.T, s Poller, ready func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ready(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the source never delivered")
		}
		s.Poll()
	}
}

// pageSync invokes Page and fails the test on unexpected errors. Page
// dispatches Fetch on a worker goroutine, so this polls for done.
func pageSync(t *testing.T, s *ChainedSource, parent RowKey, offset, limit int) Page {
	t.Helper()
	var got Page
	var gerr error
	done := false
	s.Page(parent, offset, limit, func(p Page, err error) { got, gerr, done = p, err, true })
	pollSource(t, s, func() bool { return done })
	if gerr != nil {
		t.Fatalf("Page(%q): unexpected error: %v", string(parent), gerr)
	}
	return got
}

// TestChainedSource_UsersGroupsRoles walks the full Settings-shaped
// chain: root users carry carets, expansion scopes memberships by the
// parent Record id, and role leaves are terminal.
func TestChainedSource_UsersGroupsRoles(t *testing.T) {
	s := chainFixture()

	root := pageSync(t, s, "", 0, 0)
	if root.Total != 2 || len(root.Items) != 2 {
		t.Fatalf("root: got %d items total %d, want 2/2", len(root.Items), root.Total)
	}
	for _, r := range root.Items {
		if !r.HasKids {
			t.Fatalf("root row %q: want caret (non-terminal default)", r.Label)
		}
	}
	if root.Items[0].Key != "L0/u1" || root.Items[1].Key != "L0/u2" {
		t.Fatalf("root keys not prefixed: %q %q", root.Items[0].Key, root.Items[1].Key)
	}

	kids := pageSync(t, s, root.Items[0].Key, 0, 0)
	if kids.Total != 2 {
		t.Fatalf("u1 memberships: got total %d want 2", kids.Total)
	}
	if kids.Items[0].Label != "eng" || kids.Items[1].Label != "ops" {
		t.Fatalf("u1 membership labels: %q %q", kids.Items[0].Label, kids.Items[1].Label)
	}
	if kids.Items[0].Key != "L1/m1" {
		t.Fatalf("membership key not prefixed: %q", kids.Items[0].Key)
	}
	for _, r := range kids.Items {
		if !r.HasKids {
			t.Fatalf("membership %q: want caret (level below remains)", r.Label)
		}
	}

	leaf := pageSync(t, s, kids.Items[0].Key, 0, 0)
	if leaf.Total != 1 || leaf.Items[0].Label != "admin" {
		t.Fatalf("role leaf: got %+v", leaf.Items)
	}
	if leaf.Items[0].HasKids {
		t.Fatal("role leaf: terminal rows must not carry a caret")
	}
	if leaf.Items[0].Key != "L2/role" {
		t.Fatalf("role key not prefixed: %q", leaf.Items[0].Key)
	}

	// Expanding the leaf itself is a terminal page: empty, no error.
	empty := pageSync(t, s, leaf.Items[0].Key, 0, 0)
	if empty.Total != 0 || len(empty.Items) != 0 {
		t.Fatalf("leaf expand: got %+v, want empty", empty.Items)
	}
}

// TestChainedSource_EmptyBranch covers the childless user: expanding u2
// yields an empty page with no error, and re-paging the same parent
// returns stable keys.
func TestChainedSource_EmptyBranch(t *testing.T) {
	s := chainFixture()
	root := pageSync(t, s, "", 0, 0)

	empty := pageSync(t, s, root.Items[1].Key, 0, 0)
	if empty.Total != 0 || len(empty.Items) != 0 {
		t.Fatalf("childless expand: got %+v, want empty", empty.Items)
	}

	again := pageSync(t, s, root.Items[0].Key, 0, 0)
	if len(again.Items) != 2 || again.Items[0].Key != "L1/m1" {
		t.Fatalf("re-page keys unstable: %+v", again.Items)
	}
}

// TestChainedSource_Windowing confirms per-level offset/limit windows
// with Totals for scrollbar sizing.
func TestChainedSource_Windowing(t *testing.T) {
	s := chainFixture()
	root := pageSync(t, s, "", 0, 0)

	win := pageSync(t, s, root.Items[0].Key, 1, 1)
	if win.Total != 2 || len(win.Items) != 1 || win.Items[0].Label != "ops" {
		t.Fatalf("window [1,2): got %+v total %d", win.Items, win.Total)
	}
	beyond := pageSync(t, s, root.Items[0].Key, 9, 5)
	if beyond.Total != 2 || len(beyond.Items) != 0 {
		t.Fatalf("offset past end: got %+v total %d", beyond.Items, beyond.Total)
	}
}

// TestChainedSource_UnknownParent documents the flat-source choice:
// keys never issued yield an empty page, nil error.
func TestChainedSource_UnknownParent(t *testing.T) {
	s := chainFixture()
	got := pageSync(t, s, "L9/nope", 0, 0)
	if got.Total != 0 || len(got.Items) != 0 {
		t.Fatalf("unknown parent: got %+v, want empty", got.Items)
	}
}

// TestChainedSource_InvalidConfig makes misconfiguration loud: zero or
// over-cap levels surface an error instead of guessing.
func TestChainedSource_InvalidConfig(t *testing.T) {
	for _, levels := range [][]ChainLevel{nil, {}, make([]ChainLevel, MaxChainLevels+1)} {
		s := &ChainedSource{Levels: levels}
		var perr error
		s.Page("", 0, 0, func(_ Page, err error) { perr = err })
		if perr == nil {
			t.Fatalf("levels=%d: want config error, got nil", len(levels))
		}
	}
}

// TestChainedSource_FetchError passes level errors through with an empty
// page, mirroring FuncSource.
func TestChainedSource_FetchError(t *testing.T) {
	boom := errors.New("boom")
	s := &ChainedSource{Levels: []ChainLevel{{
		Name:  "bad",
		Fetch: func(Row, int, int) (Page, error) { return Page{}, boom },
	}}}
	var perr error
	var got Page
	done := false
	s.Page("", 0, 0, func(p Page, err error) { got, perr, done = p, err, true })
	pollSource(t, s, func() bool { return done })
	if !errors.Is(perr, boom) {
		t.Fatalf("want boom, got %v", perr)
	}
	if len(got.Items) != 0 {
		t.Fatalf("error page must be empty: %+v", got.Items)
	}
}

// TestChainedSource_HasKidsOverride covers caret suppression: a level
// reporting no children for a parent drops that parent's caret while
// siblings keep theirs.
func TestChainedSource_HasKidsOverride(t *testing.T) {
	s := chainFixture()
	no := false
	s.Levels[1].HasKidsOf = func(parent Row) *bool {
		if parent.Label == "ops" {
			return &no
		}
		return nil
	}
	root := pageSync(t, s, "", 0, 0)
	kids := pageSync(t, s, root.Items[0].Key, 0, 0)
	if !kids.Items[0].HasKids {
		t.Fatal("eng: default caret expected")
	}
	if kids.Items[1].HasKids {
		t.Fatal("ops: override should suppress caret")
	}
}

// TestChainedSource_ColumnsAndReload checks the DataSource bundle:
// Columns passes through, Reload broadcasts ChangeReload.
func TestChainedSource_ColumnsAndReload(t *testing.T) {
	s := chainFixture()
	if cols := s.Columns(); len(cols) != 3 || cols[0].Title != "Email" {
		t.Fatalf("Columns not passed through: %+v", cols)
	}
	var got []Change
	unsub := s.Changes().Subscribe(func(c Change) { got = append(got, c) })
	defer unsub()
	s.Reload()
	if len(got) != 1 || got[0].Kind != ChangeReload || got[0].Parent != "" {
		t.Fatalf("Reload broadcast wrong: %+v", got)
	}
}

// TestChainedSourceUpdateField: UpdateField writes the named field, refuses a
// field the level does not carry, and UpdateCell still works by index.
func TestChainedSourceUpdateField(t *testing.T) {
	s := chainFixture()
	s.Cols = []TreeColumn{{Title: "Email", Field: "email"}, {Title: "Group", Field: "group"}}
	var wrote []map[string]string
	s.Levels[0].Update = func(key RowKey, cells map[string]string, done func(error)) {
		wrote = append(wrote, cells)
		done(nil)
	}
	nodes := map[*TreeNode]RowKey{}
	s.attachTree(func(n *TreeNode) RowKey { return nodes[n] })
	pageSync(t, s, "", 0, 0)
	n := &TreeNode{}
	nodes[n] = "L0/u1"
	s.UpdateField(n, "group", "x")
	s.UpdateField(n, "nope", "y")
	s.UpdateCell(n, 0, "z")
	if len(wrote) != 2 || wrote[0]["group"] != "x" || wrote[1]["email"] != "z" {
		t.Fatalf("wrote = %v", wrote)
	}
}
