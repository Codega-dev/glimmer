package inputs

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// avatarGroupPreviewNames is the sample content Preview shows for a
// name-less group.
const avatarGroupPreviewNames = "Ada Lovelace, Grace Hopper, Alan Turing"

// AvatarGroup defaults, in Space multiples: a 28dp table-row circle that
// starts 20dp after the one before it, separated by a 2dp ring.
const (
	avatarGroupDefaultMax          = 4
	avatarGroupDefaultSizeUnits    = 7
	avatarGroupDefaultOverlapUnits = 2
	avatarGroupDefaultRingUnits    = 0.5
	// avatarGroupMinMax is the smallest Max honoured: one name plus the
	// overflow circle. A smaller Max reads as this.
	avatarGroupMinMax = 2
)

// AvatarGroup shows a list of people — assignees, watchers — as an
// overlapping stack of Avatars with a "+K" overflow circle (MUI
// AvatarGroup). Each circle carries a ring in the surface colour, so the one
// on top reads as cut out of the one below.
//
// Names is the comma-separated list of display names (data, bound through
// SetNames). Max is the most circles shown, the overflow circle included:
// with n <= Max names every name shows and there is no overflow; with n > Max
// the first Max-1 names show, followed by a "+K" circle for the other
// K = n-(Max-1). Max below 2 reads as 2. Each name avatar shows the name's
// initials with the full name as its tooltip; the overflow circle's tooltip
// lists the hidden names.
//
// Geometry is the widget's own, in Space multiples: SizeUnits is each
// circle's diameter, OverlapUnits how far each circle covers the one before
// it, RingUnits the ring width, and Ring its colour (zero = Surface). The
// group is a composite with no Draw: later circles paint over earlier ones
// (the default child draw order), so the overflow circle is on top.
//
// Write Names, Max and the geometry fields directly or through the setters:
// Measure and Layout reconcile the children with the fields, so a direct
// write (as generated Build() code makes) converges on the same tree.
//
// **invariant:** the children are exactly one Avatar per shown name, in name
// order, followed by the overflow Avatar (id "<id>-more"); nothing else is a
// child of the group.
// **invariant:** the overflow Avatar is visible iff K > 0, and then its
// Label is "+K".
// **invariant:** Measure is n*size - (n-1)*overlap wide (zero with no
// circles) by size tall, for the n circles shown, and the group's
// intrinsic Hints.Min equals it, so a squeezed column never clips the stack.
// Under core.PreviewTree a name-less group draws three sample names.
type AvatarGroup struct {
	*core.BaseWidget

	// Names is the comma-separated list of display names. SetNames is the
	// writer a data binding uses.
	Names string

	// Max is the most circles shown, the overflow circle included.
	Max int

	// SizeUnits, OverlapUnits and RingUnits are the circle diameter, the
	// overlap between neighbours and the ring width, as Space multiples.
	SizeUnits    float64
	OverlapUnits float64
	RingUnits    float64

	// Ring is the ring colour each circle paints; zero follows Surface.
	Ring theme.ColorValue

	// more is the overflow avatar declared in Build and resolved by wire;
	// moreTip is its tooltip, retexted on every rebuild.
	more    *Avatar
	moreTip *ToolTip

	// applied is the state the children were last reconciled with.
	applied avatarGroupState

	// autoMin is the Hints.Min this group set for itself last, so an
	// owner's own SetMinSize is never overwritten.
	autoMin render.Size

	// previewing is set by Preview; a name-less group then draws the sample
	// names; never set by the app.
	previewing bool
}

// avatarGroupState is what the children depend on. Names and Max decide
// which avatars exist; the resolved pixel geometry and the ring decide how
// each is sized and painted.
type avatarGroupState struct {
	names   string
	max     int
	sizePx  int
	ring    float64
	ringCol theme.ColorValue
}

// NewAvatarGroup builds an empty group: no names, Max 4, the 28dp table-row
// geometry. Its Build declares the hidden overflow avatar; wire resolves it.
func NewAvatarGroup(id string) *AvatarGroup {
	g := &AvatarGroup{
		BaseWidget:   core.NewBaseWidget(id),
		Max:          avatarGroupDefaultMax,
		SizeUnits:    avatarGroupDefaultSizeUnits,
		OverlapUnits: avatarGroupDefaultOverlapUnits,
		RingUnits:    avatarGroupDefaultRingUnits,
	}
	g.Build()
	g.wire()
	g.sync()
	return g
}

// wire resolves the overflow avatar Build declared and attaches its tooltip,
// whose text sync rewrites to the hidden names.
func (g *AvatarGroup) wire() {
	g.more, _ = core.FindByID(g, g.ID()+"-more").(*Avatar)
	if g.more == nil {
		return
	}
	g.moreTip = AttachToolTip(g.more, "")
	g.more.AddChild(g.moreTip)
}

// SetNames sets the comma-separated display names and rebuilds the
// avatars: each name is trimmed and empty ones are dropped. This is the
// setter a data binding writes through.
func (g *AvatarGroup) SetNames(s string) {
	g.Names = s
	g.sync()
}

// SetMax sets the most circles shown, the overflow circle included (below 2
// reads as 2), and rebuilds the avatars.
func (g *AvatarGroup) SetMax(n int) {
	g.Max = n
	g.sync()
}

// restyle re-applies the geometry and ring fields to the children after a
// direct write to one of them (the catalog Style setters call it).
func (g *AvatarGroup) restyle() {
	g.sync()
	g.Repaint()
}

// Preview seeds a name-less group with three sample names so the host canvas
// and headless previews show a stack of circles instead of an empty box. It
// satisfies core.Previewable: idempotent (a no-op once the group holds names)
// and only ever called by preview harnesses, never the live app. It does not
// change Names, and a group that has names ignores it.
func (g *AvatarGroup) Preview() {
	g.previewing = true
	g.sync()
}

// splitAvatarNames splits a comma-separated list into trimmed, non-empty
// names.
func splitAvatarNames(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if name := strings.TrimSpace(part); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// effMax is Max with the floor applied.
func (g *AvatarGroup) effMax() int {
	return max(g.Max, avatarGroupMinMax)
}

// shownNames returns the names the group draws: g.Names when it holds a
// name, else the sample names while previewing, else empty.
func (g *AvatarGroup) shownNames() string {
	if strings.TrimSpace(g.Names) != "" {
		return g.Names
	}
	if g.previewing {
		return avatarGroupPreviewNames
	}
	return ""
}

// shown splits names into the ones that get an avatar and the ones the
// overflow circle stands for (empty when every name shows).
func (g *AvatarGroup) shown(names []string) (visible, hidden []string) {
	m := g.effMax()
	if len(names) <= m {
		return names, nil
	}
	return names[:m-1], names[m-1:]
}

// effRing reports the ring colour: the override when set, else the Surface
// token the zero value means.
func (g *AvatarGroup) effRing() theme.ColorValue {
	if !g.Ring.IsZero() {
		return g.Ring
	}
	return theme.TokenColor(theme.ColorSurface)
}

// geometry resolves the circle size and the step between circle origins
// (size minus overlap, never negative) against the active theme.
func (g *AvatarGroup) geometry() (size, step int) {
	tok := theme.Active().Tokens
	size = tok.Space(g.SizeUnits)
	step = max(size-tok.Space(g.OverlapUnits), 0)
	return size, step
}

// circles returns the children that are shown, in paint order.
func (g *AvatarGroup) circles() []core.Widget {
	return core.VisibleChildren(g.Children())
}

// sync reconciles the children with the fields: a change of Names or Max
// rebuilds the name avatars and the overflow circle, a change of the
// geometry or ring re-applies it to every child. It is cheap when nothing
// moved, so Measure and Layout call it on every pass.
func (g *AvatarGroup) sync() {
	size, _ := g.geometry()
	want := avatarGroupState{
		names:   g.shownNames(),
		max:     g.effMax(),
		sizePx:  size,
		ring:    g.RingUnits,
		ringCol: g.Ring,
	}
	if want == g.applied {
		return
	}
	if want.names != g.applied.names || want.max != g.applied.max {
		g.rebuild()
	}
	for _, ch := range g.Children() {
		if av, ok := ch.(*Avatar); ok {
			g.styleAvatar(av, size)
		}
	}
	g.applied = want
	g.Repaint()
}

// rebuild replaces the name avatars with one per shown name, inserted
// before the overflow circle, and shows the overflow circle with "+K" and
// the hidden names as its tooltip when names are hidden.
func (g *AvatarGroup) rebuild() {
	for _, ch := range append([]core.Widget(nil), g.Children()...) {
		if ch != core.Widget(g.more) {
			g.RemoveChild(ch)
		}
	}
	visible, hidden := g.shown(splitAvatarNames(g.shownNames()))
	for i, name := range visible {
		av := NewAvatar(g.ID()+"-"+strconv.Itoa(i), kanbanInitials(name))
		av.AddChild(AttachToolTip(av, name))
		g.InsertChild(av, i)
	}
	if g.more == nil {
		return
	}
	g.more.SetVisible(len(hidden) > 0)
	if len(hidden) > 0 {
		g.more.SetLabel("+" + strconv.Itoa(len(hidden)))
	} else {
		g.more.SetLabel("")
	}
	if g.moreTip != nil {
		g.moreTip.Text = strings.Join(hidden, ", ")
	}
}

// styleAvatar applies the group's size and ring to one child.
func (g *AvatarGroup) styleAvatar(av *Avatar, size int) {
	av.SetSize(size)
	av.RingUnits = g.RingUnits
	av.Ring = g.Ring
	av.RepaintSelf()
}

// natural is the stack's size: n circles of size, each starting step after
// the one before it; zero wide with no circles, always size tall.
func (g *AvatarGroup) natural() render.Size {
	size, step := g.geometry()
	n := len(g.circles())
	if n == 0 {
		return render.Size{W: 0, H: size}
	}
	return render.Size{W: size + (n-1)*step, H: size}
}

// syncMin keeps the intrinsic minimum at the stack's natural size, unless
// an owner set its own (a Hints.Min this group did not write).
func (g *AvatarGroup) syncMin(nat render.Size) {
	if g.Hints.Min == (render.Size{}) || g.Hints.Min == g.autoMin {
		g.Hints.Min = nat
		g.autoMin = nat
	}
}

// Measure reports the stack's natural size, n*size - (n-1)*overlap by size,
// and floors the intrinsic minimum to it.
func (g *AvatarGroup) Measure(c render.Constraints) render.Size {
	g.sync()
	nat := g.natural()
	g.syncMin(nat)
	return g.ClampToHints(nat, c)
}

// Layout places circle i at x + i*(size - overlap), vertically centred in
// r; hidden children collapse to a zero rect.
func (g *AvatarGroup) Layout(r render.Rect) {
	g.sync()
	g.syncMin(g.natural())
	g.SetBounds(r)
	size, step := g.geometry()
	h := min(size, max(r.H, 0))
	y := r.Y + (r.H-h)/2
	for i, ch := range g.circles() {
		ch.Layout(render.Rect{X: r.X + i*step, Y: y, W: size, H: h})
	}
	core.CollapseHiddenBounds(g.Children(), r)
}
