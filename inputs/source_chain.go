package inputs

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/core"
)

// MaxChainLevels caps a ChainedSource at four depths. Deeper chains page
// poorly (each level multiplies the loader fan-out) and the Configure data
// Hierarchy step only authors up to four — deeper nesting belongs in a
// dedicated view, not a tree.
const MaxChainLevels = 4

// ChainLevel is one depth of a ChainedSource. Levels chain parent → child:
// the root page serves Levels[0]; expanding a level-d row serves
// Levels[d+1] scoped to that parent row.
//
//   - Fetch scopes children to parent and owns windowing: it receives the
//     parent Row (Key "" plus nil Record at root) with [offset,
//     offset+limit) and returns that window plus the parent's Total.
//     limit == 0 means "all remaining from offset". Fetch runs on a worker
//     goroutine inside Page, so it may block on network round-trips; its
//     result waits for Poll.
//   - Fetch MUST scope via parent.Record link fields (e.g.
//     parent.Record["id"]), never parent.Key: ChainedSource prefixes Keys
//     per level ("L1/…") so two levels never collide, and the prefix is
//     routing metadata, not the domain id. parent.Record always carries
//     the unprefixed raw values the level's Row built.
//   - HasKidsOf is an optional caret override per parent row. Nil means
//     the default: HasKids = (level < len(Levels)-1), i.e. every
//     non-terminal row offers expand, terminal rows never do. Return
//     non-nil to suppress a caret (user with zero memberships) or —
//     unusually — to force one on a terminal row. It observes the
//     returned row with its prefixed routing Key ("L1/…"), so match on
//     Record or Label when the raw id matters.
//   - Columns names this level's fields in column order. Position i feeds
//     shared column slot i, so a level whose table differs from its parent's
//     shows its own fields under the same headers. Empty means "the level's
//     rows already carry Label/Texts for the shared columns". A level with
//     fewer fields leaves trailing cells blank; a field the row lacks is
//     blank too. The same mapping turns cell text back into a field map for
//     Insert and Update.
//   - Insert, Update and Delete are optional per-level writes. A nil
//     function makes that depth read-only: ChainedSource refuses with
//     ErrLevelReadOnly and CanInsertChild reports false so the Tree hides
//     its Add affordance there. Insert receives the parent Row (Key ""
//     plus nil Record at root; Record carries the raw link fields, like
//     Fetch) and cells keyed by field name; it returns the new row's raw
//     key. Update and Delete receive the raw (unprefixed) key. They may
//     complete asynchronously, from any goroutine; done must be called
//     exactly once.
type ChainLevel struct {
	Name      string
	Columns   []string
	Fetch     func(parent Row, offset, limit int) (Page, error)
	HasKidsOf func(parent Row) *bool

	Insert func(parent Row, cells map[string]string, done func(RowKey, error))
	Update func(key RowKey, cells map[string]string, done func(error))
	Delete func(key RowKey, done func(error))
}

// ErrLevelReadOnly is reported when a write targets a ChainedSource level
// that has no matching Insert / Update / Delete function (or, for an
// insert, no level below the parent).
var ErrLevelReadOnly = errors.New("inputs: chain level is read-only")

// ChainedSource routes Tree paging across heterogeneous levels — the
// chained-levels shape (users → memberships → role) where each depth
// comes from a different table. It implements DataSource on top of the
// existing Tree source mode: no widget, token, or variant changes.
//
// Key stability (the DataSource invariant): a child key is
// "L<depth>/<raw>" where raw is whatever Key the level's Fetch assigned.
// The same (parent, raw) always yields the same Key, and levels never
// collide even when two tables share ids.
//
// **invariant:** len(Levels) is within [1, MaxChainLevels]; Page reports
// a configuration violation as an error rather than guessing.
// **invariant:** Levels and Cols are immutable after the first Page call —
// Page reads them on a worker goroutine.
// **invariant:** parent.Row records are replayed verbatim to Fetch —
// Fetch must treat Record as read-only.
// **invariant:** a write is dispatched to the level the target row (or the
// new row's parent) belongs to; a level without the function is refused
// with ErrLevelReadOnly and nothing is published.
// **invariant:** done callbacks and Changes run on the UI goroutine: work that
// finishes later is queued and delivered by Poll, which the bound widget calls
// each frame. The Tree keeps its rows in plain maps, so a callback from a
// worker would corrupt them.
type ChainedSource struct {
	Levels []ChainLevel
	Cols   []TreeColumn

	changes core.Publisher[Change]

	mu      sync.Mutex
	known   map[RowKey]knownRow
	keyOf   func(*TreeNode) RowKey
	pending []func() // finished work for Poll, in completion order
}

// knownRow remembers which level a returned key belongs to plus the raw
// Row Fetch built, so Page can route grandchildren and replay the parent
// Record to the next level's Fetch.
type knownRow struct {
	level  int
	parent RowKey
	row    Row // as served to the Tree (projected)
	raw    Row // as Fetch built it, replayed to the next level's Fetch
}

// Compile-time proof ChainedSource satisfies the Tree source contract.
var _ DataSource = (*ChainedSource)(nil)
var _ RowMutator = (*ChainedSource)(nil)
var _ HierarchicalInserter = (*ChainedSource)(nil)
var _ Poller = (*ChainedSource)(nil)

// Poll delivers the pages and writes that finished since the last call. It
// implements Poller; Tree.Update calls it on the UI goroutine.
func (s *ChainedSource) Poll() {
	s.mu.Lock()
	pending := s.pending
	s.pending = nil
	s.mu.Unlock()
	for _, fn := range pending {
		fn()
	}
}

// post queues fn for the next Poll. Safe from any goroutine.
func (s *ChainedSource) post(fn func()) {
	s.mu.Lock()
	s.pending = append(s.pending, fn)
	s.mu.Unlock()
}

// settle runs a level write and the apply step it finishes with. A write that
// finished by the time start returns is applied here, on the caller's
// goroutine, so an in-memory level stays synchronous; a later one waits for
// Poll.
func (s *ChainedSource) settle(start func(finish func(apply func()))) {
	var mu sync.Mutex
	var ready func()
	returned := false
	start(func(apply func()) {
		mu.Lock()
		if !returned {
			ready = apply
			mu.Unlock()
			return
		}
		mu.Unlock()
		s.post(apply)
	})
	mu.Lock()
	returned = true
	fn := ready
	mu.Unlock()
	if fn != nil {
		fn()
	}
}

// Columns returns the column layout advertised to Tree on SetSource. May
// be nil, in which case Tree keeps its existing Columns.
func (s *ChainedSource) Columns() []TreeColumn { return s.Cols }

// Changes returns the broadcast point for row-level deltas.
// A successful level Insert publishes ChangeInsert (the new row), a
// successful Update publishes ChangeUpdate, and a successful Delete
// publishes a ChangeReload of the deleted row's parent. Reload publishes
// ChangeReload for the whole tree.
func (s *ChainedSource) Changes() *core.Publisher[Change] { return &s.changes }

// Page serves the children of parent from the level below it: parent ""
// serves Levels[0]; a level-d key serves Levels[d+1]. Unknown parents and
// terminal rows yield an empty page (Total 0, nil error) — the flat-source
// "empty Page" choice — so expanding a childless row simply shows
// nothing. A nil done is a no-op. Fetch errors and configuration
// violations (zero or >MaxChainLevels levels) yield an empty page with
// the error.
//
// Page returns immediately and runs Fetch on a worker goroutine so remote
// levels never block the UI thread; done runs in the next Poll.
func (s *ChainedSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if done == nil {
		return
	}
	if len(s.Levels) == 0 || len(s.Levels) > MaxChainLevels {
		done(Page{Total: 0}, fmt.Errorf("inputs: ChainedSource needs 1..%d levels, got %d", MaxChainLevels, len(s.Levels)))
		return
	}
	depth, parentRow, ok := s.route(parent)
	if !ok || depth >= len(s.Levels) {
		done(Page{Total: 0}, nil)
		return
	}
	go func() {
		lvl := s.Levels[depth]
		page, err := lvl.Fetch(parentRow, offset, limit)
		if err != nil {
			s.post(func() { done(Page{Total: 0}, err) })
			return
		}
		out := make([]Row, 0, len(page.Items))
		for _, r := range page.Items {
			r.Key = RowKey(fmt.Sprintf("L%d/%s", depth, string(r.Key)))
			r.HasKids = s.hasKids(depth, r)
			raw := r
			r = s.project(depth, r)
			out = append(out, r)
			s.remember(r, raw, depth, parent)
		}
		s.post(func() { done(Page{Items: out, Total: page.Total}, nil) })
	}()
}

// route maps a parent key to the child depth plus the raw parent Row the
// next Fetch scopes against. Root ("") routes to depth 0 with a zero
// Row. Unknown keys report ok=false.
func (s *ChainedSource) route(parent RowKey) (depth int, parentRow Row, ok bool) {
	if parent == "" {
		return 0, Row{}, true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.known == nil {
		return 0, Row{}, false
	}
	kr, found := s.known[parent]
	if !found {
		return 0, Row{}, false
	}
	return kr.level + 1, kr.raw, true
}

// remember records a returned row's level and raw Row for grandchild
// routing and Record replay.
func (s *ChainedSource) remember(r, raw Row, depth int, parent RowKey) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.known == nil {
		s.known = map[RowKey]knownRow{}
	}
	s.known[r.Key] = knownRow{level: depth, parent: parent, row: r, raw: raw}
}

// hasKids resolves the expand caret for one returned row: the level's
// HasKidsOf override wins when non-nil, else the default (more levels
// remain below this depth).
func (s *ChainedSource) hasKids(depth int, row Row) bool {
	if depth < len(s.Levels) {
		if fn := s.Levels[depth].HasKidsOf; fn != nil {
			if override := fn(row); override != nil {
				return *override
			}
		}
	}
	return depth < len(s.Levels)-1
}

// Reload publishes ChangeReload for the whole tree. Tree re-pages on it,
// which re-invokes per-level Fetch — call this after whatever Fetch
// reads changed.
func (s *ChainedSource) Reload() {
	s.changes.Publish(Change{Kind: ChangeReload, Parent: ""})
}

// fieldsOf returns the field name behind each shared column slot for a
// level: the level's own Columns when set, else the shared column's Field.
func (s *ChainedSource) fieldsOf(depth int) []string {
	if depth >= 0 && depth < len(s.Levels) && len(s.Levels[depth].Columns) > 0 {
		return s.Levels[depth].Columns
	}
	out := make([]string, len(s.Cols))
	for i, c := range s.Cols {
		out[i] = c.Field
	}
	return out
}

// project maps a level's own fields onto the shared column slots. Rows of
// levels without Columns pass through untouched. The returned row carries a
// copied Record overlaid with the shared columns' Field keys (so
// Field-keyed columns read this level's fields) plus Texts by position;
// Label follows the level's first field. A field the row lacks is blank.
func (s *ChainedSource) project(depth int, r Row) Row {
	if depth >= len(s.Levels) || len(s.Levels[depth].Columns) == 0 {
		return r
	}
	fields := s.Levels[depth].Columns
	n := len(s.Cols)
	if len(fields) > n {
		n = len(fields)
	}
	rec := make(map[string]any, len(r.Record)+n)
	for k, v := range r.Record {
		rec[k] = v
	}
	texts := make([]string, n)
	for i := 0; i < n; i++ {
		var v any
		if i < len(fields) && fields[i] != "" {
			v = recordPath(r.Record, fields[i])
		}
		texts[i] = cellValueString(v)
		if i < len(s.Cols) && s.Cols[i].Field != "" {
			rec[s.Cols[i].Field] = v
		}
	}
	if fields[0] != "" {
		r.Label = texts[0]
	}
	// Cells built for the level's own projection would sit in the wrong slots.
	r.Cells = nil
	r.Texts = texts
	r.Record = rec
	return r
}

// recordPath reads a possibly-dotted field ("group.name") from a Record: a
// direct key wins, else the path walks nested maps. Missing is nil.
func recordPath(rec map[string]any, path string) any {
	if v, ok := rec[path]; ok {
		return v
	}
	var cur any = rec
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[seg]
	}
	return cur
}

// LevelNames returns each level's Name, in depth order. Tree uses it as the
// default for RowKinds.
func (s *ChainedSource) LevelNames() []string {
	out := make([]string, len(s.Levels))
	for i, l := range s.Levels {
		out[i] = l.Name
	}
	return out
}

// attachTree is called by Tree.SetSource so the node-addressed RowMutator
// methods can resolve a *TreeNode to its RowKey.
func (s *ChainedSource) attachTree(keyOf func(*TreeNode) RowKey) {
	s.mu.Lock()
	s.keyOf = keyOf
	s.mu.Unlock()
}

func (s *ChainedSource) keyFor(n *TreeNode) (RowKey, bool) {
	s.mu.Lock()
	fn := s.keyOf
	s.mu.Unlock()
	if n == nil || fn == nil {
		return "", false
	}
	k := fn(n)
	return k, k != ""
}

func rawKey(k RowKey) RowKey {
	if i := strings.Index(string(k), "/"); i >= 0 {
		return k[i+1:]
	}
	return k
}

// cellMap turns per-column text into a field-keyed map for a level.
// Columns without a field are dropped.
func (s *ChainedSource) cellMap(depth int, cells []string) map[string]string {
	fields := s.fieldsOf(depth)
	out := make(map[string]string, len(cells))
	for i, c := range cells {
		if i < len(fields) && fields[i] != "" {
			out[fields[i]] = c
		}
	}
	return out
}

// CanInsertChild reports whether a row can be added under parent (nil =
// root): the level below it must exist and have an Insert function. Tree
// hides its Add affordance when this is false.
func (s *ChainedSource) CanInsertChild(parent *TreeNode) bool {
	depth, _, ok := s.insertTarget(parent)
	return ok && depth < len(s.Levels) && s.Levels[depth].Insert != nil
}

// insertTarget resolves the parent node to (child depth, parent key).
func (s *ChainedSource) insertTarget(parent *TreeNode) (int, RowKey, bool) {
	if parent == nil {
		return 0, "", true
	}
	k, ok := s.keyFor(parent)
	if !ok {
		return 0, "", false
	}
	s.mu.Lock()
	kr, found := s.known[k]
	s.mu.Unlock()
	if !found {
		return 0, "", false
	}
	return kr.level + 1, k, true
}

// InsertUnder adds a row below parent (key "" = root) from field-keyed
// cells, dispatching to the child level's Insert. A level without Insert
// completes done with ErrLevelReadOnly. On success it publishes
// ChangeInsert for the new row.
func (s *ChainedSource) InsertUnder(parent RowKey, cells map[string]string, done func(RowKey, error)) {
	if done == nil {
		done = func(RowKey, error) {}
	}
	depth, parentRaw, ok := s.route(parent)
	if !ok {
		done("", fmt.Errorf("inputs: unknown parent row %q", parent))
		return
	}
	if depth >= len(s.Levels) || s.Levels[depth].Insert == nil {
		done("", ErrLevelReadOnly)
		return
	}
	s.settle(func(finish func(func())) {
		s.Levels[depth].Insert(parentRaw, cells, func(raw RowKey, err error) {
			finish(func() { s.applyInsert(parent, depth, cells, raw, err, done) })
		})
	})
}

// applyInsert records and publishes the row a level Insert created.
func (s *ChainedSource) applyInsert(parent RowKey, depth int, cells map[string]string, raw RowKey, err error, done func(RowKey, error)) {
	if err != nil {
		done("", err)
		return
	}
	key := RowKey(fmt.Sprintf("L%d/%s", depth, string(raw)))
	rec := make(map[string]any, len(cells))
	for k, v := range cells {
		rec[k] = v
	}
	row := Row{Key: key, Record: rec}
	if f := s.fieldsOf(depth); len(f) > 0 {
		row.Label = cells[f[0]]
	}
	row.HasKids = s.hasKids(depth, row)
	rawRow := row
	row = s.project(depth, row)
	s.remember(row, rawRow, depth, parent)
	s.changes.Publish(Change{Kind: ChangeInsert, Parent: parent, Index: math.MaxInt32, Key: key, Item: &row})
	done(key, nil)
}

// InsertRow implements RowMutator: a root-level insert into level 0.
func (s *ChainedSource) InsertRow(cells []string, done func(ok bool)) {
	s.InsertChildRow(nil, cells, done)
}

// InsertChildRow implements HierarchicalInserter: parent nil means root.
func (s *ChainedSource) InsertChildRow(parent *TreeNode, cells []string, done func(ok bool)) {
	finish := func(ok bool) {
		if done != nil {
			done(ok)
		}
	}
	depth, pk, ok := s.insertTarget(parent)
	if !ok {
		finish(false)
		return
	}
	s.InsertUnder(pk, s.cellMap(depth, cells), func(_ RowKey, err error) { finish(err == nil) })
}

// UpdateCell implements RowMutator: it resolves the column's field from the
// row's level and writes it through UpdateField. A column the level does not
// carry is a no-op.
func (s *ChainedSource) UpdateCell(node *TreeNode, col int, text string) {
	key, ok := s.keyFor(node)
	if !ok {
		return
	}
	s.mu.Lock()
	kr, found := s.known[key]
	s.mu.Unlock()
	if !found || kr.level >= len(s.Levels) {
		return
	}
	fields := s.fieldsOf(kr.level)
	if col < 0 || col >= len(fields) || fields[col] == "" {
		return
	}
	s.UpdateField(node, fields[col], text)
}

// UpdateField implements FieldUpdater: it writes one named field through the
// row's level Update and, on success, publishes ChangeUpdate with the new
// text. A read-only level, an unknown row or a field the level does not carry
// is a no-op.
func (s *ChainedSource) UpdateField(node *TreeNode, field string, text string) {
	key, ok := s.keyFor(node)
	if !ok {
		return
	}
	s.mu.Lock()
	kr, found := s.known[key]
	s.mu.Unlock()
	if !found || kr.level >= len(s.Levels) || s.Levels[kr.level].Update == nil {
		return
	}
	carried := false
	for _, f := range s.fieldsOf(kr.level) {
		if f == field && f != "" {
			carried = true
			break
		}
	}
	if !carried {
		return
	}
	apply := func() {
		raw := kr.raw
		rec := make(map[string]any, len(raw.Record)+1)
		for k, v := range raw.Record {
			rec[k] = v
		}
		rec[field] = text
		raw.Record = rec
		row := s.project(kr.level, raw)
		s.mu.Lock()
		s.known[key] = knownRow{level: kr.level, parent: kr.parent, row: row, raw: raw}
		s.mu.Unlock()
		s.changes.Publish(Change{Kind: ChangeUpdate, Key: key, Item: &row})
	}
	s.settle(func(finish func(func())) {
		s.Levels[kr.level].Update(rawKey(key), map[string]string{field: text}, func(err error) {
			if err == nil {
				finish(apply)
			}
		})
	})
}

// DeleteRow implements RowMutator: it deletes through the row's level
// Delete and, on success, publishes a ChangeReload of the row's parent. A
// read-only level, or an unknown row, is a no-op.
func (s *ChainedSource) DeleteRow(node *TreeNode) {
	key, ok := s.keyFor(node)
	if !ok {
		return
	}
	s.mu.Lock()
	kr, found := s.known[key]
	s.mu.Unlock()
	if !found || kr.level >= len(s.Levels) || s.Levels[kr.level].Delete == nil {
		return
	}
	apply := func() {
		s.mu.Lock()
		delete(s.known, key)
		s.mu.Unlock()
		s.changes.Publish(Change{Kind: ChangeReload, Parent: kr.parent})
	}
	s.settle(func(finish func(func())) {
		s.Levels[kr.level].Delete(rawKey(key), func(err error) {
			if err == nil {
				finish(apply)
			}
		})
	})
}
