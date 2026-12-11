package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// editorTestTheme installs an explicit theme with real spacing and
// distinctive error tokens. An internal test cannot import themes (it would
// close the import cycle: themes blank-imports inputs), so the suite builds
// the tokens it asserts on directly instead of reading themes.Light().
func editorTestTheme(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	tok := theme.Tokens{
		SpacingBase:      4,
		Primary:          color.RGBA{R: 0x0b, G: 0x57, B: 0xd0, A: 0xff},
		Error:            color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
		ErrorContainer:   color.RGBA{R: 0xf9, G: 0xde, B: 0xdc, A: 0xff},
		OnErrorContainer: color.RGBA{R: 0x41, G: 0x0d, B: 0x0b, A: 0xff},
		OnSurface:        color.RGBA{R: 0x1b, G: 0x1b, B: 0x1f, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x44, G: 0x47, B: 0x4e, A: 0xff},
		Surface:          color.RGBA{R: 0xfd, G: 0xf8, B: 0xf8, A: 0xff},
		SurfaceHigh:      color.RGBA{R: 0xf3, G: 0xed, B: 0xf7, A: 0xff},
		Outline:          color.RGBA{R: 0x74, G: 0x77, B: 0x7f, A: 0xff},
		OutlineVariant:   color.RGBA{R: 0xc4, G: 0xc6, B: 0xd0, A: 0xff},
	}
	theme.SetTheme(&theme.Theme{Tokens: tok})
	t.Cleanup(func() { theme.SetTheme(prev) })
	return tok
}

// editorTable builds the shared four-column fixture: Product (Choice),
// Qty (Number, at least 1), Price and Total (no Editor, read-only).
func editorTable(t *testing.T, mut RowMutator) (*Tree, []*TreeNode) {
	t.Helper()
	tt := NewTree("ed")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Product", Editor: CellEditor{Kind: EditChoice, Options: []string{"Widget A", "Widget B", "Gadget Pro", "Sprocket"}}},
		{Title: "Qty", Editor: CellEditor{Kind: EditNumber, Min: 1, HasMin: true}},
		{Title: "Price"},
		{Title: "Total"},
	})
	if mut != nil {
		tt.Mutator = mut
	}
	rows := []*TreeNode{
		{Label: "Widget A", Texts: []string{"Widget A", "5", "9.99", "49.95"}},
		{Label: "Gadget Pro", Texts: []string{"Gadget Pro", "2", "19.99", "39.98"}},
	}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: rows})
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	return tt, rows
}

func editorLabel(t *testing.T, tt *Tree, node *TreeNode, col int) *Label {
	t.Helper()
	lbl, ok := tt.cellFor(node, col).(*Label)
	if !ok {
		t.Fatalf("col %d cell = %T, want *Label", col, tt.cellFor(node, col))
	}
	return lbl
}

// TestEditorDecidesEditability pins the rule: a declared column is editable
// iff its Editor.Kind is not EditNone, whatever Tree.Editable says; a tree
// with no declared columns edits its row label when Editable is set.
func TestEditorDecidesEditability(t *testing.T) {
	editorTestTheme(t)
	tt, rows := editorTable(t, nil)
	node := rows[0]

	if _, ok := tt.cellFor(node, 0).(*ComboBox); !ok {
		t.Errorf("Product cell = %T, want *ComboBox (EditChoice)", tt.cellFor(node, 0))
	}
	if lbl := editorLabel(t, tt, node, 1); !lbl.Editable {
		t.Error("Qty cell Editable = false, want true (EditNumber)")
	}
	for _, col := range []int{2, 3} {
		lbl := editorLabel(t, tt, node, col)
		if lbl.Editable {
			t.Errorf("col %d cell Editable = true, want false (no Editor)", col)
		}
		if !lbl.Selectable {
			t.Errorf("col %d cell Selectable = false, want true (read-only text stays copyable)", col)
		}
	}

	// Editable true changes nothing on a tree with declared columns.
	tt.Editable = true
	tt.SetColumns(tt.Columns())
	if _, ok := tt.cellFor(node, 0).(*ComboBox); !ok {
		t.Errorf("Editable=true: Product cell = %T, want still *ComboBox", tt.cellFor(node, 0))
	}
	if lbl := editorLabel(t, tt, node, 1); !lbl.Editable {
		t.Error("Editable=true: Qty cell lost its editability")
	}
	for _, col := range []int{2, 3} {
		if lbl := editorLabel(t, tt, node, col); lbl.Editable {
			t.Errorf("Editable=true: col %d cell became editable, want still read-only", col)
		}
	}

	// A tree with no declared columns edits its row label when Editable set.
	lt := NewTree("edlist")
	lt.SetColumns(nil)
	lt.HideRoot = true
	lt.Editable = true
	lrows := []*TreeNode{{Label: "item"}}
	lt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: lrows})
	lt.Refresh()
	if lbl := editorLabel(t, lt, lrows[0], 0); !lbl.Editable {
		t.Error("column-less list with Editable=true: row label Editable = false, want true")
	}
	lt.Editable = false
	lt.SetColumns(nil)
	if lbl := editorLabel(t, lt, lrows[0], 0); lbl.Editable {
		t.Error("column-less list with Editable=false: row label Editable = true, want false")
	}
}

// TestCellEditorCheck is table-driven over Check: bounds, steps, choices,
// Required, and the custom Message override.
func TestCellEditorCheck(t *testing.T) {
	minOnly := CellEditor{Kind: EditNumber, Min: 1, HasMin: true}
	maxOnly := CellEditor{Kind: EditNumber, Max: 10, HasMax: true}
	both := CellEditor{Kind: EditNumber, Min: 1, HasMin: true, Max: 10, HasMax: true}
	stepInt := CellEditor{Kind: EditNumber, Min: 1, HasMin: true, Step: 1}
	stepHalf := CellEditor{Kind: EditNumber, Step: 0.5}
	choice := CellEditor{Kind: EditChoice, Options: []string{"a", "b"}}
	cases := []struct {
		name    string
		ed      CellEditor
		in      string
		wantMsg string
		wantOK  bool
	}{
		{"required empty text", CellEditor{Kind: EditText, Required: true}, "", "Required", false},
		{"required blank text", CellEditor{Kind: EditText, Required: true}, "   ", "Required", false},
		{"optional empty text", CellEditor{Kind: EditText}, "", "", true},
		{"optional empty number", minOnly, "", "", true},
		{"optional empty choice", choice, "", "", true},
		{"required empty choice", CellEditor{Kind: EditChoice, Options: []string{"a"}, Required: true}, "", "Required", false},
		{"text passthrough", CellEditor{Kind: EditText}, "hello", "", true},
		{"below min", minOnly, "0", "Must be at least 1", false},
		{"at min", minOnly, "1", "", true},
		{"above min no max", minOnly, "100", "", true},
		{"above max", maxOnly, "11", "Must be at most 10", false},
		{"at max", maxOnly, "10", "", true},
		{"inside both", both, "5", "", true},
		{"not a number", minOnly, "abc", "Must be a number", false},
		{"step int refuse", stepInt, "2.5", "Must be a multiple of 1", false},
		{"step int ok", stepInt, "3", "", true},
		{"step half refuse", stepHalf, "1.25", "Must be a multiple of 0.5", false},
		{"step half ok", stepHalf, "1.5", "", true},
		{"custom message wins", CellEditor{Kind: EditNumber, Min: 1, HasMin: true, Message: "Qty at least 1"}, "0", "Qty at least 1", false},
		{"choice off-list", choice, "c", "Pick one of the options", false},
		{"choice on-list", choice, "a", "", true},
	}
	for _, tc := range cases {
		msg, ok := tc.ed.Check(tc.in)
		if ok != tc.wantOK || msg != tc.wantMsg {
			t.Errorf("%s: Check(%q) = (%q, %v), want (%q, %v)", tc.name, tc.in, msg, ok, tc.wantMsg, tc.wantOK)
		}
	}
}

// TestEditNumberRefusesBelowMin double-clicks Qty, types a refused value and
// presses Enter: the editor stays open with the message and nothing commits;
// a valid value then commits through the mutator.
func TestEditNumberRefusesBelowMin(t *testing.T) {
	editorTestTheme(t)
	rec := &recordingMutator{}
	tt, rows := editorTable(t, rec)
	node := rows[0]
	lbl := editorLabel(t, tt, node, 1)

	lbl.BeginEdit()
	lbl.OnTextInput('0')
	lbl.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if !lbl.IsEditing() {
		t.Fatal("refused Enter left edit mode, want the editor kept open")
	}
	if got := lbl.EditMessage(); got != "Must be at least 1" {
		t.Errorf("EditMessage = %q, want %q", got, "Must be at least 1")
	}
	if len(rec.updates) != 0 {
		t.Errorf("refused edit committed %d updates, want 0", len(rec.updates))
	}

	lbl.CancelEdit()
	lbl.BeginEdit()
	for _, r := range "3" {
		lbl.OnTextInput(r)
	}
	lbl.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if lbl.IsEditing() {
		t.Error("valid Enter kept the editor open, want a commit")
	}
	if len(rec.updates) != 1 {
		t.Fatalf("valid edit committed %d updates, want 1", len(rec.updates))
	}
	if u := rec.updates[0]; u.node != node || u.col != 1 || u.text != "3" {
		t.Errorf("commit = {col:%d text:%q}, want {col:1 text:%q}", u.col, u.text, "3")
	}
}

// TestRefusedEditBlurDiscards pins the blur half of the contract: focus loss
// on a refused value cancels — the value reverts, nothing commits, the
// message clears.
func TestRefusedEditBlurDiscards(t *testing.T) {
	editorTestTheme(t)
	rec := &recordingMutator{}
	tt, rows := editorTable(t, rec)
	node := rows[0]
	lbl := editorLabel(t, tt, node, 1)

	lbl.BeginEdit()
	lbl.OnTextInput('0')
	lbl.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if !lbl.IsEditing() {
		t.Fatal("setup: refused Enter should keep the editor open")
	}
	lbl.OnFocus(&core.FocusEvent{Gained: false})
	if lbl.IsEditing() {
		t.Error("blur on a refused value kept the editor open, want a cancel")
	}
	if lbl.Text != "5" {
		t.Errorf("after blur-cancel: Text = %q, want the reverted %q", lbl.Text, "5")
	}
	if len(rec.updates) != 0 {
		t.Errorf("blur on a refused value committed %d updates, want 0", len(rec.updates))
	}
	if got := lbl.EditMessage(); got != "" {
		t.Errorf("after blur-cancel: EditMessage = %q, want cleared", got)
	}
}

// editorColorClose reports whether two opaque colors agree within tol per
// channel, for anti-aliased edges in CPU renders.
func editorColorClose(got, want color.RGBA, tol int) bool {
	d := func(a, b uint8) int {
		if a > b {
			return int(a) - int(b)
		}
		return int(b) - int(a)
	}
	return d(got.R, want.R) <= tol && d(got.G, want.G) <= tol && d(got.B, want.B) <= tol && d(got.A, want.A) <= tol
}

// TestCellMessagePainted draws the refused-edit state to a CPU surface: the
// message box under the cell carries the ErrorContainer fill inside the body
// viewport, rides in Children after the cells, the editing ring reads Error,
// and a valid commit clears it all.
func TestCellMessagePainted(t *testing.T) {
	tok := editorTestTheme(t)
	rec := &recordingMutator{}
	tt, rows := editorTable(t, rec)
	node := rows[0]
	lbl := editorLabel(t, tt, node, 1)

	lbl.BeginEdit()
	// A clean edit paints no ring: the caret and selection mark the cell.
	s0 := canvas.NewCPUSurface(600, 400)
	tt.Draw(s0)
	img0 := s0.Image()
	cb0 := lbl.Bounds()
	prim := false
	for x := cb0.X; x < cb0.X+cb0.W && !prim; x++ {
		for y := cb0.Y - 1; y <= cb0.Y+1 && !prim; y++ {
			if editorColorClose(img0.RGBAAt(x, y), tok.Primary, 3) {
				prim = true
			}
		}
	}
	if prim {
		t.Error("a Primary ring around a clean edit — only a refused edit is ringed")
	}
	lbl.OnTextInput('0')
	lbl.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})

	s := canvas.NewCPUSurface(600, 400)
	tt.Draw(s)
	mb := tt.cellMessage.Bounds()
	if mb.IsEmpty() {
		t.Fatal("no message box laid out after a refused edit")
	}
	img := s.Image()
	// Sample the left padding strip at mid-height: clear of the text (which
	// starts past the left padding) and of the rounded corners.
	if got := img.RGBAAt(mb.X+1, mb.Y+mb.H/2); !editorColorClose(got, tok.ErrorContainer, 3) {
		t.Errorf("message interior = %#v, want ErrorContainer %#v (±3)", got, tok.ErrorContainer)
	}
	vp := tt.bodyViewport()
	if mb.X < vp.X || mb.Y < vp.Y || mb.X+mb.W > vp.X+vp.W || mb.Y+mb.H > vp.Y+vp.H {
		t.Errorf("message box %v escapes the body viewport %v", mb, vp)
	}
	found := false
	for _, w := range tt.Children() {
		if w == core.Widget(tt.cellMessage) {
			found = true
		}
	}
	if !found {
		t.Error("message box missing from Children — it would not hit-test")
	}
	// The editing ring around the refused cell reads Error.
	cb := lbl.Bounds()
	ring := false
	for x := cb.X; x < cb.X+cb.W && !ring; x++ {
		for y := cb.Y - 1; y <= cb.Y+1 && !ring; y++ {
			if editorColorClose(img.RGBAAt(x, y), tok.Error, 3) {
				ring = true
			}
		}
	}
	if !ring {
		t.Error("no Error ring pixel on the refused cell's top edge — want a 2px Error editing ring")
	}

	// A valid commit clears the message from the tree.
	lbl.CancelEdit()
	lbl.BeginEdit()
	for _, r := range "3" {
		lbl.OnTextInput(r)
	}
	lbl.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if _, text := tt.cellMessageTarget(); text != "" {
		t.Errorf("after a valid commit the message target is still %q", text)
	}
	for _, w := range tt.Children() {
		if w == core.Widget(tt.cellMessage) {
			t.Error("message box still in Children after a valid commit")
		}
	}
}

// TestEditChoiceFromOptions pins the Choice cell: the ComboBox offers the
// four Options in order and a pick commits the picked value.
func TestEditChoiceFromOptions(t *testing.T) {
	editorTestTheme(t)
	rec := &recordingMutator{}
	tt, rows := editorTable(t, rec)
	node := rows[0]
	cb, ok := tt.cellFor(node, 0).(*ComboBox)
	if !ok {
		t.Fatalf("Product cell = %T, want *ComboBox", tt.cellFor(node, 0))
	}
	if got := cb.triggerLabel(); got != "Widget A" {
		t.Errorf("trigger = %q, want the current value %q", got, "Widget A")
	}
	cb.commitIndex(1)
	cb.commitIndex(2)
	cb.commitIndex(3)
	want := []string{"Widget B", "Gadget Pro", "Sprocket"}
	if len(rec.updates) != len(want) {
		t.Fatalf("got %d commits, want %d (%v)", len(rec.updates), len(want), want)
	}
	for i, w := range want {
		if u := rec.updates[i]; u.node != node || u.col != 0 || u.text != w {
			t.Errorf("commit %d = {col:%d text:%q}, want {col:0 text:%q}", i, u.col, u.text, w)
		}
	}
}

// TestEditorOutranksDropdownHook pins the precedence: a declared Choice
// Editor wins over a host CellDropdownFor answering the same column.
func TestEditorOutranksDropdownHook(t *testing.T) {
	editorTestTheme(t)
	rec := &recordingMutator{}
	tt, rows := editorTable(t, rec)
	node := rows[0]
	tt.Designer.CellDropdownFor = func(*TreeNode, int) *CellDropdown {
		return &CellDropdown{
			Options: []ComboOption{{Value: "h1", Label: "Hook 1"}, {Value: "h2", Label: "Hook 2"}},
			Value:   "h1",
		}
	}
	tt.InvalidateColumnCells(0)
	cb, ok := tt.cellFor(node, 0).(*ComboBox)
	if !ok {
		t.Fatalf("Product cell = %T, want *ComboBox", tt.cellFor(node, 0))
	}
	if got := cb.triggerLabel(); got != "Widget A" {
		t.Errorf("trigger = %q, want the Editor value %q, not the hook's", got, "Widget A")
	}
	cb.commitIndex(1)
	if len(rec.updates) != 1 || rec.updates[0].text != "Widget B" {
		t.Errorf("pick committed %v, want one update with %q", rec.updates, "Widget B")
	}
}

// TestEditBoolAndReadOnlyBool pins the Bool cell: a bool value in an EditBool
// column is an enabled Checkbox that commits "false" on toggle; in a column
// with no Editor it is disabled and inert.
func TestEditBoolAndReadOnlyBool(t *testing.T) {
	editorTestTheme(t)
	build := func(id string, ed CellEditor) (*Tree, *TreeNode, *recordingMutator) {
		tt := NewTree(id)
		tt.HideRoot = true
		tt.SuppressHierarchy = true
		tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Flag", Field: "flag", Editor: ed}})
		rec := &recordingMutator{}
		tt.Mutator = rec
		node := &TreeNode{Label: "r", Record: map[string]any{"flag": true}}
		tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{node}})
		tt.Refresh()
		tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
		return tt, node, rec
	}

	tt, node, rec := build("booled", CellEditor{Kind: EditBool})
	cb, ok := tt.cellFor(node, 1).(*Checkbox)
	if !ok {
		t.Fatalf("EditBool cell = %T, want *Checkbox", tt.cellFor(node, 1))
	}
	if !cb.Enabled {
		t.Fatal("EditBool checkbox Enabled = false, want true")
	}
	b := cb.Bounds()
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}})
	if len(rec.updates) != 1 {
		t.Fatalf("toggle committed %d updates, want 1", len(rec.updates))
	}
	if u := rec.updates[0]; u.node != node || u.col != 1 || u.text != "false" {
		t.Errorf("toggle commit = {col:%d text:%q}, want {col:1 text:%q}", u.col, u.text, "false")
	}

	tt2, node2, rec2 := build("boolro", CellEditor{})
	cb2, ok := tt2.cellFor(node2, 1).(*Checkbox)
	if !ok {
		t.Fatalf("read-only bool cell = %T, want *Checkbox", tt2.cellFor(node2, 1))
	}
	if cb2.Enabled {
		t.Error("bool cell with no Editor Enabled = true, want disabled")
	}
	b2 := cb2.Bounds()
	cb2.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: b2.X + b2.W/2, Y: b2.Y + b2.H/2}})
	if len(rec2.updates) != 0 {
		t.Errorf("disabled checkbox committed %d updates, want 0", len(rec2.updates))
	}
}

// TestBulkEditOffersChoiceColumns pins bulk edit over declared Editors: with
// no host hook, two selected rows still offer the Product column, and
// applying a pick commits for both rows.
func TestBulkEditOffersChoiceColumns(t *testing.T) {
	editorTestTheme(t)
	rec := &recordingMutator{}
	tt := NewTree("bulk")
	tt.Selection = SelectionMulti
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name"},
		{Title: "Product", Editor: CellEditor{Kind: EditChoice, Options: []string{"Widget A", "Gadget Pro", "Sprocket"}}},
	})
	tt.Mutator = rec
	rows := []*TreeNode{
		{Label: "r1", Texts: []string{"r1", "Widget A"}},
		{Label: "r2", Texts: []string{"r2", "Sprocket"}},
	}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: rows})
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
	tt.Select(rows[0])
	tt.Select(rows[1])

	brows := tt.bulkEditRows(tt.SelectedNodes())
	if len(brows) != 1 {
		t.Fatalf("bulk rows = %d, want 1 (the Product Choice column, with no hook)", len(brows))
	}
	if brows[0].col != 1 {
		t.Errorf("bulk row col = %d, want 1 (Product)", brows[0].col)
	}

	tt.applyBulkEdit(map[int]string{1: "Gadget Pro"})
	if len(rec.updates) != 2 {
		t.Fatalf("bulk apply committed %d updates, want 2 (one per row)", len(rec.updates))
	}
	for _, u := range rec.updates {
		if u.col != 1 || u.text != "Gadget Pro" {
			t.Errorf("bulk commit = {col:%d text:%q}, want {col:1 text:%q}", u.col, u.text, "Gadget Pro")
		}
	}
}

// draftRec records draft inserts (and cell writes) for the draft-row test.
type draftRec struct {
	inserts [][]string
	updates []recordedUpdate
}

func (m *draftRec) InsertRow(cells []string, done func(bool)) {
	m.inserts = append(m.inserts, append([]string(nil), cells...))
	if done != nil {
		done(true)
	}
}
func (m *draftRec) UpdateCell(node *TreeNode, col int, text string) {
	m.updates = append(m.updates, recordedUpdate{node, col, text})
}
func (m *draftRec) DeleteRow(*TreeNode) {}

// TestDraftRowChecksEditors pins the draft gate: a refused draft cell keeps
// the draft open with the message showing and inserts nothing; a valid draft
// inserts.
func TestDraftRowChecksEditors(t *testing.T) {
	editorTestTheme(t)
	tt := NewTree("drafted")
	tt.Insertable = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Editor: CellEditor{Kind: EditText}},
		{Title: "Qty", Editor: CellEditor{Kind: EditNumber, Min: 1, HasMin: true}},
	})
	rec := &draftRec{}
	tt.Mutator = rec
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true})
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 240})
	if tt.draftNode == nil {
		t.Fatal("Insertable tree should have a draft row")
	}
	setDraft := func(col int, text string) {
		t.Helper()
		ti, ok := tt.draftNode.Cells[col].(*TextInput)
		if !ok {
			t.Fatalf("draft cell %d is not a TextInput", col)
		}
		ti.SetText(text)
	}
	setDraft(0, "Ada")
	setDraft(1, "0")
	tt.commitDraft()
	if len(rec.inserts) != 0 {
		t.Fatalf("refused draft inserted %d rows, want 0", len(rec.inserts))
	}
	if tt.draftErrCol != 1 {
		t.Errorf("draftErrCol = %d, want 1 (Qty)", tt.draftErrCol)
	}
	if tt.draftErrMsg != "Must be at least 1" {
		t.Errorf("draftErrMsg = %q, want %q", tt.draftErrMsg, "Must be at least 1")
	}
	if cell, msg := tt.cellMessageTarget(); msg == "" || cell != tt.draftNode.Cells[1] {
		t.Errorf("message target = (%v, %q), want the Qty draft cell with a message", cell, msg)
	}

	setDraft(1, "2")
	tt.commitDraft()
	if len(rec.inserts) != 1 {
		t.Fatalf("valid draft inserted %d rows, want 1", len(rec.inserts))
	}
	if got := rec.inserts[0]; len(got) < 2 || got[0] != "Ada" || got[1] != "2" {
		t.Errorf("inserted row = %v, want [Ada 2]", got)
	}
	if tt.draftErrMsg != "" {
		t.Errorf("after a valid draft: draftErrMsg = %q, want cleared", tt.draftErrMsg)
	}
}

// TestClearedDraftDropsItsRefusal pins that a refusal does not outlive the
// values it refused: clearing the draft after a refused commit closes the
// message, and closing the draft drops it too.
func TestClearedDraftDropsItsRefusal(t *testing.T) {
	editorTestTheme(t)
	tt := NewTree("draftclear")
	tt.Insertable = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Editor: CellEditor{Kind: EditText}},
		{Title: "Qty", Editor: CellEditor{Kind: EditNumber, Min: 1, HasMin: true}},
	})
	tt.Mutator = &draftRec{}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true})
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 240})
	tt.beginDraft()
	tt.draftNode.Cells[0].(*TextInput).SetText("Ada")
	tt.draftNode.Cells[1].(*TextInput).SetText("0")
	tt.commitDraft()
	if tt.draftErrMsg == "" {
		t.Fatal("setup: the draft was not refused")
	}
	tt.draftNode.Cells[0].(*TextInput).SetText("")
	tt.draftNode.Cells[1].(*TextInput).SetText("")
	tt.draftBlurPending = true
	tt.checkDraftBlur()
	if tt.draftErrMsg != "" || tt.draftErrCol != -1 {
		t.Errorf("cleared draft kept its refusal: col %d msg %q", tt.draftErrCol, tt.draftErrMsg)
	}
	if tt.drafting {
		t.Error("cleared draft stayed open after focus left")
	}
	if _, msg := tt.cellMessageTarget(); msg != "" {
		t.Errorf("message target still reports %q after the draft closed", msg)
	}
}

// TestBoolInNumberColumnCommits pins that a checkbox toggle is not run
// through a text Check: a bool value in an EditNumber column commits.
func TestBoolInNumberColumnCommits(t *testing.T) {
	editorTestTheme(t)
	tt := NewTree("boolnum")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Flag", Field: "flag", Editor: CellEditor{Kind: EditNumber}}})
	rec := &recordingMutator{}
	tt.Mutator = rec
	node := &TreeNode{Label: "r", Record: map[string]any{"flag": true}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{node}})
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	cb, ok := tt.cellFor(node, 1).(*Checkbox)
	if !ok {
		t.Fatalf("cell = %T, want *Checkbox", tt.cellFor(node, 1))
	}
	b := cb.Bounds()
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}})
	if len(rec.updates) != 1 || rec.updates[0].text != "false" {
		t.Errorf("toggle committed %v, want one update with %q", rec.updates, "false")
	}
}
