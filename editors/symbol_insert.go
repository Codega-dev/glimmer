package editors

import (
	"image"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// CanInsertSymbol reports whether an emoji or icon can go in at the selection:
// the editor is editable and neither end is in a code block, whose text is
// what it is and holds no picture.
func (e *Editor) CanInsertSymbol() bool {
	return e.effectiveEditable() && !e.Selection.Focus.IsZero() &&
		!e.inCodeBlock(e.Selection.Anchor.NodeID) && !e.inCodeBlock(e.Selection.Focus.NodeID)
}

// InsertSymbol puts s in the place of the selection, or at the caret, as one
// undo step, and the caret after it. An emoji is text, so it takes the marks
// around it and, while suggesting, is a suggestion as typing is. An icon is an
// image inside the line. It carries no suggestion, as no picture does, so it
// goes in directly. It reports false, and changes nothing, where
// CanInsertSymbol does, for an empty Symbol, and for an icon in a flavor that
// has no images.
func (e *Editor) InsertSymbol(s Symbol) bool {
	if !e.CanInsertSymbol() || s.Emoji == "" && s.Address == "" {
		return false
	}
	fl, images := e.Flavor.(imageEmbedFlavor)
	if s.Emoji == "" && !images {
		return false
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()
	if !e.Selection.IsCollapsed() {
		e.DeleteRange(e.Selection)
	}
	if s.Emoji != "" {
		e.InsertText(e.Selection.Focus, s.Emoji)
		return true
	}
	return e.insertInline(e.Selection.Focus, fl.newImageEmbed(s.Address, symbolWords(s)))
}

// insertInline inserts an inline embed at p, splitting the text run there, and
// puts the caret in the text after it.
func (e *Editor) insertInline(p Position, embed *EmbedNode) bool {
	// Beside an embed that is a block of its own there is no line to go into.
	if eb, ok := FindNode(e.Doc, p.NodeID).(*EmbedNode); ok {
		if block := BlockOf(e.Doc, eb.NodeID()); block != nil && block != e.Doc && len(block.Children()) == 1 && eb.Kind() != "image" {
			edge := EmbedEdgeTop
			if p.Offset >= eb.RuneCount() {
				edge = EmbedEdgeBottom
			}
			e.placeCaretAdjacentToEmbed(eb.NodeID(), edge)
			p = e.Selection.Focus
		}
	}
	leaf := FindNode(e.Doc, p.NodeID)
	parent, idx := FindParent(e.Doc, p.NodeID)
	if leaf == nil || parent == nil {
		return false
	}
	// The picture is part of the bold, or of the link, that it is put in.
	if isTextRun(leaf) {
		within := p.Offset > 0 && p.Offset < leaf.RuneCount()
		for _, mark := range [...]string{"bold", "italic", "strike", "underline"} {
			if v, _ := leaf.Attr(mark).(bool); v {
				embed.SetAttr(mark, true)
			}
		}
		for _, link := range [...]string{"linkURL", "linkTitle"} {
			if v, _ := leaf.Attr(link).(string); v != "" && within {
				embed.SetAttr(link, v)
			}
		}
		if within && !e.splitRun(leaf, p.Offset, nextNodeID()) {
			return false
		}
	}
	at := idx
	if p.Offset > 0 || isTextRun(leaf) && leaf.Text() == "" {
		at++
	}
	if e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: at, Inserted: embed, AuthorID: e.Author, Stamp: nextLamportTS()}) != nil {
		return false
	}
	after, ok := adjacentTextRunPos(e.Doc, embed, false)
	if !ok {
		after, ok = e.insertEmptyTextRunBeside(embed.NodeID(), false, true)
	}
	if ok {
		e.Selection = Range{Anchor: after, Focus: after}
	}
	return ok
}

// flavorSymbols is what the picker needs of a flavor: the host's icon sets and
// what loads their pictures. GlimmerDocFlavor answers through the
// MarkdownFlavor it embeds.
type flavorSymbols interface {
	symbolSources() (sets func() []IconSet, load func(url string) image.Image)
}

func (f MarkdownFlavor) symbolSources() (func() []IconSet, func(string) image.Image) {
	return f.IconSets, f.OnLoadImage
}

// OpenSymbolPicker shows the emoji and icon picker under anchor, or beneath the
// caret when anchor is nil, with the focus in its search field. A pick goes in
// at the editor's selection (InsertSymbol); it, Escape and a click outside
// close the picker and leave the focus in the editor. It returns false, and
// shows nothing, where CanInsertSymbol does, and in the click whose press on
// anchor has just closed the picker.
func (e *Editor) OpenSymbolPicker(anchor core.Widget) bool {
	e.CloseSymbolPicker()
	id := e.ID() + "-symbols-popover"
	if !e.CanInsertSymbol() || anchor != nil && inputs.PopoverClosedByPress(id, anchor) {
		return false
	}
	if anchor == nil {
		caret := e.pointForPosition(e.Selection.Focus)
		at := core.NewBaseWidget(e.ID() + "-symbols-at")
		at.SetParent(e)
		at.SetBounds(render.Rect{X: e.Bounds().X + caret.X, Y: e.Bounds().Y + caret.Y, W: 1, H: render.BasicTextHeight})
		anchor = at
	}
	p := NewSymbolPicker(e.ID() + "-symbols")
	if fl, ok := e.Flavor.(flavorSymbols); ok {
		sets, load := fl.symbolSources()
		if load != nil {
			p.SetImageLoader(load)
		}
		if sets != nil {
			p.SetIconSets(sets())
		}
	}
	pop := inputs.NewPopover(id, anchor, p)
	p.SubscribePicked(func(s Symbol) {
		e.CloseSymbolPicker()
		e.InsertSymbol(s)
		e.revealCaret()
		e.Repaint()
	})
	p.SubscribeDismissed(e.CloseSymbolPicker)
	pop.SetOnDismiss(func() {
		e.symbolPicker, e.symbolPopover = nil, nil
		// A click outside has given the focus to what it hit; only a focus that
		// would go down with the picker comes back to the document.
		if f := dispatch.Focused(); f == nil || under(f, pop) {
			e.AcceptFocus()
		}
		core.FireUnmount(pop)
	})
	e.symbolPicker, e.symbolPopover = p, pop
	pop.Show()
	p.FocusSearch()
	return true
}

// CloseSymbolPicker closes the emoji and icon picker if it is open.
func (e *Editor) CloseSymbolPicker() {
	pop := e.symbolPopover
	if pop == nil {
		return
	}
	pop.Dismiss()
	if e.symbolPopover == pop {
		pop.OnDismiss() // no popup layer held it, so nothing called back
	}
}

// under reports whether w is root or sits below it.
func under(w, root core.Widget) bool {
	for ; w != nil; w = w.Parent() {
		if w == root {
			return true
		}
	}
	return false
}

// SymbolPicker is the open emoji and icon picker, nil while there is none.
func (e *Editor) SymbolPicker() *SymbolPicker { return e.symbolPicker }
