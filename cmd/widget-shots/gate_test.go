// Screenshot gate: every PNG committed under docs/shots must have a scene
// that draws it, match that scene's render pixel for pixel, and keep its
// subject inside the canvas. See "Screenshot gate" in
// docs/kb/testing-and-conformance.md for the split between the -short run
// (producer mapping, name collisions, determinism) and the full run.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// shotsDir is the committed-shot directory, relative to this package.
const shotsDir = "../../docs/shots"

// lightScenes returns exactly the set the binary renders: the registry plus
// the notificationlist scenes the binary appends.
func lightScenes() []scenes.Scene { return allScenes() }

// renderUnder draws scene under th and restores the previously active theme,
// so sequential tests each pick their theme without leaking it.
func renderUnder(th *theme.Theme, s scenes.Scene) *image.RGBA {
	prev := theme.Active()
	theme.SetTheme(th)
	defer theme.SetTheme(prev)
	return scenes.Render(s)
}

// loadPNG decodes path into a normalized *image.RGBA: origin at (0,0),
// tightly packed, so Pix compares directly against scenes.Render output.
func loadPNG(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out, nil
}

// sceneMap indexes scenes by name.
func sceneMap(ss []scenes.Scene) map[string]scenes.Scene {
	m := make(map[string]scenes.Scene, len(ss))
	for _, s := range ss {
		m[s.Name] = s
	}
	return m
}

// dateDependentPrefixes names scene families whose render reads the wall
// clock, so an exact pixel comparison would fail the day after regeneration:
//   - calendar-, datepicker-, datetimepicker-, daterange-: the Calendar
//     widget rings "today" (datetime/calendar.go:495 draws the ring against
//     time.Now(); :161 defaults an unset display to the current month), and
//     the picker scenes embed Calendars.
//   - notificationlist-: each row stamps formatRelativeTime(time.Now(), t)
//     (inputs/notificationlist.go:606), fed by the shots' time.Now() feed
//     (cmd/widget-shots/notificationlistshots/notificationlistshots.go:137).
//   - chart-time-range: TimeSpanPicker resolves its span against the clock on
//     every read (charts/timerange.go:133).
//
// Checked and deliberately absent: datefield-, timefield-, datetimefield-
// and timepicker- pin fixed values and read the clock only in interaction
// handlers (segmented_field.go cycle, date_time_picker.go clock subscription),
// never in the paint path; digital/analog clocks draw their set value; no
// tree- scene carries a value the adaptive renderer resolves against today
// (tree cells hold fixed past dates; timefmt.Detect only accepts full
// YYYY-MM-DD forms, so fileexplorer-style "Apr 2" labels never detect).
// The entry list shrinks when the widgets gain a settable clock (an owner
// decision, see the report to the owner).
var dateDependentPrefixes = []string{
	"calendar-",
	"datepicker-",
	"datetimepicker-",
	"daterange-",
	"notificationlist-",
	"chart-time-range",
	"timeline-",
}

// isDateDependent reports whether scene name falls under dateDependentPrefixes.
func isDateDependent(name string) bool {
	for _, p := range dateDependentPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// identicalBacklog maps "a|b" (names sorted) to the one-line reason two
// scenes still render byte-identical PNGs. Shrink-only, like the conformance
// backlogs: an entry whose scenes no longer render identically fails the
// test as stale — delete the line instead of keeping it. Never add; burn
// down.
var identicalBacklog = map[string]string{
	// The Stack Filled / Stack Outlined catalog variants resolve to the same
	// Filled / Outlined notice surface the surface shots show: the same
	// banner by construction. Owned by the notificationlist workstream.
	"notificationlist-stack-filled|notificationlist-surface-filled":     "Stack Filled resolves to the same Filled notice surface",
	"notificationlist-stack-outlined|notificationlist-surface-outlined": "Stack Outlined resolves to the same Outlined notice surface",
	// The default spacer commits to a single horizontal spring (see the
	// shot Desc): identical to the horizontal spacer by intent.
	"spacer-default|spacer-hspacer": "default spacer is the horizontal spacer by intent",
	// The resizable shot's own Expect says it looks identical to tree-3col:
	// the resize affordance has no resting chrome. Identical by intent.
	"tree-3col|tree-3col-resizable": "resize affordance has no resting chrome, by intent",
	// Rest states with nothing selected and no menu open: flat (default mode,
	// no selection), SelectionNone, and the state-only row-menu check (whose
	// Expect declares it identical to tree-3rows-flat). Identical until a
	// selected/open state is staged. Owned by the tree shots workstream.
	"tree-3rows-flat|tree-selection-none":    "rest states with no selection: identical until a selected state is staged",
	"tree-3rows-flat|tree-with-row-menu":     "row-menu check is state-only by intent (see its Expect)",
	"tree-selection-none|tree-with-row-menu": "rest states with no selection and no open menu",
}

// edgeBacklog maps a scene name to the one-line reason its subject still
// touches the canvas edge. Shrink-only, like the conformance backlogs: an
// entry whose scene stays off the edge (or is gone) fails the test as stale
// — delete the line instead of keeping it. Never add; burn down.
var edgeBacklog = map[string]string{
	// Modal colour-picker dialogs open against the full canvas, so the scrim
	// fills it by design (see the scrim-shots comment in colorpickershots).
	"colorpicker-dialog-custom": "full-canvas scrim",
	"colorpicker-dialog-nolink": "full-canvas scrim",
	"colorpicker-dialog-themes": "full-canvas scrim",
	// Modal dialogs open against the full canvas (newDialogScene lays the
	// dialog out on sceneW x sceneH regardless of the harness inset), so the
	// scrim fills it by design. The non-modal banner instead anchors full
	// width flush to the bottom edge by design (see its Expect).
	"dialog-basic":       "full-canvas scrim",
	"dialog-form":        "full-canvas scrim",
	"dialog-fullscreen":  "full-canvas scrim",
	"dialog-layout-host": "full-canvas scrim",
	"dialog-non-modal":   "bottom-anchored full-width banner flush to the canvas edge by design",
	"dialog-scrollable":  "full-canvas scrim",
	"dialog-size-md":     "full-canvas scrim",
	"dialog-size-xs":     "full-canvas scrim",
	// The showcase document is taller than its canvas: the last paragraph
	// runs past the bottom edge. Owned by the editor shots workstream
	// (shorten the doc or grow the canvas).
	"editor-block-spacing": "showcase document runs past the canvas bottom",
	// The rename dialog sizes its scrim from rootSize (the harness root
	// bounds, 384x332) instead of the 400x340 canvas, so the wash starts at
	// the origin but stops short of the right and bottom edges. Owned by the
	// fileexplorer/dialog workstream.
	"fileexplorer-rename": "rename dialog scrim sizes from the harness root bounds instead of the canvas",
	// The popups open wider than the tree they open from and run past the
	// right edge; the saved-filter popovers drop past the bottom edge.
	// Owned by the tree shots workstream.
	"tree-bulk-edit-popup":           "popup larger than the tree it opens from",
	"tree-bulk-edit-popup-no-common": "popup larger than the tree it opens from",
	"tree-filter-popup-set":          "popup larger than the tree it opens from",
	"tree-saved-menu":                "saved-filter popover extends past the canvas bottom",
	"tree-saved-save":                "saved-filter popover extends past the canvas bottom",
	"tree-saved-save-shared":         "saved-filter popover extends past the canvas bottom",
}

// TestEveryCommittedShotHasAProducer runs under -short (no rendering): every
// *.png in docs/shots is either a scene name or a scene name plus the -dark
// suffix. A file with no producer is either deleted drift or a factory that
// needs restoring — never silent.
func TestEveryCommittedShotHasAProducer(t *testing.T) {
	theme.SetTheme(themes.Light())
	byName := sceneMap(lightScenes())
	entries, err := os.ReadDir(shotsDir)
	if err != nil {
		t.Fatalf("read %s: %v", shotsDir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			continue
		}
		stem := strings.TrimSuffix(e.Name(), ".png")
		if _, ok := byName[stem]; ok {
			continue
		}
		if strings.HasSuffix(stem, "-dark") {
			if _, ok := byName[strings.TrimSuffix(stem, "-dark")]; ok {
				continue
			}
		}
		t.Errorf("docs/shots/%s has no producer scene: delete it, or restore the factory that drew it", e.Name())
	}
}

// TestNoSceneNameCollidesWithItsDarkRender runs under -short: no scene name S
// may coexist with a scene named S+"-dark", since the -dark flag's output for
// S would overwrite it.
func TestNoSceneNameCollidesWithItsDarkRender(t *testing.T) {
	theme.SetTheme(themes.Light())
	byName := sceneMap(lightScenes())
	var collisions []string
	for name := range byName {
		if _, ok := byName[name+"-dark"]; ok {
			collisions = append(collisions, name)
		}
	}
	sort.Strings(collisions)
	for _, name := range collisions {
		t.Errorf("scene %q collides with its dark render: scenes %q and %q both claim %s-dark.png", name, name, name+"-dark", name)
	}
}

// deterministicScenes is the spread of widget kinds TestRenderIsDeterministic
// renders twice: none reads the wall clock in its paint path.
var deterministicScenes = []string{
	"textinput-outlined",
	"checkbox",
	"avatar-initials",
	"togglebutton-group",
	"skeleton-text",
	"drawer-permanent",
	"backdrop",
	"kanban-board",
	"kanban-board-compact",
	"kanban-card-settings",
	"tree-3col",
	"combobox-open",
	"dialog-basic",
	"tooltip-plain",
}

// TestRenderIsDeterministic runs under -short: each listed scene renders
// byte-identical Pix twice under the light theme. The shot harness draws on
// the CPU backend (canvas.NewCPUSurface) with embedded fonts, so there is no
// GPU or font drift to absorb — exact equality is the bar.
func TestRenderIsDeterministic(t *testing.T) {
	theme.SetTheme(themes.Light())
	byName := sceneMap(lightScenes())
	light := themes.Light()
	for _, name := range deterministicScenes {
		s, ok := byName[name]
		if !ok {
			t.Errorf("deterministic scene %q is gone: rename the entry, never skip it", name)
			continue
		}
		first := renderUnder(light, s)
		second := renderUnder(light, s)
		if !bytes.Equal(first.Pix, second.Pix) {
			t.Errorf("scene %q rendered different pixels on consecutive runs", name)
		}
	}
}

// TestEveryProducerHasACommittedShot is skipped under -short: every scene must
// have docs/shots/<name>.png, so a new scene cannot land unshot.
func TestEveryProducerHasACommittedShot(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the committed PNG set")
	}
	theme.SetTheme(themes.Light())
	var missing []string
	for _, s := range lightScenes() {
		if _, err := os.Stat(filepath.Join(shotsDir, s.Name+".png")); err != nil {
			missing = append(missing, s.Name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("%d scenes have no committed shot: %s\nregenerate with `go run ./cmd/widget-shots` from the repository root and commit `docs/shots`", len(missing), strings.Join(firstN(missing, 40), ", "))
	}
}

// exactCompare returns "" when actual and golden are pixel-identical, else a
// one-line reason: a dimension mismatch is its own line.
func exactCompare(actual, golden *image.RGBA) string {
	if actual.Bounds().Dx() != golden.Bounds().Dx() || actual.Bounds().Dy() != golden.Bounds().Dy() {
		return "dimensions differ"
	}
	if bytes.Equal(actual.Pix, golden.Pix) {
		return ""
	}
	changed := 0
	for i := 0; i < len(actual.Pix); i += 4 {
		if actual.Pix[i] != golden.Pix[i] || actual.Pix[i+1] != golden.Pix[i+1] || actual.Pix[i+2] != golden.Pix[i+2] || actual.Pix[i+3] != golden.Pix[i+3] {
			changed++
		}
	}
	return fmt.Sprintf("%d pixels differ", changed)
}

// compareScene renders s under th and compares exactly against path, unless
// the scene is date-dependent (dimension-only check plus a log line). It
// returns "" on match, else a one-line failure.
func compareScene(s scenes.Scene, th *theme.Theme, path string) string {
	actual := renderUnder(th, s)
	golden, err := loadPNG(path)
	if err != nil {
		return "missing committed PNG"
	}
	if actual.Bounds().Dx() != golden.Bounds().Dx() || actual.Bounds().Dy() != golden.Bounds().Dy() {
		return "dimensions differ"
	}
	if isDateDependent(s.Name) {
		return ""
	}
	return exactCompare(actual, golden)
}

// failCurrent fails once with the count, the first 40 names, and the
// regenerate sentence.
func failCurrent(t *testing.T, failures []string) {
	t.Helper()
	if len(failures) == 0 {
		return
	}
	sort.Strings(failures)
	t.Fatalf("%d committed shots are stale or missing: %s\nregenerate with `go run ./cmd/widget-shots` from the repository root and commit `docs/shots`", len(failures), strings.Join(firstN(failures, 40), ", "))
}

func firstN(ss []string, n int) []string {
	if len(ss) > n {
		return ss[:n]
	}
	return ss
}

// TestCommittedShotsAreCurrent is skipped under -short: every scene renders
// under the light theme and must match its committed PNG pixel for pixel.
// Date-dependent families get a dimension-only check (logged). Collects every
// failing name, then fails once with the count, the first 40 names, and the
// regenerate sentence.
func TestCommittedShotsAreCurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the committed PNG set")
	}
	theme.SetTheme(themes.Light())
	light := themes.Light()
	var failures []string
	for _, s := range lightScenes() {
		reason := compareScene(s, light, filepath.Join(shotsDir, s.Name+".png"))
		if isDateDependent(s.Name) {
			t.Logf("date-dependent %s: dimension check only (%s)", s.Name, reasonOrOK(reason))
		}
		if reason != "" {
			failures = append(failures, s.Name+": "+reason)
		}
	}
	failCurrent(t, failures)
}

func reasonOrOK(reason string) string {
	if reason == "" {
		return "ok"
	}
	return reason
}

// TestCommittedDarkShotsAreCurrent is skipped under -short: for every
// committed X-dark.png where X is a scene, X renders under the dark theme and
// must match exactly (same date-dependence rule as the light set).
func TestCommittedDarkShotsAreCurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the committed PNG set")
	}
	theme.SetTheme(themes.Light())
	byName := sceneMap(lightScenes())
	entries, err := os.ReadDir(shotsDir)
	if err != nil {
		t.Fatalf("read %s: %v", shotsDir, err)
	}
	dark := themes.Dark()
	var failures []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "-dark.png") {
			continue
		}
		base := strings.TrimSuffix(e.Name(), "-dark.png")
		s, ok := byName[base]
		if !ok {
			continue // owned by TestEveryCommittedShotHasAProducer
		}
		reason := compareScene(s, dark, filepath.Join(shotsDir, e.Name()))
		if isDateDependent(s.Name) {
			t.Logf("date-dependent %s-dark: dimension check only (%s)", base, reasonOrOK(reason))
		}
		if reason != "" {
			failures = append(failures, base+"-dark: "+reason)
		}
	}
	failCurrent(t, failures)
}

// TestNoTwoShotsRenderIdentically is skipped under -short: renders all scenes
// under light, hashes Pix, and fails for any group of two or more scenes with
// equal hashes unless every pair of the group is in identicalBacklog. A
// backlog entry whose scenes no longer render identically fails as stale.
func TestNoTwoShotsRenderIdentically(t *testing.T) {
	if testing.Short() {
		t.Skip("renders every scene")
	}
	theme.SetTheme(themes.Light())
	light := themes.Light()
	byHash := map[string][]string{}
	for _, s := range lightScenes() {
		img := renderUnder(light, s)
		sum := sha256.Sum256(img.Pix)
		// Hash the canvas size too: two blank canvases of different sizes are
		// different shots, not identical ones.
		sum = sha256.Sum256([]byte(hex.EncodeToString(sum[:]) + img.Bounds().String()))
		byHash[hex.EncodeToString(sum[:])] = append(byHash[hex.EncodeToString(sum[:])], s.Name)
	}
	pairKey := func(a, b string) string {
		if a > b {
			a, b = b, a
		}
		return a + "|" + b
	}
	var failures []string
	for _, group := range byHash {
		if len(group) < 2 {
			continue
		}
		sort.Strings(group)
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				if _, ok := identicalBacklog[pairKey(group[i], group[j])]; !ok {
					failures = append(failures, group[i]+" renders identically to "+group[j])
				}
			}
		}
	}
	rendered := map[string]*image.RGBA{}
	render := func(name string, byName map[string]scenes.Scene) *image.RGBA {
		if img, ok := rendered[name]; ok {
			return img
		}
		img := renderUnder(light, byName[name])
		rendered[name] = img
		return img
	}
	byName := sceneMap(lightScenes())
	for key := range identicalBacklog {
		parts := strings.SplitN(key, "|", 2)
		if len(parts) != 2 {
			failures = append(failures, "identicalBacklog entry "+key+" is malformed")
			continue
		}
		a, okA := byName[parts[0]]
		b, okB := byName[parts[1]]
		if !okA || !okB {
			failures = append(failures, "identicalBacklog entry "+key+" names a gone scene: remove it")
			continue
		}
		if !bytes.Equal(render(a.Name, byName).Pix, render(b.Name, byName).Pix) {
			failures = append(failures, "identicalBacklog entry "+key+" no longer renders identically: remove it")
		}
	}
	sort.Strings(failures)
	for _, f := range failures {
		t.Error(f)
	}
}

// sceneBackground replicates the page fill scenes.Render paints before the
// subject, so the edge check compares against the same ground.
func sceneBackground() color.RGBA {
	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	return bg
}

// TestSubjectsStayOffTheCanvasEdge is skipped under -short: renders all
// scenes under light and fails for any whose subject touches the canvas edge
// unless the name is in edgeBacklog. A backlog entry whose scene stays off
// the edge (or is gone) fails as stale.
func TestSubjectsStayOffTheCanvasEdge(t *testing.T) {
	if testing.Short() {
		t.Skip("renders every scene")
	}
	theme.SetTheme(themes.Light())
	light := themes.Light()
	byName := sceneMap(lightScenes())
	touched := map[string]string{}
	for _, s := range lightScenes() {
		img := renderUnder(light, s)
		if edges := scenes.TouchedEdges(img, sceneBackground()); edges != "" {
			touched[s.Name] = edges
		}
	}
	var failures []string
	names := make([]string, 0, len(touched))
	for name := range touched {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, ok := edgeBacklog[name]; !ok {
			failures = append(failures, name+" touches the canvas edge ("+touched[name]+")")
		}
	}
	for name := range edgeBacklog {
		s, ok := byName[name]
		if !ok {
			failures = append(failures, "edgeBacklog entry "+name+" names a gone scene: remove it")
			continue
		}
		img := renderUnder(light, s)
		if edges := scenes.TouchedEdges(img, sceneBackground()); edges == "" {
			failures = append(failures, "edgeBacklog entry "+name+" stays off the edge now: remove it")
		}
	}
	sort.Strings(failures)
	for _, f := range failures {
		t.Error(f)
	}
}
