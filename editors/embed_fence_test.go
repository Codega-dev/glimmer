package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// fenceStub is a minimal interactive FenceEmbed a host might register: it
// records what it was built with, owns a widget, and can drive CommitBody
// like a host widget's config-change path would.
type fenceStub struct {
	info, body string
	host       FenceEmbedHost
	widget     *core.BaseWidget
}

func (s *fenceStub) Kind() string                       { return "fence:" + s.info }
func (s *fenceStub) Measure() render.Size               { return render.Size{W: 120, H: 48} }
func (s *fenceStub) Paint(canvas.Surface, render.Point) {}
func (s *fenceStub) Body() string                       { return s.body }
func (s *fenceStub) Widget() core.Widget                { return s.widget }

// commitBody is the host-side gesture: update own state, then persist
// through the host handle (Body must reflect the committed value — the
// FenceEmbed contract).
func (s *fenceStub) commitBody(body string) {
	s.body = body
	s.host.CommitBody(body)
}

// fenceRecorder builds fenceStubs and remembers every instance so tests can
// observe rebuild-from-attrs (a rebuild appends a new stub).
type fenceRecorder struct{ built []*fenceStub }

func (rec *fenceRecorder) builder(info, body string, host FenceEmbedHost) FenceEmbed {
	s := &fenceStub{
		info: info, body: body, host: host,
		widget: core.NewBaseWidget("fence-w-" + nextNodeID()),
	}
	rec.built = append(rec.built, s)
	return s
}

// staticFenceStub is a FenceEmbed with no widget (does not implement
// InteractiveEmbed) — a purely painted embed.
type staticFenceStub struct{ info, body string }

func (s *staticFenceStub) Kind() string                       { return "fence:" + s.info }
func (s *staticFenceStub) Measure() render.Size               { return render.Size{W: 60, H: 20} }
func (s *staticFenceStub) Paint(canvas.Surface, render.Point) {}
func (s *staticFenceStub) Body() string                       { return s.body }

// registerFence registers a recorder-backed builder for key and unregisters
// it when the test ends, so the global registry never leaks across tests.
func registerFence(t *testing.T, key string) *fenceRecorder {
	t.Helper()
	rec := &fenceRecorder{}
	RegisterFenceEmbed(key, rec.builder)
	t.Cleanup(func() { RegisterFenceEmbed(key, nil) })
	return rec
}

// editorWithFenceEmbed builds an editor whose document is a single
// fence-embed paragraph, laid out and drawn so embedBounds is populated.
func editorWithFenceEmbed(t *testing.T, editable bool, info, body string, build FenceEmbedBuilder) (*Editor, *EmbedNode) {
	t.Helper()
	e := NewEditor("e", MarkdownFlavor{})
	e.SetEditable(editable)
	doc := NewDocNode()
	p := NewParagraphNode()
	embed := newFenceEmbed(info, body, build)
	p.AppendChild(embed)
	doc.AppendChild(p)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	img := core.NewOffscreenSurface(600, 400)
	e.Draw(img)
	return e, embed
}

func TestFenceEmbed_ParseRoundTrip(t *testing.T) {
	registerFence(t, "fence-rt")
	f := MarkdownFlavor{}

	cases := []struct {
		name      string
		src       string
		wantEmbed bool
	}{
		{"registered fence becomes embed", "```fence-rt\n{\"cols\": 2}\n```", true},
		{"unregistered fence stays code block", "```mystery\nplain code\n```", false},
		{"bare fence stays code block", "```\nno info\n```", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := f.Parse(tc.src)
			blocks := doc.Children()
			if len(blocks) != 1 {
				t.Fatalf("blocks: got %d, want 1", len(blocks))
			}
			if tc.wantEmbed {
				kids := blocks[0].Children()
				if len(kids) != 1 {
					t.Fatalf("embed paragraph children: got %d, want 1", len(kids))
				}
				eb, ok := kids[0].(*EmbedNode)
				if !ok {
					t.Fatalf("registered fence should parse to an EmbedNode, got %T", kids[0])
				}
				if eb.Kind() != "fence" {
					t.Errorf("embed kind: got %q, want fence", eb.Kind())
				}
				if info, _ := eb.Attr(fenceInfoAttr).(string); info != "fence-rt" {
					t.Errorf("info attr: got %q, want fence-rt", info)
				}
				if body, _ := eb.Attr(fenceBodyAttr).(string); body != "{\"cols\": 2}" {
					t.Errorf("body attr: got %q, want the fence body", body)
				}
				if _, ok := eb.Renderer.(*fenceEmbedRenderer); !ok {
					t.Errorf("renderer: got %T, want *fenceEmbedRenderer", eb.Renderer)
				}
			} else if _, ok := blocks[0].(*CodeBlockNode); !ok {
				t.Fatalf("unregistered fence should stay a code block, got %T", blocks[0])
			}
			if got := f.Serialize(doc); got != tc.src {
				t.Errorf("round-trip: got %q, want %q", got, tc.src)
			}
		})
	}
}

func TestFenceEmbed_BuilderReceivesInfoBodyHost(t *testing.T) {
	rec := registerFence(t, "fence-args")
	doc := MarkdownFlavor{}.Parse("```fence-args\nbody-1\n```")
	// The builder runs lazily on first use; trigger it via Measure.
	blocks := doc.Children()
	if len(blocks) != 1 {
		t.Fatalf("blocks: got %d, want 1", len(blocks))
	}
	kids := blocks[0].Children()
	if len(kids) != 1 {
		t.Fatalf("embed paragraph children: got %d, want 1", len(kids))
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok {
		t.Fatalf("expected EmbedNode, got %T", kids[0])
	}
	_ = eb.Measure(render.Constraints{}, nil)
	if len(rec.built) != 1 {
		t.Fatalf("builder calls: got %d, want 1", len(rec.built))
	}
	s := rec.built[0]
	if s.info != "fence-args" || s.body != "body-1" {
		t.Errorf("builder args: info=%q body=%q, want fence-args/body-1", s.info, s.body)
	}
	if s.host == nil {
		t.Fatal("builder should receive a non-nil host")
	}
	// CommitBody before the embed is wired into an editor must be a no-op,
	// not a panic.
	s.host.CommitBody("early")
}

func TestFenceEmbed_CommitBodyOpUndoRedo(t *testing.T) {
	rec := registerFence(t, "fence-commit")
	e, embed := editorWithFenceEmbed(t, true, "fence-commit", "v1", rec.builder)
	defer e.Close()
	_ = e.Children() // wires CommitBody → SetEmbedAttr

	opsBefore := len(e.OpLog.History())
	rec.built[0].commitBody("v2")

	if got := len(e.OpLog.History()); got != opsBefore+1 {
		t.Fatalf("commit: OpLog grew to %d, want %d (one OpSetAttr)", got, opsBefore+1)
	}
	if got, _ := embed.Attr(fenceBodyAttr).(string); got != "v2" {
		t.Errorf("after commit: body attr = %q, want v2", got)
	}
	if got := (MarkdownFlavor{}).Serialize(e.Doc); got != "```fence-commit\nv2\n```" {
		t.Errorf("after commit: serialized = %q, want the new body", got)
	}

	fer := embed.Renderer.(*fenceEmbedRenderer)
	e.Undo()
	if got, _ := embed.Attr(fenceBodyAttr).(string); got != "v1" {
		t.Errorf("after undo: body attr = %q, want v1", got)
	}
	if got := fer.fe.Body(); got != "v1" {
		t.Errorf("after undo: renderer Body = %q, want v1 (rebuilt from attr)", got)
	}
	if got := (MarkdownFlavor{}).Serialize(e.Doc); got != "```fence-commit\nv1\n```" {
		t.Errorf("after undo: serialized = %q, want the old body", got)
	}

	e.Redo()
	if got, _ := embed.Attr(fenceBodyAttr).(string); got != "v2" {
		t.Errorf("after redo: body attr = %q, want v2", got)
	}
	if got := fer.fe.Body(); got != "v2" {
		t.Errorf("after redo: renderer Body = %q, want v2 (rebuilt from attr)", got)
	}
}

func TestFenceEmbed_SelfCommitDoesNotRebuild(t *testing.T) {
	// A commit issued by the host renderer itself must not trigger
	// syncEmbedRenderers to rebuild it — Body already matches the new attr
	// (mirror of the table's gridEqual short-circuit).
	rec := registerFence(t, "fence-self")
	e, embed := editorWithFenceEmbed(t, true, "fence-self", "v1", rec.builder)
	defer e.Close()
	_ = e.Children()

	fer := embed.Renderer.(*fenceEmbedRenderer)
	before := fer.fe
	rec.built[0].commitBody("v2")
	if fer.fe != before {
		t.Error("a self-commit must not rebuild the host renderer")
	}
}

func TestFenceEmbed_NilRendererRoundTripAndPaintSafe(t *testing.T) {
	// A fence embed in a process with no registered builder (e.g. replayed
	// attrs): serialization reads the attrs, and Measure/Paint fall back to
	// the placeholder without panicking.
	eb := NewEmbedNode(nil)
	eb.SetAttr("kind", "fence")
	eb.SetAttr(fenceInfoAttr, "fence-none")
	eb.SetAttr(fenceBodyAttr, "cfg")
	p := NewParagraphNode()
	p.AppendChild(eb)
	doc := NewDocNode()
	doc.AppendChild(p)

	if got := (MarkdownFlavor{}).Serialize(doc); got != "```fence-none\ncfg\n```" {
		t.Errorf("nil-renderer serialize: got %q, want the attr-backed fence", got)
	}
	sz := eb.Measure(render.Constraints{}, nil)
	if sz.W <= 0 || sz.H <= 0 {
		t.Errorf("nil-renderer Measure: got %+v, want a non-zero fallback", sz)
	}
	img := core.NewOffscreenSurface(50, 20)
	eb.Paint(img, render.Point{}, nil)
}

func TestFenceEmbed_InteractiveExposedInChildren(t *testing.T) {
	rec := registerFence(t, "fence-kids")
	for _, editable := range []bool{true, false} {
		mode := map[bool]string{true: "edit", false: "present"}[editable]
		t.Run(mode, func(t *testing.T) {
			e, embed := editorWithFenceEmbed(t, editable, "fence-kids", "v1", rec.builder)
			defer e.Close()
			fer := embed.Renderer.(*fenceEmbedRenderer)
			stub := fer.fe.(*fenceStub)

			found := false
			for _, w := range e.Children() {
				if w == core.Widget(stub.widget) {
					found = true
				}
			}
			if !found {
				t.Fatalf("Children() in %s mode should expose the fence embed's widget", mode)
			}
			b := stub.widget.Bounds()
			if b.W <= 0 || b.H <= 0 {
				t.Fatalf("fence widget bounds after Children(): %+v, want non-zero", b)
			}
		})
	}
}

func TestFenceEmbed_StaticRendererHasNoWidget(t *testing.T) {
	build := func(info, body string, host FenceEmbedHost) FenceEmbed {
		return &staticFenceStub{info: info, body: body}
	}
	RegisterFenceEmbed("fence-static", build)
	t.Cleanup(func() { RegisterFenceEmbed("fence-static", nil) })

	e, embed := editorWithFenceEmbed(t, false, "fence-static", "v1", build)
	defer e.Close()
	if w := embed.Renderer.(*fenceEmbedRenderer).Widget(); w != nil {
		t.Fatalf("a non-interactive FenceEmbed must yield a nil Widget, got %T", w)
	}
	for _, w := range e.Children() {
		if w == nil {
			t.Fatal("Children() must not contain a nil widget")
		}
	}
}

func TestFenceEmbed_MeasureFillsContentWidth(t *testing.T) {
	rec := registerFence(t, "fence-width")
	e, embed := editorWithFenceEmbed(t, true, "fence-width", "v1", rec.builder)
	defer e.Close()

	fer := embed.Renderer.(*fenceEmbedRenderer)
	if fer.maxW <= 0 {
		t.Fatal("layout should hand the fence embed the editor content width (maxW)")
	}
	if got := fer.Measure().W; got != fer.maxW {
		t.Errorf("Measure().W = %d, want %d (fill the content width)", got, fer.maxW)
	}
}
