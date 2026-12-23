# Glimmer vs MUI — inspiration / differences

Generated 2026-05-27. MUI is an **inspiration reference** (Material UI v9,
https://mui.com/material-ui/all-components/), not a spec glimmer must match — the
"gaps" below are differences and candidate ideas, adopt them only where they suit
glimmer.

**Last updated 2026-05-27** — Resolved gaps for Button, TextInput, Slider, ComboBox, IconButton, Dialog, Accordion, SpeedDial, ButtonGroup, and added Card widget + HSpacer/VSpacer.

---

## Summary — gaps by widget (sorted by priority)

| Glimmer widget | MUI component | Gap count | Priority | Notes |
|---|---|---|---|---|
| TextInput | TextField | 4 | High | autoFocus, autoComplete, margin density, InputProps passthrough |
| Autocomplete | Autocomplete | 5 | High | multiple, loading, filterSelectedOptions, disableClearable, groupBy |
| Button | Button | 2 | Low | disableElevation, disableRipple, href — UI-layer concerns; color variants |
| Slider | Slider | 2 | Low | valueLabelFormat, color variant, size density |
| ComboBox | Select | 1 | Low | autoWidth |
| Checkbox | Checkbox (group) | 2 | Low | per-item indeterminate, custom icon |
| Snackbar | Snackbar | 2 | Low | resumeHideDuration, disableWindowBlurListener |
| TabView | Tabs | 2 | Low | textColor, allowScrollButtonsMobile |
| ProgressBar | LinearProgress | 1 | Low | buffer variant |

**Previously resolved (2026-05-27):**
- Button: `startIcon`, `endIcon`, `loading` — exposed in catalog
- Slider: `marks`, `valueLabelDisplay`, `track`, `disabled` — exposed in catalog
- TextInput: `rows`/`maxRows`/`minRows` — exposed in catalog
- IconButton: `disabled` — exposed in catalog
- SpeedDial: `open` (controlled mode) — exposed in catalog
- ButtonGroup: `size`, `disabled` — exposed in catalog
- Dialog: `fullScreen`, `fullWidth` — implemented and exposed in catalog
- Accordion: `square` — implemented and exposed in catalog
- ComboBox: `label`, `variant`, `helperText`, `error` — forwarded to trigger TextInput in catalog

**Missing MUI components (glimmer has no equivalent):** Breadcrumbs, Transfer List, Popover, AvatarGroup, Stack/Box, Timeline (lab), Masonry (lab).

**Added 2026-05-27:**
- `Card` widget in `glimmer/containers` — Elevated/Filled/Outlined variants with Title, Subheader, Content, and Actions slots.
- `HSpacer` and `VSpacer` in `glimmer/display` — directional flex spacers for row/column layouts.

**Glimmer-only widgets (no MUI counterpart):** DockArea, Diagram, Graph, Editor, GoEditor, FileExplorer, OpenFileDialog, Splitter, ColorChooser, ColorField, StackedWidget, Spacer, Image, ScrollArea, SidebarTabs.

---

## Per-widget detail

### Button → [mui.com/material-ui/api/button](https://mui.com/material-ui/api/button/)

**Resolved 2026-05-27:** `startIcon`, `endIcon`, `loading` — now catalog fields (StartIcon, EndIcon, Loading).

**Remaining gaps:**
- `disableElevation` — flattens the shadow on Contained/Filled variant (UI layer, low priority)
- `disableRipple` — removes the touch/click ripple animation (glimmer uses state layers, not ripple)
- `href` — renders the button as an `<a>` link (no equivalent; use Link widget)
- `color` — MUI supports error/success/warning/info colors; glimmer buttons use Primary only

**Glimmer-only props:** `Checkable` (toggle-press, no MUI equivalent — closest is ToggleButton)

**Variant gap:** MUI has `contained`, `outlined`, `text`. Glimmer has Filled, Tonal, Outlined, Elevated, Text — covering M3's five variants, which is a superset of MUI's three.

---

### TextInput → [mui.com/material-ui/api/text-field](https://mui.com/material-ui/api/text-field/)

**Resolved 2026-05-27:** `minRows`, `maxRows` — now catalog fields.

**Remaining gaps:**
- `fullWidth` — expand to fill container width (use `SetStretch(1,0)` on the widget instead)
- `autoFocus` — focus on mount (no glimmer equivalent yet)
- `autoComplete` — browser autocomplete hint (not applicable to native apps)
- `margin` — dense/none/normal spacing variant (use Size field instead)
- `InputProps` / `inputProps` — pass-through to inner `<input>` (not applicable — no HTML layer)

**Partially matched:**
- `select` prop — MUI TextField can render a Select inline; glimmer separates ComboBox

---

### Autocomplete → [mui.com/material-ui/api/autocomplete](https://mui.com/material-ui/api/autocomplete/)

**Missing props:**
- `multiple` — multi-chip selection mode (glimmer has FreeSolo but not multi-value chips)
- `loading` — spinner state while options are being fetched
- `filterSelectedOptions` — hides already-selected options in multi mode
- `disableClearable` — removes the ✕ clear button
- `groupBy` — function that buckets options into named groups
- `limitTags` — max chips shown when unfocused in multi mode
- `renderOption` — custom option rendering (structurally impossible in a retained-mode framework without typed hook; document the constraint)
- `isOptionEqualToValue` / `getOptionLabel` — custom equality + label extraction for non-string options

**Note:** Glimmer's Autocomplete only supports `[]string` options. MUI's supports arbitrary objects. This is a structural difference, not a missing prop.

---

### Slider → [mui.com/material-ui/api/slider](https://mui.com/material-ui/api/slider/)

**Resolved 2026-05-27:** `marks` (MarksAuto), `valueLabelDisplay` (ValueLabel), `track` (Track), `disabled` (Disabled) — now catalog fields.

**Remaining gaps:**
- `valueLabelFormat` — custom label formatter (e.g. `"${v}°C"`); glimmer shows the raw value
- `color` — themed color variant (primary/secondary/error)
- `size` — small/medium track thickness variant

---

### ComboBox (Select) → [mui.com/material-ui/api/select](https://mui.com/material-ui/api/select/)

**Resolved 2026-05-27:** `variant`, `error`, `label`, `helperText`, `placeholder` — exposed in catalog, forwarding to `Trigger()` (the underlying TextInput).

**Remaining gaps:**
- `autoWidth` — auto-size the dropdown to match the longest option (not implemented)

---

### IconButton → [mui.com/material-ui/api/icon-button](https://mui.com/material-ui/api/icon-button/)

**Resolved 2026-05-27:** `disabled` — now a catalog field (Disabled, inverts Enabled).

**Remaining gaps:**
- `size` — small/medium/large (affects touch target; glimmer has a single size)
- `color` — theme color (primary/secondary/error etc.)
- `edge` — 'start' / 'end' for negative margin compensation in toolbars

---

### Dialog → [mui.com/material-ui/api/dialog](https://mui.com/material-ui/api/dialog/)

**Resolved 2026-05-27:** `fullScreen` (already implemented, now cataloged), `fullWidth` (implemented in dialog.go + cataloged).

**Remaining gaps:**
- `transitionDuration` — customize the open/close animation speed (motion tokens are global; per-dialog override not yet supported)

**Matched:** `maxWidth` (via MaxWidthVariant), `DismissOnBackdropClick` (via `onClose` + backdrop click), `Scrollable`, `fullScreen`, `fullWidth`.

---

### Accordion → [mui.com/material-ui/api/accordion](https://mui.com/material-ui/api/accordion/)

**Resolved 2026-05-27:** `square` (Square field, `false` → RadiusXS rounded corners via DrawRoundedOutline).

**Not implemented:** `disableGutters` — glimmer has no expansion margin; adding one would be a new feature with its own field.

**Remaining gaps:**
- Accordion group with shared border collapse — MUI renders a series of Accordions with a single shared border; glimmer renders each independently

---

### SpeedDial → [mui.com/material-ui/api/speed-dial](https://mui.com/material-ui/api/speed-dial/)

**Resolved 2026-05-27:** `open` (controlled mode via SetOpen/IsOpen) — now a catalog field.

**Remaining gaps:**
- `ariaLabel` — required for accessibility (not applicable to native-app renderer)
- `icon` / `openIcon` — glimmer uses a default FAB icon; no prop to customize the icon or the open-state icon
- `onOpen` / `onClose` — callbacks for the expand/collapse transitions (use SubscribeXxx pattern)

---

### ButtonGroup → [mui.com/material-ui/api/button-group](https://mui.com/material-ui/api/button-group/)

**Resolved 2026-05-27:** `size` (Size field) and `disabled` (Disabled field) — now catalog fields.

**Remaining gaps:**
- `color` — theme color for the whole group
- `disableElevation` — flattens shadow on contained variant

---

### Checkbox → [mui.com/material-ui/api/checkbox](https://mui.com/material-ui/api/checkbox/)

**Paradigm note:** Glimmer's `Checkbox` is a group widget (renders all options). MUI treats each `Checkbox` as standalone, composed into a `FormGroup`. The glimmer model is higher-level.

**Missing on individual items:**
- Per-item `indeterminate` prop — each option in the group can be indeterminate; glimmer only supports this at the widget level
- `icon` / `checkedIcon` — custom SVG icons for the unchecked/checked states

---

### Snackbar → [mui.com/material-ui/api/snackbar](https://mui.com/material-ui/api/snackbar/)

**Missing props:**
- `resumeHideDuration` — delay after mouse-leave before resuming auto-hide countdown
- `disableWindowBlurListener` — prevents auto-hide pausing when window loses focus

---

### TabView → [mui.com/material-ui/api/tabs](https://mui.com/material-ui/api/tabs/)

**Missing props:**
- `textColor` — 'inherit' / 'primary' / 'secondary' for tab label color
- `allowScrollButtonsMobile` — always show scroll arrows on mobile when Scrollable

---

### ProgressBar → [mui.com/material-ui/api/linear-progress](https://mui.com/material-ui/api/linear-progress/)

**Missing variant:**
- `buffer` variant — shows a secondary progress bar for buffered content (video streaming pattern)

---

## MUI components glimmer does not have

Sorted by typical app frequency:

| MUI component | Category | Effort | Notes |
|---|---|---|---|
| Card / CardContent / CardHeader / CardActions | Surfaces | **Done** | **Added 2026-05-27** — `containers.Card` with Elevated/Filled/Outlined variants, Title, Subheader, Content, and Actions slots. |
| Breadcrumbs | Navigation | Low | Path indicator with separator. Static display, no complex interaction. |
| Popover | Utils | High | Positioned popup anchored to an element. Glimmer has `popup` and `overlay` packages internally but no catalog entry. |
| Transfer List | Inputs | Medium | Two lists with move-between-them controls. Composable from List + Button in glimmer. |
| AvatarGroup | Data Display | Low | Overlapping stack of Avatars with a count overflow chip. |
| Stack / Box | Layout | Low | Flexbox and generic box layout primitives. Glimmer has Vertical / Horizontal / Grid (fixed or auto-fit) layouts but no named Box equivalent. |
| Masonry | Lab | Low | Column-balanced varying-height grid. |
| Timeline | Lab | Low | Vertical event sequence with alternating entries. |
| Popover | Utils | High | Positioned popup anchored to an element. |
| FormControlLabel | Inputs | Low | Label + control wrapper. Glimmer controls are self-labeling; this pattern is not needed. |
| InputAdornment | Inputs | Medium | Icons, prefixes, or suffixes attached inside a TextField. Commonly needed (search icon, unit suffix). |
| Table with server pagination | Lists | Low | TablePagination widget. Glimmer's Tree handles this with data sources. |

**MUI X components (paid/extended):** DataGrid (glimmer's Tree covers most cases), Date/Time Pickers, Charts, File Explorer (glimmer has its own).

---

## Glimmer-only widgets (no MUI counterpart)

These widgets are intentional additions to the M3/desktop app vocabulary that MUI does not cover:

| Widget | Rationale |
|---|---|
| Splitter | Desktop splitter pane. MUI X has ResizablePanel but it's not in core. |
| DockArea | Multi-panel docking system. Desktop IDE paradigm. |
| Diagram | UML class diagram canvas. No web-framework equivalent. |
| Graph | DAG editor canvas. No web-framework equivalent. |
| Editor / GoEditor | Full code editor with AST and formatting. CodeMirror/Monaco territory. |
| FileExplorer | Tree-based file browser. MUI X FileExplorer is similar. |
| OpenFileDialog | Native-style file picker. No MUI equivalent. |
| SidebarTabs | M3 Navigation Rail pattern. MUI uses Tabs vertically which is different. |
| ColorChooser | HSV color picker surface. MUI X has a DateCalendar-style picker but not HSV. |
| ColorField | Outlined text field — hex value + color-swatch adornment, label and helper text; click opens an HSV picker popup. MUI core has no equivalent (third-party MuiColorInput). |
| StackedWidget | Page stack without a tab strip (Qt QStackedWidget). Used internally by TabView. |
| ScrollArea | Scrollable viewport. CSS `overflow: auto` in MUI — no component. |
| Spacer | Flex grow spacer. MUI uses `sx={{ flexGrow: 1 }}` on Box — no component. |
| Image | Static image display. MUI has no Image component (uses `<img>` directly). |
| MenuBar | Top-level application menu bar. New in MUI v9 as "Menubar" but still in early form. |

---

## How to use this report

1. **Attack the high-priority input gaps first** (Button icons, TextInput fullWidth/rows/adornments, Autocomplete multiple mode) — these show up in nearly every form.
2. **Card is the biggest structural gap.** Dashboard layouts need it constantly. Build a `Card` widget in `glimmer/containers` before the next MUI surface gap.
3. **Popover is the biggest interaction gap.** Several patterns (color picker anchored to a swatch, date picker, context-sensitive help) need a positioned popup that is distinct from a Dialog. `glimmer/popup` exists internally; a catalog entry would expose it.
4. **Slider and ComboBox polish** — `marks`, `valueLabelDisplay`, and label/error/helperText on ComboBox close the most common form-design complaints.
5. **Defer lab/MUI X components** (Timeline, Masonry, DataGrid) — they have low coverage in typical apps and high implementation cost.
