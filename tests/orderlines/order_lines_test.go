package orderlines

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var outDir = flag.String("orderlines.out", "", "write the screen PNGs of both states to this directory")

const pageW, pageH = 640, 620

// newPage installs the light theme and builds a laid-out page.
func newPage(t *testing.T) *OrderLines {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	newSession(t)
	o := NewOrderLines()
	relayout(o)
	return o
}

// relayout runs the two-pass measure / layout at the page width.
func relayout(o *OrderLines) {
	o.Measure(render.Constraints{MaxW: pageW, MaxH: pageH})
	o.Layout(render.Rect{X: 0, Y: 0, W: pageW, H: pageH})
	o.Measure(render.Constraints{MaxW: pageW, MaxH: pageH})
	o.Layout(render.Rect{X: 0, Y: 0, W: pageW, H: pageH})
}

// draw paints the page on a CPU surface over the theme's ground.
func draw(o *OrderLines) *image.RGBA {
	relayout(o)
	s := canvas.NewCPUSurface(pageW, pageH)
	s.FillRect(image.Rect(0, 0, pageW, pageH), theme.Active().Tokens.SurfaceDim)
	o.Draw(s)
	if ov, ok := core.Widget(o).(interface{ DrawOverlay(canvas.Surface) }); ok {
		ov.DrawOverlay(s)
	}
	return s.Image()
}

// session is the dispatcher and script input of the current test; focus
// lives in the dispatcher, so one session spans a test's gestures.
var session struct {
	d  *dispatch.Dispatcher
	si *dispatch.ScriptInput
}

func newSession(t *testing.T) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() {
		dispatch.SetActiveDispatcher(prevD)
		dispatch.SetInputSource(prevIn)
	})
	d.AttachDragLayer(dnd.NewController())
	d.AttachPopupLayer(popup.NewLayer())
	session.d, session.si = d, si
}

// run drives steps through the session's dispatcher.
func run(t *testing.T, o *OrderLines, steps ...testutil.Step) {
	t.Helper()
	for _, p := range testutil.RunGesture(t, o, pageW, pageH, testutil.Gesture{Steps: steps}, nil, session.d, session.si) {
		t.Error(p)
	}
	relayout(o)
}

func mv(x, y int) testutil.Step    { return testutil.Step{Kind: testutil.GestureMove, X: x, Y: y} }
func press(x, y int) testutil.Step { return testutil.Step{Kind: testutil.GesturePress, X: x, Y: y} }
func release(x, y int) testutil.Step {
	return testutil.Step{Kind: testutil.GestureRelease, X: x, Y: y}
}

func click(x, y int) []testutil.Step { return []testutil.Step{mv(x, y), press(x, y), release(x, y)} }

func center(w core.Widget) (int, int) {
	b := w.Bounds()
	return b.X + b.W/2, b.Y + b.H/2
}

func clickWidget(t *testing.T, o *OrderLines, w core.Widget) {
	t.Helper()
	x, y := center(w)
	run(t, o, click(x, y)...)
}

// cell returns the cell widget of row r in the column titled title.
func cell(t *testing.T, o *OrderLines, r int, title string) core.Widget {
	t.Helper()
	col := -1
	for i, c := range o.lines.Columns() {
		if c.Title == title {
			col = i
		}
	}
	if col < 0 {
		t.Fatalf("no column %q", title)
	}
	draw(o)
	cy, ok := o.lines.RowCenterY(r)
	if !ok {
		t.Fatalf("no row %d", r)
	}
	b := o.lines.Bounds()
	x0 := b.X
	widths := o.lines.ColumnWidths()
	for i := 0; i < col; i++ {
		x0 += widths[i]
	}
	x1 := x0 + widths[col]
	for _, w := range o.lines.Children() {
		wb := w.Bounds()
		if wb.X >= x0 && wb.X+wb.W <= x1 && cy >= wb.Y && cy < wb.Y+wb.H {
			return w
		}
	}
	x := x0
	t.Fatalf("no cell at row %d column %q (%d,%d)", r, title, x, cy)
	return nil
}

func label(t *testing.T, o *OrderLines, r int, title string) *inputs.Label {
	t.Helper()
	l, ok := cell(t, o, r, title).(*inputs.Label)
	if !ok {
		t.Fatalf("%s cell of row %d is %T, want *Label", title, r, cell(t, o, r, title))
	}
	return l
}

func doubleClick(t *testing.T, o *OrderLines, w core.Widget) {
	t.Helper()
	x, y := center(w)
	steps := append(click(x, y), click(x, y)...)
	run(t, o, steps...)
}

func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

// hasColor reports whether any pixel of r in img is within tol of c.
func hasColor(img *image.RGBA, r image.Rectangle, c color.RGBA, tol int) bool {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if near(img.RGBAAt(x, y), c, tol) {
				return true
			}
		}
	}
	return false
}

func writePNG(t *testing.T, img *image.RGBA, name string) {
	t.Helper()
	if *outDir == "" {
		return
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(*outDir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestOrderLines_ChoiceCell(t *testing.T) {
	o := newPage(t)
	cb, ok := cell(t, o, 0, "Product").(*inputs.ComboBox)
	if !ok {
		t.Fatalf("Product cell = %T, want *ComboBox", cell(t, o, 0, "Product"))
	}
	want := []string{"Widget A", "Widget B", "Gadget Pro", "Service hr"}
	opts := cb.Options()
	if len(opts) != len(want) {
		t.Fatalf("options = %v, want %v", opts, want)
	}
	for i, w := range want {
		if opts[i] != w {
			t.Fatalf("option %d = %q, want %q", i, opts[i], w)
		}
	}
	// Pick through the dispatcher: open the dropdown, Down, Enter.
	clickWidget(t, o, cb)
	key := func(k core.Key) []testutil.Step {
		return []testutil.Step{{Kind: testutil.GestureKey, Key: k}, {Kind: testutil.GestureKeyUp, Key: k}}
	}
	steps := append(key(core.KeyArrowDown), key(core.KeyEnter)...)
	run(t, o, steps...)
	if got := o.source.Items[0].product; got != "Widget B" {
		t.Fatalf("Items[0].product = %q, want Widget B", got)
	}
	relayout(o)
	if got := cell(t, o, 0, "Product"); got != nil {
		if c, ok := got.(*inputs.ComboBox); ok && c.Value() != "Widget B" {
			t.Fatalf("cell shows %q, want Widget B", c.Value())
		}
	}
}

func TestOrderLines_QtyMinRejectsZero(t *testing.T) {
	o := newPage(t)
	q := label(t, o, 1, "Qty")
	doubleClick(t, o, q)
	if !q.IsEditing() {
		t.Fatal("double-click did not start editing Qty")
	}
	run(t, o, testutil.Step{Kind: testutil.GestureType, Text: "0"},
		testutil.Step{Kind: testutil.GestureKey, Key: core.KeyEnter},
		testutil.Step{Kind: testutil.GestureKeyUp, Key: core.KeyEnter})
	if !q.IsEditing() {
		t.Fatal("Enter on 0 left edit mode")
	}
	if got := q.EditMessage(); got != "Must be at least 1" {
		t.Fatalf("message = %q", got)
	}
	if o.source.Items[1].qty != 10 {
		t.Fatalf("qty = %d, want 10", o.source.Items[1].qty)
	}
	img := draw(o)
	b := q.Bounds()
	zone := image.Rect(b.X-4, b.Y+b.H, b.X+b.W+160, b.Y+b.H+40)
	if !hasColor(img, zone, theme.Active().Tokens.ErrorContainer, 3) {
		t.Error("no ErrorContainer pixel under the Qty cell")
	}

	// Replace the text: select all, type 12, Enter.
	run(t, o, testutil.Step{Kind: testutil.GestureKey, Key: core.KeyBackspace},
		testutil.Step{Kind: testutil.GestureKeyUp, Key: core.KeyBackspace},
		testutil.Step{Kind: testutil.GestureType, Text: "12"},
		testutil.Step{Kind: testutil.GestureKey, Key: core.KeyEnter},
		testutil.Step{Kind: testutil.GestureKeyUp, Key: core.KeyEnter})
	if o.source.Items[1].qty != 12 {
		t.Fatalf("qty = %d, want 12", o.source.Items[1].qty)
	}
	relayout(o)
	if got := label(t, o, 1, "Total").Text; got != "$150.00" {
		t.Fatalf("Total = %q, want $150.00", got)
	}
}

func TestOrderLines_PriceReadOnly(t *testing.T) {
	o := newPage(t)
	before := append([]line(nil), o.source.Items...)
	for _, title := range []string{"Price", "Total"} {
		l := label(t, o, 0, title)
		if l.Editable {
			t.Errorf("%s cell is editable", title)
		}
		doubleClick(t, o, l)
		if l.IsEditing() {
			t.Errorf("%s cell started an edit", title)
		}
	}
	for i := range before {
		if o.source.Items[i] != before[i] {
			t.Errorf("item %d changed", i)
		}
	}
}

func TestOrderLines_CustomerRequired(t *testing.T) {
	o := newPage(t)
	save := findByID(o, o.ID()+".save")
	clickWidget(t, o, save)
	if len(o.saved) != 0 {
		t.Fatal("saved with no customer")
	}
	if !o.customer.Error() || o.customer.ErrorText() != "Customer is required" {
		t.Fatalf("customer error = %v %q", o.customer.Error(), o.customer.ErrorText())
	}
	if o.discountCode.Error() {
		t.Error("hidden discount-code is in error")
	}
	img := draw(o)
	writePNG(t, img, "save-no-customer.png")
	b := o.customer.Bounds()
	zone := image.Rect(b.X, b.Y+b.H/2, b.X+b.W, b.Y+b.H)
	if !hasColor(img, zone, theme.Active().Tokens.Error, 3) {
		t.Error("Error colour not painted in the customer field")
	}

	o.customer.SetText("Northwind Traders")
	clickWidget(t, o, save)
	if o.customer.Error() {
		t.Error("error not cleared")
	}
	if len(o.saved) != 3 {
		t.Fatalf("saved %d lines, want 3", len(o.saved))
	}
	// Second state: customer picked, discount ticked.
	clickWidget(t, o, o.applyDiscount)
	writePNG(t, draw(o), "customer-discount.png")
}

func findByID(root core.Widget, id string) core.Widget {
	if root.ID() == id {
		return root
	}
	for _, c := range root.Children() {
		if w := findByID(c, id); w != nil {
			return w
		}
	}
	return nil
}

func TestOrderLines_DiscountFollowsCheckbox(t *testing.T) {
	o := newPage(t)
	if o.discountCode.Base().IsVisible() {
		t.Fatal("discount-code starts visible")
	}
	clickWidget(t, o, o.applyDiscount)
	if !o.applyDiscount.Checked() || !o.discountCode.Base().IsVisible() {
		t.Fatal("ticking did not show discount-code")
	}
	relayout(o)
	cb, dc, hd := o.applyDiscount.Bounds(), o.discountCode.Bounds(), findByID(o, o.ID()+".lines-head").Bounds()
	if dc.H == 0 || dc.Y < cb.Y+cb.H || dc.Y+dc.H > hd.Y {
		t.Fatalf("discount-code %v not between checkbox %v and heading %v", dc, cb, hd)
	}
	clickWidget(t, o, o.applyDiscount)
	if o.discountCode.Base().IsVisible() {
		t.Fatal("unticking did not hide discount-code")
	}
}

func TestOrderLines_ReorderStillWritesField(t *testing.T) {
	o := newPage(t)
	cols := o.lines.Columns()
	re := []inputs.TreeColumn{cols[1], cols[2], cols[3], cols[0]}
	o.lines.SetColumns(re)
	relayout(o)
	first := label(t, o, 2, "Qty")
	first.BeginEdit()
	first.OnTextInput('5')
	first.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if o.source.Items[2].qty != 5 || o.source.Items[2].product != "Service hr" {
		t.Fatalf("after SetColumns: %+v", o.source.Items[2])
	}

	// Run-time header drag: Product to the end.
	o = newPage(t)
	o.lines.ReorderableColumns = true
	relayout(o)
	b := o.lines.Bounds()
	hy := b.Y + o.lines.HeaderHeightPx()/2
	w := o.lines.ColumnWidths()
	run(t, o, mv(b.X+w[0]/2, hy), press(b.X+w[0]/2, hy), mv(b.X+w[0]/2+60, hy),
		mv(b.X+w[0]+w[1]+w[2]+w[3]-4, hy), release(b.X+w[0]+w[1]+w[2]+w[3]-4, hy))
	if got := o.lines.Columns()[3].Title; got != "Product" {
		t.Fatalf("drag did not move Product to the end: %v", o.lines.Columns())
	}
	l := label(t, o, 2, "Qty")
	l.BeginEdit()
	l.OnTextInput('7')
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if o.source.Items[2].qty != 7 || o.source.Items[2].product != "Service hr" {
		t.Fatalf("after drag: %+v", o.source.Items[2])
	}
}

func TestOrderLines_NoHandBehaviour(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "order_lines.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	banned := map[string]bool{"CellDropdownFor": true, "UpdateCell": true, "Editable": true, "SetError": true, "SetVisible": true}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if banned[x.Sel.Name] {
				t.Errorf("order_lines.go uses .%s", x.Sel.Name)
			}
		case *ast.Ident:
			if x.Name == "CellDropdownFor" || x.Name == "UpdateCell" {
				t.Errorf("order_lines.go uses %s", x.Name)
			}
		}
		return true
	})
}

func TestOrderLines_CodecIsGenerated(t *testing.T) {
	wd, _ := os.Getwd()
	tmp, err := filepath.Rel(wd, filepath.Join(t.TempDir(), "line_fields_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "github.com/ricochet2200/glimmer/cmd/genfieldcodec", "-type", "line", "-out", tmp)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("genfieldcodec: %v\n%s", err, out)
	}
	got, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("line_fields_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("line_fields_gen.go differs from a fresh genfieldcodec run")
	}
}
