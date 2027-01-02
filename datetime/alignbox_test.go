package datetime

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestDatetimeFieldsReportAlignInsets(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	builders := []struct {
		name  string
		build func() core.Widget
	}{
		{"DateField", func() core.Widget { f := NewDateField("d"); f.SetLabel("Due"); return f }},
		{"TimeField", func() core.Widget { f := NewTimeField("t"); f.SetLabel("At"); return f }},
		{"DateTimeField", func() core.Widget { f := NewDateTimeField("dt"); f.SetLabel("When"); return f }},
	}
	for _, tc := range builders {
		t.Run(tc.name, func(t *testing.T) {
			field := tc.build()
			ab, ok := field.(core.AlignBoxer)
			if !ok {
				t.Fatalf("%s does not implement AlignBoxer", tc.name)
			}
			top, bottom := ab.AlignInsets(260)
			if top+bottom <= 0 {
				t.Fatalf("%s labelled insets = %d,%d, want non-zero", tc.name, top, bottom)
			}
			btn := inputs.NewButton("btn", "Go")
			root := core.NewBaseWidget("row")
			hl := layout.NewHorizontalLayout(8)
			hl.CrossAlign = core.AlignStretch
			root.SetLayout(hl)
			root.AddChild(field)
			root.AddChild(btn)
			h := root.Measure(render.Constraints{MaxW: 340}).H
			root.Layout(render.Rect{X: 0, Y: 0, W: 340, H: h})
			b := field.Bounds()
			top, bottom = ab.AlignInsets(b.W)
			boxH := b.H - top - bottom
			if boxH <= 0 {
				t.Fatalf("%s: box height %d <= 0 from bounds %v insets %d,%d", tc.name, boxH, b, top, bottom)
			}
			fc := float64(b.Y+top) + float64(boxH)/2
			bb := btn.Bounds()
			bc := float64(bb.Y) + float64(bb.H)/2
			if d := math.Abs(fc - bc); d > 1 {
				t.Fatalf("%s: button centre %.1f, field box centre %.1f (diff %.1f)", tc.name, bc, fc, d)
			}
		})
	}
}
