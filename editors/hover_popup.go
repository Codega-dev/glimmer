package editors

import (
	"context"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// hoverIdleThreshold is how many frames the cursor must rest before a
// hover request fires. ~36 frames at 60fps ≈ 600 ms — long enough that
// brushing past code doesn't spam the LSP server, short enough that
// intentional hovers feel responsive.
const hoverIdleThreshold = 36

// hoverPopupMaxWidth caps the popup width in pixels. Longer lines wrap
// (we just truncate per-line for now; a proper word-wrap pass can land
// later if hover docs prove unreadable in real usage).
const hoverPopupMaxWidth = 380

// hoverPopupMaxLines caps how much hover text we render — gopls can
// return entire godoc paragraphs and we don't want the popup eating
// the screen.
const hoverPopupMaxLines = 12

// hoverPopupPadding is the hover popup's padding: one grid unit, resolved
// at use so SpacingBase changes follow.
func hoverPopupPadding() int {
	return theme.Active().Tokens.Space(1)
}

// hoverPopupState is the live popup. Painted by the editor's Draw
// method on top of everything else; created when HoverProvider returns
// non-empty text and torn down on caret move / scroll / focus loss.
type hoverPopupState struct {
	Lines  []string
	Anchor render.Point
}

// maybeFireHover increments the hover idle counter and, when it crosses the
// threshold, composes the hover popup from two sources: the messages of any
// diagnostics whose range covers the hovered position, and — when one is
// installed — the HoverProvider's docs appended below. Called once per frame
// from Update().
//
// Surfacing diagnostics here, in the editor rather than the flavor, is the
// client-side merge LSP expects: a server publishes diagnostics over
// textDocument/publishDiagnostics and answers symbol docs over
// textDocument/hover as two separate channels, leaving the client to combine
// them in one popup. It also means non-LSP validators (the Go analyzer, the
// trailing-whitespace example) get message-on-hover for free.
func (e *Editor) maybeFireHover() {
	// A finger cannot hover: on touch, only a long-press opens the popup
	// (see OnLongPress in wireMouse).
	if !core.HoverAvailable() {
		return
	}
	if !e.hoverHasPos || e.hoverState != nil {
		return
	}
	// Nothing can produce a popup with neither a provider nor any
	// diagnostics. A read-only editor surfaces no diagnostics — the lint
	// mark is an edit affordance — so with no provider there is nothing
	// to ask either.
	if !e.effectiveEditable() && e.HoverProvider == nil {
		return
	}
	if e.HoverProvider == nil && len(e.Diagnostics) == 0 {
		return
	}
	e.hoverIdleFrames++
	if e.hoverIdleFrames < hoverIdleThreshold {
		return
	}
	// Reset the counter so the popup fires once until the next cursor move.
	e.hoverIdleFrames = 0
	e.fireHover()
}

// fireHover fires the hover request for the current hoverPos immediately:
// diagnostics are gathered synchronously on the main goroutine, then the
// provider (when installed) runs on a goroutine before installing the popup.
// Shared by the resting-cursor path (maybeFireHover) and the touch long-press
// path (OnLongPress).
func (e *Editor) fireHover() {
	pos := e.caretFromPoint(e.hoverPos)
	if pos.IsZero() {
		return
	}
	// Read-only editors carry no diagnostic text in the popup; the
	// provider's docs, when one is installed, still show.
	diagText := ""
	if e.effectiveEditable() {
		// DiagnosticsAt walks the live doc tree, so gather synchronously on
		// the main goroutine before any async provider call.
		diagText = e.diagnosticHoverText(pos)
	}

	if e.HoverProvider == nil {
		if diagText != "" {
			e.installHoverState(diagText)
		}
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer cancel()
		// Diagnostics first, then the provider's docs — matching VS Code,
		// where the error reads above the symbol documentation.
		combined := composeHoverText(diagText, e.HoverProvider(ctx, e.Doc, pos))
		if combined == "" {
			return
		}
		// Hop back onto the next Update by stashing the result; the popup is
		// read by paintHoverPopup, which runs on the main goroutine.
		e.installHoverState(combined)
	}()
}

// diagnosticHoverText returns the newline-joined messages of every diagnostic
// whose range covers pos, each tagged with its severity, or "" when nothing is
// wrong under the cursor.
func (e *Editor) diagnosticHoverText(pos Position) string {
	diags := e.DiagnosticsAt(pos)
	if len(diags) == 0 {
		return ""
	}
	var b strings.Builder
	for i, d := range diags {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(severityLabel(d.Severity))
		b.WriteString(d.Message)
	}
	return b.String()
}

// composeHoverText stacks diagnostic text above provider docs, separated by a
// blank line. Either part may be empty.
func composeHoverText(diagText, providerText string) string {
	switch {
	case diagText == "":
		return providerText
	case providerText == "":
		return diagText
	default:
		return diagText + "\n\n" + providerText
	}
}

// severityLabel is the textual prefix a diagnostic gets in the hover popup. The
// popup is monochrome, so severity reads in words rather than colour (the
// squiggle already carries the colour cue inline).
func severityLabel(s Severity) string {
	switch s {
	case SeverityError:
		return "Error: "
	case SeverityWarning:
		return "Warning: "
	case SeverityInfo:
		return "Info: "
	default:
		return "Hint: "
	}
}

// installHoverState builds the popup state from text and triggers a
// repaint. Safe to call from any goroutine — it only writes the
// pointer, which paintHoverPopup reads under the same goroutine in
// practice (the editor isn't multi-threaded in painting).
func (e *Editor) installHoverState(text string) {
	lines := splitHoverLines(text)
	state := &hoverPopupState{
		Lines:  lines,
		Anchor: e.hoverPos,
	}
	e.hoverState = state
	e.Repaint()
}

// dismissHover clears any active popup and resets the idle counter.
// Called on caret move, mouse move, scroll, or focus loss.
func (e *Editor) dismissHover() {
	if e.hoverState != nil {
		e.hoverState = nil
		e.Repaint()
	}
	e.hoverIdleFrames = 0
}

// noteHoverCursor records the latest cursor position for the hover
// trigger. Resetting hoverIdleFrames here means any motion postpones
// the popup; only resting the cursor fires it.
func (e *Editor) noteHoverCursor(local render.Point) {
	if !e.hoverHasPos || e.hoverPos != local {
		e.hoverPos = local
		e.hoverHasPos = true
		e.dismissHover()
	}
}

// splitHoverLines normalizes hover text into the line list the popup
// renders. Long lines are truncated to fit the popup's max width;
// excess lines past hoverPopupMaxLines are dropped with a "…" marker.
func splitHoverLines(text string) []string {
	raw := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	attr := chromeTextAttr()
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		out = append(out, render.FitRichTextWithEllipsis(line, hoverPopupMaxWidth, attr))
	}
	if len(out) > hoverPopupMaxLines {
		out = append(out[:hoverPopupMaxLines-1], "…")
	}
	return out
}

// hoverPopupRect returns the hover popup's bounds-local rect, sized from the
// chrome face: one chromeTextMetrics line per hover line plus the padding,
// hung one line plus a caret gap below the anchor (above it when there is no
// room). Returns ok=false when no popup is open.
func (e *Editor) hoverPopupRect() (x, y, w, h int, ok bool) {
	if e.hoverState == nil {
		return 0, 0, 0, 0, false
	}
	attr := chromeTextAttr()
	lineH, _ := chromeTextMetrics()
	maxW := 0
	for _, line := range e.hoverState.Lines {
		if lw := render.MeasureRichText(line, attr); lw > maxW {
			maxW = lw
		}
	}
	padding := hoverPopupPadding()
	w = maxW + 2*padding
	h = len(e.hoverState.Lines)*lineH + 2*padding
	x = e.hoverState.Anchor.X
	caretGap := theme.Active().Tokens.Space(1)
	y = e.hoverState.Anchor.Y + lineH + caretGap
	if y+h > e.Bounds().H {
		y = e.hoverState.Anchor.Y - h - caretGap
	}
	if y < 0 {
		y = 0
	}
	if x+w > e.Bounds().W {
		x = e.Bounds().W - w
	}
	if x < 0 {
		x = 0
	}
	return x, y, w, h, true
}

// paintHoverPopup renders the active hover popup onto layer. Anchored
// at the cursor with a small upward bias so the popup hangs below the
// caret when there's room and above it when there isn't.
func (e *Editor) paintHoverPopup(layer canvas.Surface) {
	x, y, popupW, popupH, ok := e.hoverPopupRect()
	if !ok {
		return
	}
	attr := chromeTextAttr()
	lineH, ascent := chromeTextMetrics()
	padding := hoverPopupPadding()
	es := theme.Active().Editor
	bg := es.HoverPopupSurface
	border := es.HoverPopupBorder
	textCol := es.HoverPopupText
	fillRect(layer, float64(x), float64(y), float64(popupW), float64(popupH), bg)
	fillRect(layer, float64(x), float64(y), float64(popupW), 1, border)
	fillRect(layer, float64(x), float64(y+popupH-1), float64(popupW), 1, border)
	fillRect(layer, float64(x), float64(y), 1, float64(popupH), border)
	fillRect(layer, float64(x+popupW-1), float64(y), 1, float64(popupH), border)
	for i, line := range e.hoverState.Lines {
		baseY := y + padding + i*lineH + ascent
		render.DrawRichStyledText(layer, line, x+padding, baseY, textCol, attr)
	}
}
