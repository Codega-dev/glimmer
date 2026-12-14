package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// visibleChildren counts the children of w that take part in layout.
func visibleChildren(w core.Widget) int {
	n := 0
	for _, c := range w.Children() {
		if c.Base().IsVisible() {
			n++
		}
	}
	return n
}

func msgCard(c *Chat, i int) *chatMessageCard { return c.cards[i].(*chatMessageCard) }

func thinkingCardAt(c *Chat, i int) *chatThinkingCard {
	return c.cards[i].(*chatThinkingCard)
}

func toolCardAt(c *Chat, i int) *chatToolCard { return c.cards[i].(*chatToolCard) }

func noticeCardAt(c *Chat, i int) *chatNoticeCard { return c.cards[i].(*chatNoticeCard) }

// The transcript is a plain Container now; these read its scroll and content
// state the way the hand-rolled transcript used to expose it.

// transcriptGap is the declared gap between cards: Space(1).
func transcriptGap() int { return theme.Active().Tokens.Space(1) }

// transcriptContentH is the content height of the last scrolled layout.
func transcriptContentH(c *Chat) int { return c.transcript.lastContent.H }

// transcriptContentHeight measures the cards at transcript width w (the
// scrollbar gutter — bar plus its tight gap — is reserved), without laying
// anything out.
func transcriptContentHeight(c *Chat, w int) int {
	tok := theme.Active().Tokens
	sbW := tok.ScrollbarGutter(tok.Space(theme.ScrollbarUnits))
	return c.transcript.LayoutEngine().Measure(c.transcript.LayoutInputs(), render.Constraints{MaxW: max(0, w-sbW)}).H
}

func transcriptScrollY(c *Chat) int { _, y := c.transcript.ScrollOffset(); return y }

func transcriptMaxScroll(c *Chat) int { return c.transcript.scroll.maxOffY() }

// transcriptPinned reports whether the view is riding the newest message.
func transcriptPinned(c *Chat) bool {
	return c.transcript.FollowEnd() && c.transcript.scroll.atEnd
}
