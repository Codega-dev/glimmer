package inputs

import (
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func useAlignTestTheme(t *testing.T) {
	t.Helper()
	installCardTheme(t)
}

// alignTestRow lays children out in a HorizontalLayout of width at height
// (or at the row's measured height when height <= 0).
func alignTestRow(t *testing.T, width, height int, align core.Align, children ...core.Widget) *core.BaseWidget {
	t.Helper()
	root := core.NewBaseWidget("align-test-row")
	hl := layout.NewHorizontalLayout(8)
	hl.CrossAlign = align
	root.SetLayout(hl)
	for _, ch := range children {
		root.AddChild(ch)
	}
	if height <= 0 {
		height = root.Measure(render.Constraints{MaxW: width}).H
	}
	root.Layout(render.Rect{X: 0, Y: 0, W: width, H: height})
	return root
}

func alignTestBoxCenter(w core.Widget) (float64, bool) {
	ab, ok := w.(core.AlignBoxer)
	if !ok {
		return 0, false
	}
	b := w.Bounds()
	top, bottom := ab.AlignInsets(b.W)
	if top < 0 {
		top = 0
	}
	if bottom < 0 {
		bottom = 0
	}
	h := b.H - top - bottom
	if h <= 0 {
		return 0, false
	}
	return float64(b.Y+top) + float64(h)/2, true
}

func alignTestBoundsCenterY(w core.Widget) float64 {
	b := w.Bounds()
	return float64(b.Y) + float64(b.H)/2
}

func TestAlignBox_ButtonAndFieldCentres(t *testing.T) {
	useAlignTestTheme(t)
	longErr := strings.Repeat("this value is not valid in this form and needs another look ", 6)
	cases := []struct {
		name  string
		build func(id string) *TextInput
	}{
		{"plain", func(id string) *TextInput { return NewTextInput(id) }},
		{"label", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetLabel("Name")
			return f
		}},
		{"Small+label", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetSize(theme.TextInputSizeSmall)
			f.SetLabel("Name")
			return f
		}},
		{"Filled+label", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetVariant(theme.TextInputFilled)
			f.SetLabel("Name")
			return f
		}},
		{"Filled+Small+label", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetVariant(theme.TextInputFilled)
			f.SetSize(theme.TextInputSizeSmall)
			f.SetLabel("Name")
			return f
		}},
		{"helper", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetHelperText("Shown below the field")
			return f
		}},
		{"label+helper", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetLabel("Name")
			f.SetHelperText("Shown below the field")
			return f
		}},
		{"label+wrapping error", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetLabel("Name")
			f.SetErrorText(longErr)
			f.SetError(true)
			return f
		}},
		{"Small+label+wrapping error", func(id string) *TextInput {
			f := NewTextInput(id)
			f.SetSize(theme.TextInputSizeSmall)
			f.SetLabel("Name")
			f.SetErrorText(longErr)
			f.SetError(true)
			return f
		}},
		{"label+multi-line", func(id string) *TextInput {
			f := NewTextInput(id)
			f.Multiline = true
			f.SetLabel("Name")
			f.SetText("first line\nsecond line")
			return f
		}},
	}
	for _, tc := range cases {
		for _, align := range []core.Align{core.AlignCenter, core.AlignStretch} {
			for _, extra := range []int{0, 30} {
				name := tc.name
				if align == core.AlignCenter {
					name += "/Center"
				} else {
					name += "/Stretch"
				}
				if extra == 0 {
					name += "/own"
				} else {
					name += "/+30"
				}
				t.Run(name, func(t *testing.T) {
					field := tc.build("field")
					btn := NewButton("btn", "Go")
					root := core.NewBaseWidget("row")
					hl := layout.NewHorizontalLayout(8)
					hl.CrossAlign = align
					root.SetLayout(hl)
					root.AddChild(field)
					root.AddChild(btn)
					own := root.Measure(render.Constraints{MaxW: 360}).H
					root.Layout(render.Rect{X: 0, Y: 0, W: 360, H: own + extra})
					bc, ok := alignTestBoxCenter(field)
					if !ok {
						t.Fatalf("field reported no alignment box (bounds %v)", field.Bounds())
					}
					btnC := alignTestBoundsCenterY(btn)
					if d := math.Abs(bc - btnC); d > 1 {
						t.Fatalf("button centre %.1f, field box centre %.1f (diff %.1f); field bounds %v button bounds %v",
							btnC, bc, d, field.Bounds(), btn.Bounds())
					}
				})
			}
		}
	}
}

func TestAlignBox_WrappingErrorMovesNeitherControl(t *testing.T) {
	useAlignTestTheme(t)
	longErr := strings.Repeat("the value is invalid and this message wraps over several lines ", 5)
	layoutAt := func(width int) (*TextInput, *Button, *core.BaseWidget) {
		field := NewTextInput("field")
		field.SetLabel("Name")
		field.SetErrorText(longErr)
		field.SetError(true)
		field.SetStretch(1, 0)
		btn := NewButton("btn", "Go")
		root := core.NewBaseWidget("row")
		hl := layout.NewHorizontalLayout(8)
		hl.CrossAlign = core.AlignCenter
		root.SetLayout(hl)
		root.AddChild(field)
		root.AddChild(btn)
		h := root.Measure(render.Constraints{MaxW: width}).H
		root.Layout(render.Rect{X: 0, Y: 0, W: width, H: h})
		return field, btn, root
	}
	narrowField, narrowBtn, _ := layoutAt(300)
	wideField, wideBtn, _ := layoutAt(700)
	_, nt := narrowField.AlignInsets(narrowField.Bounds().W)
	_, wt := wideField.AlignInsets(wideField.Bounds().W)
	if nt <= wt {
		t.Fatalf("narrow wrapping error bottom inset %d, want more than wider %d (narrow field %v, wide field %v)",
			nt, wt, narrowField.Bounds(), wideField.Bounds())
	}
	for stage, pair := range map[string][2]core.Widget{
		"narrow": {narrowField, narrowBtn},
		"wide":   {wideField, wideBtn},
	} {
		fc, ok := alignTestBoxCenter(pair[0])
		if !ok {
			t.Fatalf("%s: field has no box", stage)
		}
		btnC := alignTestBoundsCenterY(pair[1])
		if d := math.Abs(btnC - fc); d > 1 {
			t.Fatalf("%s: button centre %.1f vs field box centre %.1f (diff %.1f)", stage, btnC, fc, d)
		}
	}
}

func TestAlignBox_SeededRandomRows(t *testing.T) {
	useAlignTestTheme(t)
	rng := rand.New(rand.NewSource(1302))
	aligns := []core.Align{core.AlignStart, core.AlignCenter, core.AlignEnd, core.AlignStretch}
	for iter := 0; iter < 1000; iter++ {
		width := 200 + rng.Intn(901)
		align := aligns[rng.Intn(len(aligns))]
		n := 2 + rng.Intn(3)
		children := make([]core.Widget, 0, n)
		for j := 0; j < n; j++ {
			id := "w"
			switch rng.Intn(9) {
			case 0:
				children = append(children, NewButton(id, "Go"))
			case 1:
				tx := NewTextInput(id)
				tx.SetLabel("Name")
				children = append(children, tx)
			case 2:
				tx := NewTextInput(id)
				tx.SetLabel("Name")
				tx.SetHelperText("Supporting text that may wrap at a narrow row width")
				children = append(children, tx)
			case 3:
				tx := NewTextInput(id)
				tx.SetLabel("Name")
				tx.SetErrorText(strings.Repeat("wrapping error message ", 4))
				tx.SetError(true)
				children = append(children, tx)
			case 4:
				children = append(children, NewTextInput(id))
			case 5:
				children = append(children, NewLabel(id, "Label"))
			case 6:
				c := NewContainer(id)
				c.SetVariant(theme.ContainerPlain)
				c.SetMinSize(24, 0)
				children = append(children, c)
			case 7:
				children = append(children, NewSeparator(id))
			case 8:
				ni := NewNumberInput(id)
				ni.SetLabel("Qty")
				children = append(children, ni)
			}
		}
		root := core.NewBaseWidget("row")
		hl := layout.NewHorizontalLayout(8)
		hl.CrossAlign = align
		root.SetLayout(hl)
		for _, ch := range children {
			root.AddChild(ch)
		}
		h := root.Measure(render.Constraints{MaxW: width}).H
		root.Layout(render.Rect{X: 0, Y: 0, W: width, H: h})
		row := root.Bounds()
		var centres []float64
		for _, ch := range children {
			b := ch.Bounds()
			if b.Y < row.Y || b.Y+b.H > row.Y+row.H {
				t.Fatalf("iter %d width %d align %v: child %s bounds %v outside row %v", iter, width, align, ch.ID(), b, row)
			}
			nat := ch.Measure(render.Constraints{MaxW: b.W})
			if b.H < nat.H {
				t.Fatalf("iter %d width %d align %v: child %s laid out %d high, needs %d (label/helper cut)", iter, width, align, ch.ID(), b.H, nat.H)
			}
			if top, bottom := alignTestInsets(ch, b.W); top+bottom > b.H {
				t.Fatalf("iter %d width %d align %v: child %s insets %d+%d exceed bounds %v", iter, width, align, ch.ID(), top, bottom, b)
			}
			if align == core.AlignCenter {
				if c, ok := alignTestBoxCenter(ch); ok {
					centres = append(centres, c)
				}
			}
		}
		if align == core.AlignCenter && len(centres) > 1 {
			lo, hi := centres[0], centres[0]
			for _, c := range centres[1:] {
				if c < lo {
					lo = c
				}
				if c > hi {
					hi = c
				}
			}
			if hi-lo > 1 {
				t.Fatalf("iter %d width %d: centred row box centres span %.1f..%.1f", iter, width, lo, hi)
			}
		}
	}
}

func alignTestInsets(w core.Widget, width int) (top, bottom int) {
	if ab, ok := w.(core.AlignBoxer); ok {
		top, bottom = ab.AlignInsets(width)
	}
	return top, bottom
}

func TestAlignBox_StretchContainerAndSeparatorFillRow(t *testing.T) {
	useAlignTestTheme(t)
	field := NewTextInput("field")
	field.SetLabel("Name")
	field.SetHelperText("Help text below")
	cont := NewContainer("cont")
	cont.SetVariant(theme.ContainerPlain)
	cont.SetMinSize(40, 0)
	sep := NewSeparator("sep")
	root := core.NewBaseWidget("row")
	hl := layout.NewHorizontalLayout(8)
	hl.CrossAlign = core.AlignStretch
	root.SetLayout(hl)
	root.AddChild(field)
	root.AddChild(cont)
	root.AddChild(sep)
	natural := root.Measure(render.Constraints{MaxW: 420}).H
	for _, h := range []int{natural, 300} {
		root.Layout(render.Rect{X: 0, Y: 0, W: 420, H: h})
		if got := cont.Bounds().H; got != h {
			t.Errorf("height %d: container height = %d, want full row %d", h, got, h)
		}
		if got := sep.Bounds().H; got != h {
			t.Errorf("height %d: separator height = %d, want full row %d", h, got, h)
		}
		if cont.Bounds().Y != 0 || sep.Bounds().Y != 0 {
			t.Errorf("height %d: container Y=%d separator Y=%d, want 0", h, cont.Bounds().Y, sep.Bounds().Y)
		}
	}
}

func TestAlignBox_ReportersAllLabelTypes(t *testing.T) {
	useAlignTestTheme(t)
	cases := []struct {
		name  string
		build func() core.Widget
	}{
		{"TextInput", func() core.Widget { f := NewTextInput("f"); f.SetLabel("Name"); return f }},
		{"ComboBox", func() core.Widget { f := NewComboBox("f", []string{"One", "Two"}); f.SetLabel("Name"); return f }},
		{"NumberInput", func() core.Widget { f := NewNumberInput("f"); f.SetLabel("Name"); return f }},
		{"ColorField", func() core.Widget { f := NewColorField("f"); f.SetLabel("Name"); return f }},
		{"SpaceField", func() core.Widget { f := NewSpaceField("f"); f.SetLabel("Name"); return f }},
		{"FontPicker", func() core.Widget { f := NewFontPicker("f"); f.SetLabel("Name"); return f }},
		{"ChipInput", func() core.Widget { f := NewChipInput("f"); f.SetLabel("Name"); return f }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			field := tc.build()
			ab, ok := field.(core.AlignBoxer)
			if !ok {
				t.Fatalf("%s does not implement AlignBoxer", tc.name)
			}
			top, bottom := ab.AlignInsets(320)
			if top+bottom <= 0 {
				t.Fatalf("%s labelled insets = %d,%d, want non-zero", tc.name, top, bottom)
			}
			btn := NewButton("btn", "Go")
			root := core.NewBaseWidget("row")
			hl := layout.NewHorizontalLayout(8)
			hl.CrossAlign = core.AlignStretch
			root.SetLayout(hl)
			root.AddChild(field)
			root.AddChild(btn)
			h := root.Measure(render.Constraints{MaxW: 360}).H
			root.Layout(render.Rect{X: 0, Y: 0, W: 360, H: h})
			fc, ok := alignTestBoxCenter(field)
			if !ok {
				t.Fatalf("%s has no box after layout (bounds %v)", tc.name, field.Bounds())
			}
			bc := alignTestBoundsCenterY(btn)
			if d := math.Abs(fc - bc); d > 1 {
				t.Fatalf("%s: button centre %.1f, field box centre %.1f (diff %.1f)", tc.name, bc, fc, d)
			}
		})
	}
}

func TestAlignBox_ForwardingThroughUnpaintedContainer(t *testing.T) {
	useAlignTestTheme(t)
	// Unpainted Container holding a row with a labelled field: forwards insets.
	field := NewTextInput("field")
	field.SetLabel("Name")
	inner := core.NewBaseWidget("inner-row")
	ihl := layout.NewHorizontalLayout(0)
	ihl.CrossAlign = core.AlignStretch
	inner.SetLayout(ihl)
	inner.AddChild(field)
	wrap := NewContainer("wrap")
	wrap.SetVariant(theme.ContainerPlain)
	wrap.SetLayout(layout.NewHorizontalLayout(0))
	wrap.AddChild(inner)
	btn := NewButton("btn", "Go")
	root := core.NewBaseWidget("outer-row")
	ohl := layout.NewHorizontalLayout(8)
	ohl.CrossAlign = core.AlignStretch
	root.SetLayout(ohl)
	root.AddChild(wrap)
	root.AddChild(btn)
	h := root.Measure(render.Constraints{MaxW: 420}).H
	root.Layout(render.Rect{X: 0, Y: 0, W: 420, H: h})
	top, bottom := wrap.AlignInsets(wrap.Bounds().W)
	if top+bottom <= 0 {
		t.Fatalf("unpainted container insets = %d,%d, want non-zero", top, bottom)
	}
	fc, ok := alignTestBoxCenter(field)
	if !ok {
		t.Fatalf("inner field has no alignment box")
	}
	bc := alignTestBoundsCenterY(btn)
	if d := math.Abs(fc - bc); d > 1 {
		t.Fatalf("unpainted wrapper: outer button centre %.1f, inner field box centre %.1f (diff %.1f)", bc, fc, d)
	}

	// A painted Container is its own box and reports 0, 0.
	pfield := NewTextInput("pfield")
	pfield.SetLabel("Name")
	pwrap := NewContainer("pwrap")
	pwrap.SetVariant(theme.ContainerFilled)
	pwrap.Fill = theme.ColorValueForColor(theme.Active().Tokens.OnSurface)
	pwrap.SetLayout(layout.NewHorizontalLayout(0))
	pwrap.AddChild(pfield)
	if top, bottom := pwrap.AlignInsets(240); top != 0 || bottom != 0 {
		t.Fatalf("painted container insets = %d,%d, want 0,0", top, bottom)
	}

	// A BaseWidget wrapper follows the same rule.
	bfield := NewTextInput("bfield")
	bfield.SetLabel("Name")
	bwrap := core.NewBaseWidget("bwrap")
	bwrap.SetLayout(layout.NewHorizontalLayout(0))
	bwrap.AddChild(bfield)
	if top, bottom := bwrap.AlignInsets(240); top+bottom <= 0 {
		t.Fatalf("base widget wrapper insets = %d,%d, want non-zero", top, bottom)
	}
	paintedBox := core.NewBaseWidget("painted-box")
	paintedBox.SetLayout(layout.NewHorizontalLayout(0))
	paintedBox.AddChild(bfield)
	bg := theme.Active().Tokens.OnSurface
	paintedBox.SetStyle(&render.Style{BackgroundColor: &bg})
	if top, bottom := paintedBox.AlignInsets(240); top != 0 || bottom != 0 {
		t.Fatalf("painted BaseWidget insets = %d,%d, want 0,0", top, bottom)
	}
}

func TestAlignBox_TreeHandleCentresOnCondition(t *testing.T) {
	useAlignTestTheme(t)
	ed := fullMsgEditor()
	drawForTest(ed, 560)
	drawForTest(ed, 560)
	tt := ruleTreeOf(ed)
	if tt == nil {
		t.Fatal("no rule tree")
	}
	checked := 0
	for row, node := range tt.visible {
		if kind, _ := node.Record[ruleRowKindKey].(string); kind != "ruleLeaf" {
			continue
		}
		cell := tt.cellFor(node, 0)
		if cell == nil {
			t.Fatalf("row %d: no cell", row)
		}
		var cond *Condition
		var walk func(core.Widget)
		walk = func(w core.Widget) {
			if c, ok := w.(*Condition); ok {
				cond = c
			}
			for _, ch := range w.Children() {
				walk(ch)
			}
		}
		walk(cell)
		if cond == nil {
			t.Fatalf("row %d: no Condition in cell", row)
		}
		want := alignTestBoundsCenterY(cond)
		got := float64(tt.rowHandleGlyphCenterY(row))
		if math.Abs(got-want) > 1 {
			t.Fatalf("row %d: handle centre Y %.1f, condition centre %.1f", row, got, want)
		}
		hr := tt.rowHandleRect(row)
		if hr.H != tt.rowHOf(row) {
			t.Fatalf("row %d: handle hit height %d, want full row %d", row, hr.H, tt.rowHOf(row))
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no leaf rows checked")
	}
}

type alignProbeField struct {
	*TextInput
	count *int
}

func (f *alignProbeField) Measure(c render.Constraints) render.Size {
	*f.count++
	return f.TextInput.Measure(c)
}

// TestAlignBox_NestedContainerMeasureCost guards the forwarding memo: eight
// nested unpainted Containers around a field with a long error must not
// re-measure the tree per nesting level. The pre-change baseline for this
// tree was 13 TextInput Measure calls; the allowed ceiling is three times it.
func TestAlignBox_NestedContainerMeasureCost(t *testing.T) {
	useAlignTestTheme(t)
	count := 0
	field := &alignProbeField{
		TextInput: NewTextInput("field"),
		count:     &count,
	}
	field.SetLabel("Name")
	field.SetError(true)
	field.SetErrorText(strings.Repeat("this value is required and must be longer ", 12))
	var w core.Widget = field
	for i := 0; i < 8; i++ {
		c := NewContainer("c")
		c.SetVariant(theme.ContainerPlain)
		c.SetLayout(layout.NewHorizontalLayout(0))
		c.AddChild(w)
		w = c
	}
	sz := w.Measure(render.Constraints{MaxW: 600})
	w.Layout(render.Rect{X: 0, Y: 0, W: 600, H: sz.H})
	const baseline = 13
	if count > 3*baseline {
		t.Fatalf("nested containers measured the field %d times, want at most %d (3x pre-change baseline %d)", count, 3*baseline, baseline)
	}
}
