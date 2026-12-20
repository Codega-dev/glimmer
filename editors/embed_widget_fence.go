package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// RegisterWidgetFence registers a read-only widget fence: a fenced code block
// whose info string's first word equals the first word of info renders as the
// widget that build returns for the fence body, instead of a code block. build
// receives the fence body and returns the widget; it is called lazily on first
// use and its result is reused on every call to Widget(). A nil build removes
// any registration for info (RegisterFenceEmbed(info, nil)).
//
// **invariant:** the registered fence never commits its body — it is a view of
// its body, and Widget() returns the same *core.Widget for the renderer's
// lifetime (or nil when build returns nil, in which case Measure reports one
// text line of height and Paint does nothing).
func RegisterWidgetFence(info string, build func(body string) core.Widget) {
	if build == nil {
		RegisterFenceEmbed(info, nil)
		return
	}
	RegisterFenceEmbed(info, func(info, body string, host FenceEmbedHost) FenceEmbed {
		_ = host
		return &widgetFence{info: info, body: body, widget: build(body)}
	})
}

// widgetFence is the unexported FenceEmbed (and InteractiveEmbed) a
// RegisterWidgetFence registration produces.
type widgetFence struct {
	info   string
	body   string
	widget core.Widget
}

func (f *widgetFence) Kind() string {
	fields := strings.Fields(f.info)
	if len(fields) == 0 {
		return f.info
	}
	return fields[0]
}

func (f *widgetFence) Body() string { return f.body }

func (f *widgetFence) Widget() core.Widget { return f.widget }

func (f *widgetFence) Measure() render.Size {
	if f.widget == nil {
		return render.Size{H: render.BasicTextHeight}
	}
	return f.widget.Measure(render.Constraints{})
}

// measureAt makes the fence width-aware so its height can follow the content
// width the editor gives it, mirroring how a child widget is measured.
func (f *widgetFence) measureAt(maxW int) render.Size {
	if f.widget == nil {
		return render.Size{H: render.BasicTextHeight}
	}
	return f.widget.Measure(render.Constraints{MaxW: maxW})
}

// laysOut reports that the embed's widget must be laid out at its place when
// it owns one.
func (f *widgetFence) laysOut() bool { return f.widget != nil }

func (f *widgetFence) Paint(canvas.Surface, render.Point) {}

var _ FenceEmbed = (*widgetFence)(nil)
var _ InteractiveEmbed = (*widgetFence)(nil)
var _ widthAwareFence = (*widgetFence)(nil)
var _ layoutFence = (*widgetFence)(nil)
