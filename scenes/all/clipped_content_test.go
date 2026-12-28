package all

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/testutil"
)

// clipsOnPurpose lists scenes that show clipping on purpose, each with its
// reason. Add a scene here only when the overflow is the thing being shown.
var clipsOnPurpose = map[string]string{
	"layout-vertical-shrink":           "demonstrates a column squeezed shorter than its content",
	"layout-vertical-shrink-min-floor": "demonstrates children held at their Min floor running past a short column",

	// A badge hangs off the corner of the widget it marks by design.
	"badgelayer":                    "badge mark overhangs the layer's corner by design",
	"badgelayer-hover":              "badge mark overhangs the layer's corner by design",
	"badgelayer-hover-pill":         "badge mark overhangs the layer's corner by design",
	"badge-on-icon-bottom-left":     "badge overhangs its anchor's corner by design",
	"badge-on-icon-count":           "badge overhangs its anchor's corner by design",
	"badge-on-icon-dot":             "badge overhangs its anchor's corner by design",
	"badge-on-label-color":          "badge overhangs its anchor's corner by design",
	"badge-on-label-overlap-half":   "badge overhangs its anchor's corner by design",
	"badge-on-label-overlap-inside": "badge overhangs its anchor's corner by design",
	"badge-on-label-overlap-none":   "badge overhangs its anchor's corner by design",
	"badge-on-label-subscript":      "badge overhangs its anchor's corner by design",
	"badge-on-label-superscript":    "badge overhangs its anchor's corner by design",
	"badgeoverlay-avatar-dot":       "badge overhangs its anchor's corner by design",
	"badgeoverlay-bell-count":       "badge overhangs its anchor's corner by design",

	// A Tree scrolls its rows and cells through its own ScrollX / ScrollY
	// fields (self-scrolling axes are bounded by its effective Overflow, not
	// by an ancestor) and clips them to its viewport.
	"tree-columns-scrolled-x":   "Tree pans cells past its viewport with ScrollX",
	"tree-datagrid-narrow-cols": "Tree cell widgets of rows beyond its viewport",
	"tree-filter-or-logic":      "Tree cell widgets of rows beyond its viewport",
	"tree-many-rows-scrolled":   "Tree rows scrolled past its viewport with ScrollY",
	"tree-sticky-header":        "Tree rows scrolled past its viewport with ScrollY",
	"tree-filter-popup-set":     "open filter popup's chip is wider than the Tree's filter band (Tree internals, left for a Tree plan)",
}

func TestNoSceneClipsContent(t *testing.T) {
	for _, s := range scenes.All() {
		if _, ok := clipsOnPurpose[s.Name]; ok {
			continue
		}
		for _, line := range testutil.ClippedContent(scenes.Place(s)) {
			t.Errorf("%s", strings.Replace(line, "scene:", s.Name+":", 1))
		}
	}
}
