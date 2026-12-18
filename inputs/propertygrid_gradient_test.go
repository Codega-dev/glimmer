package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// gradientCellAdd clicks the editor's "Add stop" button the way the
// editor's own tests drive it: through the button, not the dispatcher.
func gradientCellAdd(t *testing.T, ed *GradientEditor) {
	t.Helper()
	core.FindByID(ed, ed.ID()+"_add").(*Button).TriggerClick()
}

// TestPropertyGridGradientCell pins the FieldGradient value cell: an
// editable row shows a GradientEditor loaded with the row's stops, and
// adding a stop publishes one PropertyEdited carrying a theme.GradientValue
// with one more stop — the stops the edit did not touch keep their token
// binding and exact Opacity, so a transparent fade end stays transparent —
// while a read-only row shows text.
func TestPropertyGridGradientCell(t *testing.T) {
	t.Run("editable row shows the stops and publishes the edit", func(t *testing.T) {
		recipe := theme.GradientValue{
			Angle: 180,
			Stops: []theme.GradientStopValue{
				{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
				{Offset: 1, Color: theme.TokenColor(theme.ColorPrimary)},
			},
		}
		g, edited := editorGrid(t, PropertyRow{
			Key:   "f",
			Field: catalog.FieldSpec{Name: "Fill", Type: catalog.FieldGradient},
			Value: recipe,
		})
		ed := mustGridWidget[*GradientEditor](t, g, "pg-f-val")

		want := recipe.Resolve(theme.Active().Tokens)
		if len(ed.rows) != len(want.Stops) {
			t.Fatalf("editor rows = %d, want %d", len(ed.rows), len(want.Stops))
		}
		for i, r := range ed.rows {
			if r.stop != want.Stops[i] {
				t.Errorf("row %d stop = %+v, want %+v", i, r.stop, want.Stops[i])
			}
		}

		gradientCellAdd(t, ed)
		if len(*edited) != 1 {
			t.Fatalf("add stop published %d events, want 1", len(*edited))
		}
		ev := (*edited)[0]
		if ev.Key != "f" || ev.Field != "Fill" {
			t.Errorf("edited key/field = %v/%q, want f/Fill", ev.Key, ev.Field)
		}
		gv, ok := ev.Value.(theme.GradientValue)
		if !ok {
			t.Fatalf("published %T, want theme.GradientValue", ev.Value)
		}
		if len(gv.Stops) != len(recipe.Stops)+1 {
			t.Fatalf("published %d stops, want %d", len(gv.Stops), len(recipe.Stops)+1)
		}
		if gv.Stops[0].Color != theme.TokenColor(theme.ColorPrimary) ||
			gv.Stops[len(gv.Stops)-1].Color != theme.TokenColor(theme.ColorPrimary) {
			t.Errorf("token-bound Primary stop lost its binding: %+v", gv.Stops)
		}
	})

	t.Run("edge fade keeps the stops it did not touch", func(t *testing.T) {
		fade := theme.GradientValue{
			Angle: 90,
			Stops: []theme.GradientStopValue{
				{Offset: 0, Color: theme.TokenColor(theme.ColorSurface), Opacity: 1},
				{Offset: 1, Color: theme.TokenColor(theme.ColorSurface), Opacity: theme.OpacityTransparent},
			},
		}
		g, edited := editorGrid(t, PropertyRow{
			Key:   "f",
			Field: catalog.FieldSpec{Name: "Fill", Type: catalog.FieldGradient},
			Value: fade,
		})
		ed := mustGridWidget[*GradientEditor](t, g, "pg-f-val")

		gradientCellAdd(t, ed)
		if len(*edited) != 1 {
			t.Fatalf("add stop published %d events, want 1", len(*edited))
		}
		gv, ok := (*edited)[0].Value.(theme.GradientValue)
		if !ok {
			t.Fatalf("published %T, want theme.GradientValue", (*edited)[0].Value)
		}
		if len(gv.Stops) != 3 {
			t.Fatalf("published %d stops, want 3", len(gv.Stops))
		}
		if gv.Stops[0] != fade.Stops[0] || gv.Stops[2] != fade.Stops[1] {
			t.Errorf("fade ends changed: got %+v and %+v, want %+v and %+v",
				gv.Stops[0], gv.Stops[2], fade.Stops[0], fade.Stops[1])
		}
	})

	t.Run("read-only row shows a label", func(t *testing.T) {
		g, _ := editorGrid(t, PropertyRow{
			Key:      "f",
			Field:    catalog.FieldSpec{Name: "Fill", Type: catalog.FieldGradient},
			Value:    theme.GradientValue{Angle: 180},
			ReadOnly: true,
		})
		mustGridWidget[*Label](t, g, "pg-f-val")
	})
}
