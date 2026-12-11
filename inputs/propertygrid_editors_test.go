package inputs

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/theme"
)

// editorGrid builds a grid over a one-row source, lays it out and records the
// PropertyEdited events the row's editor publishes.
func editorGrid(t *testing.T, row PropertyRow) (*PropertyGrid, *[]PropertyEdited) {
	t.Helper()
	g := NewPropertyGrid("pg")
	g.SetSource(NewPropertySliceSource(row))
	layoutGrid(g)
	edited := new([]PropertyEdited)
	g.SubscribeEdited(func(ev PropertyEdited) { *edited = append(*edited, ev) })
	return g, edited
}

func TestPropertyEditorBool(t *testing.T) {
	freshDispatcher(t)
	g, edited := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "Flag", Type: catalog.FieldBool},
		Value: false,
	})
	box := mustGridWidget[*Checkbox](t, g, "pg-f-val")
	if box.Checked() {
		t.Error("bool editor seeded checked; want unchecked")
	}
	clickGridWidget(t, g, box)
	want := PropertyEdited{Key: "f", Field: "Flag", Value: true}
	if len(*edited) != 1 || (*edited)[0] != want {
		t.Errorf("edited = %+v, want [%+v]", *edited, want)
	}
}

func TestPropertyEditorString(t *testing.T) {
	g, edited := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "Text", Type: catalog.FieldString},
		Value: "hi",
	})
	input := mustGridWidget[*TextInput](t, g, "pg-f-val")
	if got := input.Text(); got != "hi" {
		t.Errorf("seeded text = %q, want hi", got)
	}
	input.SetText("typed")
	want := PropertyEdited{Key: "f", Field: "Text", Value: "typed"}
	if len(*edited) != 1 || (*edited)[0] != want {
		t.Errorf("edited = %+v, want [%+v]", *edited, want)
	}
}

func TestPropertyEditorIntRefusesNonNumbers(t *testing.T) {
	g, edited := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "N", Type: catalog.FieldInt},
		Value: 3,
	})
	input := mustGridWidget[*TextInput](t, g, "pg-f-val")
	if got := input.Text(); got != "3" {
		t.Errorf("seeded text = %q, want 3", got)
	}
	input.SetText("12")
	if len(*edited) != 1 {
		t.Fatalf("edited = %+v, want one publish", *edited)
	}
	if v, ok := (*edited)[0].Value.(int); !ok || v != 12 {
		t.Errorf("published %v (%T), want int 12", (*edited)[0].Value, (*edited)[0].Value)
	}
	input.SetText("x")
	if len(*edited) != 1 {
		t.Errorf("non-number published: %+v", *edited)
	}
}

func TestPropertyEditorDimAcceptsTokenOrPixels(t *testing.T) {
	g, edited := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "Gap", Type: catalog.FieldDim},
		Value: theme.DimValue{Literal: 4},
	})
	input := mustGridWidget[*TextInput](t, g, "pg-f-val")
	if got := input.Text(); got != "4" {
		t.Errorf("seeded text = %q, want 4", got)
	}
	input.SetText("8")
	if len(*edited) != 1 || (*edited)[0].Value != (theme.DimValue{Literal: 8}) {
		t.Errorf("pixels edited = %+v, want DimValue{Literal: 8}", *edited)
	}
	input.SetText("SpacingBase")
	if len(*edited) != 2 || (*edited)[1].Value != (theme.DimValue{Token: theme.DimSpacingBase}) {
		t.Errorf("token edited = %+v, want DimValue{Token: DimSpacingBase}", *edited)
	}
}

func TestPropertyEditorEnumPublishesOptionValue(t *testing.T) {
	fs, ok := catalog.FieldSpecFor("Button", "Variant")
	if !ok {
		t.Fatal("catalog has no Button Variant field")
	}
	if len(fs.Options) < 2 {
		t.Fatalf("Button Variant has %d options, want at least 2", len(fs.Options))
	}
	g, edited := editorGrid(t, PropertyRow{Key: "f", Field: fs, Value: fs.Options[0].Value})
	combo := mustGridWidget[*ComboBox](t, g, "pg-f-val")
	if got := combo.Value(); got != fs.Options[0].Label {
		t.Errorf("seeded value = %q, want %q", got, fs.Options[0].Label)
	}
	combo.commitIndex(1)
	want := PropertyEdited{Key: "f", Field: fs.Name, Value: fs.Options[1].Value}
	if len(*edited) != 1 || (*edited)[0] != want {
		t.Errorf("edited = %+v, want [%+v]", *edited, want)
	}
}

func TestPropertyEditorColour(t *testing.T) {
	cv := theme.LiteralColor(color.RGBA{R: 12, G: 200, B: 40, A: 255})
	g, _ := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "Fill", Type: catalog.FieldColor},
		Value: cv,
	})
	field := mustGridWidget[*ColorField](t, g, "pg-f-val")
	if got := field.ColorValue(); got != cv {
		t.Errorf("colour = %+v, want %+v", got, cv)
	}
}

func TestPropertyEditorIconOffersResolvableNames(t *testing.T) {
	prev := theme.Active()
	withIcons := *theme.Active()
	withIcons.Icons = material.Set
	theme.SetTheme(&withIcons)
	t.Cleanup(func() { theme.SetTheme(prev) })

	g, edited := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "Icon", Type: catalog.FieldIcon},
	})
	combo := mustGridWidget[*ComboBox](t, g, "pg-f-val")
	options := combo.Options()
	if len(options) == 0 || options[0] != propertyIconNone {
		t.Fatalf("icon options = %v, want %s first", options, propertyIconNone)
	}
	resolvable := map[string]bool{}
	for _, name := range theme.Active().Icons.Names() {
		resolvable[name] = true
	}
	for _, opt := range options[1:] {
		if !resolvable[opt] {
			t.Errorf("icon option %q does not resolve", opt)
		}
	}
	combo.commitIndex(0)
	if len(*edited) != 1 {
		t.Fatalf("edited = %+v, want one publish", *edited)
	}
	if v, ok := (*edited)[0].Value.(string); !ok || v != "" {
		t.Errorf("%s published %v (%T), want empty string", propertyIconNone, (*edited)[0].Value, (*edited)[0].Value)
	}
}

func TestPropertyEditorReadOnlyShowsText(t *testing.T) {
	g1, _ := editorGrid(t, PropertyRow{
		Key:      "f",
		Field:    catalog.FieldSpec{Name: "Text", Type: catalog.FieldString},
		Value:    "Save",
		ReadOnly: true,
	})
	label := mustGridWidget[*Label](t, g1, "pg-f-val")
	if label.Text != "Save" {
		t.Errorf("read-only string label = %q, want Save", label.Text)
	}

	g2, _ := editorGrid(t, PropertyRow{
		Key:      "f",
		Field:    catalog.FieldSpec{Name: "Flag", Type: catalog.FieldBool},
		Value:    true,
		ReadOnly: true,
	})
	box := mustGridWidget[*Checkbox](t, g2, "pg-f-val")
	if box.Enabled {
		t.Error("read-only bool checkbox is enabled")
	}
	if !box.Checked() {
		t.Error("read-only bool checkbox does not show its value")
	}
}

func TestPropertyEditorFuncIsText(t *testing.T) {
	g, _ := editorGrid(t, PropertyRow{
		Key:   "f",
		Field: catalog.FieldSpec{Name: "On", Type: catalog.FieldFunc},
	})
	mustGridWidget[*Label](t, g, "pg-f-val")
}

func TestPropertyEditorSecretMasksAndNeverSeeds(t *testing.T) {
	g, edited := editorGrid(t, PropertyRow{
		Key:    "f",
		Field:  catalog.FieldSpec{Name: "Token", Type: catalog.FieldString},
		Value:  "hunter2",
		Secret: true,
		Note:   "(unset)",
	})
	input := mustGridWidget[*TextInput](t, g, "pg-f-val")
	if input.Type != theme.TextInputTypePassword {
		t.Errorf("secret type = %v, want password", input.Type)
	}
	if got := input.Text(); got != "" {
		t.Errorf("secret seeded with %q, want empty", got)
	}
	if got := input.Placeholder(); got != "(unset)" {
		t.Errorf("placeholder = %q, want (unset)", got)
	}
	input.SetText("abc")
	want := PropertyEdited{Key: "f", Field: "Token", Value: "abc"}
	if len(*edited) != 1 || (*edited)[0] != want {
		t.Errorf("edited = %+v, want [%+v]", *edited, want)
	}
	if !input.Masked() {
		t.Error("secret field is not masked")
	}
}

func TestPropertyEditorSecretReadOnlyShowsMask(t *testing.T) {
	fs := catalog.FieldSpec{Name: "Token", Type: catalog.FieldString}

	g1, _ := editorGrid(t, PropertyRow{Key: "f", Field: fs, Value: "hunter2", Secret: true, ReadOnly: true})
	label1 := mustGridWidget[*Label](t, g1, "pg-f-val")
	if label1.Text != propertySecretMask {
		t.Errorf("noteless secret label = %q, want %q", label1.Text, propertySecretMask)
	}
	if strings.Contains(label1.Text, "hunter2") {
		t.Error("secret label shows the value")
	}

	g2, _ := editorGrid(t, PropertyRow{Key: "f", Field: fs, Value: "hunter2", Secret: true, Note: "configured", ReadOnly: true})
	label2 := mustGridWidget[*Label](t, g2, "pg-f-val")
	if label2.Text != "configured" {
		t.Errorf("secret label = %q, want configured", label2.Text)
	}
	if strings.Contains(label2.Text, "hunter2") {
		t.Error("secret label shows the value")
	}
}

func TestPropertyEditorStringListPublishesItems(t *testing.T) {
	fs := catalog.FieldSpec{Name: "Tags", Type: catalog.FieldString, Default: []string{}}

	g, edited := editorGrid(t, PropertyRow{Key: "f", Field: fs, Value: []string{"a", "b"}})
	input := mustGridWidget[*TextInput](t, g, "pg-f-val")
	if got := input.Text(); got != "a, b" {
		t.Errorf("list seed = %q, want a, b", got)
	}
	input.SetText(" a , ,c ")
	if len(*edited) != 1 {
		t.Fatalf("edited = %+v, want one publish", *edited)
	}
	items, ok := (*edited)[0].Value.([]string)
	if !ok || len(items) != 2 || items[0] != "a" || items[1] != "c" {
		t.Errorf("list items = %v (%T), want [a c]", (*edited)[0].Value, (*edited)[0].Value)
	}
	input.SetText("")
	if len(*edited) != 2 {
		t.Fatalf("edited = %+v, want two publishes", *edited)
	}
	items, ok = (*edited)[1].Value.([]string)
	if !ok || items == nil || len(items) != 0 {
		t.Errorf("cleared list = %v (%T), want a non-nil empty []string", (*edited)[1].Value, (*edited)[1].Value)
	}

	g2, _ := editorGrid(t, PropertyRow{Key: "f", Field: fs, Value: []string{"a", "b"}, ReadOnly: true})
	label := mustGridWidget[*Label](t, g2, "pg-f-val")
	if label.Text != "a, b" {
		t.Errorf("read-only list label = %q, want a, b", label.Text)
	}
}

func TestPropertyEditorStringSuggestionsAcceptFreeText(t *testing.T) {
	fs := catalog.FieldSpec{
		Name:  "Widget",
		Type:  catalog.FieldString,
		Options: []catalog.FieldOption{
			{Value: "card1", Label: "card1"},
			{Value: "lbl1", Label: "lbl1"},
		},
	}
	g, edited := editorGrid(t, PropertyRow{Key: "f", Field: fs, Value: "card1"})
	combo := mustGridWidget[*ComboBox](t, g, "pg-f-val")
	if combo.ComboVariant() != ComboFreeSolo {
		t.Errorf("combo variant = %v, want free-solo", combo.ComboVariant())
	}
	if got := combo.Value(); got != "card1" {
		t.Errorf("seeded value = %q, want card1", got)
	}
	if combo.MinWidth != 0 {
		t.Errorf("MinWidth = %d, want 0", combo.MinWidth)
	}
	options := combo.Options()
	if len(options) != 2 || options[0] != "card1" || options[1] != "lbl1" {
		t.Fatalf("options = %v, want [card1 lbl1]", options)
	}
	combo.commitIndex(1)
	if len(*edited) != 1 {
		t.Fatalf("edited = %+v, want one publish", *edited)
	}
	if v, ok := (*edited)[0].Value.(string); !ok || v != "lbl1" {
		t.Errorf("pick published %v, want lbl1", (*edited)[0].Value)
	}
	combo.Trigger().SetText("other")
	combo.refilter()
	combo.acceptEditable()
	if len(*edited) != 2 {
		t.Fatalf("edited = %+v, want two publishes", *edited)
	}
	if v, ok := (*edited)[1].Value.(string); !ok || v != "other" {
		t.Errorf("typed text published %v, want other", (*edited)[1].Value)
	}
}