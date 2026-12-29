package slideedit

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/slides"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
)

// backgroundColors are offered beside a picture's address.
var backgroundColors = []string{"#ffffff", "#f8f9fa", "#0d1117", "#1f2937", "#0b3d91", "#134e4a", "#7c2d12", "#4c1d95"}

// rowSource serves the inspector's rows as they are now. It says so only when
// the inspector must build them anew.
//
// **invariant:** rows is what the deck and the selection give, and a row's key
// says what kind of field it is.
type rowSource struct {
	rows    []inputs.PropertyRow
	changes core.Publisher[data.Change[inputs.PropertyRow]]
}

func (s *rowSource) Changes() *core.Publisher[data.Change[inputs.PropertyRow]] { return &s.changes }

func (s *rowSource) Page(_ data.Key, offset, limit int, done func(data.Page[inputs.PropertyRow], error)) {
	from := min(max(0, offset), len(s.rows))
	to := len(s.rows)
	if limit > 0 {
		to = min(to, from+limit)
	}
	done(data.Page[inputs.PropertyRow]{Items: s.rows[from:to], Total: len(s.rows)}, nil)
}

// set changes the rows. typing leaves the fields alone while only values
// changed.
func (s *rowSource) set(rows []inputs.PropertyRow, typing bool) {
	same := len(rows) == len(s.rows)
	for i := 0; same && i < len(rows); i++ {
		a, b := rows[i], s.rows[i]
		same = a.Key == b.Key && a.Kind == b.Kind && a.Label == b.Label && a.Note == b.Note && a.ReadOnly == b.ReadOnly &&
			slices.Equal(a.Actions, b.Actions) && (typing || a.Value == b.Value)
	}
	s.rows = rows
	if !same {
		s.changes.Publish(data.Change[inputs.PropertyRow]{Kind: data.ChangeReload})
	}
}

// ── Rows ────────────────────────────────────────────────────────────────────

func section(name string) inputs.PropertyRow {
	return inputs.PropertyRow{Key: data.Key("section/" + name), Kind: inputs.PropertySection, Label: name}
}

func field(key, label string, t catalog.FieldType, value any, doc string) inputs.PropertyRow {
	return inputs.PropertyRow{Key: data.Key(key), Value: value,
		Field: catalog.FieldSpec{Name: key, Label: label, Type: t, Default: value, Doc: doc}}
}

func textRow(key, label, value, doc string) inputs.PropertyRow {
	return field(key, label, catalog.FieldString, value, doc)
}

// percentRow is a fraction shown as a percentage.
func percentRow(key, label string, v float64) inputs.PropertyRow {
	return field(key, label+" %", catalog.FieldFloat, math.Round(v*1000)/10, "")
}

func choiceRow(key, label, value string, choices ...string) inputs.PropertyRow {
	r := field(key, label, catalog.FieldEnum, value, "")
	for _, c := range choices {
		r.Field.Options = append(r.Field.Options, catalog.FieldOption{Value: c, Label: strings.ToUpper(c[:1]) + c[1:]})
	}
	return r
}

func command(key, label, text string, actions ...string) inputs.PropertyRow {
	return inputs.PropertyRow{Key: data.Key(key), Kind: inputs.PropertyCommand, Label: label, Note: text, Actions: actions}
}

func note(key, label, text string) inputs.PropertyRow {
	return inputs.PropertyRow{Key: data.Key(key), Kind: inputs.PropertyNote, Label: label, Note: text}
}

// inspect is the rows for what is selected.
func (e *DeckEditor) inspect() []inputs.PropertyRow {
	var rows []inputs.PropertyRow
	switch {
	case e.Show().Err() != nil:
		if e.source != "" {
			rows = append(rows, note("broken", "Text", "It must start with the deck's settings between two lines of ---"))
		}
	case e.sel.Kind == SelectDeck:
		rows = e.deckRows()
	case e.slide() == nil:
	case e.sel.Kind == SelectOverlay:
		rows = e.overlayRows()
	case e.sel.Kind == SelectPicture:
		rows = e.pictureRows()
	case e.sel.Kind == SelectText:
		rows = e.textRows()
	default:
		rows = e.slideRows()
	}
	if e.readOnly() {
		kept := rows[:0]
		for _, r := range rows {
			if r.ReadOnly = true; r.Kind == inputs.PropertyCommand && !strings.HasPrefix(string(r.Key), "select/") {
				continue
			}
			r.Actions = nil
			kept = append(kept, r)
		}
		rows = kept
	}
	return rows
}

func (e *DeckEditor) deckRows() []inputs.PropertyRow {
	c := e.Show().Deck().Config
	rows := []inputs.PropertyRow{
		textRow("deck/title", "Title", c.Title, "The deck's name in menus and in search"),
		textRow("deck/description", "Description", c.Description, "One line on what the deck is about"),
		textRow("deck/lang", "Language", c.Lang, "The language of the text, such as en"),
	}
	for _, f := range e.fields {
		rows = append(rows, textRow("deck/"+f.Key, f.Label, slidescript.DeckValue(e.source, f.Key), f.Doc))
	}
	rows = append(rows, section("Crop of every background"))
	return append(rows, cropRows("deckcrop/", slidescript.ResolveCrop(c.Crop, ""))...)
}

func cropRows(prefix string, c *slidescript.Crop) []inputs.PropertyRow {
	if c == nil {
		c = &slidescript.Crop{}
	}
	return []inputs.PropertyRow{percentRow(prefix+"top", "Top", c.Top), percentRow(prefix+"right", "Right", c.Right),
		percentRow(prefix+"bottom", "Bottom", c.Bottom), percentRow(prefix+"left", "Left", c.Left)}
}

func (e *DeckEditor) slideRows() []inputs.PropertyRow {
	s, l := e.slide(), e.layout()
	c := s.Config
	rows := []inputs.PropertyRow{textRow("slide/title", "Name", c.Title, "What the slide is called in lists. It is not drawn on the slide.")}
	if !strings.HasPrefix(strings.TrimSpace(s.Lead), "#") {
		rows = append(rows, command("heading", "Heading", "Add"))
	}
	align, valign := c.Align, c.Valign
	if align == "" {
		align = "left"
	}
	switch valign {
	case "":
		valign = "top"
	case "center":
		valign = "middle"
	}
	rows = append(rows, section("Layout"), choiceRow("slide/align", "Across", align, "left", "center", "right"),
		choiceRow("slide/valign", "Down", valign, "top", "middle", "bottom"), section("Background"))
	bg := textRow("slide/background", "Picture", c.Background, "The address of a picture, or a colour such as #0b3d91")
	for _, v := range backgroundColors {
		bg.Field.Options = append(bg.Field.Options, catalog.FieldOption{Value: v, Label: v})
	}
	rows = append(rows, bg)
	if c.Background == "" || slidescript.IsColor(c.Background) {
		v, _ := diagram.ParseColor(c.Background)
		rows = append(rows, field("color", "Colour", catalog.FieldColor, theme.ColorValue{Literal: v.Resolve(theme.Active().Tokens)}, ""))
	}
	if e.picks {
		rows = append(rows, command("pick/background", "", "Choose…"))
	}
	if d := e.Show().Slide(e.index); d != nil && d.HasPicture() {
		text := "On the slide"
		if e.cropping {
			text = "Done"
		}
		rows = append(rows, section("Crop"), command("crop", "Crop", text))
		rows = append(rows, cropRows("crop/", s.Crop)...)
		rows = append(rows, command("cropall", "All slides", "Crop alike"))
		if s.Crop != nil {
			rows = append(rows, command("cropnone", "This slide", "No crop"))
		}
	}
	rows = append(rows, section("Columns"))
	for i, col := range s.Columns {
		name := col.Heading
		if name == "" {
			name = "No heading"
		}
		actions := []string{"delete"}
		if i > 0 {
			actions = append(actions, "up")
		}
		rows = append(rows, command(fmt.Sprint("select/column/", i), fmt.Sprint(i+1), name, actions...))
	}
	rows = append(rows, command("column", "", "Add"))
	if len(l.Images) > 0 {
		rows = append(rows, section("Pictures"))
	}
	for _, img := range l.Images {
		name := img.Alt
		if name == "" {
			name = img.Path
		}
		rows = append(rows, command(fmt.Sprint("select/picture/", img.Index), fmt.Sprint(img.Index+1), name, "delete"))
	}
	if len(l.Elements) > 0 {
		rows = append(rows, section("Overlays"))
	}
	for _, el := range l.Elements {
		rows = append(rows, command(fmt.Sprintf("select/%s/%d", el.Kind, el.Index), "", fmt.Sprintf("%s %d", overlayNames[el.Kind], el.Index+1), "delete"))
	}
	return rows
}

func (e *DeckEditor) textRows() []inputs.PropertyRow {
	if e.sel.Text != slidescript.ColumnBodyText {
		return []inputs.PropertyRow{note("text", "Text", "Edit it under the slide")}
	}
	c := e.slide().Columns[e.sel.Index]
	level := c.Level
	if level == 0 {
		level = slidescript.DefaultColumnLevel
	}
	r := choiceRow("column/level", "Size", fmt.Sprint("H", level), "H1", "H2", "H3", "H4")
	return []inputs.PropertyRow{textRow("column/heading", "Heading", c.Heading, "Leave it empty for a column without one"), r,
		command("delete", "", "Delete")}
}

func (e *DeckEditor) pictureRows() []inputs.PropertyRow {
	img := e.layout().Image(e.sel.Index)
	rows := []inputs.PropertyRow{
		textRow("picture/path", "Address", img.Path, ""),
		textRow("picture/alt", "Description", img.Alt, "For readers who cannot see it"),
		field("picture/width", "Width px", catalog.FieldInt, img.Width, "0 is the picture's own size"),
	}
	if e.picks {
		rows = append(rows, command("pick/picture", "", "Choose…"))
	}
	return append(rows, command("delete", "", "Remove"))
}

func (e *DeckEditor) overlayRows() []inputs.PropertyRow {
	s, i := e.slide(), e.sel.Index
	turn := func(o slides.Overlay) inputs.PropertyRow {
		return field("over/rotate", "Turned °", catalog.FieldFloat, math.Round(math.Remainder(o.Angle*180/math.Pi, 360)*10)/10+0, "")
	}
	o, _ := e.stage.selected()
	d := e.Show().Slide(e.index)
	at := d.Written(o.Kind, o.Box)
	rows := []inputs.PropertyRow{percentRow("over/x", "Left", at.X), percentRow("over/y", "Top", at.Y)}
	switch e.sel.Overlay {
	case slidescript.KindNode:
		n := s.Nodes[i]
		align := n.Align
		if align == "" {
			align = "left"
		}
		rows = append(rows, percentRow("over/width", "Width", at.W), turn(o),
			choiceRow("over/align", "Align", align, "left", "center", "right"),
			field("over/step", "Step", catalog.FieldInt, n.Step, "0 shows it with the slide. 1 and up come one key at a time in a presentation."))
	case slidescript.KindRegion:
		grow, err := strconv.ParseFloat(s.Regions[i].Grow, 64)
		if err != nil {
			grow = 1
		}
		rows = append(rows, percentRow("over/w", "Width", at.W), percentRow("over/h", "Height", at.H), turn(o),
			field("over/grow", "Zoom", catalog.FieldFloat, grow, "How much larger the part of the picture is drawn"))
	case slidescript.KindSpotlight:
		shape := s.Spotlights[i].Shape
		if shape == "" {
			shape = "rect"
		}
		rows = append(rows, percentRow("over/w", "Width", at.W), percentRow("over/h", "Height", at.H), turn(o),
			choiceRow("over/shape", "Shape", shape, "rect", "circle"))
	}
	return append(rows, command("delete", "", "Delete"))
}

// ── What the rows do ────────────────────────────────────────────────────────

// setValue writes a value changed in the inspector into the deck.
func (e *DeckEditor) setValue(key string, value any) {
	if e.readOnly() {
		return
	}
	group, name, _ := strings.Cut(key, "/")
	src, i, n := e.source, e.index, e.sel.Index
	text := fmt.Sprint(value)
	number, _ := value.(float64)
	switch group {
	case "deck":
		src = slidescript.SetDeckKey(src, name, text)
	case "deckcrop":
		c := slidescript.ResolveCrop(e.Show().Deck().Config.Crop, "").With(name, number/100)
		src = slidescript.SetDeckKey(src, "crop", slidescript.FormatCrop(c))
	case "crop":
		src = slidescript.SetSlideCrop(src, i, e.crop().With(name, number/100))
	case "slide":
		if text == "left" && name == "align" || text == "top" && name == "valign" {
			text = "" // what a slide has without saying so
		}
		src = slidescript.SetSlideConfig(src, i, name, text)
	case "color":
		v, _ := value.(theme.ColorValue)
		c := v.Resolve(theme.Active().Tokens)
		if c == (color.RGBA{}) {
			text = ""
		} else {
			text = theme.FormatHexColor(c)
		}
		src = slidescript.SetSlideConfig(src, i, "background", text)
	case "column":
		if name == "heading" {
			src = slidescript.SetColumnHeading(src, i, n, text)
		} else if level, err := strconv.Atoi(strings.TrimPrefix(text, "H")); err == nil {
			src = slidescript.SetColumnHeadingLevel(src, i, n, level)
		}
	case "picture":
		switch name {
		case "path":
			src = slidescript.SetImagePath(src, i, n, text)
		case "alt":
			src = slidescript.SetImageAlt(src, i, n, text)
		case "width":
			w, _ := value.(int)
			src = slidescript.SetImageWidth(src, i, n, max(0, w))
		}
	case "over":
		switch name {
		case "x", "y", "w", "h", "width":
			text = percent(number / 100)
		case "rotate":
			text = strconv.FormatFloat(number, 'f', -1, 64) + "deg"
		case "grow":
			if number < minZoom {
				return
			}
		case "step":
			if step, _ := value.(int); step < 0 {
				return
			}
		}
		src = slidescript.SetElementAttrs(src, i, e.sel.Overlay, n, slidescript.AttrPatch{Key: name, Value: text})
	}
	e.change(src, true)
}

// minZoom is the least a zoom region may enlarge.
const minZoom = 0.1

// runCommand does what a button in the inspector says.
func (e *DeckEditor) runCommand(key string) {
	if what, ok := strings.CutPrefix(key, "select/"); ok {
		e.Select(selectionNamed(what))
		return
	}
	if !e.canEdit() {
		return
	}
	switch key {
	case "heading":
		src := slidescript.InsertSlideHeading(e.source, e.index, e.slide().Config.Title)
		e.sel = Selection{Kind: SelectText, Text: slidescript.LeadText}
		e.commit(src)
	case "column":
		e.addColumn()
	case "delete":
		e.deleteSelected()
	case "crop":
		e.setCropping(!e.cropping)
	case "cropall":
		e.commit(slidescript.ApplyCropToDeck(e.source, e.index, e.crop()))
	case "cropnone":
		e.commit(slidescript.SetSlideCrop(e.source, e.index, nil))
	case "pick/background":
		e.picture.Publish(PictureSlot{Slide: e.index, Picture: BackgroundPicture})
	case "pick/picture":
		e.picture.Publish(PictureSlot{Slide: e.index, Picture: e.sel.Index})
	}
}

// selectionNamed reads the end of a select/… key: a kind and an index.
func selectionNamed(what string) Selection {
	kind, at, _ := strings.Cut(what, "/")
	i, _ := strconv.Atoi(at)
	switch kind {
	case "column":
		return Selection{Kind: SelectText, Text: slidescript.ColumnBodyText, Index: i}
	case "picture":
		return Selection{Kind: SelectPicture, Index: i}
	}
	return Selection{Kind: SelectOverlay, Overlay: slidescript.Kind(kind), Index: i}
}

// runAction moves or removes one thing of the slide's lists.
func (e *DeckEditor) runAction(key, action string) {
	what, ok := strings.CutPrefix(key, "select/")
	if !ok || !e.canEdit() {
		return
	}
	s := selectionNamed(what)
	switch action {
	case "up":
		e.commit(slidescript.MoveColumn(e.source, e.index, s.Index, s.Index-1))
	case "delete":
		e.sel = s
		e.deleteSelected()
		e.Select(Selection{})
	}
}
