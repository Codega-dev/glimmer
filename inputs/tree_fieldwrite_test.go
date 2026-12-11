package inputs

import (
	"errors"
	"strconv"
	"testing"
)

type fieldRecorder struct {
	recordingMutator
	fields []recordedField
}

type recordedField struct {
	node        *TreeNode
	field, text string
}

func (m *fieldRecorder) UpdateField(node *TreeNode, field, text string) {
	m.fields = append(m.fields, recordedField{node, field, text})
}

func writeCols() []TreeColumn {
	return []TreeColumn{
		{Title: "Product", Field: "product", Editor: CellEditor{Kind: EditText}},
		{Title: "Qty", Field: "qty", Editor: CellEditor{Kind: EditNumber}},
		{Title: "Price", Field: "price"},
	}
}

func TestCommitGoesByFieldAfterMoveColumn(t *testing.T) {
	tt := NewTree("fw")
	rec := &fieldRecorder{}
	tt.Mutator = rec
	tt.SetColumns(writeCols())
	node := &TreeNode{Record: map[string]any{"product": "a", "qty": "1", "price": "2"}}
	tt.moveColumn(1, 0)
	if !tt.commitCell(node, 0, "3") {
		t.Fatal("commit refused")
	}
	if len(rec.fields) != 1 || rec.fields[0].field != "qty" || rec.fields[0].text != "3" {
		t.Fatalf("fields = %+v", rec.fields)
	}
	if len(rec.updates) != 0 {
		t.Fatalf("UpdateCell called: %+v", rec.updates)
	}
}

func TestIndexMutatorStillGetsUpdateCell(t *testing.T) {
	tt := NewTree("fw")
	rec := &recordingMutator{}
	tt.Mutator = rec
	tt.SetColumns(writeCols())
	node := &TreeNode{}
	tt.moveColumn(1, 0)
	tt.commitCell(node, 0, "3")
	if len(rec.updates) != 1 || rec.updates[0].col != 0 || rec.updates[0].text != "3" {
		t.Fatalf("updates = %+v", rec.updates)
	}
}

type fwLine struct {
	id, product string
	qty         int
	price       int
}

func fwSource(set func(*fwLine, string, string) error) *SliceSource[fwLine] {
	return &SliceSource[fwLine]{
		Items: []fwLine{{"L1", "pen", 2, 5}, {"L2", "ink", 1, 7}},
		Cols: []TreeColumn{
			{Title: "Qty", Field: "qty", Editor: CellEditor{Kind: EditNumber}},
			{Title: "Total", Field: "total"},
		},
		Key: func(l fwLine) RowKey { return RowKey(l.id) },
		Row: func(l fwLine) Row {
			return Row{Key: RowKey(l.id), Record: map[string]any{
				"qty": strconv.Itoa(l.qty), "total": strconv.Itoa(l.qty * l.price)}}
		},
		SetField: set,
	}
}

func fwSet(l *fwLine, field, text string) error {
	if field != "qty" {
		return errors.New("no field")
	}
	v, err := strconv.Atoi(text)
	if err != nil {
		return err
	}
	l.qty = v
	return nil
}

func fwTree(src *SliceSource[fwLine]) (*Tree, *TreeNode) {
	tt := NewTree("fw")
	tt.SetSource(src)
	return tt, tt.VisibleNodes()[0]
}

func TestSliceSourceWritesThroughSetField(t *testing.T) {
	src := fwSource(fwSet)
	tt, node := fwTree(src)
	got := collectChanges(t, src, func() {
		if !tt.commitCell(node, 0, "4") {
			t.Error("commit refused")
		}
	})
	if src.Items[0].qty != 4 {
		t.Fatalf("qty = %d", src.Items[0].qty)
	}
	if len(got) != 1 || got[0].Kind != ChangeUpdate {
		t.Fatalf("changes = %+v", got)
	}
	if txt := tt.cellDisplayText(tt.VisibleNodes()[0], 1); txt != "20" {
		t.Fatalf("total = %q, want 20", txt)
	}
}

func TestSliceSourceCodecErrorKeepsItem(t *testing.T) {
	src := fwSource(func(*fwLine, string, string) error { return errors.New("bad") })
	tt, node := fwTree(src)
	tt.commitCell(node, 0, "4")
	if src.Items[0].qty != 2 {
		t.Fatalf("item changed: %+v", src.Items[0])
	}
	if txt := tt.cellDisplayText(tt.VisibleNodes()[0], 0); txt != "2" {
		t.Fatalf("cell = %q, want 2", txt)
	}
}

func TestSliceSourceWithoutSetFieldStaysReadOnly(t *testing.T) {
	src := fwSource(nil)
	tt, node := fwTree(src)
	if tt.activeMutator() != nil {
		t.Fatal("read-only source has a mutator")
	}
	tt.SetColumns([]TreeColumn{{Title: "Qty", Field: "qty"}})
	if _, ok := tt.defaultCellFor(node, 0).(*Label); !ok {
		t.Fatalf("cell = %T, want *Label", tt.defaultCellFor(node, 0))
	}
	host := &recordingMutator{}
	src.SetField = fwSet
	tt.Mutator = host
	if tt.activeMutator() != RowMutator(host) {
		t.Fatal("host mutator must win")
	}
}

func TestStaticMutatorUpdateFieldWritesRecord(t *testing.T) {
	tt := NewTree("st")
	tt.SetColumns([]TreeColumn{{Title: "Qty", Field: "qty", Editor: CellEditor{Kind: EditNumber}}})
	node := &TreeNode{Record: map[string]any{"qty": "2"}}
	tt.SetRoot(&TreeNode{Children: []*TreeNode{node}})
	if !tt.commitCell(node, 0, "5") {
		t.Fatal("commit refused")
	}
	tt.Refresh()
	if got := tt.cellDisplayText(node, 0); got != "5" {
		t.Fatalf("cell = %q, want 5", got)
	}
}
