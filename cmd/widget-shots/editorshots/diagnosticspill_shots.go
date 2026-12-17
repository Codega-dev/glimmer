package editorshots

import (
	"fmt"

	"context"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// diagnosticsPillShots are the DiagnosticsPill scenes: none, a few, many, and
// the open list. Each sits after the name in an invented file strip, where a host
// puts it.
func diagnosticsPillShots() []Shot {
	return []Shot{
		shotDiagnosticsPill("diagnostics-pill-none",
			"A file with no problems: the pill is hidden, the strip shows only the file name",
			"A bordered strip holding the file name \"garden-notes.md\" at the left and nothing after it.",
			330, false, pillDiagnostics(0, 0)),
		shotDiagnosticsPill("diagnostics-pill-few",
			"A few problems: two errors and a warning",
			"After the file name in the strip a red-tinted pill with an error icon and \"2 errors, 1 warning\", and beside it a small arrow-down icon button.",
			330, false, pillDiagnostics(2, 1)),
		shotDiagnosticsPill("diagnostics-pill-warnings",
			"Only warnings: the pill takes the warning colours",
			"After the file name in the strip an amber-tinted pill with a warning icon and \"2 warnings\", and beside it a small arrow-down icon button.",
			330, false, pillDiagnostics(0, 2)),
		shotDiagnosticsPill("diagnostics-pill-many",
			"Many problems: the count grows, the pill stays one line",
			"After the file name in the strip a red-tinted pill with an error icon and \"24 errors, 7 warnings\", and beside it a small arrow-down icon button.",
			330, false, pillDiagnostics(24, 7)),
		shotDiagnosticsPill("diagnostics-pill-open",
			"The open list: whole-file, page-setting and text problems, errors first, each with where it is",
			"Below the pill a menu of five rows with an error or warning icon each: \"Front matter is not valid YAML.\" over \"Whole file\"; \"Title is required.\" over \"Page settings · Title\"; two text errors, \"Link to /guides/setup is broken.\" over \"links\" and \"Heading levels skip from 2 to 4.\" over \"headings\"; and last a warning, \"Position should be a number.\", over \"Page settings · Position\". The pill above reads \"4 errors, 1 warning\".",
			330, true, pillList()),
	}
}

func pillDiagnostics(errs, warns int) []editors.Diagnostic {
	var out []editors.Diagnostic
	for i := 0; i < errs; i++ {
		d := editors.Diagnostic{Severity: editors.SeverityError, Message: fmt.Sprintf("Link %d points to a page that does not exist.", i+1), Source: "links"}
		out = append(out, d)
	}
	for i := 0; i < warns; i++ {
		out = append(out, editors.Diagnostic{Severity: editors.SeverityWarning, Message: fmt.Sprintf("Image %d has no description.", i+1), Source: "images"})
	}
	return out
}

// pillList is the open scene's mix of problems.
func pillList() []editors.Diagnostic {
	return []editors.Diagnostic{
		{Severity: editors.SeverityWarning, Message: "Position should be a number.", MetaKey: "weight"},
		{Severity: editors.SeverityError, Message: "Link to /guides/setup is broken.", Source: "links"},
		{Severity: editors.SeverityError, Message: "Title is required.", MetaKey: "title"},
		{Severity: editors.SeverityError, Message: "Front matter is not valid YAML.", WholeFile: true},
		{Severity: editors.SeverityError, Message: "Heading levels skip from 2 to 4.", Source: "headings"},
	}
}

// pillScene is a file strip with a pill at its end, on a fixed canvas, so an
// open list has room below it. It paints the list through DrawOverlay, which
// the headless harness invokes after the main tree.
type pillScene struct {
	*core.BaseWidget
	strip *inputs.Container
	pill  *editors.DiagnosticsPill
	w, h  int
	open  bool
}

func (s *pillScene) Measure(render.Constraints) render.Size { return render.Size{W: s.w, H: s.h} }

func (s *pillScene) Layout(r render.Rect) {
	s.SetBounds(r)
	size := s.strip.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	s.strip.Layout(render.Rect{X: r.X, Y: r.Y, W: r.W, H: size.H})
	if s.open {
		s.pill.OpenList() // no-op once open
	}
}

func (s *pillScene) Draw(screen canvas.Surface)        { s.strip.Draw(screen) }
func (s *pillScene) DrawOverlay(screen canvas.Surface) { s.pill.DrawOverlay(screen) }

// shotDiagnosticsPill builds one scene over diags, on a canvas of 420 by h.
func shotDiagnosticsPill(name, desc, expect string, h int, open bool, diags []editors.Diagnostic) Shot {
	const w = 420
	return Shot{
		Name: name, W: w, H: h, Desc: desc, Expect: expect,
		Make: func() core.Widget {
			if open {
				// The list opens on the popup layer, which needs a dispatcher.
				d := dispatch.NewDispatcher()
				d.AttachPopupLayer(popup.NewLayer())
				dispatch.SetActiveDispatcher(d)
			}
			ed := editors.NewEditor("pill-shot-editor", editors.MarkdownFlavor{FrontMatter: true})
			ed.Reload("---\ntitle: Garden notes\n---\nBody text.\n")
			ed.AddValidator(func(_ context.Context, _ editors.Node) []editors.Diagnostic { return diags })
			p := editors.NewDiagnosticsPill("pill-shot")
			p.SetFieldLabels(map[string]string{"title": "Title", "weight": "Position"})
			p.Bind(ed)
			ed.ValidateNow()

			tok := theme.Active().Tokens
			strip := inputs.NewContainer("pill-shot-strip")
			strip.SetVariant(theme.ContainerOutlined)
			strip.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitDefault)))
			file := inputs.NewLabel("pill-shot-file", "garden-notes.md")
			strip.AddChild(file)
			strip.AddChild(p)
			// The spacer keeps the pill off the canvas edge, so its open list
			// has room to the right of it.
			spacer := inputs.NewLabel("pill-shot-spacer", "")
			spacer.SetStretch(1, 0)
			strip.AddChild(spacer)

			s := &pillScene{BaseWidget: core.NewBaseWidget(name + "-scene"), strip: strip, pill: p, w: w - 2*shotInset, h: h - 2*shotInset, open: open}
			s.SetSelf(s)
			return s
		},
	}
}
