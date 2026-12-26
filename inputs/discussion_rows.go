package inputs

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// discussionEntry is one stamped timeline slot: a comment at a thread
// level, or the "Show N earlier replies" row that stands in for hidden
// replies of parentID.
type discussionEntry struct {
	c        Comment
	level    int
	parentID string
	hidden   int
}

// threadEntries orders comments for display: each post is followed by its
// replies, a post with more than three replies keeps only its newest two
// behind an expander (unless expanded), and replies to a post that is not
// in the set are shown as top-level posts.
func (d *Discussion) threadEntries() []discussionEntry {
	ids := map[string]bool{}
	for _, c := range d.comments {
		ids[c.ID] = true
	}
	kids := map[string][]Comment{}
	var roots []Comment
	for _, c := range d.comments {
		if c.ParentID != "" && ids[c.ParentID] {
			kids[c.ParentID] = append(kids[c.ParentID], c)
		} else {
			roots = append(roots, c)
		}
	}
	var out []discussionEntry
	var walk func(c Comment, level int)
	walk = func(c Comment, level int) {
		out = append(out, discussionEntry{c: c, level: level})
		replies := kids[c.ID]
		if len(replies) > discussionMaxReplies && !d.expandedKids[c.ID] {
			hidden := len(replies) - discussionRepliesShown
			out = append(out, discussionEntry{level: level + 1, parentID: c.ID, hidden: hidden})
			replies = replies[hidden:]
		}
		for _, r := range replies {
			walk(r, level+1)
		}
	}
	for _, c := range roots {
		walk(c, 0)
	}
	return out
}

// rebuildRows restamps the timeline from the fetched comments.
func (d *Discussion) rebuildRows() {
	d.rowsStale = false
	if box := d.inline.box; box != nil {
		if _, ok := d.findComment(d.inline.commentID); !ok {
			d.rescueInline()
		} else if p := box.Parent(); p != nil {
			p.Base().DetachChild(box)
		}
	}
	for _, ch := range append([]core.Widget(nil), d.timeline.Children()...) {
		d.timeline.RemoveChild(ch)
	}
	d.rowsByID = map[string]*Container{}
	for _, e := range d.threadEntries() {
		if e.hidden > 0 {
			d.timeline.AddChild(d.buildMoreRow(e))
			continue
		}
		d.timeline.AddChild(d.buildItem(e))
	}
	d.Repaint()
}

func (d *Discussion) indentFor(level int) int {
	return theme.Active().Tokens.Space(6) * min(level, discussionMaxIndent)
}

func (d *Discussion) buildMoreRow(e discussionEntry) core.Widget {
	item := core.NewBaseWidget(d.rowPart(e.parentID, "replies-more"))
	l := layout.NewVerticalLayout(0)
	l.InnerPadding.Left = d.indentFor(e.level)
	item.SetLayout(l)
	link := quietLink(d.rowPart(e.parentID, "replies-collapsed"), fmt.Sprintf("Show %d earlier replies", e.hidden))
	parent := e.parentID
	link.SubscribeClicked(func() {
		d.expandedKids[parent] = true
		d.rebuildRows()
	})
	item.AddChild(link)
	return item
}

// rowTint returns the row's role: the note / anchored-live Primary wash, the
// undecided-suggestion Info wash, or none.
func rowTint(c Comment) (theme.ColorToken, bool) {
	switch {
	case c.Proposal != nil:
		if c.Resolution.State == Unresolved {
			return theme.ColorInfo, true
		}
	case c.Anchor.Kind != AnchorNone:
		if c.Resolution.State == Unresolved && c.Anchor.Status == AnchorAttached {
			return theme.ColorPrimary, true
		}
	case c.Audience.Kind == AudienceGroup && c.Resolution.State != Resolved:
		return theme.ColorPrimary, true
	}
	return "", false
}

func relativeTime(now, t time.Time) string {
	dur := now.Sub(t)
	switch {
	case t.IsZero():
		return ""
	case dur < time.Minute:
		return "just now"
	case dur < time.Hour:
		return fmt.Sprintf("%dm ago", int(dur.Minutes()))
	case dur < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(dur.Hours()))
	case dur < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(dur.Hours()/24))
	}
	return t.Format("Jan 2, 2006")
}

func flagColor(tone string) WidgetColor {
	switch strings.ToLower(tone) {
	case "warning":
		return WidgetColorWarning
	case "error":
		return WidgetColorError
	case "success":
		return WidgetColorSuccess
	case "info":
		return WidgetColorInfo
	}
	return WidgetColorDefault
}

func quietLabel(id, text string) *Label {
	l := NewLabel(id, text)
	l.Typography = theme.UITextStyleCaption
	l.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
	return l
}

func quietLink(id, text string) *Link {
	l := NewLink(id, text)
	l.Typography = theme.UITextStyleCaption
	return l
}

// buildItem stamps one comment: an indented item holding the row and, when
// open on it, the inline composer.
func (d *Discussion) buildItem(e discussionEntry) core.Widget {
	c := e.c
	tok := theme.Active().Tokens
	item := core.NewBaseWidget(d.rowPart(c.ID, "item"))
	il := layout.NewVerticalLayout(tok.Space(theme.GapUnitTight))
	il.InnerPadding.Left = d.indentFor(e.level)
	item.SetLayout(il)

	row := NewContainer(d.rowPart(c.ID, "comment-row"))
	row.SetVariant(theme.ContainerPlain)
	row.SetShape(render.Soft)
	rl := layout.NewHorizontalLayout(0)
	row.SetLayout(rl)
	var role theme.ColorToken
	tinted := false
	if role, tinted = rowTint(c); tinted {
		row.Fill = theme.LiteralColor(render.MixRGB(tok.Surface, theme.TokenColor(role).Resolve(tok), render.SoftContainerOpacity))
		stripe := NewContainer(d.rowPart(c.ID, "row-stripe"))
		stripe.SetVariant(theme.ContainerFilled)
		stripe.Fill = theme.TokenColor(role)
		stripe.SetMinSize(tok.Space(1), 0)
		row.AddChild(stripe)
	}
	if d.target == c.ID {
		row.BorderColor = theme.TokenColor(theme.ColorPrimary)
		row.BorderWidth = theme.DimValue{Literal: 2}
	}
	body := core.NewBaseWidget(d.rowPart(c.ID, "content"))
	body.SetStretch(1, 0)
	bl := layout.NewVerticalLayout(tok.Space(theme.GapUnitDefault))
	bl.InnerPadding = render.Box{Top: tok.Space(theme.InsetUnitSm), Right: tok.Space(theme.InsetUnitMd), Bottom: tok.Space(theme.InsetUnitSm), Left: tok.Space(theme.InsetUnitMd)}
	body.SetLayout(bl)
	row.AddChild(body)
	d.rowsByID[c.ID] = row

	collapsed := c.Resolution.State == Resolved && c.Proposal == nil && !d.openResolved[c.ID]
	body.AddChild(d.buildHeader(c, collapsed))
	if !collapsed {
		d.buildRowBody(body, c)
	}
	item.AddChild(row)
	if d.inline.commentID == c.ID {
		item.AddChild(d.buildInline(c))
	}
	return item
}

func (d *Discussion) buildHeader(c Comment, collapsed bool) core.Widget {
	tok := theme.Active().Tokens
	head := core.NewBaseWidget(d.rowPart(c.ID, "row-header"))
	head.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))

	initials := c.Author.Initials
	icon := ""
	if c.Author.Kind == AuthorContact {
		initials = ""
		icon = "mail"
	} else if initials == "" && c.Author.Name != "" {
		initials = strings.ToUpper(string([]rune(c.Author.Name)[:1]))
	}
	av := NewAvatar(d.rowPart(c.ID, "row-avatar"), initials)
	av.Icon = icon
	av.Size = tok.Space(6)
	av.SetMinSize(av.Size, av.Size)
	head.AddChild(av)

	author := NewLabel(d.rowPart(c.ID, "row-author"), c.Author.Name)
	author.Typography = theme.UITextStyleLabel
	head.AddChild(author)
	if c.Author.Detail != "" && c.Author.Kind == AuthorContact {
		head.AddChild(AttachToolTip(author, c.Author.Detail))
	}

	switch {
	case c.Channel.Name != "":
		ch := NewChip(d.rowPart(c.ID, "row-audience"), channelLabel(c))
		ch.SetChipVariant(ChipOutlined)
		ch.SetChipSize(ChipSizeSmall)
		head.AddChild(ch)
	case c.Audience.Kind == AudienceGroup && c.Audience.Label != "":
		ch := NewChip(d.rowPart(c.ID, "row-audience"), c.Audience.Label)
		ch.SetChipSize(ChipSizeSmall)
		ch.Color = WidgetColorPrimary
		head.AddChild(ch)
	}

	if !c.At.IsZero() {
		tm := quietLabel(d.rowPart(c.ID, "row-time"), relativeTime(clock.Now(), c.At))
		head.AddChild(tm)
		head.AddChild(AttachToolTip(tm, c.At.Format("Jan 2, 2006, 3:04 PM")))
	}
	if !c.EditedAt.IsZero() {
		head.AddChild(quietLabel(d.rowPart(c.ID, "row-edited"), "edited"))
	}
	if c.Resolution.State == Resolved && c.Proposal == nil {
		head.AddChild(quietLabel(d.rowPart(c.ID, "row-resolved-label"), "Resolved"))
		label := "Show"
		if !collapsed {
			label = "Hide"
		}
		tg := quietLink(d.rowPart(c.ID, "row-resolved-toggle"), label)
		id := c.ID
		tg.SubscribeClicked(func() {
			d.openResolved[id] = !d.openResolved[id]
			d.rebuildRows()
		})
		head.AddChild(tg)
	}
	spacer := core.NewBaseWidget(d.rowPart(c.ID, "row-spacer"))
	spacer.SetStretch(1, 0)
	head.AddChild(spacer)
	if menu := d.buildMenuButton(c); menu != nil {
		head.AddChild(menu)
	}
	return head
}

func channelLabel(c Comment) string {
	if c.Channel.Inbound {
		return "← " + c.Channel.Name
	}
	return "→ " + c.Channel.Name
}

// menuItems lists the overflow entries a row offers: Edit / Delete on the
// user's own posts, Delete on one they may delete, View original on an inbound channel post.
func (d *Discussion) menuItems(c Comment) []menus.MenuItem {
	var items []menus.MenuItem
	id := c.ID
	if c.Delivery.State != DeliverySending && c.Delivery.State != DeliveryFailed {
		if c.Mine {
			items = append(items, menus.MenuItem{Label: "Edit", OnClick: func() { d.openInline(id, true) }})
		}
		if c.Mine || c.CanDelete {
			items = append(items, menus.MenuItem{Label: "Delete", OnClick: func() { d.deleteRequested.Publish(id) }})
		}
	}
	if c.Channel.Inbound {
		items = append(items, menus.MenuItem{Label: "View original", OnClick: func() { d.originalRequested.Publish(id) }})
	}
	return items
}

// buildMenuButton returns the overflow button, or nil when the row has no
// entries — a menu with nothing to offer is never rendered.
func (d *Discussion) buildMenuButton(c Comment) core.Widget {
	if len(d.menuItems(c)) == 0 {
		return nil
	}
	btn := NewButton(d.rowPart(c.ID, "row-menu"), "")
	btn.SetVariant(theme.ButtonIcon)
	btn.SetIconName("more_vert")
	btn.SetSize(theme.ButtonSizeSmall)
	menu := NewMenu(d.rowPart(c.ID, "row-menu-menu"), nil)
	cc := c
	btn.SubscribeClicked(func() {
		menu.Items = d.menuItems(cc)
		menu.ShowAnchored(btn)
	})
	return btn
}

func (d *Discussion) buildRowBody(body *core.BaseWidget, c Comment) {
	tok := theme.Active().Tokens
	id := c.ID
	if strings.TrimSpace(c.Body) != "" {
		body.AddChild(newDiscussionBody(d.rowPart(id, "row-body"), c.Body))
	}

	if c.Proposal != nil {
		d.buildProposal(body, c)
	} else {
		d.buildQuote(body, c)
	}
	if len(c.Attachments) > 0 {
		att := core.NewBaseWidget(d.rowPart(id, "row-attachments"))
		att.SetLayout(layout.NewWrapLayout(tok.Space(theme.GapUnitTight), tok.Space(theme.GapUnitTight)))
		for i, a := range c.Attachments {
			ch := NewChip(d.rowPart(id, fmt.Sprintf("row-attachment-%d", i)), a.Name+" · "+a.Size)
			ch.SetChipVariant(ChipOutlined)
			ch.SetChipSize(ChipSizeSmall)
			ch.Clickable = true
			name := a.Name
			ch.SubscribeClicked(func() { d.attachmentOpened.Publish(DiscussionAttachment{ID: id, Name: name}) })
			att.AddChild(ch)
		}
		body.AddChild(att)
	}
	if c.Channel.Name != "" || c.Delivery.State != DeliveryNone || len(c.Flags) > 0 {
		body.AddChild(d.buildDelivery(c))
	}

	actions := core.NewBaseWidget(d.rowPart(id, "row-actions"))
	actions.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitLoose)))
	if !c.NoReply {
		reply := NewLink(d.rowPart(id, "row-reply"), "Reply")
		reply.SubscribeClicked(func() {
			d.replyRequested.Publish(id)
			d.openInline(id, false)
		})
		actions.AddChild(reply)
	}
	if c.NoResolve {
		// Neither link: this viewer may not decide it.
	} else if c.Anchor.Kind != AnchorNone && c.Proposal == nil {
		text, state := "Resolve", Resolved
		if c.Resolution.State == Resolved {
			text, state = "Reopen", Unresolved
		}
		res := NewLink(d.rowPart(id, "row-resolve"), text)
		res.SubscribeClicked(func() { d.resolveRequested.Publish(DiscussionResolve{ID: id, State: state}) })
		actions.AddChild(res)
	} else if c.Resolution.State == Resolved && c.Proposal == nil {
		re := NewLink(d.rowPart(id, "row-resolve"), "Reopen")
		re.SubscribeClicked(func() { d.resolveRequested.Publish(DiscussionResolve{ID: id, State: Unresolved}) })
		actions.AddChild(re)
	}
	if len(actions.Children()) > 0 {
		body.AddChild(actions)
	}
}

// buildQuote adds the line that says what text a post is about, with its Jump. A
// post on the whole document has none.
func (d *Discussion) buildQuote(body *core.BaseWidget, c Comment) {
	if c.Anchor.Kind == AnchorNone || c.Anchor.Kind == AnchorDocument {
		return
	}
	tok := theme.Active().Tokens
	id := c.ID
	line := core.NewBaseWidget(d.rowPart(id, "row-quoteline"))
	line.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))
	q := quietLabel(d.rowPart(id, "row-quote"), "…"+c.Anchor.Before+c.Anchor.Target+c.Anchor.After+"…")
	q.Wrap = true
	q.SetStretch(1, 0)
	line.AddChild(q)
	if c.Anchor.Status == AnchorAttached {
		jump := quietLink(d.rowPart(id, "row-jump"), "Jump to")
		jump.SubscribeClicked(func() { d.jumpRequested.Publish(id) })
		line.AddChild(jump)
	}
	body.AddChild(line)
	if c.Anchor.Status == AnchorOrphaned && c.Proposal == nil {
		gone := quietLabel(d.rowPart(id, "row-orphaned"), "The text this comment was attached to has changed.")
		gone.Wrap = true
		body.AddChild(gone)
	}
}

func (d *Discussion) buildProposal(body *core.BaseWidget, c Comment) {
	tok := theme.Active().Tokens
	id := c.ID
	summary := NewLabel(d.rowPart(id, "row-proposal"), c.Proposal.Summary)
	summary.Wrap = true
	body.AddChild(summary)
	d.buildQuote(body, c)
	if c.Proposal.Detail != "" {
		label := "Show changes"
		if d.openProposals[id] {
			label = "Hide changes"
		}
		tg := NewLink(d.rowPart(id, "row-proposal-toggle"), label)
		tg.SubscribeClicked(func() {
			d.openProposals[id] = !d.openProposals[id]
			d.rebuildRows()
		})
		body.AddChild(tg)
		if d.openProposals[id] {
			det := NewContainer(d.rowPart(id, "row-proposal-detail"))
			det.SetVariant(theme.ContainerOutlined)
			dl := layout.NewVerticalLayout(tok.Space(theme.GapUnitTight))
			dl.InnerPadding = render.Box{Top: tok.Space(1), Right: tok.Space(theme.InsetUnitSm), Bottom: tok.Space(1), Left: tok.Space(theme.InsetUnitSm)}
			det.SetLayout(dl)
			for i, line := range strings.Split(c.Proposal.Detail, "\n") {
				l := NewLabel(d.rowPart(id, fmt.Sprintf("row-proposal-diff-%d", i)), line)
				l.Typography = theme.UITextStyleCaption
				det.AddChild(l)
			}
			body.AddChild(det)
		}
	}
	if c.Proposal.Unplaced {
		gone := quietLabel(d.rowPart(id, "row-proposal-unplaced"), "The text this change was for is gone, so it cannot be accepted.")
		gone.Wrap = true
		body.AddChild(gone)
	}
	if c.Resolution.State == Unresolved && c.Proposal.Undecidable {
		return
	}
	if c.Resolution.State == Unresolved {
		acts := core.NewBaseWidget(d.rowPart(id, "row-proposal-actions"))
		acts.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))
		if !c.Proposal.Unplaced {
			acc := NewButton(d.rowPart(id, "row-proposal-accept"), "Accept")
			acc.SetVariant(theme.ButtonFilled)
			acc.SetSize(theme.ButtonSizeSmall)
			acc.SubscribeClicked(func() { d.resolveRequested.Publish(DiscussionResolve{ID: id, State: Accepted}) })
			acts.AddChild(acc)
		}
		rej := NewButton(d.rowPart(id, "row-proposal-reject"), "Reject")
		rej.SetVariant(theme.ButtonOutlined)
		rej.SetSize(theme.ButtonSizeSmall)
		rej.SubscribeClicked(func() { d.resolveRequested.Publish(DiscussionResolve{ID: id, State: Rejected}) })
		acts.AddChild(rej)
		body.AddChild(acts)
		return
	}
	verb := "Accepted"
	if c.Resolution.State == Rejected {
		verb = "Rejected"
	}
	v := verb
	if c.Resolution.By != "" {
		v += " by " + c.Resolution.By
	}
	if !c.Resolution.At.IsZero() {
		v += " · " + relativeTime(clock.Now(), c.Resolution.At)
	}
	body.AddChild(quietLabel(d.rowPart(id, "row-verdict"), v))
}

func (d *Discussion) buildDelivery(c Comment) core.Widget {
	tok := theme.Active().Tokens
	id := c.ID
	line := core.NewBaseWidget(d.rowPart(id, "row-delivery"))
	line.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))
	text := c.Delivery.Detail
	switch c.Delivery.State {
	case DeliverySending:
		text = "Sending…"
	case DeliveryFailed:
		text = "Not sent: " + c.Delivery.Detail
	}
	if text != "" {
		lbl := quietLabel(d.rowPart(id, "row-delivery-text"), text)
		if c.Delivery.State == DeliveryFailed {
			lbl.TextColor = theme.TokenColor(theme.ColorError)
		}
		line.AddChild(lbl)
	}
	if c.Delivery.State == DeliveryFailed {
		retry := quietLink(d.rowPart(id, "row-delivery-retry"), "Retry")
		retry.SubscribeClicked(func() { d.retryRequested.Publish(id) })
		line.AddChild(retry)
	}
	for i, f := range c.Flags {
		ch := NewChip(d.rowPart(id, fmt.Sprintf("row-delivery-flag-%d", i)), f.Label)
		ch.SetChipSize(ChipSizeSmall)
		ch.Color = flagColor(f.Tone)
		line.AddChild(ch)
		if f.Help != "" {
			line.AddChild(AttachToolTip(ch, f.Help))
		}
	}
	return line
}

// openInline opens the inline composer under id: a reply (inheriting the
// parent's mode) or an edit of the post's own text.
func (d *Discussion) openInline(id string, edit bool) {
	if d.inline.commentID == id && d.inline.edit == edit {
		return
	}
	d.rescueInline()
	d.inline = discussionInline{commentID: id, edit: edit}
	d.rebuildRows()
}

func (d *Discussion) closeInline() {
	d.inline = discussionInline{}
	d.rebuildRows()
}

// modeFor picks the mode a reply to c inherits: the mode named like its
// channel, else the one tinted like its audience, else the current mode.
func (d *Discussion) modeFor(c Comment) DiscussionMode {
	for _, m := range d.modes {
		if c.Channel.Name != "" && strings.EqualFold(m.Label, c.Channel.Name) {
			return m
		}
	}
	if c.Channel.Name == "" {
		for _, m := range d.modes {
			if m.Tinted == (c.Audience.Kind == AudienceGroup) {
				return m
			}
		}
	}
	return d.modes[d.modeIdx]
}

func (d *Discussion) findComment(id string) (Comment, bool) {
	for _, c := range d.comments {
		if c.ID == id {
			return c, true
		}
	}
	return Comment{}, false
}

func (d *Discussion) buildInline(c Comment) core.Widget {
	if d.inline.box != nil {
		return d.inline.box
	}
	tok := theme.Active().Tokens
	id := c.ID
	box := core.NewBaseWidget(d.rowPart(id, "inline"))
	bl := layout.NewVerticalLayout(tok.Space(theme.GapUnitTight))
	bl.InnerPadding.Left = tok.Space(theme.InsetUnitMd)
	box.SetLayout(bl)
	in := NewTextInput(d.rowPart(id, "inline-text"))
	in.Multiline = true
	mode := d.modeFor(c)
	submitLabel := "Reply"
	if d.inline.edit {
		in.SetText(c.Body)
		submitLabel = "Save"
	} else {
		in.SetPlaceholder(mode.Placeholder)
	}
	d.inline.text = in
	box.AddChild(in)
	acts := core.NewBaseWidget(d.rowPart(id, "inline-actions"))
	acts.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))
	ok := NewButton(d.rowPart(id, "inline-submit"), submitLabel)
	ok.SetVariant(theme.ButtonFilled)
	ok.SetSize(theme.ButtonSizeSmall)
	cancel := NewButton(d.rowPart(id, "inline-cancel"), "Cancel")
	cancel.SetVariant(theme.ButtonText)
	cancel.SetSize(theme.ButtonSizeSmall)
	edit := d.inline.edit
	ok.SubscribeClicked(func() {
		text := strings.TrimSpace(in.Text())
		if text == "" {
			return
		}
		d.inline = discussionInline{}
		if edit {
			d.editRequested.Publish(DiscussionEdit{ID: id, Text: text})
		} else {
			d.submitted.Publish(DiscussionSubmission{ModeKey: mode.Key, Text: text, ParentID: id})
		}
		d.rebuildRows()
	})
	cancel.SubscribeClicked(func() { d.closeInline() })
	acts.AddChild(ok)
	acts.AddChild(cancel)
	box.AddChild(acts)
	d.inline.box = box
	return box
}
