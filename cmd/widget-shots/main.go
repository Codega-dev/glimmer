// widget-shots renders each MUI-aligned widget to a PNG under docs/shots/
// for visual side-by-side comparison against mui.com. Rendering goes straight
// to a pure-Go CPU surface (canvas.NewCPUSurface) — no ebiten, no window, no
// GPU command queue — so the tool builds and runs with CGO_ENABLED=0 on
// headless Linux (CI goldens, the wiki corpus).
package main

import (
	"flag"
	"fmt"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/accessshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/appshellshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/avatargroupshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/badgeshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/buttonshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/chipinputshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/chipshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/colorpickershots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/comboboxshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/datetimeshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/diagramshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/dialogshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/discussionshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/editorshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/emptystateshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/fabshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/fileexplorershots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/graphshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/layoutshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/menushots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/notificationlistshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/numberinputshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/steppershots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/switchshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/tabviewshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/textinputshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/tooltipshots"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/treeshots"
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/umlshots"
	"github.com/ricochet2200/glimmer/core"
	_ "github.com/ricochet2200/glimmer/editors/docx"
	_ "github.com/ricochet2200/glimmer/editors/golang"
	_ "github.com/ricochet2200/glimmer/editors/lsp"
	_ "github.com/ricochet2200/glimmer/editors/slidetext"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// renderOne draws a shot onto a fresh CPU surface at a small inset and encodes
// the PNG. No GPU, no frame loop — the pixels are ready the instant Draw returns.
// nameSuffix is appended to every PNG name (-dark sets "-dark").
var nameSuffix string

func renderOne(outDir string, s scenes.Scene) error {
	img := scenes.Render(s)

	out := filepath.Join(outDir, s.Name+nameSuffix+".png")
	f, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer f.Close()
	return png.Encode(f, img)
}

// allScenes returns exactly the set the tool renders: the registry plus the
// notificationlist scenes the binary appends. A test in package main calls
// it to see the same set.
func allScenes() []scenes.Scene {
	shots := scenes.All()

	// NotificationList scenes live in the notificationlistshots subpackage
	// (same pattern as Tree) but are deliberately NOT registered with the
	// scenes registry: they do not meet its uniform-canvas and sweep
	// properties. The binary appends them here instead.
	for _, ns := range notificationlistshots.All() {
		ns := ns
		shots = append(shots, scenes.Scene{
			Name: ns.Name, W: ns.W, H: ns.H,
			Make: func() core.Widget { return ns.Make() },
		})
	}
	return shots
}

func main() {
	// This tool renders hundreds of shots; -filter narrows a run to the shots
	// whose name contains a substring, which is what makes it usable for
	// iterating on one widget. -list prints the names without rendering.
	filter := flag.String("filter", "", "only render shots whose name contains this substring")
	list := flag.Bool("list", false, "print every shot name and exit without rendering")
	dark := flag.Bool("dark", false, "render with the dark theme; files get a -dark suffix")
	flag.Parse()

	theme.SetTheme(themes.Light())
	if *dark {
		theme.SetTheme(themes.Dark())
		nameSuffix = "-dark"
	}

	outDir := filepath.Join("docs", "shots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("mkdir %s: %v", outDir, err)
	}

	shots := allScenes()

	if *list {
		for _, s := range shots {
			fmt.Println(s.Name)
		}
		return
	}
	if *filter != "" {
		var kept []scenes.Scene
		for _, s := range shots {
			if strings.Contains(strings.ToLower(s.Name), strings.ToLower(*filter)) {
				kept = append(kept, s)
			}
		}
		if len(kept) == 0 {
			log.Fatalf("no shot name contains %q (use -list to see them)", *filter)
		}
		fmt.Printf("filter %q: rendering %d of %d shots\n", *filter, len(kept), len(shots))
		shots = kept
	}

	seen := map[string]string{}
	for _, s := range shots {
		out := s.Name + nameSuffix + ".png"
		if prev, ok := seen[out]; ok {
			log.Fatalf("output file collision: scenes %q and %q both write %s", prev, s.Name, out)
		}
		seen[out] = s.Name
	}

	for _, s := range shots {
		if err := renderOne(outDir, s); err != nil {
			log.Printf("%s: %v", s.Name, err)
			continue
		}
		fmt.Printf("ok  %s.png\n", s.Name)
	}

	if err := writeTreeVerification(filepath.Join("docs", "notes", "tree-verification.md")); err != nil {
		log.Fatalf("write tree-verification.md: %v", err)
	}
	fmt.Println("ok  tree-verification.md")

	if err := writeColumnMenuVerification(filepath.Join("docs", "notes", "columnmenu-verification.md")); err != nil {
		log.Fatalf("write columnmenu-verification.md: %v", err)
	}
	fmt.Println("ok  columnmenu-verification.md")

	if err := writeNumberInputVerification(filepath.Join("docs", "notes", "numberinput-verification.md")); err != nil {
		log.Fatalf("write numberinput-verification.md: %v", err)
	}
	fmt.Println("ok  numberinput-verification.md")

	if err := writeTextInputVerification(filepath.Join("docs", "notes", "textinput-verification.md")); err != nil {
		log.Fatalf("write textinput-verification.md: %v", err)
	}
	fmt.Println("ok  textinput-verification.md")

	if err := writeButtonVerification(filepath.Join("docs", "notes", "button-verification.md")); err != nil {
		log.Fatalf("write button-verification.md: %v", err)
	}
	fmt.Println("ok  button-verification.md")

	if err := writeChipVerification(filepath.Join("docs", "notes", "chip-verification.md")); err != nil {
		log.Fatalf("write chip-verification.md: %v", err)
	}
	fmt.Println("ok  chip-verification.md")

	if err := writeComboBoxVerification(filepath.Join("docs", "notes", "combobox-verification.md")); err != nil {
		log.Fatalf("write combobox-verification.md: %v", err)
	}
	fmt.Println("ok  combobox-verification.md")

	if err := writeTabViewVerification(filepath.Join("docs", "notes", "tabview-verification.md")); err != nil {
		log.Fatalf("write tabview-verification.md: %v", err)
	}
	fmt.Println("ok  tabview-verification.md")

	if err := writeBadgeVerification(filepath.Join("docs", "notes", "badge-verification.md")); err != nil {
		log.Fatalf("write badge-verification.md: %v", err)
	}
	fmt.Println("ok  badge-verification.md")

	if err := writeSwitchVerification(filepath.Join("docs", "notes", "switch-verification.md")); err != nil {
		log.Fatalf("write switch-verification.md: %v", err)
	}
	fmt.Println("ok  switch-verification.md")

	if err := writeTooltipVerification(filepath.Join("docs", "notes", "tooltip-verification.md")); err != nil {
		log.Fatalf("write tooltip-verification.md: %v", err)
	}
	fmt.Println("ok  tooltip-verification.md")

	if err := writeNotificationListVerification(filepath.Join("docs", "notes", "notificationlist-verification.md")); err != nil {
		log.Fatalf("write notificationlist-verification.md: %v", err)
	}
	fmt.Println("ok  notificationlist-verification.md")

	if err := writeEditorVerification(filepath.Join("docs", "notes", "editor-verification.md")); err != nil {
		log.Fatalf("write editor-verification.md: %v", err)
	}
	fmt.Println("ok  editor-verification.md")

	if err := writeFileExplorerVerification(filepath.Join("docs", "notes", "fileexplorer-verification.md")); err != nil {
		log.Fatalf("write fileexplorer-verification.md: %v", err)
	}
	fmt.Println("ok  fileexplorer-verification.md")

	if err := writeDialogVerification(filepath.Join("docs", "notes", "dialog-verification.md")); err != nil {
		log.Fatalf("write dialog-verification.md: %v", err)
	}
	fmt.Println("ok  dialog-verification.md")

	if err := writeFABVerification(filepath.Join("docs", "notes", "fab-verification.md")); err != nil {
		log.Fatalf("write fab-verification.md: %v", err)
	}
	fmt.Println("ok  fab-verification.md")

	if err := writeBottomSheetVerification(filepath.Join("docs", "notes", "bottomsheet-verification.md")); err != nil {
		log.Fatalf("write bottomsheet-verification.md: %v", err)
	}
	fmt.Println("ok  bottomsheet-verification.md")

	if err := writeDateTimeVerification(filepath.Join("docs", "notes", "datetime-verification.md")); err != nil {
		log.Fatalf("write datetime-verification.md: %v", err)
	}
	fmt.Println("ok  datetime-verification.md")

	if err := writeLayoutVerification(filepath.Join("docs", "notes", "layout-verification.md")); err != nil {
		log.Fatalf("write layout-verification.md: %v", err)
	}
	fmt.Println("ok  layout-verification.md")

	if err := writeStepperVerification(filepath.Join("docs", "notes", "stepper-verification.md")); err != nil {
		log.Fatalf("write stepper-verification.md: %v", err)
	}
	fmt.Println("ok  stepper-verification.md")

	if err := writeColorPickerVerification(filepath.Join("docs", "notes", "colorpicker-verification.md")); err != nil {
		log.Fatalf("write colorpicker-verification.md: %v", err)
	}
	fmt.Println("ok  colorpicker-verification.md")
}

// writeColorPickerVerification emits docs/notes/colorpicker-verification.md — the
// colour-picker shot review page covering the two tab bodies (Custom wheel,
// Themes role swatches) and the assembled modal in each of its modes.
func writeColorPickerVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Color picker — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	b.WriteString("The picker is one dialog with two tabs. **The active tab is the mode:**\n")
	b.WriteString("applying from *Themes* returns a `theme.ColorRef` token binding, applying\n")
	b.WriteString("from *Custom* returns a `#RRGGBBAA` literal — which is why there is no\n")
	b.WriteString("separate \"Link to token\" switch. With `AllowLink=false` the Themes tab\n")
	b.WriteString("and the whole strip are omitted rather than shown inert.\n\n")
	for _, cs := range colorpickershots.All() {
		fmt.Fprintf(&b, "## %s\n\n", cs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", cs.Name, cs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", cs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", cs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeStepperVerification emits docs/notes/stepper-verification.md using the same
// shot review format as the other suites. Reference:
// https://mui.com/material-ui/react-stepper/.
func writeStepperVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Stepper widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-stepper/.\n\n")
	for _, ss := range steppershots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ss.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ss.Name, ss.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ss.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ss.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeLayoutVerification emits docs/notes/layout-verification.md — the Layout
// shot review page covering VerticalLayout, HorizontalLayout, GridLayout
// and WrapLayout against real widgets, so sizing behaviour (natural,
// stretch, Min/Max, shrink, cross-align) is visible at a glance.
func writeLayoutVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Layout — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the sizing behaviour the\n")
	b.WriteString("variant claims to demonstrate. Skim every section and flag any whose\n")
	b.WriteString("**Expect** does not match the rendered image. The host Container is\n")
	b.WriteString("painted with the Outlined variant so its bounds are visible against\n")
	b.WriteString("the children.\n\n")
	for _, ls := range layoutshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ls.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ls.Name, ls.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ls.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ls.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeNotificationListVerification emits
// docs/notes/notificationlist-verification.md using the same shot review format
// as the other suites: both density variants over a mixed-severity feed,
// the folded narrow list, and the empty state.
func writeNotificationListVerification(path string) error {
	var b strings.Builder
	b.WriteString("# NotificationList widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	for _, ns := range notificationlistshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ns.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ns.Name, ns.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ns.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ns.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeSwitchVerification emits docs/notes/switch-verification.md — the Switch
// (ButtonGroup variant) shot review page.
func writeSwitchVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Switch variant — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	for _, ss := range switchshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ss.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ss.Name, ss.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ss.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ss.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeTreeVerification emits docs/notes/tree-verification.md — a curated review
// document the human approver reads alongside the freshly-rendered PNGs to
// confirm each Tree variant looks correct before any becomes a regression
// golden. Order matches treeshots.All() so the test subtest sequence and
// the review markdown read in lockstep.
func writeTreeVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Tree widget — visual verification\n\n")
	b.WriteString("Each section below pairs a PNG in `docs/shots/` with the state the variant\n")
	b.WriteString("claims to demonstrate. Skim every section and flag any whose **Expect**\n")
	b.WriteString("does not match the rendered image. Only after sign-off does the matching\n")
	b.WriteString("PNG become a regression golden under `inputs/testdata/tree_goldens/`.\n\n")
	for _, ts := range treeshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ts.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ts.Name, ts.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ts.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ts.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeColumnMenuVerification emits docs/notes/columnmenu-verification.md — a
// focused review surface for the Tree's column (kebab) menu, pulled from
// the tree-column-menu* shot factories so the doc stays in sync with the
// fixtures. Reference: https://mui.com/x/react-data-grid/column-menu/.
func writeColumnMenuVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Column menu (kebab) — visual verification\n\n")
	b.WriteString("The Tree's built-in column menu, opened from the hover-revealed \"⋮\"\n")
	b.WriteString("header affordance or a header right-click. It is a `menus.Menu` — the\n")
	b.WriteString("same widget behind the FileExplorer context menu and MenuBar — so the\n")
	b.WriteString("layout fixes below apply everywhere a menu is used.\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state it demonstrates;\n")
	b.WriteString("flag any whose **Expect** does not match the rendered image.\n")
	b.WriteString("Reference: https://mui.com/x/react-data-grid/column-menu/.\n\n")
	for _, ts := range treeshots.All() {
		if !strings.HasPrefix(ts.Name, "tree-column-menu") {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", ts.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ts.Name, ts.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ts.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ts.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeNumberInputVerification emits docs/notes/numberinput-verification.md
// using the same shot review format as Tree.
func writeNumberInputVerification(path string) error {
	var b strings.Builder
	b.WriteString("# NumberInput widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	for _, ns := range numberinputshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ns.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ns.Name, ns.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ns.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ns.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeTextInputVerification emits docs/notes/textinput-verification.md using
// the same shot review format as Tree / NumberInput.
func writeTextInputVerification(path string) error {
	var b strings.Builder
	b.WriteString("# TextInput widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	for _, ts := range textinputshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ts.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ts.Name, ts.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ts.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ts.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeButtonVerification emits docs/notes/button-verification.md using the same
// shot review format as Tree / NumberInput.
func writeButtonVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Button widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-button/.\n\n")
	for _, bs := range buttonshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", bs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", bs.Name, bs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", bs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", bs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeChipVerification emits docs/notes/chip-verification.md using the same shot
// review format as the other suites. Reference:
// https://mui.com/material-ui/react-chip/.
func writeChipVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Chip widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-chip/.\n\n")
	for _, cs := range chipshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", cs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", cs.Name, cs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", cs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", cs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeComboBoxVerification emits docs/notes/combobox-verification.md using the
// same shot review format as Tree / NumberInput / TextInput.
func writeComboBoxVerification(path string) error {
	var b strings.Builder
	b.WriteString("# ComboBox widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	for _, cs := range comboboxshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", cs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", cs.Name, cs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", cs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", cs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeTabViewVerification emits docs/notes/tabview-verification.md using the
// same shot review format as Autocomplete / ComboBox. Reference:
// https://mui.com/material-ui/react-tabs/ and the Navigation Rail
// component for the vertical / IconOnly variants.
func writeTabViewVerification(path string) error {
	var b strings.Builder
	b.WriteString("# TabView widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-tabs/.\n\n")
	for _, tvs := range tabviewshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", tvs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", tvs.Name, tvs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", tvs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", tvs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeBadgeVerification emits docs/notes/badge-verification.md using the same
// shot review format as the other suites. Reference:
// https://mui.com/material-ui/react-badge/. Standalone shots only;
// in-context placement is reviewed alongside the host widget (see the
// tabview-with-badges shot in tabview-verification.md).
func writeBadgeVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Badge widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-badge/.\n\n")
	for _, bs := range badgeshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", bs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", bs.Name, bs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", bs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", bs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeEditorVerification emits docs/notes/editor-verification.md showing
// proportional-font and heading-scale rendering variants.
func writeEditorVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Editor widget — proportional-font visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the rendering variant being tested.\n")
	b.WriteString("Inspect each screenshot and flag any whose **Expect** description does not match\n")
	b.WriteString("the rendered image. Pay particular attention to:\n\n")
	b.WriteString("- **Character spacing:** proportional faces show variable widths (i < W), monospace shows uniform widths\n")
	b.WriteString("- **Heading scales:** H1 ≈1.6×, H2 ≈1.35×, H3 ≈1.15× relative to body text\n")
	b.WriteString("- **Inline code:** spans with `code` attr stay monospace even inside proportional text\n")
	b.WriteString("- **Cursor alignment:** caret position matches the clicked glyph, no flicker or jump on heading format\n\n")
	for _, es := range editorshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", es.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", es.Name, es.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", es.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", es.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeDialogVerification emits docs/notes/dialog-verification.md using the same
// shot review format as the other suites. Reference:
// https://mui.com/material-ui/react-dialog/.
func writeDialogVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Dialog widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-dialog/.\n\n")
	for _, ds := range dialogshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ds.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ds.Name, ds.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ds.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ds.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeTooltipVerification emits docs/notes/tooltip-verification.md covering the M3
// plain and rich tooltip variants. Reference:
// https://m3.material.io/components/tooltips/specs.
func writeTooltipVerification(path string) error {
	var b strings.Builder
	b.WriteString("# ToolTip widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://m3.material.io/components/tooltips/specs.\n\n")
	for _, ts := range tooltipshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", ts.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", ts.Name, ts.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", ts.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", ts.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeDateTimeVerification emits docs/notes/datetime-verification.md — the
// MUI X date-picker family shot review page. Covers Calendar, the
// three clock primitives, the segmented fields, and the static
// composite pickers. Reference:
// https://mui.com/x/react-date-pickers/.
func writeDateTimeVerification(path string) error {
	var b strings.Builder
	b.WriteString("# Datetime widgets — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/x/react-date-pickers/.\n\n")
	b.WriteString("Shots are taken with a fixed reference date (2026-05-28) so today-highlighting\n")
	b.WriteString("and locale-aware rendering read deterministically across runs.\n\n")
	for _, dts := range datetimeshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", dts.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", dts.Name, dts.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", dts.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", dts.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeFABVerification emits docs/notes/fab-verification.md. Reference:
// https://mui.com/material-ui/react-floating-action-button/.
func writeFABVerification(path string) error {
	var b strings.Builder
	b.WriteString("# FAB widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image. Reference: https://mui.com/material-ui/react-floating-action-button/.\n\n")
	for _, fs := range fabshots.All() {
		fmt.Fprintf(&b, "## %s\n\n", fs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", fs.Name, fs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", fs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", fs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeFileExplorerVerification emits docs/notes/fileexplorer-verification.md using
// the same shot review format as the other suites.
func writeFileExplorerVerification(path string) error {
	var b strings.Builder
	b.WriteString("# FileExplorer widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	for _, fs := range fileexplorershots.All() {
		fmt.Fprintf(&b, "## %s\n\n", fs.Name)
		fmt.Fprintf(&b, "![%s](../shots/%s.png)\n\n", fs.Name, fs.Name)
		fmt.Fprintf(&b, "**Config:** %s\n\n", fs.Desc)
		fmt.Fprintf(&b, "**Expect:** %s\n\n", fs.Expect)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// writeBottomSheetVerification emits docs/notes/bottomsheet-verification.md. Reference:
// https://mui.com/material-ui/react-drawer/ (anchor=bottom) / M3 Bottom Sheet.
func writeBottomSheetVerification(path string) error {
	var b strings.Builder
	b.WriteString("# BottomSheet widget — visual verification\n\n")
	b.WriteString("Each section pairs a PNG in `docs/shots/` with the state the variant claims\n")
	b.WriteString("to demonstrate. Skim every section and flag any whose **Expect** does\n")
	b.WriteString("not match the rendered image.\n\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
