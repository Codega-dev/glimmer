package inputs

import (
	"image/color"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func childIDs(w core.Widget) []string {
	var out []string
	for _, c := range w.Children() {
		out = append(out, c.Base().ID())
	}
	return out
}

func wantIDs(t *testing.T, what string, w core.Widget, want ...string) {
	t.Helper()
	if got := childIDs(w); !reflect.DeepEqual(got, want) {
		t.Errorf("%s children = %v, want %v", what, got, want)
	}
}

// chat_session.glimmer.go: the banner over the Chat, the banner hidden, and a
// hidden banner takes neither space nor the Space(2) gap.
func TestChatSession_BuildDeclaresBannerOverChat(t *testing.T) {
	installChatTheme(t)
	s := newChatSession("s", nil, nil)
	wantIDs(t, "session", s, "s.error", "s.body")
	if s.alert.IsVisible() {
		t.Error("banner starts visible, want hidden")
	}
	const w, h = 600, 400
	s.Layout(render.Rect{W: w, H: h})
	if got := s.chat.Bounds(); got.Y != 0 || got.H != h {
		t.Errorf("chat with no banner = %v, want the whole session (no gap)", got)
	}
	if b := s.alert.Bounds(); b.W != 0 || b.H != 0 {
		t.Errorf("hidden banner bounds = %v, want zero", b)
	}

	s.showError("boom")
	ab, cb := s.alert.Bounds(), s.chat.Bounds()
	if ab.H <= 0 {
		t.Fatalf("banner showing a message has H = %d", ab.H)
	}
	if gap := theme.Active().Tokens.Space(2); cb.Y != ab.Y+ab.H+gap || cb.Y+cb.H != h {
		t.Errorf("chat %v under banner %v: want a Space(2) = %d gap and the rest of the height", cb, ab, gap)
	}
	s.clearError()
	if got := s.chat.Bounds(); got.Y != 0 || got.H != h {
		t.Errorf("chat after clearError = %v, want the whole session again", got)
	}
}

// chat.glimmer.go: the Chat holds the transcript and the dock; the dock holds
// the drawer's wrapper and the composer; the wrapper holds the panel; the
// composer holds the strip, the input and the bar; the bar holds plus,
// options, spacer, compact, busy, stop and send, in that order.
func TestChat_BuildDeclaresTheTree(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	wantIDs(t, "chat", c, "c.transcript", "c.dock")
	wantIDs(t, "dock", c.dock, "c.accessory-slot", "c.composer")
	wantIDs(t, "slot", c.accessorySlot, "c.accessory-slot.panel")
	wantIDs(t, "composer", c.composerBox, "c.composer.attachments", "c.composer.input", "c.composer.bar")
	wantIDs(t, "bar", core.FindByID(c, "c.composer.bar"), "c.composer.plus", "c.composer.options",
		"c.composer.spacer", "c.composer.bar.accessory", "c.composer.compact", "c.composer.busy", "c.composer.stop", "c.composer.send")
	if core.FindByID(c, "c.composer.row") != nil {
		t.Error("c.composer.row still exists")
	}
	if c.composerBox.Variant() != theme.ContainerOutlined || c.composerBox.Shape() != render.Soft {
		t.Errorf("composer variant %v shape %v, want Outlined and Soft", c.composerBox.Variant(), c.composerBox.Shape())
	}
	sp := theme.Active().Tokens.Space(2)
	if got := c.composerBox.EffectivePadding(); got != (render.Box{Left: sp, Top: sp, Right: sp, Bottom: sp}) {
		t.Errorf("composer padding = %+v, want Space(2) = %d on every side", got, sp)
	}
	if c.input.Variant() != theme.TextInputBare {
		t.Errorf("input variant = %v, want Bare", c.input.Variant())
	}
	if vl, ok := c.dock.LayoutEngine().(*layout.VerticalLayout); !ok || vl.Spacing != 0 {
		t.Errorf("dock layout = %#v, want a zero-gap vertical stack", c.dock.LayoutEngine())
	}
}

// The optional parts start hidden, and a hidden part has zero bounds and
// costs no gap: the idle composer is padding, input, one gap, bar, padding.
func TestChatComposer_HiddenAtStartCostNothing(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	hidden := []core.Widget{c.strip, c.optBar, c.composerBarAccessorySlot, c.compactBtn, c.spinner, c.stopBtn, c.accessorySlot}
	for _, w := range hidden {
		if w.Base().IsVisible() {
			t.Errorf("%s starts visible, want hidden", w.Base().ID())
		}
	}
	for _, w := range []core.Widget{c.plusBtn, c.input, c.sendBtn} {
		if !w.Base().IsVisible() {
			t.Errorf("%s starts hidden, want visible", w.Base().ID())
		}
	}
	c.Layout(render.Rect{W: 600, H: 400})
	for _, w := range hidden {
		if b := w.Base().Bounds(); b.W != 0 || b.H != 0 {
			t.Errorf("hidden %s bounds = %v, want zero", w.Base().ID(), b)
		}
	}
	tk := theme.Active().Tokens
	bar := core.FindByID(c, "c.composer.bar").Base().Bounds()
	if got, want := c.composerBox.Bounds().H, 2*tk.Space(2)+c.input.Bounds().H+tk.Space(1)+bar.H; got != want {
		t.Errorf("idle composer H = %d, want padding + input + one gap + bar + padding = %d", got, want)
	}
	if tb, db := c.transcript.Bounds(), c.dock.Bounds(); tb.Y != 0 || tb.Bottom()+tk.Space(1) != db.Y || db.Bottom() != 400 {
		t.Errorf("transcript %v, dock %v: want transcript, one Space(1) gap, dock to the bottom", tb, db)
	}
	if c.dock.Bounds() != c.composerBox.Bounds() {
		t.Errorf("dock %v != composer %v with the drawer hidden (it must cost no space)", c.dock.Bounds(), c.composerBox.Bounds())
	}
}

// A staged attachment adds the strip's height and one gap; dropdowns add
// nothing to the height.
func TestChatComposer_StripAddsHeightDropdownsDoNot(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	r := render.Rect{W: 600, H: 400}
	c.Layout(r)
	idle := c.composerBox.Bounds().H
	gap := theme.Active().Tokens.Space(1)
	c.Attach(ChatAttachment{Name: "a.png", MIME: "image/png", Data: []byte{1}})
	if got, want := c.composerBox.Bounds().H, idle+gap+c.strip.Bounds().H; got != want || c.strip.Bounds().H == 0 {
		t.Errorf("composer with strip H = %d (strip %d), want %d", got, c.strip.Bounds().H, want)
	}
	if sb, ib := c.strip.Bounds(), c.input.Bounds(); sb.Bottom()+gap != ib.Y {
		t.Errorf("strip %v, input %v: want the strip one Space(1) above the input", sb, ib)
	}
	c.ClearAttachments()
	if c.strip.IsVisible() || c.composerBox.Bounds().H != idle {
		t.Errorf("after clearing: strip visible=%v, composer H=%d, want hidden and %d", c.strip.IsVisible(), c.composerBox.Bounds().H, idle)
	}
	c.SetDropdowns([]ChatDropdown{{ID: "m", Options: []string{"model one", "model two"}}, {ID: "t", Options: []string{"think"}}})
	if !c.optBar.IsVisible() {
		t.Error("dropdowns installed but the options hidden")
	}
	if got := c.composerBox.Bounds().H; got != idle {
		t.Errorf("composer with dropdowns H = %d, want idle %d", got, idle)
	}
	bar := core.FindByID(c, "c.composer.bar").Base().Bounds()
	if ob := c.optBar.Bounds(); ob.Y < bar.Y || ob.Bottom() > bar.Bottom() {
		t.Errorf("options %v outside the bar %v", ob, bar)
	}
	for _, box := range c.optCombos {
		if box.Variant() != theme.TextInputBare {
			t.Errorf("dropdown %s variant = %v, want Bare", box.ID(), box.Variant())
		}
	}
	c.SetDropdowns(nil)
	if c.optBar.IsVisible() || c.composerBox.Bounds().H != idle {
		t.Errorf("after removing dropdowns: options visible=%v, composer H=%d", c.optBar.IsVisible(), c.composerBox.Bounds().H)
	}
}

// The bar sits directly under the input at one row and at four; the input
// spans the box's inner width; Send's right edge is the box's inner right
// edge; the composer's bottom is the Chat's bottom.
func TestChatComposer_BarUnderInputSendAtInnerEdge(t *testing.T) {
	installChatTheme(t)
	for _, text := range []string{"", "a\nb\nc\nd"} {
		c := NewChat("c")
		r := render.Rect{W: 600, H: 400}
		c.Layout(r)
		c.SetComposerText(text)
		c.Layout(r)
		tk := theme.Active().Tokens
		cb, ib := c.composerBox.Bounds(), c.input.Bounds()
		bar := core.FindByID(c, "c.composer.bar").Base().Bounds()
		pad := tk.Space(2)
		if ib.Bottom()+tk.Space(1) != bar.Y {
			t.Errorf("%q: input %v, bar %v: want the bar one Space(1) under the input", text, ib, bar)
		}
		if ib.X != cb.X+pad || ib.W != cb.W-2*pad {
			t.Errorf("%q: input %v, composer %v: want the input across the inner width", text, ib, cb)
		}
		if sb := c.sendBtn.Bounds(); sb.Right() != cb.Right()-pad {
			t.Errorf("%q: send %v right edge, want the composer's inner right edge %d", text, sb, cb.Right()-pad)
		}
		if bar.Bottom() != cb.Bottom()-pad || cb.Bottom() != r.H {
			t.Errorf("%q: bar %v, composer %v: want the bar on the bottom padding and the composer at the chat's bottom", text, bar, cb)
		}
	}
}

// The trailing slot holds exactly one of Send, Stop and the spinner (step 3's
// table), all in one rectangle; the composer's height and the input's width
// do not change between idle and busy.
func TestChatComposer_TrailingSlot(t *testing.T) {
	installChatTheme(t)
	cases := []struct {
		name             string
		setup            func(c *Chat)
		send, stop, spin bool
	}{
		{"idle", func(c *Chat) {}, true, false, false},
		{"idle with a stop subscriber", func(c *Chat) { c.SubscribeStop(func() {}) }, true, false, false},
		{"busy with a stop subscriber", func(c *Chat) { c.SubscribeStop(func() {}); c.SetBusy(true) }, false, true, false},
		{"busy with an in-flight service turn", func(c *Chat) { c.turn = &serviceTurn{}; c.SetBusy(true) }, false, true, false},
		{"busy, nothing can stop the turn", func(c *Chat) { c.SetBusy(true) }, false, false, true},
	}
	ref := NewChat("chat")
	r := render.Rect{W: 600, H: 400}
	ref.Layout(r)
	slot, idleH, idleInput := ref.sendBtn.Bounds(), ref.composerBox.Bounds().H, ref.input.Bounds().W
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewChat("chat")
			c.Layout(r)
			tc.setup(c)
			c.Layout(r)
			for _, x := range []struct {
				name string
				w    core.Widget
				want bool
			}{{"send", c.sendBtn, tc.send}, {"stop", c.stopBtn, tc.stop}, {"spinner", c.spinner, tc.spin}} {
				if got := x.w.Base().IsVisible(); got != x.want {
					t.Errorf("%s visible = %v, want %v", x.name, got, x.want)
				}
				if x.want && x.w.Base().Bounds() != slot {
					t.Errorf("%s at %v, want the trailing slot %v", x.name, x.w.Base().Bounds(), slot)
				}
			}
			if !c.sendBtn.Enabled || !c.stopBtn.Enabled {
				t.Error("a trailing button was disabled; hidden controls are hidden, never disabled")
			}
			if got := c.composerBox.Bounds().H; got != idleH {
				t.Errorf("composer H = %d, want idle %d", got, idleH)
			}
			if got := c.input.Bounds().W; got != idleInput {
				t.Errorf("input W = %d, want idle %d", got, idleInput)
			}
		})
	}
}

// The drawer: the panel holds the host widget, sits flush on the composer's
// top edge and is inset Space(3) from the composer's sides; the transcript
// ends one Space(1) above the wrapper. A hidden host widget hides the wrapper
// and gives the transcript its height back; nil empties the drawer.
func TestChat_DrawerSitsFlushOnTheComposer(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	r := render.Rect{W: 600, H: 400}
	c.Layout(r)
	before := c.transcript.Bounds()
	tk := theme.Active().Tokens

	box := newAccessoryBox("box", 600, 40)
	c.SetComposerAccessory(box)
	if !c.accessorySlot.IsVisible() {
		t.Error("drawer hidden with a host widget mounted")
	}
	wantIDs(t, "panel", c.accessoryPanel, "box")
	c.Layout(r)
	pb, cb, wb, tb := c.accessoryPanel.Bounds(), c.composerBox.Bounds(), c.accessorySlot.Bounds(), c.transcript.Bounds()
	if pb.Bottom() != cb.Y {
		t.Errorf("panel %v bottom != composer %v top", pb, cb)
	}
	if pb.X != cb.X+tk.Space(3) || pb.Right() != cb.Right()-tk.Space(3) {
		t.Errorf("panel %v, composer %v: want a Space(3) = %d inset each side", pb, cb, tk.Space(3))
	}
	if tb.Bottom()+tk.Space(1) != wb.Y {
		t.Errorf("transcript %v, wrapper %v: want one Space(1) gap", tb, wb)
	}
	if bb := box.Bounds(); bb.H != 40 || bb.Y < pb.Y || bb.Bottom() > pb.Bottom() {
		t.Errorf("host %v not inside the panel %v at its height 40", bb, pb)
	}
	box.SetVisible(false)
	c.Layout(r)
	if c.accessorySlot.IsVisible() {
		t.Error("a hidden host widget left the drawer showing")
	}
	if got := c.transcript.Bounds(); got != before {
		t.Errorf("hidden host: transcript %v, want %v back", got, before)
	}
	c.SetComposerAccessory(nil)
	if c.accessorySlot.IsVisible() || len(c.accessoryPanel.Children()) != 0 {
		t.Error("clearing the accessory left the drawer shown or occupied")
	}
}

// The box shows focus: Primary while the input has focus, the declared colour
// after; the input's ring is the box's own fill either way, so it never shows.
func TestChatComposer_BoxShowsFocus(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	tk := theme.Active().Tokens
	declared := *c.composerBox.resolveStyle().BorderColor
	check := func(state string, wantBorder color.RGBA) {
		t.Helper()
		st := c.composerBox.resolveStyle()
		if st.BorderColor == nil || *st.BorderColor != wantBorder {
			t.Errorf("%s: box border = %v, want %v", state, st.BorderColor, wantBorder)
		}
		if ring := c.input.chrome().BorderColor; ring == nil || *ring != c.composerBox.EffectiveFill() {
			t.Errorf("%s: input ring = %v, want the box's fill %v", state, ring, c.composerBox.EffectiveFill())
		}
	}
	check("unfocused", declared)
	c.input.OnFocus(&core.FocusEvent{Gained: true})
	if !c.input.IsFocused() {
		t.Fatal("input not focused after a focus-gained event")
	}
	if c.composerBox.BorderColor != theme.TokenColor(theme.ColorPrimary) {
		t.Errorf("focused box BorderColor = %+v, want the Primary token", c.composerBox.BorderColor)
	}
	check("focused", tk.Primary)
	c.input.OnFocus(&core.FocusEvent{Gained: false})
	check("blurred", declared)
}

// A long transcript gives up its own height; it never squeezes the composer
// or the drawer below their measured heights.
func TestChat_LongTranscriptDoesNotSqueezeComposer(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	box := newAccessoryBox("box", 600, 40)
	c.SetComposerAccessory(box)
	c.Layout(render.Rect{W: 600, H: 300})
	comp, acc := c.composerBox.Bounds().H, box.Bounds().H
	for i := 0; i < 60; i++ {
		c.AppendMessage(ChatRoleAssistant, strings.Repeat("word ", 30))
	}
	c.Layout(render.Rect{W: 600, H: 300})
	if got := c.composerBox.Bounds().H; got != comp {
		t.Errorf("composer H = %d with a long transcript, want %d", got, comp)
	}
	if got := box.Bounds().H; got != acc {
		t.Errorf("accessory H = %d with a long transcript, want %d", got, acc)
	}
	if got := c.composerBox.Bounds().Y + c.composerBox.Bounds().H; got != 300 {
		t.Errorf("composer bottom = %d, want the chat's bottom 300", got)
	}
}

// chat.glimmer.go declares the ids in tree order and no .composer.row; the
// old separate chat_composer.glimmer.go is gone.
func TestChat_GlimmerFileDeclaresComposerIDsInOrder(t *testing.T) {
	src, err := os.ReadFile("chat.glimmer.go")
	if err != nil {
		t.Fatal(err)
	}
	last := -1
	for _, id := range []string{
		`".transcript"`, `".dock"`, `".accessory-slot"`, `".accessory-slot.panel"`, `".composer"`,
		`".composer.attachments"`, `".composer.input"`, `".composer.bar"`, `".composer.plus"`,
		`".composer.options"`, `".composer.spacer"`, `".composer.bar.accessory"`, `".composer.compact"`, `".composer.busy"`,
		`".composer.stop"`, `".composer.send"`,
	} {
		i := strings.Index(string(src), id)
		if i < 0 {
			t.Fatalf("chat.glimmer.go does not declare %s", id)
		}
		if i < last {
			t.Errorf("chat.glimmer.go declares %s out of order", id)
		}
		last = i
	}
	if strings.Contains(string(src), `".composer.row"`) {
		t.Error("chat.glimmer.go still declares .composer.row")
	}
	if _, err := os.Stat("chat_composer.glimmer.go"); err == nil {
		t.Error("chat_composer.glimmer.go exists; the composer is declared in chat.glimmer.go")
	}
}

// The composer's four icon buttons carry their verb as Tooltip, so
// icon-only buttons name what they stand for.
func TestChatComposer_IconButtonsCarryTooltips(t *testing.T) {
	installChatTheme(t)
	c := NewChat("c")
	cases := []struct {
		id   string
		want string
	}{
		{"c.composer.plus", "Add"},
		{"c.composer.compact", "Compact"},
		{"c.composer.stop", "Stop"},
		{"c.composer.send", "Send"},
	}
	for _, tc := range cases {
		w := core.FindByID(c, tc.id)
		if w == nil {
			t.Fatalf("FindByID(%q) = nil", tc.id)
		}
		btn, ok := w.(*Button)
		if !ok {
			t.Fatalf("FindByID(%q) = %T, want *Button", tc.id, w)
		}
		if btn.Tooltip != tc.want {
			t.Errorf("%s Tooltip = %q, want %q", tc.id, btn.Tooltip, tc.want)
		}
	}
}
