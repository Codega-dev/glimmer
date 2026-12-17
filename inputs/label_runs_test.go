package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func installRunsLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// runsParagraph is the five-run paragraph from acceptance 2: plain, Strong,
// a Primary-token colour, Italic and a Link.
func runsParagraph() []inputs.LabelRun {
	return []inputs.LabelRun{
		{Text: "The quick brown "},
		{Text: "strong fox ", Strong: true},
		{Text: "jumps over the lazy ", Color: theme.TokenColor(theme.ColorPrimary)},
		{Text: "sleeping dog ", Italic: true},
		{Text: "and runs away quickly", Link: "https://example.com"},
	}
}

// paragraphReferenceRuns builds the same runs and faces independently of the
// widget's mapping, so the label's layout can be compared against
// render.LayoutStyledRuns.
func paragraphReferenceRuns(runs []inputs.LabelRun) []render.StyledRun {
	body := theme.UIText(theme.UITextStyleBody)
	out := make([]render.StyledRun, len(runs))
	for i, r := range runs {
		attr := body
		if r.Strong {
			attr.Weight = 700
		}
		attr.Italic = r.Italic
		attr.Underline = r.Underline
		out[i] = render.StyledRun{Text: r.Text, Attr: attr, Link: r.Link}
	}
	return out
}

// labelLineMetrics returns the wrapped line height and the vertical padding
// the default label style adds, by measuring one- and two-line plain labels.
func labelLineMetrics(t *testing.T) (lineH, padH int) {
	t.Helper()
	one := inputs.NewLabel("one", "x")
	one.Wrap = true
	two := inputs.NewLabel("two", "x\nx")
	two.Wrap = true
	h1 := one.Measure(render.Constraints{MaxW: 100}).H
	h2 := two.Measure(render.Constraints{MaxW: 100}).H
	lineH = h2 - h1
	if lineH <= 0 {
		t.Fatalf("premise: line height = %d", lineH)
	}
	return lineH, h1 - lineH
}

// selectSpan drags a selection through the label's public mouse handlers.
func selectSpan(l *inputs.Label, x1, y1, x2, y2 int) string {
	l.ClearSelection()
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x1, Y: y1}})
	l.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: x2, Y: y2},
		Buttons: 1 << core.MouseButtonLeft,
	})
	l.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x2, Y: y2}})
	return l.SelectedText()
}

// labelLineRanges recovers each visual line's Start/End rune offsets from the
// label itself: dragging from the start of the text to the left edge of line i
// selects [0, Start), and dragging to the right edge selects [0, End).
func labelLineRanges(t *testing.T, l *inputs.Label, lines, lineH int) [][2]int {
	t.Helper()
	b := l.Bounds()
	out := make([][2]int, lines)
	y0 := b.Y + lineH/2
	for i := 0; i < lines; i++ {
		y := b.Y + i*lineH + lineH/2
		toStart := selectSpan(l, b.X, y0, b.X, y)
		toEnd := selectSpan(l, b.X, y0, b.X+b.W+10, y)
		out[i] = [2]int{len([]rune(toStart)), len([]rune(toEnd))}
	}
	return out
}

func TestLabelRunsWrapLikeLayout(t *testing.T) {
	installRunsLightTheme(t)

	const width = 200
	l := inputs.NewLabel("l", "ignored legacy text")
	l.Runs = runsParagraph()
	l.Wrap = true

	size := l.Measure(render.Constraints{MaxW: width})
	l.Layout(render.Rect{X: 0, Y: 0, W: width, H: size.H})

	want := render.LayoutStyledRuns(paragraphReferenceRuns(l.Runs), width)
	if len(want) < 2 {
		t.Fatalf("premise: five-run paragraph must wrap at %dpx, got %d lines", width, len(want))
	}
	lineH, padH := labelLineMetrics(t)
	if lines := (size.H - padH) / lineH; lines != len(want) {
		t.Fatalf("measured %d lines (height %d), want %d", lines, size.H, len(want))
	}
	got := labelLineRanges(t, l, len(want), lineH)
	for i := range want {
		if got[i][0] != want[i].Start || got[i][1] != want[i].End {
			t.Errorf("line %d: Start/End = %d/%d, want %d/%d", i, got[i][0], got[i][1], want[i].Start, want[i].End)
		}
	}
	maxLineW := 0
	for _, rl := range want {
		if rl.Width > maxLineW {
			maxLineW = rl.Width
		}
	}
	if size.W != maxLineW {
		t.Errorf("measured width = %d, want widest line %d", size.W, maxLineW)
	}
}

func distRGBA(a, b color.RGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}

func TestLabelRunColourAcrossBreak(t *testing.T) {
	installRunsLightTheme(t)

	tk := theme.Active().Tokens
	primary := tk.Primary
	l := inputs.NewLabel("l", "")
	l.Runs = []inputs.LabelRun{{Text: "alpha beta gamma delta", Color: theme.TokenColor(theme.ColorPrimary)}}
	l.Wrap = true
	lineH, padH := labelLineMetrics(t)

	// Find a width at which this run breaks across exactly two lines.
	wrapW, measuredH := 0, 0
	for cand := 240; cand > 0; cand-- {
		h := l.Measure(render.Constraints{MaxW: cand}).H
		if h == 2*lineH+padH {
			wrapW, measuredH = cand, h
			break
		}
	}
	if wrapW == 0 {
		t.Fatal("premise: could not find a width giving exactly two lines")
	}
	l.Layout(render.Rect{X: 0, Y: 0, W: wrapW, H: measuredH})

	b := l.Bounds()
	surf := canvas.NewCPUSurface(b.W, b.H)
	bg := tk.Surface
	surf.FillRect(image.Rect(0, 0, b.W, b.H), bg)
	l.Draw(surf)
	img := surf.Image()

	for line := 0; line < 2; line++ {
		top := line * lineH
		bottom := top + lineH
		best := 1 << 30
		var bestCol color.RGBA
		for y := top; y < bottom && y < b.H; y++ {
			for x := 0; x < b.W; x++ {
				px := img.RGBAAt(x, y)
				if d := distRGBA(px, primary); d < best {
					best = d
					bestCol = px
				}
			}
		}
		if best > 48 {
			t.Errorf("line %d: closest ink %v is distance %d from Primary %v (no Primary ink on this line)", line, bestCol, best, primary)
		}
	}
}

func TestLabelRunsSelectionCopy(t *testing.T) {
	installRunsLightTheme(t)

	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	l := inputs.NewLabel("l", "wrong legacy text")
	l.Runs = []inputs.LabelRun{{Text: "one "}, {Text: "two "}, {Text: "three "}, {Text: "four"}}
	l.Wrap = true
	size := l.Measure(render.Constraints{MaxW: 400})
	l.Layout(render.Rect{X: 0, Y: 0, W: 400, H: size.H})
	lineH, _ := labelLineMetrics(t)

	ref := paragraphReferenceRuns(l.Runs)
	rls := render.LayoutStyledRuns(ref, 400)
	if len(rls) != 1 {
		t.Fatalf("premise: text must fit on one line, got %d lines", len(rls))
	}
	rl := rls[0]

	// Compute the absolute X of rune boundary k inside piece p, using the
	// reference layout's piece geometry.
	boundaryX := func(p render.RunPiece, k int) int {
		part := []rune(l.Runs[p.Run].Text)[p.RuneStart:p.RuneEnd]
		ea := render.EnsureAttrDefaults(ref[p.Run].Attr)
		offs := render.RichTextCaretOffsets(string(part), ea)
		return l.Bounds().X + p.X + offs[k]
	}
	findPiece := func(run int) render.RunPiece {
		for _, p := range rl.Pieces {
			if p.Run == run {
				return p
			}
		}
		t.Fatalf("reference line has no piece for run %d: %+v", run, rl.Pieces)
		return render.RunPiece{}
	}
	x1 := boundaryX(findPiece(1), 2) // middle of run 2 ("two ")
	x2 := boundaryX(findPiece(3), 2) // middle of run 4 ("four")
	y := l.Bounds().Y + lineH/2

	want := "o three fo"
	if got := selectSpan(l, x1, y, x2, y); got != want {
		t.Fatalf("SelectedText = %q, want %q", got, want)
	}

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	copied, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard: %v", err)
	}
	if copied != want {
		t.Fatalf("clipboard = %q, want %q", copied, want)
	}
}

func TestLabelRunsWrapFixedPoint(t *testing.T) {
	installRunsLightTheme(t)

	l := inputs.NewLabel("l", "")
	l.Runs = runsParagraph()
	l.Wrap = true
	nat := l.Measure(render.Constraints{MaxW: 200})
	if nat.W == 0 || nat.H == 0 {
		t.Fatalf("measured zero size: %+v", nat)
	}
	before := render.LayoutStyledRuns(paragraphReferenceRuns(l.Runs), 200)
	if len(before) < 2 {
		t.Fatalf("premise: paragraph must wrap at 200px, got %d lines", len(before))
	}

	// Lay the label out at the width Measure reported; it must not wrap again.
	l.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	if again := l.Measure(render.Constraints{MaxW: nat.W}); again != nat {
		t.Fatalf("measure at measured width = %+v, want %+v", again, nat)
	}
	after := render.LayoutStyledRuns(paragraphReferenceRuns(l.Runs), nat.W)
	if len(after) != len(before) {
		t.Fatalf("laid out at measured width %d: %d lines, want %d", nat.W, len(after), len(before))
	}
	lineH, _ := labelLineMetrics(t)
	got := labelLineRanges(t, l, len(after), lineH)
	for i := range after {
		if got[i][0] != after[i].Start || got[i][1] != after[i].End {
			t.Errorf("line %d after layout: Start/End = %d/%d, want %d/%d", i, got[i][0], got[i][1], after[i].Start, after[i].End)
		}
	}
}

func TestLabelRunsEdgeCases(t *testing.T) {
	installRunsLightTheme(t)

	t.Run("every run empty", func(t *testing.T) {
		l := inputs.NewLabel("l", "legacy")
		l.Runs = []inputs.LabelRun{{Text: ""}, {Text: ""}}
		empty := inputs.NewLabel("e", "")
		wantW := empty.Measure(render.Constraints{MaxW: 100}).W
		if wantW != 80 {
			t.Fatalf("premise: empty label width = %d, want emptyLabelW 80", wantW)
		}
		sz := l.Measure(render.Constraints{MaxW: 100})
		if sz.W != wantW {
			t.Fatalf("width = %d, want emptyLabelW %d", sz.W, wantW)
		}
		l.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
		if l.PaintedText() != nil {
			t.Fatalf("PaintedText = %+v, want nil", l.PaintedText())
		}
	})

	t.Run("newline inside a run", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "first\nsecond"}}
		lineH, padH := labelLineMetrics(t)
		wantH := 2*lineH + padH
		got := l.Measure(render.Constraints{MaxW: 1000})
		if got.H != wantH {
			t.Fatalf("height = %d, want 2 lines x %d + padding = %d", got.H, lineH, wantH)
		}
	})

	t.Run("no Wrap breaks only at newlines", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "abcdefghij klmnop"}}
		lineH, padH := labelLineMetrics(t)
		l.Truncate = inputs.TruncateEllipsis // truncation other than wrapping does not apply
		wantH := lineH + padH
		if got := l.Measure(render.Constraints{MaxW: 20}); got.H != wantH {
			t.Fatalf("without Wrap/TruncateWrap height = %d, want one line %d", got.H, wantH)
		}
		l.Truncate = inputs.TruncateWrap
		if wrapped := l.Measure(render.Constraints{MaxW: 20}); wrapped.H <= wantH {
			t.Fatalf("with TruncateWrap height = %d, want > one line %d", wrapped.H, wantH)
		}
	})

	t.Run("Editable true", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "hi"}}
		l.SetEditable(true)
		l.BeginEdit()
		if l.IsEditing() {
			t.Fatal("BeginEdit should be ignored while Runs is non-empty")
		}
	})

	t.Run("SplitPrint", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "hello world foo bar"}}
		l.Wrap = true
		head, tail, ok := l.SplitPrint(200, 100)
		if ok || head != nil || tail != nil {
			t.Fatalf("SplitPrint = (%v, %v, %v), want (nil, nil, false)", head, tail, ok)
		}
	})

	t.Run("PaintedText", func(t *testing.T) {
		l := inputs.NewLabel("l", "legacy")
		l.Runs = []inputs.LabelRun{
			{Text: "one"},
			{Text: ""},
			{Text: "two", Color: theme.TokenColor(theme.ColorPrimary)},
			{Text: "link", Link: "https://example.com"},
		}
		if got := l.PaintedText(); got != nil {
			t.Fatalf("unlaid-out PaintedText = %+v, want nil", got)
		}
		l.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 24})
		runs := l.PaintedText()
		if len(runs) != 3 {
			t.Fatalf("runs = %d, want 3 (one per non-empty run)", len(runs))
		}
		tk := theme.Active().Tokens
		wantText := []string{"one", "two", "link"}
		wantCol := []color.RGBA{l.ResolvedTextColor(), tk.Primary, tk.LinkText}
		for i, r := range runs {
			if r.Text != wantText[i] {
				t.Errorf("run %d Text = %q, want %q", i, r.Text, wantText[i])
			}
			if r.Box != l.Bounds() {
				t.Errorf("run %d Box = %+v, want %+v", i, r.Box, l.Bounds())
			}
			if r.Color != wantCol[i] {
				t.Errorf("run %d Color = %v, want %v", i, r.Color, wantCol[i])
			}
			if r.NaturalW <= 0 || r.NaturalH <= 0 {
				t.Errorf("run %d natural size = %dx%d, want positive", i, r.NaturalW, r.NaturalH)
			}
		}
	})

	t.Run("empty Runs slice", func(t *testing.T) {
		a := inputs.NewLabel("a", "hello world")
		b := inputs.NewLabel("b", "hello world")
		b.Runs = []inputs.LabelRun{}
		for _, c := range []render.Constraints{{MaxW: 100}, {MaxW: 20}} {
			ca, cb := a.Measure(c), b.Measure(c)
			if ca.W != cb.W || ca.H != cb.H {
				t.Fatalf("measures differ at %+v: %+v vs %+v", c, ca, cb)
			}
		}
		a.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 20})
		b.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 20})
		ra, rb := a.PaintedText(), b.PaintedText()
		if len(ra) != len(rb) || len(ra) != 1 || ra[0] != rb[0] {
			t.Fatalf("PaintedText differs: %+v vs %+v", ra, rb)
		}
	})
}
