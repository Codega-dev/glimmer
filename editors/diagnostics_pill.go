package editors

import (
	"sort"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

// Default texts of a DiagnosticsPill.
const (
	diagnosticsPillNextTip       = "Next problem"
	diagnosticsPillListTip       = "Show every problem"
	diagnosticsPillWholeFile     = "Whole file"
	diagnosticsPillInText        = "In the text"
	diagnosticsPillSettings      = "Page settings"
	diagnosticsPillErrorWord     = "error"
	diagnosticsPillWarningWord   = "warning"
	diagnosticsPillSettingsSplit = " · "
)

// DiagnosticsPill is the compact problem indicator of an editor: a pill with
// the number of errors and warnings, a button that steps to the next one, and
// a list of every one that opens from the pill. It is bound to an Editor and
// follows the diagnostics the editor publishes (SubscribeDiagnosticsChanged),
// so format, schema and host validators all land in this one place.
//
// What shows:
//   - No error or warning: nothing. The pill is hidden, because a control with
//     nothing to show or do would be dead. A host that wants a "no problems"
//     mark draws its own.
//   - Otherwise a pill reading "3 errors", "2 warnings" or "2 errors, 1
//     warning", in the Error colours while any is an error and in the Warning
//     colours when all are warnings, and an icon button to its right.
//   - Information and hint diagnostics are neither counted nor listed: the
//     number on the pill is the number of rows in the list.
//
// The list opens from the pill (click, Enter or Space) and has one row per
// problem: the message, and under it where it is. Errors come before
// warnings; within a severity the whole-file ones come first (detail "Whole
// file"), then those about a metadata field (detail "Page settings · Title",
// the field's label from SetFieldLabels, else its key), then those in the
// text in document order (detail the diagnostic's source, else "In the
// text"). Picking a row calls Editor.ActivateDiagnostic: a body problem
// moves the caret and puts focus in the editor, a metadata problem is
// published to a bound MetaPanel, which opens and focuses that field. A
// whole-file row has nowhere to go; picking it just closes the list.
//
// The next button steps through the rows that have somewhere to go, in list
// order, wrapping at the end, and each press activates the row like a pick
// does. The position restarts at the top whenever the editor reports new
// diagnostics. It is hidden when no row has somewhere to go, so a pill of
// whole-file problems only is just the count. The editor's own F8 and
// Shift+F8 keep stepping through body problems by caret position.
//
// **invariant:** the count is derived from the editor's last reported diagnostics each time; it is never incremented or decremented by hand.
// **invariant:** the number of rows in the list equals the number of errors plus the number of warnings shown on the pill.
// **invariant:** with no error or warning the pill is hidden and Next does nothing; with no bound editor a row has nowhere to go.
// **invariant:** the pill never changes the document or the diagnostics; it only moves the caret or focus through Editor.ActivateDiagnostic.
type DiagnosticsPill struct {
	*inputs.Container

	ed    *Editor
	unsub func()

	// entries are the counted diagnostics in list order; errors and warnings
	// are their counts by severity.
	entries          []Diagnostic
	errors, warnings int
	labels           map[string]string
	// visited is the entries index Next last went to, -1 before the first.
	visited     int
	count, next *inputs.Button
	menu        *inputs.Menu
}

// NewDiagnosticsPill returns an unbound pill, hidden until it is bound to an
// editor that has an error or a warning. Its Build declares the chrome; wire
// resolves it and attaches the clicks.
func NewDiagnosticsPill(id string) *DiagnosticsPill {
	p := &DiagnosticsPill{Container: inputs.NewContainer(id), visited: -1}
	p.SetSelf(p)
	p.Build()
	p.wire()
	p.sync()
	return p
}

// wire resolves the parts Build declared by their fixed ids and attaches the
// clicks.
func (p *DiagnosticsPill) wire() {
	id := p.ID()
	p.count, _ = core.FindByID(p, id+"-count").(*inputs.Button)
	p.next, _ = core.FindByID(p, id+"-next").(*inputs.Button)
	p.menu = inputs.NewMenu(id+"-list", nil)
	p.count.SetTooltip(diagnosticsPillListTip)
	p.count.SubscribeClicked(p.OpenList)
	p.next.SubscribeClicked(p.Next)
}

// Bind attaches the pill to ed, or detaches it with nil. The pill shows the
// editor's current diagnostics at once and follows each result after.
func (p *DiagnosticsPill) Bind(ed *Editor) {
	if p.unsub != nil {
		p.unsub()
		p.unsub = nil
	}
	p.CloseList()
	p.ed = ed
	var diags []Diagnostic
	if ed != nil {
		p.unsub = ed.SubscribeDiagnosticsChanged(p.SetDiagnostics)
		diags = ed.Diagnostics
	}
	p.SetDiagnostics(diags)
}

// SetFieldLabels sets the label shown for a metadata field in the list, by
// schema key. A key with no label shows as the key. It is data a host takes
// from the same schema it gives the MetaPanel.
func (p *DiagnosticsPill) SetFieldLabels(labels map[string]string) {
	p.labels = make(map[string]string, len(labels))
	for k, v := range labels {
		p.labels[k] = v
	}
	p.sync()
}

// Errors is the number of errors the pill shows.
func (p *DiagnosticsPill) Errors() int { return p.errors }

// Warnings is the number of warnings the pill shows.
func (p *DiagnosticsPill) Warnings() int { return p.warnings }

// Entries returns the listed diagnostics in list order.
func (p *DiagnosticsPill) Entries() []Diagnostic { return append([]Diagnostic(nil), p.entries...) }

// Text is the pill's current text, "" while it is hidden.
func (p *DiagnosticsPill) Text() string {
	if p.count == nil || !p.count.IsVisible() {
		return ""
	}
	return p.count.Text
}

// SetDiagnostics replaces what the pill shows with diags and restarts Next.
// A bound pill gets this from its editor on every result, so a host calls it
// only for a pill with no editor, or to show a set of its own; the editor's
// next result replaces it. Rows that point into the text need the bound
// editor to place them in document order and to be activated.
func (p *DiagnosticsPill) SetDiagnostics(diags []Diagnostic) {
	p.entries, p.errors, p.warnings = p.order(diags)
	p.visited = -1
	p.sync()
}

// order picks the errors and warnings of diags and sorts them for the list.
func (p *DiagnosticsPill) order(diags []Diagnostic) (entries []Diagnostic, errs, warns int) {
	for _, d := range diags {
		switch d.Severity {
		case SeverityError:
			errs++
		case SeverityWarning:
			warns++
		default:
			continue
		}
		entries = append(entries, d)
	}
	rank := func(d Diagnostic) int {
		switch {
		case d.WholeFile:
			return 0
		case d.MetaKey != "":
			return 1
		}
		return 2
	}
	// Document order is read once, not per comparison: a long file can have
	// hundreds of problems.
	at := map[string]int{}
	if p.ed != nil {
		n := 0
		walkNodes(p.ed.Doc, func(nd Node) bool {
			at[nd.NodeID()] = n
			n++
			return true
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Severity != b.Severity {
			return a.Severity < b.Severity
		}
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra < rb
		}
		if a.InBody() && b.InBody() && p.ed != nil {
			pa, pb := a.Range.Start(p.ed.Doc), b.Range.Start(p.ed.Doc)
			if at[pa.NodeID] != at[pb.NodeID] {
				return at[pa.NodeID] < at[pb.NodeID]
			}
			return pa.Offset < pb.Offset
		}
		return false
	})
	return entries, errs, warns
}

// activatable reports whether activating d has somewhere to go: a whole-file
// problem has none, and with no editor nothing can be moved.
func (p *DiagnosticsPill) activatable(d Diagnostic) bool { return p.ed != nil && !d.WholeFile }

// sync applies the counts to the chrome: visibility, text, icon and tone, and
// the list's rows.
func (p *DiagnosticsPill) sync() {
	if p.count == nil {
		return
	}
	shown := p.errors+p.warnings > 0
	p.SetVisible(shown)
	p.next.SetVisible(false)
	for _, d := range p.entries {
		if p.activatable(d) {
			p.next.SetVisible(true)
			break
		}
	}
	p.menu.Items = p.items()
	if !shown {
		p.CloseList()
		return
	}
	p.count.SetText(countText(p.errors, p.warnings))
	if p.errors > 0 {
		p.count.SetStartIcon(theme.IconError)
		p.count.Fill = theme.ColorValue{Token: theme.ColorErrorContainer}
		p.count.TextColor = theme.ColorValue{Token: theme.ColorOnErrorContainer}
	} else {
		p.count.SetStartIcon(theme.IconWarning)
		p.count.Fill = theme.ColorValue{Token: theme.ColorWarningContainer}
		p.count.TextColor = theme.ColorValue{Token: theme.ColorOnWarningContainer}
	}
	p.count.Repaint()
}

// countText is "3 errors", "2 warnings" or "2 errors, 1 warning".
func countText(errs, warns int) string {
	part := func(n int, word string) string {
		s := strconv.Itoa(n) + " " + word
		if n != 1 {
			s += "s"
		}
		return s
	}
	switch {
	case errs > 0 && warns > 0:
		return part(errs, diagnosticsPillErrorWord) + ", " + part(warns, diagnosticsPillWarningWord)
	case errs > 0:
		return part(errs, diagnosticsPillErrorWord)
	}
	return part(warns, diagnosticsPillWarningWord)
}

// items builds the list's rows, one per entry.
func (p *DiagnosticsPill) items() []menus.MenuItem {
	items := make([]menus.MenuItem, 0, len(p.entries))
	for _, d := range p.entries {
		d := d
		icon := theme.IconError
		if d.Severity == SeverityWarning {
			icon = theme.IconWarning
		}
		items = append(items, menus.MenuItem{
			Label:    d.Message,
			Detail:   p.where(d),
			IconName: icon,
			OnClick:  func() { p.activate(d) },
		})
	}
	return items
}

// where is the second line of d's row.
func (p *DiagnosticsPill) where(d Diagnostic) string {
	switch {
	case d.WholeFile:
		return diagnosticsPillWholeFile
	case d.MetaKey != "":
		name := d.MetaKey
		if l := p.labels[d.MetaKey]; l != "" {
			name = l
		}
		return diagnosticsPillSettings + diagnosticsPillSettingsSplit + name
	case d.Source != "":
		return d.Source
	}
	return diagnosticsPillInText
}

// activate goes to d through the editor and, for a body problem, puts focus
// in the editor so the caret shows.
func (p *DiagnosticsPill) activate(d Diagnostic) {
	if p.ed == nil || !p.ed.ActivateDiagnostic(d) {
		return
	}
	if d.InBody() {
		dispatch.SetFocus(p.ed)
	}
}

// OpenList opens the list of problems beneath the pill. It does nothing while
// there are none.
func (p *DiagnosticsPill) OpenList() {
	if len(p.entries) == 0 || p.menu.IsOpen() {
		return
	}
	p.menu.Items = p.items()
	p.menu.ShowAnchored(p.count)
}

// CloseList closes the list if it is open.
func (p *DiagnosticsPill) CloseList() {
	if p.menu != nil && p.menu.IsOpen() {
		p.menu.Hide()
	}
}

// ListOpen reports whether the list is open.
func (p *DiagnosticsPill) ListOpen() bool { return p.menu != nil && p.menu.IsOpen() }

// Next activates the next row that has somewhere to go, in list order,
// wrapping at the end. It does nothing when there is none.
func (p *DiagnosticsPill) Next() {
	n := len(p.entries)
	for step := 1; step <= n; step++ {
		i := (p.visited + step + n) % n
		if p.activatable(p.entries[i]) {
			p.visited = i
			p.activate(p.entries[i])
			return
		}
	}
}

// DrawOverlay paints the open list for a headless harness that has no popup
// layer; in a running app the popup layer paints it.
func (p *DiagnosticsPill) DrawOverlay(s canvas.Surface) {
	if p.menu != nil {
		p.menu.DrawOverlay(s)
	}
}
