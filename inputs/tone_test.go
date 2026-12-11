package inputs_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	. "github.com/ricochet2200/glimmer/core"
	. "github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestNoKanbanTone pins the removal of the old lane/badge tone name: no .go
// file under inputs/ (this file excepted) may declare or name the retired
// type or any of its constants. The scan walks every .go file in the
// package directory and inspects each identifier for the retired prefix.
func TestNoKanbanTone(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || path == "tone_test.go" {
			return nil
		}
		src, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		ast.Inspect(src, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, "KanbanTone") {
				t.Errorf("%s declares or names %s", path, id.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func useToneTheme(t *testing.T, th *theme.Theme) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	return theme.Active().Tokens
}

func TestToneZeroIsNeutral(t *testing.T) {
	if Tone(0) != ToneNeutral {
		t.Error("Tone(0) must be ToneNeutral")
	}
	if ToneNeutral.WidgetColor() != WidgetColorDefault {
		t.Error("Neutral must map to WidgetColorDefault")
	}
	if Tone(99).WidgetColor() != WidgetColorDefault {
		t.Error("out-of-range tone must map as Neutral")
	}
}

func TestToneWords(t *testing.T) {
	for _, tone := range Tones() {
		if got := ParseTone(tone.String()); got != tone {
			t.Errorf("ParseTone(%q) = %d, want %d", tone.String(), got, tone)
		}
	}
	if ParseTone("INFO") != ToneInfo {
		t.Error(`ParseTone("INFO") must be ToneInfo`)
	}
	if ParseTone("nope") != ToneNeutral || ParseTone("") != ToneNeutral {
		t.Error("unknown or empty word must be Neutral")
	}
	if ToneNeutral.String() != "" {
		t.Error("Neutral's word must be empty")
	}
}

func TestToneTokens(t *testing.T) {
	for name, build := range map[string]func() *theme.Theme{"Light": themes.Light, "Dark": themes.Dark} {
		t.Run(name, func(t *testing.T) {
			tok := useToneTheme(t, build())
			for _, tone := range Tones() {
				solid, soft, onSoft := ToneColors(tok, tone)
				fill, _, wsoft, wonSoft := StatusTones(tok, tone.WidgetColor())
				if soft != wsoft || onSoft != wonSoft {
					t.Errorf("tone %q: soft pair differs from statusTones", tone)
				}
				want := fill
				if tone == ToneNeutral {
					want = tok.OutlineVariant
				}
				if solid != want {
					t.Errorf("tone %q: solid = %v, want %v", tone, solid, want)
				}
			}
		})
	}
}

func TestStatusChipIsSoftSmall(t *testing.T) {
	tok := useToneTheme(t, themes.Light())
	c := NewStatusChip("c", "In review", "visibility", ToneInfo)
	if c.ChipVariant != ChipSoft || c.ChipSize != ChipSizeSmall || c.Color != WidgetColorInfo ||
		c.Icon != "visibility" || c.Clickable || c.Deletable {
		t.Fatalf("unexpected status chip config: %+v", c)
	}
	const margin = 8
	sz := c.Measure(render.Constraints{})
	r := render.Rect{X: margin, Y: margin, W: sz.W, H: sz.H}
	c.Layout(r)
	w, h := sz.W+2*margin, sz.H+2*margin
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), tok.Surface)
	c.Draw(s)
	img := s.Image()
	cy := r.Y + r.H/2
	body := img.RGBAAt(r.X+3, cy)
	want := tok.InfoContainer
	near := func(a, b uint8) bool {
		d := int(a) - int(b)
		return d >= -3 && d <= 3
	}
	if !near(body.R, want.R) || !near(body.G, want.G) || !near(body.B, want.B) {
		t.Errorf("body pixel %v, want Soft Info fill %v", body, want)
	}
	ink := false
	for x := r.X + 4; x < r.X+r.H && !ink; x++ {
		for y := r.Y; y < r.Y+r.H; y++ {
			p := img.RGBAAt(x, y)
			if !near(p.R, want.R) || !near(p.G, want.G) || !near(p.B, want.B) {
				ink = true
				break
			}
		}
	}
	if !ink {
		t.Error("icon slot has no ink")
	}
}

func TestValueIconToneTintsIcon(t *testing.T) {
	for name, build := range map[string]func() *theme.Theme{"Light": themes.Light, "Dark": themes.Dark} {
		t.Run(name, func(t *testing.T) {
			th := build()
			tok := useToneTheme(t, th)

			// ToneInfo with zero Color should set TextColor.Token to OnInfoContainer.
			{
				tt := NewTree("vi-tone")
				tt.HideRoot = true
				tt.SuppressHierarchy = true
				tt.SetColumns([]TreeColumn{
					{Title: "Kind", ValueIcons: []ValueIcon{{Value: "X", Icon: "star", Tone: ToneInfo}}},
				})
				tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
					{Label: "X", Texts: []string{"X"}},
				}})
				tt.Refresh()
				tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
				tt.Layout(tt.Bounds())
				rows := tt.VisibleNodes()
				if len(rows) != 1 {
					t.Fatalf("got %d rows, want 1", len(rows))
				}
				// Walk the tree to find the Label cell for row 0, col 0.
				var foundLabel *Label
				var walk func(Widget)
				walk = func(w Widget) {
					if lbl, ok := w.(*Label); ok {
						if lbl.IconName == "star" && lbl.Text == "" {
							foundLabel = lbl
							return
						}
					}
					for _, ch := range w.Children() {
						walk(ch)
						if foundLabel != nil {
							return
						}
					}
				}
				walk(tt)
				if foundLabel == nil {
					t.Fatal("did not find icon Label cell")
				}
				if foundLabel.TextColor.Token == "" {
					t.Errorf("TextColor.Token = %q, want OnInfoContainer token (zero Color + ToneInfo uses token path)", foundLabel.TextColor.Token)
				}
				// Verify the token resolves to the correct onSoft color.
				resolved := foundLabel.TextColor.Resolve(tok)
				want := tok.OnInfoContainer
				near := func(a, b uint8) bool {
					d := int(a) - int(b)
					return d >= -3 && d <= 3
				}
				if !near(resolved.R, want.R) || !near(resolved.G, want.G) || !near(resolved.B, want.B) {
					t.Errorf("TextColor resolved to %v, want OnInfoContainer %v", resolved, want)
				}
			}

			// ToneSuccess with zero Color should set TextColor.Token to OnSuccessContainer.
			{
				tt := NewTree("vi-success")
				tt.HideRoot = true
				tt.SuppressHierarchy = true
				tt.SetColumns([]TreeColumn{
					{Title: "Kind", ValueIcons: []ValueIcon{{Value: "S", Icon: "check_circle", Tone: ToneSuccess}}},
				})
				tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
					{Label: "S", Texts: []string{"S"}},
				}})
				tt.Refresh()
				tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
				tt.Layout(tt.Bounds())
				rows := tt.VisibleNodes()
				if len(rows) != 1 {
					t.Fatalf("got %d rows, want 1", len(rows))
				}
				var foundLabel *Label
				var walk func(Widget)
				walk = func(w Widget) {
					if lbl, ok := w.(*Label); ok {
						if lbl.IconName == "check_circle" && lbl.Text == "" {
							foundLabel = lbl
							return
						}
					}
					for _, ch := range w.Children() {
						walk(ch)
						if foundLabel != nil {
							return
						}
					}
				}
				walk(tt)
				if foundLabel == nil {
					t.Fatal("did not find icon Label cell")
				}
				if foundLabel.TextColor.Token == "" {
					t.Errorf("TextColor.Token = %q, want OnSuccessContainer token (zero Color + ToneSuccess uses token path)", foundLabel.TextColor.Token)
				}
				resolved := foundLabel.TextColor.Resolve(tok)
				want := tok.OnSuccessContainer
				near := func(a, b uint8) bool {
					d := int(a) - int(b)
					return d >= -3 && d <= 3
				}
				if !near(resolved.R, want.R) || !near(resolved.G, want.G) || !near(resolved.B, want.B) {
					t.Errorf("TextColor resolved to %v, want OnSuccessContainer %v", resolved, want)
				}
			}

			// ToneNeutral with zero Color should keep TextColor zero (column text tone path).
			{
				tt := NewTree("vi-neutral")
				tt.HideRoot = true
				tt.SuppressHierarchy = true
				tt.SetColumns([]TreeColumn{
					{Title: "Kind", ValueIcons: []ValueIcon{{Value: "Y", Icon: "star", Tone: ToneNeutral}}},
				})
				tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
					{Label: "Y", Texts: []string{"Y"}},
				}})
				tt.Refresh()
				tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
				tt.Layout(tt.Bounds())
				rows := tt.VisibleNodes()
				if len(rows) != 1 {
					t.Fatalf("got %d rows, want 1", len(rows))
				}
				var foundLabel *Label
				var walk func(Widget)
				walk = func(w Widget) {
					if lbl, ok := w.(*Label); ok {
						if lbl.IconName == "star" && lbl.Text == "" {
							foundLabel = lbl
							return
						}
					}
					for _, ch := range w.Children() {
						walk(ch)
						if foundLabel != nil {
							return
						}
					}
				}
				walk(tt)
				if foundLabel == nil {
					t.Fatal("did not find icon Label cell")
				}
				if foundLabel.TextColor.Token != "" {
					t.Errorf("TextColor.Token = %q, want empty (ToneNeutral keeps column text tone)", foundLabel.TextColor.Token)
				}
			}

			// Explicit Color wins over Tone.
			{
				tt := NewTree("vi-color-wins")
				tt.HideRoot = true
				tt.SuppressHierarchy = true
				tt.SetColumns([]TreeColumn{
					{Title: "Kind", ValueIcons: []ValueIcon{{Value: "Z", Icon: "star", Tone: ToneInfo, Color: theme.ColorValue{Literal: tok.OnErrorContainer}}}},
				})
				tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
					{Label: "Z", Texts: []string{"Z"}},
				}})
				tt.Refresh()
				tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
				tt.Layout(tt.Bounds())
				rows := tt.VisibleNodes()
				if len(rows) != 1 {
					t.Fatalf("got %d rows, want 1", len(rows))
				}
				var foundLabel *Label
				var walk func(Widget)
				walk = func(w Widget) {
					if lbl, ok := w.(*Label); ok {
						if lbl.IconName == "star" && lbl.Text == "" {
							foundLabel = lbl
							return
						}
					}
					for _, ch := range w.Children() {
						walk(ch)
						if foundLabel != nil {
							return
						}
					}
				}
				walk(tt)
				if foundLabel == nil {
					t.Fatal("did not find icon Label cell")
				}
				resolved := foundLabel.TextColor.Resolve(tok)
				want := tok.OnErrorContainer
				near := func(a, b uint8) bool {
					d := int(a) - int(b)
					return d >= -3 && d <= 3
				}
				if !near(resolved.R, want.R) || !near(resolved.G, want.G) || !near(resolved.B, want.B) {
					t.Errorf("TextColor resolved to %v, want OnErrorContainer (Color wins over Tone)", resolved)
				}
			}
		})
	}
}
