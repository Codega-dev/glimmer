package editors

import (
	"context"
	"fmt"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

type validateRequest struct {
	Gen        int
	Doc        Node
	Flavor     Flavor
	Validators []Validator
	// Clash holds the merge-clash findings, which depend on editor state a
	// worker may not read.
	Clash []Diagnostic
}

type validateMsg struct {
	Gen         int
	Diagnostics []Diagnostic
}

// debounceFrames is the idle window after a mutation before validation
// fires. ~18 frames at 60 fps ≈ 300 ms.
const debounceFrames = 18

// validateWorker runs validators off the main goroutine. Receives a doc
// clone via the request channel (clone happens on the main goroutine to
// avoid races) and posts results back. A buggy validator's panic is
// caught so the worker stays alive.
//
// Each request gets its own context.Context that gets cancelled when the
// next request arrives, so slow validators (e.g. LSP-backed) can bail
// rather than wasting work on stale docs. Each request runs in its own
// goroutine; cancellation is cooperative — validators must check
// ctx.Done() at safe points.
func (e *Editor) validateWorker() {
	var currentCancel context.CancelFunc
	for {
		select {
		case <-e.stopValidate:
			if currentCancel != nil {
				currentCancel()
			}
			return
		case req, ok := <-e.validateRequests:
			if !ok {
				if currentCancel != nil {
					currentCancel()
				}
				return
			}
			if currentCancel != nil {
				currentCancel()
			}
			ctx, cancel := context.WithCancel(context.Background())
			currentCancel = cancel
			go e.runValidation(ctx, req)
		}
	}
}

// runValidation executes the flavor validator and every registered
// Validator against req.Doc, then posts the result. If ctx is cancelled
// mid-run, the partial result is dropped.
func (e *Editor) runValidation(ctx context.Context, req validateRequest) {
	diags := safeRunFlavor(ctx, req.Flavor, req.Doc, e.OnValidatorError)
	if ctx.Err() != nil {
		return
	}
	for i, v := range req.Validators {
		if ctx.Err() != nil {
			return
		}
		diags = append(diags, safeRunValidator(ctx, fmt.Sprintf("validator#%d", i), v, req.Doc, e.OnValidatorError)...)
	}
	diags = append(diags, req.Clash...)
	if ctx.Err() != nil {
		return
	}
	select {
	case e.validateResults <- validateMsg{Gen: req.Gen, Diagnostics: diags}:
	case <-e.stopValidate:
	case <-ctx.Done():
	}
}

func safeRunFlavor(ctx context.Context, f Flavor, doc Node, onErr func(name string, recovered any)) (out []Diagnostic) {
	defer func() {
		if r := recover(); r != nil {
			if onErr != nil {
				name := ""
				if f != nil {
					name = f.Name()
				}
				onErr(name, r)
			}
			out = nil
		}
	}()
	if f == nil {
		return nil
	}
	return f.Validate(ctx, doc)
}

func safeRunValidator(ctx context.Context, name string, v Validator, doc Node, onErr func(name string, recovered any)) (out []Diagnostic) {
	defer func() {
		if r := recover(); r != nil {
			if onErr != nil {
				onErr(name, r)
			}
			out = nil
		}
	}()
	if v == nil {
		return nil
	}
	return v(ctx, doc)
}

// ValidateNow runs every validator synchronously on the main goroutine and
// updates Diagnostics. Bypasses the debounce; useful for tests and for
// save-on-validate flows. Repaints the editor.
func (e *Editor) ValidateNow() {
	ctx := context.Background()
	clone := e.Doc.Clone()
	diags := safeRunFlavor(ctx, e.Flavor, clone, e.OnValidatorError)
	for i, v := range e.Validators {
		diags = append(diags, safeRunValidator(ctx, fmt.Sprintf("validator#%d", i), v, clone, e.OnValidatorError)...)
	}
	diags = append(diags, e.clashDiagnostics(clone)...)
	e.Diagnostics = diags
	e.diagnosticsChanged.Publish(diags)
	e.Repaint()
}

// SubscribeDiagnosticsChanged registers fn to be called with the new
// diagnostics each time a validation result replaces Diagnostics: a worker
// result for the current document (async validators included, once per
// finished run; a run cancelled by a newer edit reports nothing) and each
// ValidateNow. Whole-file and MetaKey diagnostics are included, so a host
// listing problems sees them all. It does not fire when an edit clears the
// stale list; the next result replaces it. fn runs on the UI goroutine and
// gets a slice it must not modify. Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeDiagnosticsChanged(fn func([]Diagnostic)) func() {
	return e.diagnosticsChanged.Subscribe(fn)
}

// SubscribeMetaDiagnosticActivated registers fn to be called with the schema
// key of a diagnostic that ActivateDiagnostic was given. A MetaPanel bound to
// the editor listens by itself; hosts need this only for their own panels.
// Returns a handle that unsubscribes fn.
func (e *Editor) SubscribeMetaDiagnosticActivated(fn func(key string)) func() {
	return e.metaActivated.Subscribe(fn)
}

// ActivateDiagnostic jumps to d, as picking it from a list does. The
// whole-file finding for unresolved merge clashes jumps to the first one. A body
// diagnostic moves the caret to its start. A diagnostic with a MetaKey is
// published to SubscribeMetaDiagnosticActivated, which a bound MetaPanel
// answers by opening and focusing that field. A whole-file diagnostic has no
// place to go. Reports whether anything was done.
func (e *Editor) ActivateDiagnostic(d Diagnostic) bool {
	switch {
	case d.MetaKey != "":
		e.metaActivated.Publish(d.MetaKey)
		return true
	case d.WholeFile:
		// A merge-clash finding carries the first clash's position.
		if d.Source != MergeClashSource || FindNode(e.Doc, d.Range.Anchor.NodeID) == nil {
			return false
		}
		e.moveAndCollapse(d.Range.Start(e.Doc))
		return true
	}
	if FindNode(e.Doc, d.Range.Anchor.NodeID) == nil {
		return false
	}
	e.moveAndCollapse(d.Range.Start(e.Doc))
	if pic, ok := FindNode(e.Doc, d.Range.Anchor.NodeID).(*EmbedNode); ok && pic.Kind() == "image" && e.effectiveEditable() {
		e.maybeAutoOpenImageDialog(pic.NodeID()) // what is wrong with an image is put right there
	}
	return true
}

// AddValidator registers a Validator that runs alongside Flavor.Validate
// on the same debounce schedule. Use for cross-cutting checks like
// spell-check or naming conventions.
func (e *Editor) AddValidator(v Validator) {
	if v == nil {
		return
	}
	e.Validators = append(e.Validators, v)
}

// DiagnosticsAt returns every diagnostic whose range touches Position p.
// Used by the Ctrl+. quick-fix popup to gather candidate fixes at the caret.
func (e *Editor) DiagnosticsAt(p Position) []Diagnostic {
	var out []Diagnostic
	for _, d := range e.Diagnostics {
		if d.InBody() && rangeContains(d.Range, p, e.Doc) {
			out = append(out, d)
		}
	}
	return out
}

// QuickFixesAt returns the union of fixes from every diagnostic touching p.
func (e *Editor) QuickFixesAt(p Position) []Fix {
	var out []Fix
	for _, d := range e.DiagnosticsAt(p) {
		out = append(out, d.Fixes...)
	}
	return out
}

// rangeContains reports whether p lies within r's anchor..focus span.
func rangeContains(r Range, p Position, doc Node) bool {
	if r.IsCollapsed() {
		return r.Anchor.NodeID == p.NodeID && r.Anchor.Offset == p.Offset
	}
	start := r.Start(doc)
	end := r.End(doc)
	return comparePositions(p, start, doc) >= 0 && comparePositions(p, end, doc) <= 0
}

// ShowQuickFixMenu opens a popup Menu listing every Fix attached to a
// diagnostic touching the caret. No-op if the caret has no diagnostic.
func (e *Editor) ShowQuickFixMenu() {
	// Access-only: SetEditable(false) did not gate the quick-fix menu
	// before, so that behaviour is left untouched.
	if e.accessLocked() {
		return
	}
	fixes := e.QuickFixesAt(e.Selection.Focus)
	if len(fixes) == 0 {
		return
	}
	items := make([]menus.MenuItem, 0, len(fixes))
	for _, f := range fixes {
		// Capture loop variable so each closure binds its own fix.
		fix := f
		items = append(items, menus.MenuItem{
			Label: fix.Label,
			OnClick: func() {
				if fix.Apply != nil {
					fix.Apply(e)
					// Re-validate immediately so the diagnostic clears
					// (or a new one surfaces) without waiting for debounce.
					e.ValidateNow()
				}
				if e.quickFixMenu != nil {
					e.quickFixMenu.Hide()
					e.quickFixMenu = nil
				}
			},
		})
	}
	m := inputs.NewMenu(e.ID()+"_quickfix", items)
	pt := e.pointForPosition(e.Selection.Focus)
	m.Show(render.Point{X: e.Bounds().X + pt.X, Y: e.Bounds().Y + pt.Y + render.BasicTextHeight})
	e.quickFixMenu = m
	e.Repaint()
}

// JumpToDiagnostic moves the caret to the start of the next (dir = +1) or
// previous (dir = -1) diagnostic in document order. No-op if there are no
// diagnostics.
func (e *Editor) JumpToDiagnostic(dir int) {
	var body []Diagnostic
	for _, d := range e.Diagnostics {
		if d.InBody() {
			body = append(body, d)
		}
	}
	if len(body) == 0 {
		return
	}
	cur := e.Selection.Focus
	if dir > 0 {
		// First diagnostic strictly after cur.
		var best *Diagnostic
		for i := range body {
			d := &body[i]
			start := d.Range.Start(e.Doc)
			if comparePositions(start, cur, e.Doc) > 0 {
				if best == nil || comparePositions(start, best.Range.Start(e.Doc), e.Doc) < 0 {
					best = d
				}
			}
		}
		if best != nil {
			e.moveAndCollapse(best.Range.Start(e.Doc))
		}
		return
	}
	// dir < 0
	var best *Diagnostic
	for i := range body {
		d := &body[i]
		start := d.Range.Start(e.Doc)
		if comparePositions(start, cur, e.Doc) < 0 {
			if best == nil || comparePositions(start, best.Range.Start(e.Doc), e.Doc) > 0 {
				best = d
			}
		}
	}
	if best != nil {
		e.moveAndCollapse(best.Range.Start(e.Doc))
	}
}

// kickValidate snapshots the doc + validators and sends them to the worker.
// Called from Update() once the debounce window closes. Non-blocking: if
// the channel is full we drop the request and the next tick will retry.
func (e *Editor) kickValidate() {
	if e.validatorsClosed {
		return
	}
	clone := e.Doc.Clone()
	validators := append([]Validator(nil), e.Validators...)
	req := validateRequest{
		Gen:        e.validateGen,
		Doc:        clone,
		Flavor:     e.Flavor,
		Validators: validators,
		Clash:      e.clashDiagnostics(clone),
	}
	select {
	case e.validateRequests <- req:
	default:
	}
}
