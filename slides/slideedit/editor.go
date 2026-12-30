package slideedit

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/prompts"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slides"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
)

// Edited is one change to the deck's text: Span of the text before it was
// replaced by Text.
type Edited struct {
	Span   slidescript.Span
	Text   string
	Source string // the whole text after the change
}

// stageMinH is the least height of the stage.
const stageMinH = 90

// Places of a PictureSlot that are not a picture of the slide's text.
const (
	BackgroundPicture = -1 // behind the slide
	NewPicture        = -2 // added at the end of the slide's text
)

// PictureSlot says which picture an author wants to choose.
type PictureSlot struct {
	Slide   int
	Picture int // a picture of the slide's text, BackgroundPicture or NewPicture
}

// DeckField is a setting of the deck that an application keeps beside the
// title, such as its place in a menu.
type DeckField struct {
	Key   string // in the deck's YAML block
	Label string
	Doc   string
}

// DeckEditor edits a SlideScript deck on its slides: a filmstrip to add, reorder
// and delete slides, a stage to move, resize and turn what lies on one and to
// crop its background, an inspector for what is selected, and the text of the
// selection or the slide's speaker notes under the stage.
//
// The document is somebody else's: SetSource shows it, and SubscribeEdited
// reports each change as a replaced range for the owner to apply, with its undo
// and saving. Giving the changed text back through SetSource is no change.
//
// Where it is too narrow for three columns the filmstrip gives way to buttons
// and the inspector goes under the stage.
//
// **invariant:** source is the text last given or reported; only a drag shows
// another one, until it is let go.
// **invariant:** the slide shown and the selection exist in source, or there is
// no slide.
type DeckEditor struct {
	*core.BaseWidget

	edited  core.Publisher[Edited]
	picture core.Publisher[PictureSlot]

	deck          *slides.Deck // for its show and for presenting; not in the tree
	flavor        editors.MarkdownFlavor
	fields        []DeckField
	picks         bool
	locked        bool
	shownReadOnly bool // what the parts were last set up for

	source   string
	index    int
	sel      Selection
	cropping bool
	narrow   bool

	rows    *rowSource
	target  textTarget
	written string // what the text field holds, as it stands in source
	loading bool

	strip     *slides.Filmstrip
	stage     *stage
	addMenu   *inputs.Menu
	steps     *inputs.ComboBox
	grid      *inputs.PropertyGrid
	text      *editors.Editor
	textName  *inputs.Label
	head      *inputs.Label
	position  *inputs.Label
	stepCount int
}

// NewDeckEditor returns an editor without a deck.
func NewDeckEditor(id string) *DeckEditor {
	e := &DeckEditor{BaseWidget: core.NewBaseWidget(id), deck: slides.NewDeck(id + "-shown"), rows: &rowSource{}, stepCount: -1}
	e.SetSelf(e)
	e.deck.SetParent(e)
	e.SetMinSize(240, e.mainMin()+theme.Active().Tokens.Space(inspectorMin))
	e.Build()
	e.wire()
	e.refresh(false)
	return e
}

func (e *DeckEditor) part(name string) core.Widget { return core.FindByID(e, e.ID()+name) }

func (e *DeckEditor) button(name string) *inputs.Button { return e.part(name).(*inputs.Button) }

// wire resolves what Build declared and gives it its behaviour.
func (e *DeckEditor) wire() {
	e.strip = slides.NewFilmstrip(e.ID()+".strip", e.Show())
	e.strip.SetStretch(1, 0)
	e.part(".film").(*inputs.Container).AddChild(e.strip)
	e.stage = newStage(e.ID()+".stage", e)
	e.stage.SetStretch(1, 1)
	e.part(".stage-pane").(*core.BaseWidget).AddChild(e.stage)
	e.steps = e.part(".steps").(*inputs.ComboBox)
	e.grid = e.part(".grid").(*inputs.PropertyGrid)
	e.text = e.part(".text").(*editors.Editor)
	e.textName = e.part(".text-name").(*inputs.Label)
	e.head = e.part(".head").(*inputs.Label)
	e.position = e.part(".position").(*inputs.Label)
	e.addMenu = inputs.NewMenu(e.ID()+".add-menu", nil)

	e.strip.SubscribeSelected(func(i int) { e.show(i, Selection{}) })
	keys := e.strip.OnKeyDown
	e.strip.OnKeyDown = func(k *core.KeyEvent) {
		alt := k.Modifiers&core.ModAlt != 0
		switch {
		case k.Key == core.KeyDelete || k.Key == core.KeyBackspace:
			e.askDeleteSlide()
		case alt && k.Key == core.KeyArrowUp:
			e.moveSlide(-1)
		case alt && k.Key == core.KeyArrowDown:
			e.moveSlide(1)
		default:
			keys(k)
			return
		}
		k.Handled = true
	}
	on := func(name string, fn func()) { e.button(name).SubscribeClicked(fn) }
	on(".deck", func() { e.Select(Selection{Kind: SelectDeck}) })
	on(".up", func() { e.moveSlide(-1) })
	on(".down", func() { e.moveSlide(1) })
	on(".duplicate", e.duplicateSlide)
	on(".delete", e.askDeleteSlide)
	on(".previous", func() { e.SetIndex(e.index - 1) })
	on(".next", func() { e.SetIndex(e.index + 1) })
	on(".add", func() {
		e.addMenu.Items = e.addItems()
		e.addMenu.ShowAnchored(e.button(".add"))
	})
	e.steps.SubscribeChanged(func(ev inputs.ComboChangeEvent) { e.stage.slide.SetStep(stepAt(ev.Index)) })
	e.grid.SetActions([]inputs.PropertyAction{
		{Name: "up", Icon: "arrow_back", Tooltip: "Move left"},
		{Name: "delete", Icon: theme.IconClose, Tooltip: "Remove"},
	})
	e.grid.SetSource(e.rows)
	e.grid.SubscribeEdited(func(ev inputs.PropertyEdited) { e.setValue(string(ev.Key), ev.Value) })
	e.grid.SubscribeActivated(func(ev inputs.PropertyActivated) { e.runCommand(string(ev.Key)) })
	e.grid.SubscribeAction(func(ev inputs.PropertyActionEvent) { e.runAction(string(ev.Key), ev.Action) })
	e.text.SubscribeChanged(e.typed)
}

// ── What a host sets and asks ───────────────────────────────────────────────

// SubscribeEdited calls fn after each change made here.
func (e *DeckEditor) SubscribeEdited(fn func(Edited)) func() { return e.edited.Subscribe(fn) }

// SubscribePictureRequested calls fn when the author wants to choose a picture.
// The host lets them pick or upload one and gives its address to SetPicture.
// Without PicksPictures the buttons that ask are not shown.
func (e *DeckEditor) SubscribePictureRequested(fn func(PictureSlot)) func() {
	return e.picture.Subscribe(fn)
}

// SubscribeLinkFollowed calls fn with the address of a link clicked while the
// deck is presented. On the stage a click selects.
func (e *DeckEditor) SubscribeLinkFollowed(fn func(href string)) func() {
	return e.deck.SubscribeLinkFollowed(fn)
}

// PicksPictures says whether the host answers picture requests.
func (e *DeckEditor) PicksPictures(on bool) {
	e.picks = on
	e.refresh(false)
}

// SetDeckFields adds an application's own settings to those of the deck.
func (e *DeckEditor) SetDeckFields(fields []DeckField) {
	e.fields = fields
	e.refresh(false)
}

// Show is the deck as it is drawn, to share with other widgets.
func (e *DeckEditor) Show() *slides.Show { return e.deck.Show() }

// Deck is the deck's page of slides, which is not shown here: use it to present
// the deck and to give the presentation a Speaker.
func (e *DeckEditor) Deck() *slides.Deck { return e.deck }

// TextEditor edits the text of what is selected, for a host to configure as it
// does its other editors: links, pictures, completion. Its document comes and
// goes with the selection.
func (e *DeckEditor) TextEditor() *editors.Editor { return e.text }

// SetFlavor sets what reads the slides' text and loads their pictures.
func (e *DeckEditor) SetFlavor(fl editors.MarkdownFlavor) {
	e.flavor = fl
	e.deck.SetFlavor(fl)
	e.stage.wholeShow.SetFlavor(fl)
	e.target = textTarget{} // read anew
	e.refresh(false)
}

// SetGround sets what the slides are drawn on, in the filmstrip, on the stage and
// presented; see slides.Ground.
func (e *DeckEditor) SetGround(g slides.Ground) {
	e.Show().SetGround(g)
	e.stage.wholeShow.SetGround(g)
}

// Refresh draws the slides anew, for a picture that has come.
func (e *DeckEditor) Refresh() {
	e.deck.Refresh()
	e.stage.wholeShow.Refresh()
	e.refresh(false)
}

// Source is the deck's text.
func (e *DeckEditor) Source() string { return e.source }

// SetSource shows another text. The slide shown and the selection stay where
// the new text still has them.
func (e *DeckEditor) SetSource(src string) {
	if src == e.source {
		return
	}
	e.source = src
	e.stage.drag = nil
	e.Show().SetSource(src)
	e.refresh(false)
}

// SetEditable says whether the deck may be changed; without it the slides can
// still be looked at.
func (e *DeckEditor) SetEditable(on bool) {
	e.locked = !on
	e.refresh(false)
}

// Editable reports whether the deck may be changed.
func (e *DeckEditor) Editable() bool { return !e.locked }

// Index is the slide shown.
func (e *DeckEditor) Index() int { return e.index }

// SetIndex shows slide i, or the nearest there is.
func (e *DeckEditor) SetIndex(i int) {
	if i = max(0, min(i, e.Show().Len()-1)); i != e.index {
		e.show(i, Selection{})
	}
}

// Selection is what is selected on the slide shown.
func (e *DeckEditor) Selection() Selection { return e.sel }

// Select selects something on the slide shown, or the slide when it has no such
// thing.
func (e *DeckEditor) Select(s Selection) { e.show(e.index, s) }

// SetPicture puts the picture at address into slot, unless the deck may only be
// looked at.
func (e *DeckEditor) SetPicture(slot PictureSlot, address string) {
	src := e.source
	switch slot.Picture {
	case BackgroundPicture:
		src = slidescript.SetSlideConfig(src, slot.Slide, "background", address)
	case NewPicture:
		src, _ = slidescript.InsertImage(src, slot.Slide, "![]("+address+")")
	default:
		src = slidescript.SetImagePath(src, slot.Slide, slot.Picture, address)
	}
	e.commit(src)
}

// Present shows the deck full screen from the slide shown.
func (e *DeckEditor) Present() { e.deck.Present(e.index) }

// readOnly reports whether the deck may only be looked at: SetEditable said so, or the
// access of the widget or of what holds it.
func (e *DeckEditor) readOnly() bool {
	return e.locked || core.EffectiveAccess(e) != core.AccessWrite
}

func (e *DeckEditor) canEdit() bool {
	return !e.readOnly() && e.Show().Err() == nil && e.Show().Len() > 0
}

func (e *DeckEditor) layout() *slidescript.SlideLayout {
	return slidescript.Locate(e.Show().Source()).Slide(e.index)
}

// slide is the slide shown, nil when there is none.
func (e *DeckEditor) slide() *slidescript.Slide {
	if all := e.Show().Deck().Slides; e.index < len(all) {
		return &all[e.index]
	}
	return nil
}

func (e *DeckEditor) crop() *slidescript.Crop {
	if s := e.slide(); s != nil {
		return s.Crop
	}
	return nil
}

// ── Changing the deck ───────────────────────────────────────────────────────

// preview shows a text without reporting it.
func (e *DeckEditor) preview(src string) {
	e.Show().SetSource(src)
	e.stage.sync()
}

// commit makes src the deck's text and reports the change.
func (e *DeckEditor) commit(src string) { e.change(src, false) }

func (e *DeckEditor) change(src string, fromGrid bool) {
	if e.readOnly() {
		return
	}
	old := e.source
	e.source = src
	e.Show().SetSource(src)
	if src != old {
		e.edited.Publish(difference(old, src))
	}
	e.refresh(fromGrid)
}

// difference is the smallest single replacement that makes old into src.
func difference(old, src string) Edited {
	a := 0
	for a < len(old) && a < len(src) && old[a] == src[a] {
		a++
	}
	for a > 0 && (a < len(old) && !utf8.RuneStart(old[a]) || a < len(src) && !utf8.RuneStart(src[a])) {
		a--
	}
	b := 0
	for b < len(old)-a && b < len(src)-a && old[len(old)-1-b] == src[len(src)-1-b] {
		b++
	}
	for b > 0 && !utf8.RuneStart(old[len(old)-b]) {
		b--
	}
	return Edited{Span: slidescript.Span{Start: a, End: len(old) - b}, Text: src[a : len(src)-b], Source: src}
}

func (e *DeckEditor) addItems() []menus.MenuItem {
	overlay := func(k slidescript.Kind) func() {
		return func() {
			src, i := slidescript.InsertElement(e.source, e.index, k)
			if i < 0 {
				return
			}
			e.sel = Selection{Kind: SelectOverlay, Overlay: k, Index: i}
			e.commit(src)
		}
	}
	none := !e.canEdit()
	items := []menus.MenuItem{
		{Label: "Slide", Detail: "After the current one", OnClick: e.addSlide, Disabled: e.readOnly() || e.Show().Err() != nil},
		{Label: "Column", Detail: "A column of text", OnClick: e.addColumn, Disabled: none},
		{Label: "Callout", Detail: "Text floating over the slide", OnClick: overlay(slidescript.KindNode), Disabled: none},
		{Label: "Zoom region", Detail: "Magnifies part of the background", OnClick: overlay(slidescript.KindRegion), Disabled: none},
		{Label: "Spotlight", Detail: "Dims everything else", OnClick: overlay(slidescript.KindSpotlight), Disabled: none},
	}
	if e.picks {
		items = append(items, menus.MenuItem{Label: "Picture…", Detail: "In the slide's text", Disabled: none,
			OnClick: func() { e.picture.Publish(PictureSlot{Slide: e.index, Picture: NewPicture}) }})
	}
	return items
}

func (e *DeckEditor) addSlide() {
	if e.readOnly() || e.Show().Err() != nil {
		return
	}
	at := e.index
	if e.Show().Len() > 0 {
		at++
	}
	src := slidescript.InsertSlide(e.source, e.index)
	e.index, e.sel, e.cropping = at, Selection{}, false
	e.commit(src)
	e.strip.SetSelected(at)
}

func (e *DeckEditor) addColumn() {
	n := 0
	if s := e.slide(); s != nil {
		n = len(s.Columns)
	}
	e.sel = Selection{Kind: SelectText, Text: slidescript.ColumnBodyText, Index: n}
	e.commit(slidescript.InsertColumn(e.source, e.index))
}

func (e *DeckEditor) moveSlide(by int) {
	to := e.index + by
	if !e.canEdit() || to < 0 || to >= e.Show().Len() {
		return
	}
	src := slidescript.MoveSlide(e.source, e.index, to)
	e.index = to
	e.commit(src)
}

func (e *DeckEditor) duplicateSlide() {
	if !e.canEdit() {
		return
	}
	src := slidescript.DuplicateSlide(e.source, e.index)
	e.index++
	e.sel = Selection{}
	e.commit(src)
}

func (e *DeckEditor) askDeleteSlide() {
	if !e.canEdit() || e.Show().Len() < 2 {
		return
	}
	i := e.index
	name := e.Show().Name(i)
	prompts.Confirm(e, fmt.Sprintf("Delete slide %d, “%s”?", i+1, name), "Delete", func() {
		if i < e.Show().Len() && e.Show().Name(i) == name { // still the one asked about
			e.sel = Selection{}
			e.commit(slidescript.DeleteSlide(e.source, i))
		}
	})
}

// deleteSelected removes the overlay, picture or column selected.
func (e *DeckEditor) deleteSelected() {
	if !e.canEdit() {
		return
	}
	s, src := e.sel, e.source
	switch s.Kind {
	case SelectOverlay:
		src = slidescript.DeleteElement(src, e.index, s.Overlay, s.Index)
	case SelectPicture:
		src = slidescript.DeleteImage(src, e.index, s.Index)
	case SelectText:
		if s.Text != slidescript.ColumnBodyText {
			return
		}
		src = slidescript.DeleteColumn(src, e.index, s.Index)
	default:
		return
	}
	if src != e.source {
		e.sel = Selection{}
	}
	e.commit(src)
}

// ── Showing it ──────────────────────────────────────────────────────────────

func (e *DeckEditor) show(i int, s Selection) {
	if i != e.index {
		e.cropping = false
	}
	if s.Kind != SelectSlide {
		e.cropping = false
	}
	e.index, e.sel = i, s
	e.refresh(false)
}

func (e *DeckEditor) setCropping(on bool) {
	e.cropping = on
	e.refresh(false)
}

// refresh brings every part in step with the deck and the selection. After an
// edit in the inspector itself its rows stay, so the field being typed in keeps
// the caret.
func (e *DeckEditor) refresh(fromGrid bool) {
	n := e.Show().Len()
	e.index = max(0, min(e.index, n-1))
	if l := e.layout(); e.sel.Kind != SelectDeck && !e.sel.in(l) {
		e.sel = Selection{}
	}
	if d := e.Show().Slide(e.index); d == nil || !d.HasPicture() {
		e.cropping = false
	}
	e.strip.SetSelected(e.index)
	e.head.SetText(e.headline())
	e.rows.set(e.inspect(), fromGrid)
	e.loadText()
	e.syncSteps()
	e.syncButtons()
	e.stage.sync()
	e.Repaint()
}

func (e *DeckEditor) headline() string {
	switch {
	case e.Show().Err() != nil && e.source != "":
		return "Not a deck"
	case e.sel.Kind == SelectDeck:
		return "Deck"
	case e.Show().Len() == 0:
		return "No slides yet"
	case e.sel.Kind == SelectOverlay:
		return fmt.Sprintf("%s %d", overlayNames[e.sel.Overlay], e.sel.Index+1)
	case e.sel.Kind == SelectPicture:
		return fmt.Sprintf("Picture %d", e.sel.Index+1)
	case e.sel.Kind == SelectText && e.sel.Text == slidescript.ColumnBodyText:
		return fmt.Sprintf("Column %d", e.sel.Index+1)
	case e.sel.Kind == SelectText:
		return "Text"
	}
	return fmt.Sprintf("Slide %d of %d", e.index+1, e.Show().Len())
}

func (e *DeckEditor) syncButtons() {
	e.shownReadOnly = e.readOnly()
	n, can := e.Show().Len(), e.canEdit()
	e.button(".add").SetEnabled(!e.readOnly())
	e.button(".up").SetEnabled(can && e.index > 0)
	e.button(".down").SetEnabled(can && e.index < n-1)
	e.button(".duplicate").SetEnabled(can)
	e.button(".delete").SetEnabled(can && n > 1)
	e.button(".previous").SetEnabled(e.index > 0)
	e.button(".next").SetEnabled(e.index < n-1)
	e.button(".deck").SetChecked(e.sel.Kind == SelectDeck)
	e.position.SetText(fmt.Sprintf("%d / %d", min(e.index+1, n), n))
}

// stepAt is the reveal step the choice at i of the steps stands for: every
// step, then none, then each.
func stepAt(i int) int {
	if i <= 0 {
		return slides.AllSteps
	}
	return i - 1
}

// syncSteps offers the slide's reveal steps, and shows the one of a selected
// callout that is still hidden.
func (e *DeckEditor) syncSteps() {
	last := 0
	if s := e.slide(); s != nil {
		last = s.MaxStep()
	}
	if last != e.stepCount {
		e.stepCount = last
		names := []string{"All steps", "At first"}
		for i := range last {
			names = append(names, fmt.Sprintf("Step %d", i+1))
		}
		e.steps.SetOptions(names)
		e.steps.SetSelected(0, true)
		e.stage.slide.SetStep(slides.AllSteps)
	}
	e.steps.SetVisible(last > 0)
	if s := e.slide(); s != nil && e.sel.callout() && e.sel.Index < len(s.Nodes) {
		if step := s.Nodes[e.sel.Index].Step; step > e.stage.slide.Step() {
			e.steps.SetSelected(step+1, true)
			e.stage.slide.SetStep(step)
		}
	}
}

// ── The text field ──────────────────────────────────────────────────────────

// textTarget is what the text field edits. The zero value is nothing.
type textTarget struct {
	slide  int
	region slidescript.TextRegion // "" for the speaker notes
	index  int
	set    bool
}

func (e *DeckEditor) textFor() (t textTarget, label string) {
	if e.slide() == nil || e.sel.Kind == SelectDeck {
		return t, ""
	}
	t = textTarget{slide: e.index, set: true}
	switch {
	case e.sel.Kind == SelectText:
		t.region, t.index = e.sel.Text, e.sel.Index
		return t, e.headline()
	case e.sel.callout():
		t.region, t.index = slidescript.NodeBodyText, e.sel.Index
		return t, e.headline()
	}
	return t, "Speaker notes"
}

// loadText puts the target's text into the field, unless that is what it holds.
func (e *DeckEditor) loadText() {
	t, label := e.textFor()
	e.textName.SetText(label)
	e.part(".text-pane").Base().SetVisible(t.set)
	e.text.SetEditable(e.canEdit())
	text := ""
	if t.set && t.region == "" {
		text = e.slide().Config.Speaker
	} else if t.set {
		text, _ = slidescript.SlideText(e.source, t.slide, t.region, t.index)
	}
	if t == e.target && strings.TrimSpace(text) == strings.TrimSpace(e.written) {
		return
	}
	e.loading = true
	defer func() { e.loading = false }()
	if t.region == "" {
		e.text.SetFlavor(editors.PlainTextFlavor{})
	} else {
		e.text.SetFlavor(e.flavor)
	}
	e.target, e.written = t, text
	e.text.Reload(strings.TrimRight(text, "\n"))
}

// typed takes over what was typed. A text whose going would take the slide with
// it stays in the deck until there is something else on the slide.
func (e *DeckEditor) typed(text string) {
	if e.loading || !e.target.set || !e.canEdit() {
		return
	}
	text = strings.TrimRight(text, "\n")
	t, src := e.target, ""
	if t.region == "" {
		src = slidescript.SetSpeakerNotes(e.source, t.slide, text)
	} else {
		src = slidescript.SetText(e.source, t.slide, t.region, t.index, text)
	}
	if l := slidescript.Locate(src); l == nil || len(l.Slides) != e.Show().Len() {
		return
	}
	e.written = text
	e.commit(src)
}

// editText puts the caret into the text of what is selected.
func (e *DeckEditor) editText() {
	if e.target.set && e.target.region != "" {
		e.text.AcceptFocus()
	}
}

// ── Layout ──────────────────────────────────────────────────────────────────

// mainMin is the least height of the column with the stage: its bar, the text field,
// and a stage that can still be worked on.
func (e *DeckEditor) mainMin() int {
	return theme.Active().Tokens.Space(barUnits+textUnits) + stageMinH
}

// Layout puts the three columns beside each other, or the inspector under the
// stage where that is too narrow.
func (e *DeckEditor) Layout(b render.Rect) {
	if narrow := core.IsBelow(render.Constraints{MaxW: b.W}, core.BpMd); narrow != e.narrow {
		e.narrow = narrow
		e.arrange()
	}
	if e.shownReadOnly != e.readOnly() {
		e.refresh(false)
	}
	tk := theme.Active().Tokens
	e.SetBounds(b)
	main, panel := e.part(".main"), e.part(".inspector")
	if e.narrow {
		h := min(tk.Space(barUnits+textUnits+2*stageInsetUnits)+b.W*slides.CanvasH/slides.CanvasW, b.H*2/3)
		h = min(max(h, e.mainMin()), b.H)
		main.Layout(render.Rect{X: b.X, Y: b.Y, W: b.W, H: h})
		panel.Layout(render.Rect{X: b.X, Y: b.Y + h, W: b.W, H: b.H - h})
		return
	}
	left := min(tk.Space(stripUnits), b.W)
	right := min(tk.Space(inspectorUnits), b.W-left)
	e.part(".strip-pane").Layout(render.Rect{X: b.X, Y: b.Y, W: left, H: b.H})
	main.Layout(render.Rect{X: b.X + left, Y: b.Y, W: b.W - left - right, H: b.H})
	panel.Layout(render.Rect{X: b.Right() - right, Y: b.Y, W: right, H: b.H})
}

// arrange shows the parts the width has room for.
func (e *DeckEditor) arrange() {
	e.part(".strip-pane").Base().SetVisible(!e.narrow)
	e.part(".pager").Base().SetVisible(e.narrow)
}
