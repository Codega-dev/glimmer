package inputs

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/nav"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ── Colour derivation per surface (ports Alert's colour-test expectations) ──

func TestNotice_StandardSurfaceDerivesContainerPair(t *testing.T) {
	n := NewNotice("n", "hi")
	tok := theme.Active().Tokens
	fg, textFg, bg := n.paintColors()
	if fg != tok.OnInfoContainer {
		t.Errorf("Standard/Info fg (icon) = %v, want OnInfoContainer %v", fg, tok.OnInfoContainer)
	}
	if textFg != tok.OnInfoContainer {
		t.Errorf("Standard/Info textFg = %v, want OnInfoContainer %v", textFg, tok.OnInfoContainer)
	}
	if bg != tok.InfoContainer {
		t.Errorf("Standard/Info bg = %v, want InfoContainer %v", bg, tok.InfoContainer)
	}
	if got := n.effFill().Resolve(tok); got != tok.InfoContainer {
		t.Errorf("effFill = %v, want InfoContainer %v", got, tok.InfoContainer)
	}
}

func TestNotice_FilledSurfaceUsesSaturatedAccent(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Surface = NoticeFilled
	n.SetSeverity(NoticeError)
	tok := theme.Active().Tokens
	fg, textFg, bg := n.paintColors()
	if fg != tok.OnError || textFg != tok.OnError {
		t.Errorf("Filled/Error fg/textFg = %v/%v, want OnError %v", fg, textFg, tok.OnError)
	}
	if bg != tok.Error {
		t.Errorf("Filled/Error bg = %v, want Error %v", bg, tok.Error)
	}
}

func TestNotice_OutlinedSurfaceIsBorderOnly(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Surface = NoticeOutlined
	n.SetSeverity(NoticeWarning)
	tok := theme.Active().Tokens
	fg, textFg, bg := n.paintColors()
	if fg != tok.OnWarningContainer || textFg != tok.OnWarningContainer {
		t.Errorf("Outlined/Warning fg/textFg = %v/%v, want OnWarningContainer %v", fg, textFg, tok.OnWarningContainer)
	}
	if bg != (color.RGBA{}) {
		t.Errorf("Outlined bg = %v, want zero (transparent: the parent shows through)", bg)
	}
	if got := n.effBorderColor().Resolve(tok); got != tok.OnWarningContainer {
		t.Errorf("Outlined effBorderColor = %v, want OnWarningContainer %v", got, tok.OnWarningContainer)
	}
	if got := n.effectiveBorderWidth(); got != 1 {
		t.Errorf("Outlined effectiveBorderWidth = %d, want 1", got)
	}
}

func TestNotice_InverseSurfaceIgnoresSeverity(t *testing.T) {
	tok := theme.Active().Tokens
	wantBg, wantFg, wantAccent := tok.InverseSurface, tok.InverseOnSurface, tok.InversePrimary
	if wantBg == (color.RGBA{}) {
		wantBg = tok.OnSurface
	}
	if wantFg == (color.RGBA{}) {
		wantFg = tok.SurfaceDim
	}
	if wantAccent == (color.RGBA{}) {
		wantAccent = tok.Primary
	}
	for _, sev := range []NoticeSeverity{NoticeInfo, NoticeSuccess, NoticeWarning, NoticeError} {
		n := NewNotice("n", "hi")
		n.Surface = NoticeInverse
		n.SetSeverity(sev)
		fg, textFg, bg := n.paintColors()
		if fg != wantAccent || textFg != wantFg || bg != wantBg {
			t.Errorf("Inverse surface for severity %v = fg:%v textFg:%v bg:%v, want tone-agnostic %v/%v/%v",
				sev, fg, textFg, bg, wantAccent, wantFg, wantBg)
		}
	}
}

func TestNotice_RowSurfaceIsFlatWithDefaultInkText(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Surface = NoticeRow
	n.SetSeverity(NoticeSuccess)
	tok := theme.Active().Tokens
	fg, textFg, bg := n.paintColors()
	if fg != tok.OnSuccessContainer {
		t.Errorf("Row fg (icon) = %v, want OnSuccessContainer %v", fg, tok.OnSuccessContainer)
	}
	if textFg != tok.OnSurface {
		t.Errorf("Row textFg (title ink) = %v, want OnSurface %v (not tinted)", textFg, tok.OnSurface)
	}
	if bg != (color.RGBA{}) {
		t.Errorf("Row bg = %v, want zero (no fill)", bg)
	}
	if got := n.effectiveBorderWidth(); got != 0 {
		t.Errorf("Row effectiveBorderWidth = %d, want 0 (no ring)", got)
	}
}

// ── No dead controls ──────────────────────────────────────────────────────

func TestNotice_NoActionButtonWithoutLabel(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 60})
	if n.actionBtn != nil {
		t.Fatal("no ActionLabel but an action button was built")
	}
	n.ActionLabel = "Retry"
	n.Layout(n.Bounds())
	if n.actionBtn == nil || n.actionBtn.Text != "Retry" {
		t.Fatalf("ActionLabel set but no matching action button, got %+v", n.actionBtn)
	}
	n.ActionLabel = ""
	n.Layout(n.Bounds())
	if n.actionBtn != nil {
		t.Fatal("clearing ActionLabel should tear down the action button")
	}
}

func TestNotice_NoCloseButtonUnlessDismissible(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 60})
	if n.closeBtn != nil {
		t.Fatal("Dismissible is false but a close button was built")
	}
	n.Dismissible = true
	n.Layout(n.Bounds())
	if n.closeBtn == nil {
		t.Fatal("Dismissible is true but no close button was built")
	}
	n.Dismissible = false
	n.Layout(n.Bounds())
	if n.closeBtn != nil {
		t.Fatal("clearing Dismissible should tear down the close button")
	}
}

// ── Action tap and navigation ────────────────────────────────────────────

func TestNotice_ActionTapPublishesAndNavigates(t *testing.T) {
	h, _ := installNoticeRouter(t)
	n := NewNotice("n", "Deploy done")
	n.ActionLabel = "View"
	n.ActionURL = "#/feed-page"
	var tapped int
	n.SubscribeActionTapped(func() { tapped++ })
	n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 60})

	n.actionBtn.TriggerClick()

	if tapped != 1 {
		t.Fatalf("ActionTapped fired %d times, want 1", tapped)
	}
	if h.Active() != 1 {
		t.Errorf("router did not navigate: active page = %d, want 1", h.Active())
	}
}

func TestNotice_ActionTapWithoutRouterStillSignals(t *testing.T) {
	prev := nav.Default()
	nav.SetDefault(nil)
	t.Cleanup(func() { nav.SetDefault(prev) })

	n := NewNotice("n", "Deploy done")
	n.ActionLabel = "View"
	n.ActionURL = "#/feed-page"
	var tapped int
	n.SubscribeActionTapped(func() { tapped++ })
	n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 60})

	n.actionBtn.TriggerClick()
	if tapped != 1 {
		t.Errorf("ActionTapped without a router: want 1 fire (ErrNoRouter swallowed), got %d", tapped)
	}
}

func TestNotice_CloseButtonPublishesClosed(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Dismissible = true
	var closed int
	n.SubscribeClosed(func() { closed++ })
	n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 60})

	n.closeBtn.TriggerClick()
	if closed != 1 {
		t.Fatalf("Closed fired %d times, want 1", closed)
	}
}

// ── Draw paints no text itself ───────────────────────────────────────────

// TestNotice_DrawCallsNoTextPainter statically verifies Notice.Draw's own
// body never calls render.DrawUIText / DrawUITextBold: every glyph Notice
// shows is painted by a child Label or Button, not hand-drawn text.
func TestNotice_DrawCallsNoTextPainter(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "notice.go", nil, 0)
	if err != nil {
		t.Fatalf("parse notice.go: %v", err)
	}
	var drawBody *ast.BlockStmt
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || fd.Name.Name != "Draw" {
			continue
		}
		drawBody = fd.Body
	}
	if drawBody == nil {
		t.Fatal("Notice has no Draw method to check")
	}
	ast.Inspect(drawBody, func(x ast.Node) bool {
		ce, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		var name string
		switch fn := ce.Fun.(type) {
		case *ast.Ident:
			name = fn.Name
		case *ast.SelectorExpr:
			name = fn.Sel.Name
		}
		if name == "DrawUIText" || name == "DrawUITextBold" {
			t.Errorf("Notice.Draw calls %s directly; text must be painted by a child Label/Button", name)
		}
		return true
	})
}

// ── Title wrapping ───────────────────────────────────────────────────────

// installDistinctTheme installs a theme whose severity and inverse tokens are
// all distinct, so a test can tell the on-accent tint from the fill. The zero
// theme every test would otherwise inherit makes every token equal. The
// themes package cannot be imported here (it blank-imports inputs through its
// generated catalog, closing an import cycle).
func installDistinctTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Warning:          color.RGBA{R: 0xff, G: 0xc4, B: 0x00, A: 0xff},
		OnWarning:        color.RGBA{R: 0x26, G: 0x1a, B: 0x00, A: 0xff},
		Error:            color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
		OnError:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		InversePrimary:   color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		InverseSurface:   color.RGBA{R: 0x30, G: 0x2f, B: 0x37, A: 0xff},
		InverseOnSurface: color.RGBA{R: 0xdf, G: 0xdc, B: 0xe4, A: 0xff},
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestNotice_LongTitleWrapsInsteadOfClipping pins the title-wrap contract:
// a title wider than the text column grows the notice vertically instead of
// clipping mid-glyph, the title label's laid-out height equals its wrapped
// measure, the body starts at or below the title's bottom, and no child
// escapes the notice's bounds. A title that fits keeps today's height.
func TestNotice_LongTitleWrapsInsteadOfClipping(t *testing.T) {
	long := "Select a widget to edit its fields"
	// Long enough to wrap in a 320px column with an action and close button
	// (the text column there is about 104px; the threshold stays well above
	// it so a metrics change cannot silently un-wrap the test).
	if render.MeasureUITextWidthBold(long) < 150 {
		t.Fatalf("test title unexpectedly narrow: %dpx", render.MeasureUITextWidthBold(long))
	}
	short := "Saved"

	longN := NewNotice("long", "The body text under the title")
	longN.SetTitle(long)
	longN.ActionLabel = "Edit"
	longN.Dismissible = true
	longN.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})

	shortN := NewNotice("short", "The body text under the title")
	shortN.SetTitle(short)
	shortN.ActionLabel = "Edit"
	shortN.Dismissible = true
	shortN.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})

	if longN.Measure(render.Constraints{MaxW: 320}).H <= shortN.Measure(render.Constraints{MaxW: 320}).H {
		t.Errorf("wrapped title did not grow the notice: long H %d <= short H %d",
			longN.Measure(render.Constraints{MaxW: 320}).H, shortN.Measure(render.Constraints{MaxW: 320}).H)
	}

	// The title label's laid-out height equals its wrapped measure at the
	// width Layout gave it.
	want := longN.titleLabel.Measure(render.Constraints{MaxW: longN.titleLabel.Bounds().W}).H
	if longN.titleLabel.Bounds().H != want {
		t.Errorf("title label bounds H %d, want its wrapped measure %d", longN.titleLabel.Bounds().H, want)
	}
	if longN.titleLabel.Bounds().H <= render.UITextHeight {
		t.Errorf("title label still one line tall: %d", longN.titleLabel.Bounds().H)
	}

	// The body starts at or below the title's bottom.
	if longN.bodyLabel.Bounds().Y < longN.titleLabel.Bounds().Bottom() {
		t.Errorf("body label Y %d overlaps the title bottom %d",
			longN.bodyLabel.Bounds().Y, longN.titleLabel.Bounds().Bottom())
	}

	// Every non-empty child lies inside the notice.
	nb := longN.Bounds()
	for name, c := range map[string]core.Widget{
		"icon": longN.icon, "title": longN.titleLabel, "body": longN.bodyLabel,
		"meta": longN.metaLabel, "action": longN.actionBtn, "close": longN.closeBtn,
	} {
		cb := c.Bounds()
		if cb.IsEmpty() {
			continue
		}
		if !nb.ContainsRect(cb) {
			t.Errorf("child %s bounds %v escape the notice %v", name, cb, nb)
		}
	}

	// A title that fits keeps today's height: one title line.
	if shortN.titleLabel.Bounds().H != render.UITextHeight {
		t.Errorf("short title label H %d, want one line %d", shortN.titleLabel.Bounds().H, render.UITextHeight)
	}
}

// TestNotice_MetaStaysOnFirstTitleLine pins the meta's position: one line,
// top-right, aligned to the title's first line even when the title wraps.
func TestNotice_MetaStaysOnFirstTitleLine(t *testing.T) {
	n := NewNotice("n", "The body text under the title")
	n.SetTitle("Select a widget to edit its fields")
	n.Meta = "2m"
	n.ActionLabel = "Edit"
	n.Dismissible = true
	n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})

	if n.titleLabel.Bounds().H <= render.UITextHeight {
		t.Fatalf("test title did not wrap: H %d", n.titleLabel.Bounds().H)
	}
	if n.metaLabel.Bounds().Y != n.titleLabel.Bounds().Y {
		t.Errorf("meta Y %d, want the title's first-line Y %d",
			n.metaLabel.Bounds().Y, n.titleLabel.Bounds().Y)
	}
	if n.metaLabel.Bounds().H != render.UITextHeight {
		t.Errorf("meta label H %d, want one line %d", n.metaLabel.Bounds().H, render.UITextHeight)
	}
}

// ── SetSeverity no longer pins Accent ────────────────────────────────────

// TestNotice_SetSeverityDoesNotPinAccent pins the Step 1 contract: the
// Severity field is authoritative and SetSeverity leaves the Accent override
// untouched, so paintColors is unchanged by it.
func TestNotice_SetSeverityDoesNotPinAccent(t *testing.T) {
	n := NewNotice("n", "hi")
	n.Surface = NoticeFilled
	n.SetSeverity(NoticeError)
	if !n.Accent.IsZero() {
		t.Errorf("SetSeverity pinned Accent to %v; it must stay zero", n.Accent)
	}

	// A direct Severity write (the path noticeWidgetForRow uses) is the
	// reference: SetSeverity must paint exactly what it paints.
	direct := NewNotice("d", "hi")
	direct.Surface = NoticeFilled
	direct.Severity = NoticeError
	directAcc, directFg, directBg := direct.paintColors()
	accent, textFg, bg := n.paintColors()
	if accent != directAcc || textFg != directFg || bg != directBg {
		t.Errorf("SetSeverity paints differently from a direct Severity write: %v/%v/%v vs %v/%v/%v",
			accent, textFg, bg, directAcc, directFg, directBg)
	}
	tok := theme.Active().Tokens
	if accent != tok.OnError || textFg != tok.OnError || bg != tok.Error {
		t.Errorf("Filled/Error paintColors = %v/%v/%v, want OnError/OnError/Error", accent, textFg, bg)
	}
}

// TestNotice_FilledIconAndActionAreVisible pins the Filled contract after
// SetSeverity: the icon, action and close tint in the on-accent colour,
// never the fill colour (which would make them invisible).
func TestNotice_FilledIconAndActionAreVisible(t *testing.T) {
	installDistinctTheme(t)
	for _, tc := range []struct {
		sev    NoticeSeverity
		accent color.RGBA
		fill   color.RGBA
	}{
		{NoticeWarning, theme.Active().Tokens.OnWarning, theme.Active().Tokens.Warning},
		{NoticeError, theme.Active().Tokens.OnError, theme.Active().Tokens.Error},
	} {
		n := NewNotice("n", "Something happened")
		n.Surface = NoticeFilled
		n.SetSeverity(tc.sev)
		n.ActionLabel = "Undo"
		n.Dismissible = true
		n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 80})
		s := canvas.NewCPUSurface(320, 80)
		n.Draw(s)

		if got := n.icon.TextColor.Resolve(theme.Active().Tokens); got != tc.accent {
			t.Errorf("%v: icon tint %v, want on-accent %v", tc.sev, got, tc.accent)
		}
		if got := *n.actionBtn.NormalStyle.TextColor; got != tc.accent {
			t.Errorf("%v: action flat tint %v, want on-accent %v", tc.sev, got, tc.accent)
		}
		if got := *n.closeBtn.NormalStyle.TextColor; got != tc.accent {
			t.Errorf("%v: close flat tint %v, want on-accent %v", tc.sev, got, tc.accent)
		}
		if n.icon.TextColor.Resolve(theme.Active().Tokens) == tc.fill {
			t.Errorf("%v: icon tint equals the fill %v (invisible)", tc.sev, tc.fill)
		}
	}
}

// TestNotice_InverseUsesInversePrimaryAccent pins the Inverse contract: the
// accent is InversePrimary (or Primary when unset) whatever the severity.
func TestNotice_InverseUsesInversePrimaryAccent(t *testing.T) {
	installDistinctTheme(t)
	tok := theme.Active().Tokens
	want := tok.InversePrimary
	if (color.RGBA{}) == want {
		want = tok.Primary
	}
	if (color.RGBA{}) == want {
		t.Skip("theme has no inverse accent to assert")
	}
	for _, sev := range []NoticeSeverity{NoticeInfo, NoticeSuccess, NoticeWarning, NoticeError} {
		n := NewNotice("n", "hi")
		n.Surface = NoticeInverse
		n.SetSeverity(sev)
		n.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 60})
		s := canvas.NewCPUSurface(320, 60)
		n.Draw(s)
		if got := n.icon.TextColor.Resolve(tok); got != want {
			t.Errorf("%v: inverse icon tint %v, want InversePrimary %v", sev, got, want)
		}
	}
}
