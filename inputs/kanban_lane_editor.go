package inputs

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanLaneEditorColumnUnits is a lane editor column's width in Space units:
// room for a title field and three small icon buttons on one row.
const kanbanLaneEditorColumnUnits = 56

// kanbanNewLaneTitle is the title an added lane starts with.
const kanbanNewLaneTitle = "New lane"

// kanbanLaneEditor is Board settings' Lanes tab: it arranges one board's
// lanes at run time — which values each lane collects, the lane order,
// titles, limits, age caps and tones. Every edit applies to the board at
// once (Kanban.editLanes), which saves it when a layout store is installed.
// The title, Done and Esc belong to Board settings (kanbanSettings), which
// also caps the size to the board. Its fixed part is declared in
// kanban_lane_editor.glimmer.go; the lane columns and the value chips mirror
// the board, so sync keeps them by key.
//
// **invariant:** the row holds the pool, then one column per shown lane in
// lane order, then the Add lane button; the pool holds a chip for every
// vocabulary value no lane collects, in vocabulary order, and each lane
// column a chip for every value that lane collects, in its order.
// **invariant:** sync is idempotent and keyed: a column whose lane is still
// shown and a chip whose value is still listed are the same widgets before
// and after, and an input's text is written only when it differs, so a title
// or limit edit never rebuilds the editor or moves focus.
type kanbanLaneEditor struct {
	*Container

	board *Kanban

	row  *Container
	pool *kanbanValueColumn
	add  *Button

	// lanes and chips index the kept columns and chips by lane and value.
	lanes map[data.Key]*kanbanValueColumn
	chips map[data.Key]*kanbanValueChip
}

// newKanbanLaneEditor builds the lane editor <id> bound to board.
func newKanbanLaneEditor(id string, board *Kanban) *kanbanLaneEditor {
	e := &kanbanLaneEditor{
		Container: NewContainer(id),
		board:     board,
		lanes:     map[data.Key]*kanbanValueColumn{},
		chips:     map[data.Key]*kanbanValueChip{},
	}
	e.SetSelf(e)
	e.Build()
	e.wire()
	e.sync()
	return e
}

// part is the id of the editor's named part: <editor>.<name>.
func (e *kanbanLaneEditor) part(name string) string { return e.ID() + "." + name }

// wire makes the receiver Plain (Build's ApplyVariant cannot reach a type
// that embeds a Container, so the editor used to paint as a Filled surface),
// resolves the parts Build declared and subscribes the fixed controls.
func (e *kanbanLaneEditor) wire() {
	e.Container.SetVariant(theme.ContainerPlain)
	e.row = core.FindByID(e, e.part("row")).(*Container)
	e.pool = core.FindByID(e, e.part("pool")).(*kanbanValueColumn)
	e.add = core.FindByID(e, e.part("add")).(*Button)
	e.pool.bind(e, "", true)
	e.add.SubscribeClicked(e.addLane)
}

// sync brings the columns and chips in line with the board's shown lanes and
// vocabulary, keeping every widget whose key is still present.
func (e *kanbanLaneEditor) sync() {
	kb := e.board
	var pool []core.Widget
	type lanePlan struct {
		lc    *kanbanValueColumn
		chips []core.Widget
	}
	targets := map[*kanbanValueChip]core.Widget{}
	for _, v := range kb.values {
		if _, ok := kb.laneOf(v.Key); !ok {
			ch := e.chipFor(v.Key)
			pool = append(pool, ch)
			targets[ch] = e.pool.values
		}
	}
	kids := []core.Widget{e.pool}
	live := map[data.Key]bool{}
	var plans []lanePlan
	for i, col := range kb.columns {
		live[col.Key] = true
		lc := e.lanes[col.Key]
		if lc == nil {
			lc = newKanbanValueColumn(e.part("lane." + string(col.Key)))
			lc.bind(e, col.Key, false)
			e.lanes[col.Key] = lc
		}
		lc.setLane(col, i > 0, i < len(kb.columns)-1)
		var chips []core.Widget
		for _, v := range collectedValues(col) {
			if lane, ok := kb.laneOf(v); ok && lane == col.Key {
				ch := e.chipFor(v)
				chips = append(chips, ch)
				targets[ch] = lc.values
			}
		}
		plans = append(plans, lanePlan{lc, chips})
		kids = append(kids, lc)
	}
	// A chip moving between the pool and a lane (or between lanes) leaves its
	// old container before any SetChildren below, so the move is not read as
	// a discard and unmounted.
	for ch, dst := range targets {
		if p := ch.Parent(); p != nil && !sameWidget(p, dst) {
			if host, ok := p.(interface{ DetachChild(core.Widget) }); ok {
				host.DetachChild(ch)
			}
		}
	}
	// A chip no longer shown in the pool or any lane drops its cache entry;
	// the SetChildren calls below unmount it from its old parent.
	for key, ch := range e.chips {
		if _, ok := targets[ch]; !ok {
			delete(e.chips, key)
		}
	}
	e.pool.setChips(pool)
	e.pool.setPool()
	for _, pl := range plans {
		pl.lc.setChips(pl.chips)
	}
	for key := range e.lanes {
		if !live[key] {
			delete(e.lanes, key)
		}
	}
	kids = append(kids, e.add)
	if !slices.Equal(kids, e.row.Children()) {
		e.row.SetChildren(kids)
	}
}

// chipFor returns value's chip, kept across syncs, its text following the
// value's label.
func (e *kanbanLaneEditor) chipFor(value data.Key) *kanbanValueChip {
	label := e.board.valueLabel(value)
	ch := e.chips[value]
	if ch == nil {
		ch = newKanbanValueChip(e.part("value."+string(value)), label, value)
		e.chips[value] = ch
	} else if ch.Text != label {
		ch.SetText(label)
	}
	return ch
}

// Update arms the columns for a value drag in progress, then runs the base
// update. While dnd.ActivePayload is a value drag, every column that would
// accept the value is armed — all but the one it is in now (its origin);
// otherwise none is. setArmed repaints only on change.
func (e *kanbanLaneEditor) Update() {
	value, dragging := activeKanbanValueDrag()
	e.pool.setArmed(dragging && e.pool.accepts(value))
	for _, col := range e.lanes {
		col.setArmed(dragging && col.accepts(value))
	}
	e.Container.Update()
}

// activeKanbanValueDrag reports the value of the value drag in progress.
func activeKanbanValueDrag() (data.Key, bool) {
	p := dnd.ActivePayload()
	if p == nil || p.Type != KanbanValuePayloadType {
		return "", false
	}
	v, ok := p.Data.(data.Key)
	return v, ok
}

// apply hands cols to the board as an edit (shown at once, saved when a store
// is installed) and re-syncs the editor. The board re-syncs the editor it has
// open too; sync is idempotent, so the second pass changes nothing.
func (e *kanbanLaneEditor) apply(cols []KanbanColumn) {
	e.board.editLanes(cols)
	e.sync()
}

// laneIndex is the index of lane key among the board's shown lanes, or -1.
func (e *kanbanLaneEditor) laneIndex(key data.Key) int {
	for i, col := range e.board.columns {
		if col.Key == key {
			return i
		}
	}
	return -1
}

// editLane applies fn to a copy of the shown lane key and hands the result
// to the board.
func (e *kanbanLaneEditor) editLane(key data.Key, fn func(*KanbanColumn)) {
	i := e.laneIndex(key)
	if i < 0 {
		return
	}
	cols := copyKanbanColumns(e.board.columns)
	fn(&cols[i])
	e.apply(cols)
}

// setTitle renames lane key.
func (e *kanbanLaneEditor) setTitle(key data.Key, title string) {
	e.editLane(key, func(c *KanbanColumn) { c.Title = title })
}

// setLimit sets lane key's WIP limit (0 = no limit).
func (e *kanbanLaneEditor) setLimit(key data.Key, limit int) {
	e.editLane(key, func(c *KanbanColumn) { c.WipLimit = max(0, limit) })
}

// setMaxAge sets lane key's age cap in days (0 = no cap).
func (e *kanbanLaneEditor) setMaxAge(key data.Key, days int) {
	e.editLane(key, func(c *KanbanColumn) { c.MaxAgeDays = max(0, days) })
}

// setTone sets lane key's tone.
func (e *kanbanLaneEditor) setTone(key data.Key, tone Tone) {
	e.editLane(key, func(c *KanbanColumn) { c.Tone = tone })
}

// moveLane moves lane key by delta places (-1 left, +1 right).
func (e *kanbanLaneEditor) moveLane(key data.Key, delta int) {
	i := e.laneIndex(key)
	j := i + delta
	if i < 0 || j < 0 || j >= len(e.board.columns) {
		return
	}
	cols := copyKanbanColumns(e.board.columns)
	cols[i], cols[j] = cols[j], cols[i]
	e.apply(cols)
}

// removeLane drops lane key; its values go back to the pool.
func (e *kanbanLaneEditor) removeLane(key data.Key) {
	i := e.laneIndex(key)
	if i < 0 {
		return
	}
	cols := copyKanbanColumns(e.board.columns)
	e.apply(append(cols[:i], cols[i+1:]...))
}

// addLane appends a lane titled "New lane" with a minted unique key and no
// values.
func (e *kanbanLaneEditor) addLane() {
	cols := copyKanbanColumns(e.board.columns)
	cols = append(cols, KanbanColumn{Key: e.mintLaneKey(), Title: kanbanNewLaneTitle, Values: []data.Key{}})
	e.apply(cols)
}

// mintLaneKey returns a lane key no shown lane uses and no vocabulary value
// holds.
func (e *kanbanLaneEditor) mintLaneKey() data.Key {
	used := map[data.Key]bool{}
	for _, c := range e.board.columns {
		used[c.Key] = true
	}
	for _, v := range e.board.values {
		used[v.Key] = true
	}
	for n := 1; ; n++ {
		if k := data.Key("lane-" + strconv.Itoa(n)); !used[k] {
			return k
		}
	}
}

// moveValue moves value to lane (appended), or off the board when lane is
// "" (the pool). A value already there is left as it is.
func (e *kanbanLaneEditor) moveValue(value, lane data.Key) {
	cur, collected := e.board.laneOf(value)
	if (lane == "" && !collected) || (collected && cur == lane) {
		return
	}
	if lane != "" && e.laneIndex(lane) < 0 {
		return
	}
	cols := copyKanbanColumns(e.board.columns)
	for i := range cols {
		vals := collectedValues(cols[i])
		next := make([]data.Key, 0, len(vals)+1)
		for _, v := range vals {
			if v != value {
				next = append(next, v)
			}
		}
		if cols[i].Key == lane {
			next = append(next, value)
		}
		if cols[i].Values != nil || len(next) != len(vals) || cols[i].Key == lane {
			cols[i].Values = next
		}
	}
	e.apply(cols)
}

// kanbanValueColumn is one column of the lane editor: the pool of values no
// lane collects, or one lane with its title, limit, age cap, tone, move and
// remove controls. Its fixed part is declared in kanban_lane_editor_column.glimmer.go. It is
// the drop target for value chips: a value dropped on a lane is appended to
// it, one dropped on the pool leaves the board.
//
// **invariant:** while a value drag is active the column is armed exactly when
// it would accept the value (it does not hold it now) and hovered exactly
// while that drag is over it; Draw paints the faint ring when armed and the
// solid ring when hovered, and nothing otherwise.
// **invariant:** the pool shows only its name; a lane shows its title field,
// its limit field, its age field only while the board's source is age-scoped,
// its tone picker,
// Remove, Move left unless it is the first lane and Move right unless it is
// the last (hidden, never disabled).
type kanbanValueColumn struct {
	*Container

	editor *kanbanLaneEditor
	// lane is the lane key the column edits; "" for the pool.
	lane   data.Key
	isPool bool
	// syncing is set while setLane writes the inputs, so the writes are not
	// taken for edits.
	syncing bool

	// armed is lit while a value drag this column would accept is under
	// way (kanbanLaneEditor.Update); hovered while that drag is over it.
	armed   bool
	hovered bool

	name   *Label
	title  *TextInput
	left   *Button
	right  *Button
	remove *Button
	limit  *NumberInput
	age    *NumberInput
	tone   *SwatchPicker
	values *Container
}

// kanbanTonePaletteName names the lane editor's tone palette; a picked
// swatch's ref is theme.EncodeColorRef(kanbanTonePaletteName, <tone name>).
const kanbanTonePaletteName = "Lane tone"

// kanbanToneName is tone's swatch name in the lane editor's tone picker,
// shown as the swatch's hover text.
func kanbanToneName(tone Tone) string {
	switch tone {
	case ToneInfo:
		return "Info"
	case ToneSuccess:
		return "Success"
	case ToneWarning:
		return "Warning"
	case ToneError:
		return "Error"
	case TonePrimary:
		return "Primary"
	}
	return "Neutral"
}

// kanbanToneRef is the tone picker's swatch ref for tone.
func kanbanToneRef(tone Tone) string {
	return theme.EncodeColorRef(kanbanTonePaletteName, kanbanToneName(tone))
}

// kanbanTonePalette is the tone picker's one palette: a swatch per lane tone,
// in Tones() order, each showing the tone's solid colour (toneColors) in the
// active theme.
func kanbanTonePalette() theme.Palette {
	tok := theme.Active().Tokens
	pal := theme.Palette{Name: kanbanTonePaletteName}
	for _, tone := range Tones() {
		solid, _, _ := toneColors(tok, tone)
		pal.Swatches = append(pal.Swatches, theme.Swatch{Name: kanbanToneName(tone), Color: solid})
	}
	return pal
}

// kanbanToneForRef reads a tone picker ref back; ok is false for a ref that
// names no lane tone.
func kanbanToneForRef(ref string) (Tone, bool) {
	for _, tone := range Tones() {
		if kanbanToneRef(tone) == ref {
			return tone, true
		}
	}
	return ToneNeutral, false
}

// newKanbanValueColumn builds an unbound column <id>; bind attaches it to an
// editor and a lane.
func newKanbanValueColumn(id string) *kanbanValueColumn {
	c := &kanbanValueColumn{Container: NewContainer(id)}
	c.SetSelf(c)
	c.Build()
	c.wire()
	return c
}

// part is the id of the column's named part: <col>.<name>.
func (c *kanbanValueColumn) part(name string) string { return c.ID() + "." + name }

// wire resolves the parts Build declared, sets the column's tone (a style
// field Build may not assign on its receiver), Move left's icon (runtime
// chrome with no theme constant) and the tone picker's one palette of the
// five lane tones, and attaches the tooltips.
func (c *kanbanValueColumn) wire() {
	c.Fill = theme.TokenColor(theme.ColorSurfaceHigh)
	c.name = core.FindByID(c, c.part("name")).(*Label)
	c.title = core.FindByID(c, c.part("title")).(*TextInput)
	c.left = core.FindByID(c, c.part("left")).(*Button)
	c.left.SetStartIcon("chevron_left")
	c.right = core.FindByID(c, c.part("right")).(*Button)
	c.remove = core.FindByID(c, c.part("remove")).(*Button)
	c.limit = core.FindByID(c, c.part("limit")).(*NumberInput)
	c.age = core.FindByID(c, c.part("age")).(*NumberInput)
	c.tone = core.FindByID(c, c.part("tone")).(*SwatchPicker)
	c.tone.SetPalettes([]theme.Palette{kanbanTonePalette()})
	c.values = core.FindByID(c, c.part("values")).(*Container)
	c.left.SetTooltip("Move left")
	c.right.SetTooltip("Move right")
	c.remove.SetTooltip("Remove lane")
}

// bind attaches the column to editor e as the pool or as lane's column and
// subscribes its controls.
func (c *kanbanValueColumn) bind(e *kanbanLaneEditor, lane data.Key, pool bool) {
	c.editor, c.lane, c.isPool = e, lane, pool
	if pool {
		return
	}
	// A lane with no limit shows a blank field, not "0"; likewise no age cap
	// shows blank, not "0".
	c.limit.Input().SetText("")
	c.age.Input().SetText("")
	c.title.SubscribeChanged(func(s string) {
		if !c.syncing {
			e.setTitle(c.lane, s)
		}
	})
	c.limit.SubscribeChanged(func(v float64) {
		if !c.syncing {
			e.setLimit(c.lane, int(v))
		}
	})
	c.limit.Input().SubscribeChanged(func(s string) {
		if !c.syncing && s == "" {
			e.setLimit(c.lane, 0)
		}
	})
	c.age.SubscribeChanged(func(v float64) {
		if !c.syncing {
			e.setMaxAge(c.lane, int(v))
		}
	})
	c.age.Input().SubscribeChanged(func(s string) {
		if !c.syncing && s == "" {
			e.setMaxAge(c.lane, 0)
		}
	})
	c.tone.SubscribeRefChanged(func(ref string) {
		if tone, ok := kanbanToneForRef(ref); ok && !c.syncing {
			e.setTone(c.lane, tone)
		}
	})
	c.left.SubscribeClicked(func() { e.moveLane(c.lane, -1) })
	c.right.SubscribeClicked(func() { e.moveLane(c.lane, 1) })
	c.remove.SubscribeClicked(func() { e.removeLane(c.lane) })
}

// Measure reports the column at its fixed width, measuring its content at
// that width so the value chips wrap.
func (c *kanbanValueColumn) Measure(cs render.Constraints) render.Size {
	w := theme.Active().Tokens.Space(kanbanLaneEditorColumnUnits)
	cs.MaxW, cs.MinW = w, w
	sz := c.Container.Measure(cs)
	sz.W = w
	return sz
}

// setPool shows the pool's name and nothing else in the header.
func (c *kanbanValueColumn) setPool() {
	if c.name.Text != "Not on the board" {
		c.name.SetText("Not on the board")
	}
	setVisibleIfChanged(c.name, true)
}

// setLane shows col in the header: its title, its limit, its age cap while
// the board's source is age-scoped, its tone selected in the tone picker
// (without firing an edit), and Move left and Move right only where they can
// act.
func (c *kanbanValueColumn) setLane(col KanbanColumn, canLeft, canRight bool) {
	c.syncing = true
	defer func() { c.syncing = false }()
	setVisibleIfChanged(c.title, true)
	setVisibleIfChanged(c.limit, true)
	showAge := c.editor != nil && c.editor.board != nil && c.editor.board.LaneAgeAvailable()
	setVisibleIfChanged(c.age, showAge)
	setVisibleIfChanged(c.tone, true)
	if ref := kanbanToneRef(col.Tone); c.tone.SelectedRef() != ref {
		c.tone.SetSelectedRef(ref)
	}
	setVisibleIfChanged(c.remove, true)
	setVisibleIfChanged(c.left, canLeft)
	setVisibleIfChanged(c.right, canRight)
	if c.title.Text() != col.Title {
		c.title.SetText(col.Title)
	}
	if limitFieldValue(c.limit.Input().Text()) != col.WipLimit {
		c.limit.SetValue(float64(col.WipLimit))
		if col.WipLimit == 0 {
			c.limit.Input().SetText("")
		}
	}
	if showAge && limitFieldValue(c.age.Input().Text()) != col.MaxAgeDays {
		c.age.SetValue(float64(col.MaxAgeDays))
		if col.MaxAgeDays == 0 {
			c.age.Input().SetText("")
		}
	}
}

// limitFieldValue reads a limit field's text: blank, or anything that is not
// a whole number, is 0 (no limit).
func limitFieldValue(text string) int {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// setChips makes chips the column's values, in order.
func (c *kanbanValueColumn) setChips(chips []core.Widget) {
	if !slices.Equal(chips, c.values.Children()) {
		c.values.SetChildren(chips)
	}
}

// KanbanValuePayloadType is the drag payload MIME for a value chip dragged in
// the lane editor. Its Data is the value's data.Key.
const KanbanValuePayloadType = "application/x-glimmer-kanban-value"

// Compile-time proof the value chip is a drag source and the editor column a
// drop target.
var (
	_ dnd.DragSource = (*kanbanValueChip)(nil)
	_ dnd.DropTarget = (*kanbanValueColumn)(nil)
)

// kanbanValueChip is one value in the lane editor: a small chip showing the
// value's label that drags the value (KanbanValuePayloadType).
//
// **invariant:** value is the vocabulary key the chip stands for, fixed for
// the chip's life.
type kanbanValueChip struct {
	*Chip
	value data.Key
}

// newKanbanValueChip builds the chip <id> for value, labelled label.
func newKanbanValueChip(id, label string, value data.Key) *kanbanValueChip {
	ch := &kanbanValueChip{Chip: NewChip(id, label), value: value}
	ch.SetSelf(ch)
	ch.SetChipSize(ChipSizeSmall)
	// The column is a SurfaceHigh surface; the chip takes the Surface tone
	// so it reads against it, as a lane's count chip does.
	ch.Fill = theme.TokenColor(theme.ColorSurface)
	return ch
}

// StartDrag implements dnd.DragSource: a press on the chip drags its value.
// Nil ghost: the controller falls back to the chip's cached image.
func (ch *kanbanValueChip) StartDrag(render.Point) *dnd.Payload {
	return &dnd.Payload{Type: KanbanValuePayloadType, Data: ch.value}
}

// holds reports whether value is in this column now: collected by its lane,
// or, for the pool, collected by no lane.
func (c *kanbanValueColumn) holds(value data.Key) bool {
	lane, ok := c.editor.board.laneOf(value)
	if c.isPool {
		return !ok
	}
	return ok && lane == c.lane
}

// accepts reports whether a drop of value here would change anything.
func (c *kanbanValueColumn) accepts(value data.Key) bool {
	return c.editor != nil && !c.holds(value)
}

// setArmed flips the faint ring, repainting only on change.
func (c *kanbanValueColumn) setArmed(armed bool) {
	if c.armed == armed {
		return
	}
	c.armed = armed
	c.Repaint()
}

// setHovered flips the solid ring, repainting only on change.
func (c *kanbanValueColumn) setHovered(hovered bool) {
	if c.hovered == hovered {
		return
	}
	c.hovered = hovered
	c.Repaint()
}

// dragValue reads the value a drag event carries.
func dragValue(payloadType string, payload any) (data.Key, bool) {
	if payloadType != KanbanValuePayloadType {
		return "", false
	}
	v, ok := payload.(data.Key)
	return v, ok
}

// AcceptedTypes implements dnd.DropTarget: value payloads only.
func (c *kanbanValueColumn) AcceptedTypes() []string { return []string{KanbanValuePayloadType} }

// OnDragEnter implements dnd.DropTarget: lights the solid ring when the value
// would move here.
func (c *kanbanValueColumn) OnDragEnter(ev *core.DragEvent) {
	v, ok := dragValue(ev.PayloadType, ev.Payload)
	c.setHovered(ok && c.accepts(v))
}

// OnDragOver implements dnd.DropTarget: accepts a value this column does not
// hold yet.
func (c *kanbanValueColumn) OnDragOver(ev *core.DragEvent) {
	if v, ok := dragValue(ev.PayloadType, ev.Payload); ok && c.accepts(v) {
		ev.Accept = true
	}
}

// OnDragLeave implements dnd.DropTarget: drops the solid ring.
func (c *kanbanValueColumn) OnDragLeave(*core.DragEvent) { c.setHovered(false) }

// OnDrop implements dnd.DropTarget: moves the value here (appended to a
// lane, or off the board for the pool).
func (c *kanbanValueColumn) OnDrop(ev *core.DropEvent) bool {
	c.setHovered(false)
	v, ok := dragValue(ev.PayloadType, ev.Payload)
	if !ok || !c.accepts(v) {
		return false
	}
	c.editor.moveValue(v, c.lane)
	ev.Handled = true
	return true
}

// Armed reports whether the faint drop ring is lit; a test seam.
func (c *kanbanValueColumn) Armed() bool { return c.armed }

// Hovered reports whether the solid drop ring is lit; a test seam.
func (c *kanbanValueColumn) Hovered() bool { return c.hovered }

// Draw paints the column, then the drop ring while a value drag would land
// here: solid while hovered, faint while merely armed.
func (c *kanbanValueColumn) Draw(s canvas.Surface) {
	c.Container.Draw(s)
	if c.hovered || c.armed {
		dnd.DrawDropRing(s, c, c.Bounds(), c.hovered)
	}
}
