// fetch-icons downloads the curated Material Symbols subset into
// icons/material/assets and writes the pre-rasterized PNG masks into
// icons/material/assets_png. Re-run whenever you want to refresh the set
// or extend the curated list.
//
//	go run ./cmd/fetch-icons
//
// SVGs are pulled from the @material-symbols/svg-400@0.49.0 jsDelivr mirror
// at the "outlined" weight. A name listed in filledForms is a symbol's filled
// form instead, which the mirror publishes beside the outlined one. Files
// that already exist are skipped so you can re-run after adding to
// curatedNames without re-downloading the whole set. PNG masks are written only for curated names that lack one:
// existing masks are never rewritten, so re-runs leave them byte-identical.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"go/format"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/icons"

	// Link the svg leaf so the PNG step rasterizes with the same
	// rasterizer the widgets use at draw time.
	_ "github.com/ricochet2200/glimmer/icons/svg"
)

// mirrorVersion pins the @material-symbols/svg-400 jsDelivr mirror. The
// "latest" tag renames and removes symbols over time (expand_more and
// image_not_supported no longer exist upstream), so an unpinned URL would
// fail on old names and could silently restyle others; a pinned version
// keeps re-runs byte-identical. Bumping this version is a deliberate change
// that must re-check every committed name against the new file list.
const mirrorVersion = "0.49.0"

const urlTemplate = "https://cdn.jsdelivr.net/npm/@material-symbols/svg-400@" + mirrorVersion + "/outlined/%s.svg"

// maxIconBytes is the largest response body fetch accepts for one SVG. A
// real Material Symbols SVG is under 2 KiB, so anything larger is either a
// wrong URL or a substituted response.
const maxIconBytes = 1 << 20 // 1 MiB

// manifestPath is where the pinned mirror's per-icon SHA-256 hashes live.
const manifestPath = "cmd/fetch-icons/icons.sha256"

// curatedNames is the Material Symbols subset shipped with glimmer's default
// MUI theme. Add entries here and re-run `go run ./cmd/fetch-icons` to pull
// them down.
var curatedNames = []string{
	// Navigation & actions
	"home", "search", "settings", "menu", "close", "check", "add", "remove",
	"edit", "delete", "more_vert", "more_horiz",
	"arrow_back", "arrow_forward", "arrow_upward", "arrow_downward",
	"expand_more", "chevron_left", "chevron_right",
	"refresh", "save", "undo", "redo", "keyboard_arrow_up", "keyboard_arrow_down",
	// Files & content
	"folder", "folder_open", "file_copy", "content_copy", "content_paste",
	"attach_file", "image", "description",
	// Status & info
	"info", "warning", "error", "help", "check_circle",
	// Status dots: the ring and its filled form are one size, so a column
	// can read on/off as a solid dot against an empty one.
	"fiber_manual_record", "fiber_manual_record_fill",
	// Visibility & access
	"visibility", "visibility_off", "lock", "lock_open",
	// People & comms
	"person", "account_circle", "group", "login", "logout",
	"mail", "call", "share", "send", "comment",
	// Storage & sync
	"download", "upload", "cloud", "cloud_done", "cloud_off", "sync",
	// Time
	"history", "schedule", "timer", "alarm", "calendar_today", "event",
	// Place & navigation
	"location_on", "map", "navigation", "my_location",
	// Engagement
	"star", "favorite", "bookmark", "thumb_up", "thumb_down",
	// Media
	"photo_camera", "videocam", "mic", "volume_up", "volume_off",
	"play_arrow", "pause", "stop", "skip_next", "skip_previous",
	"fast_forward", "fast_rewind", "shuffle", "repeat",
	// Theming & UI
	"wb_sunny", "brightness_4", "dark_mode", "light_mode", "palette",
	"format_bold", "format_italic", "format_underlined",
	"format_list_bulleted", "format_list_numbered", "format_quote",
	"strikethrough_s",
	"check_box", "grid_on", "title", "link", "code",
	// Dev / system
	"terminal", "build", "bug_report", "science", "key", "security",
	"public", "language", "translate", "accessibility", "extension",
	// Layout
	"dashboard", "design_services", "view_list", "view_module", "sort", "filter_list",
	"fullscreen", "fullscreen_exit", "zoom_in", "zoom_out",
	"drag_handle", "drag_indicator", "keep", "widgets",
	// Diagrams & graphs
	"hub", "account_tree", "schema",
	"table_rows", "grain", "corporate_fare", "timeline", "task",
	// Labels & flags
	"label", "flag", "notifications", "print",
	// Field kinds (rule editor)
	"numbers", "calendar_month",
	// Work-item kinds (a queue's kind column)
	"confirmation_number", "fact_check", "model_training",
	// Reference-screen gaps
	"inbox", "archive", "reply", "forward", "snooze", "apps", "tune", "work",
	"payments", "school", "badge", "cancel", "arrow_drop_down", "chat",
	"apartment", "credit_card", "wallet", "receipt", "storefront",
	"open_in_new", "person_add",
	// Missing-icon placeholder and Plan 568's backlog
	"indeterminate_question_box", "broken_image", "compress", "pin",
	// Navigation & arrows
	"arrow_drop_up", "arrow_outward", "first_page", "last_page",
	"expand_circle_down", "unfold_more", "unfold_less", "keyboard_arrow_left",
	"keyboard_arrow_right", "keyboard_double_arrow_left",
	"keyboard_double_arrow_right", "swap_horiz", "swap_vert", "open_in_full",
	"close_fullscreen", "exit_to_app", "menu_open",
	// Actions
	"add_circle", "done_all", "clear_all", "backspace", "block",
	"do_not_disturb_on", "select_all", "content_cut", "playlist_add",
	"post_add", "note_add", "bookmark_add", "bookmarks", "publish",
	"autorenew", "cached", "update", "restart_alt", "find_in_page",
	"find_replace", "manage_search", "saved_search", "touch_app",
	// Mail & communication
	"drafts", "outbox", "all_inbox", "mark_email_read", "mark_email_unread",
	"forward_to_inbox", "reply_all", "move_to_inbox", "unarchive",
	"inventory_2", "label_important", "report", "mark_as_unread",
	"alternate_email", "contact_mail", "contacts", "chat_bubble", "forum",
	"feedback", "rate_review", "campaign", "call_end", "video_call",
	// People & accounts
	"person_remove", "person_search", "group_add", "groups",
	"supervisor_account", "manage_accounts", "account_box", "face",
	"sentiment_satisfied", "sentiment_dissatisfied", "admin_panel_settings",
	"verified_user", "how_to_reg", "switch_account", "contact_page", "id_card",
	// Business & finance
	"business_center", "store", "shopping_cart", "shopping_bag",
	"add_shopping_cart", "remove_shopping_cart", "sell", "attach_money",
	"euro", "currency_exchange", "savings", "account_balance",
	"account_balance_wallet", "point_of_sale", "receipt_long", "paid",
	"trending_up", "trending_down", "trending_flat", "analytics", "bar_chart",
	"pie_chart", "show_chart", "leaderboard", "query_stats", "table_chart",
	"percent", "calculate",
	// Office & documents
	"article", "assignment", "assignment_ind", "assignment_turned_in",
	"summarize", "task_alt", "checklist", "rule", "list", "list_alt",
	"notes", "sticky_note_2", "edit_note", "edit_document", "edit_square",
	"draft", "folder_shared", "folder_special", "create_new_folder",
	"drive_file_move", "drive_folder_upload", "upload_file", "download_done",
	"picture_as_pdf", "book", "menu_book",
	// Calendar & time
	"event_available", "event_busy", "event_note", "date_range", "today",
	"edit_calendar", "calendar_view_week", "calendar_view_month",
	"schedule_send", "hourglass_empty", "pending", "pending_actions",
	// Status & feedback
	"priority_high", "dangerous", "gpp_bad", "gpp_maybe", "verified",
	"sync_problem", "notification_important", "notifications_active",
	"notifications_off", "radio_button_checked", "radio_button_unchecked",
	"check_box_outline_blank", "indeterminate_check_box", "toggle_on",
	"toggle_off", "circle", "lightbulb",
	// Places & org
	"domain", "location_city", "factory", "warehouse", "local_shipping",
	"inventory", "category", "local_mall", "pin_drop", "explore",
	"home_work", "meeting_room",
	// Education & work
	"work_history", "engineering", "construction", "workspace_premium",
	// Settings & system
	"settings_applications", "power_settings_new", "power", "shield",
	"policy", "password", "fingerprint", "vpn_key", "privacy_tip",
	"lock_reset",
	// Devices & tech
	"computer", "desktop_windows", "tablet", "keyboard", "memory", "storage",
	"dns", "router", "devices", "qr_code", "qr_code_scanner", "wifi",
	"wifi_off",
	// Data & dev
	"database", "dataset", "data_object", "data_array", "api", "webhook",
	"integration_instructions", "deployed_code", "commit", "merge",
	"difference", "rocket_launch", "bolt", "cloud_upload", "cloud_download",
	"cloud_sync", "backup", "backup_table", "token",
	// Media & files
	"photo", "photo_library", "music_note", "mic_off", "videocam_off",
	"slideshow", "play_circle", "pause_circle", "stop_circle", "replay",
	"volume_down", "subtitles", "rotate_right", "filter_alt",
	"filter_alt_off",
	// Layout & view
	"view_agenda", "view_column", "view_kanban", "view_sidebar",
	"view_timeline", "view_week", "grid_view", "splitscreen",
	"dashboard_customize", "space_dashboard", "table_view", "web",
	"web_asset", "tab", "toc", "reorder", "density_medium",
	"format_align_left", "format_align_center", "format_align_right",
	"format_align_justify", "format_indent_increase", "format_indent_decrease",
	"format_size", "text_fields", "wrap_text", "vertical_align_top",
	"vertical_align_bottom", "horizontal_rule", "height", "aspect_ratio",
	"fit_screen",
	// Engagement & social
	"handshake", "volunteer_activism",
	// Help, drawing & assistants
	"support", "support_agent", "contact_support", "quiz", "format_paint",
	"brush", "draw", "edit_off", "interests", "smart_toy",
	// Committed before the version pin; the mirror renamed it, so never
	// re-fetch it with -force.
	"image_not_supported",
	// Filled forms
	"star_fill", "favorite_fill",
	// Legacy names
	"star_border", "launch", "remove_circle_outline", "help_outline",
	"favorite_border", "expand_less",
}

// filledForms maps a curated name to the symbol whose FILLED form it is. The
// set is outlined by default; a name here ships the same symbol solid, for
// the few glyphs that only mean something as an outline-versus-solid pair.
// The mirror names that file "<symbol>-fill.svg". Listed by hand rather than
// read off a "_fill" suffix: real symbol names end that way too
// ("format_color_fill").
var filledForms = map[string]string{
	"fiber_manual_record_fill": "fiber_manual_record",
	"star_fill":                "star",
	"favorite_fill":            "favorite",
}

// legacyNames maps a shipped name to the current Material Symbols name whose
// outlined SVG it copies. These are MUI-era names a builder or a model
// writes; the file is the current symbol's outlined SVG saved under the
// legacy name. Listed by hand.
var legacyNames = map[string]string{
	"star_border":           "star",
	"launch":                "open_in_new",
	"remove_circle_outline": "do_not_disturb_on",
	"help_outline":          "help",
	"favorite_border":       "favorite",
	"expand_less":           "keyboard_arrow_up",
}

// remoteFile is the mirror's file stem for a curated name.
func remoteFile(name string) string {
	if symbol, ok := filledForms[name]; ok {
		return symbol + "-fill"
	}
	if symbol, ok := legacyNames[name]; ok {
		return symbol
	}
	return name
}

func main() {
	dest := flag.String("dest", "icons/material/assets", "destination directory for SVGs")
	pngDest := flag.String("pngdest", "icons/material/assets_png", "destination directory for pre-rasterized PNG masks")
	constsOut := flag.String("consts", "icons/material/names_gen.go", "output path for the typed-constants file")
	force := flag.Bool("force", false, "redownload even if the destination file already exists")
	manifestFile := flag.String("manifest", manifestPath, "SHA-256 manifest file for the pinned mirror")
	updateManifest := flag.Bool("update-manifest", false, "record hashes for icons missing from the manifest")
	flag.Parse()

	want, err := loadManifest(*manifestFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "manifest:", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*dest, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*pngDest, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir png:", err)
		os.Exit(1)
	}

	names := append([]string(nil), curatedNames...)
	sort.Strings(names)

	client := &http.Client{Timeout: 30 * time.Second}
	var failures []string
	for _, name := range names {
		path := filepath.Join(*dest, name+".svg")
		if !*force {
			if _, err := os.Stat(path); err == nil {
				fmt.Println("skip", name)
				continue
			}
		}
		url := fmt.Sprintf(urlTemplate, remoteFile(name))
		if err := fetchIcon(client, url, name, path, want, *updateManifest); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		fmt.Println("get ", name)
	}
	if *updateManifest {
		if err := writeManifest(*manifestFile, want); err != nil {
			fmt.Fprintln(os.Stderr, "manifest:", err)
			os.Exit(1)
		}
	}
	if len(failures) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d icons failed:\n", len(failures))
		for _, n := range failures {
			fmt.Fprintln(os.Stderr, "  ", n)
		}
		os.Exit(1)
	}
	if err := writeConsts(*constsOut, names); err != nil {
		fmt.Fprintln(os.Stderr, "consts:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *constsOut)
	if err := writeMissingMasks(names, *dest, *pngDest); err != nil {
		fmt.Fprintln(os.Stderr, "masks:", err)
		os.Exit(1)
	}
}

// writeConsts emits names_gen.go with one untyped string constant per
// curated icon. Constant names are CamelCased so callers can write
// material.Home instead of stringly-typed material.Get("home").
func writeConsts(path string, names []string) error {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/fetch-icons. DO NOT EDIT.\n\n")
	buf.WriteString("package material\n\n")
	buf.WriteString("// Curated Material Symbols names. The constant value is the lookup\n")
	buf.WriteString("// key passed to Get; the constant identifier is a stable, gofmt-safe\n")
	buf.WriteString("// alias so callers don't have to spell the snake_case name.\n")
	buf.WriteString("const (\n")
	for _, n := range names {
		fmt.Fprintf(&buf, "\t%s = %q\n", camelCase(n), n)
	}
	buf.WriteString(")\n")
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("gofmt: %w\n%s", err, buf.String())
	}
	return os.WriteFile(path, formatted, 0o644)
}

// maskSize is the PNG mask edge in pixels. It matches the committed
// assets_png files (96x96 RGBA, white with alpha); Get scales the mask
// down to the requested size, so one large mask serves every size.
const maskSize = 96

// writeMissingMasks rasterizes the SVG of every curated name that lacks a
// pre-rasterized PNG mask and writes it to pngDir. Names that already have
// a mask are never rewritten, so re-runs leave them byte-identical.
// Rasterization goes through the icons/svg leaf — the same rasterizer the
// widgets use at draw time — so the mask matches what a linked leaf would
// draw; the committed files are 96x96 white-with-alpha (RGB == A).
func writeMissingMasks(names []string, svgDir, pngDir string) error {
	set := icons.NewSet("fetch-icons")
	var failures []string
	for _, name := range names {
		path := filepath.Join(pngDir, name+".png")
		if _, err := os.Stat(path); err == nil {
			continue
		}
		svg, err := os.ReadFile(filepath.Join(svgDir, name+".svg"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		if err := set.Register(name, svg); err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		img := set.Get(name, maskSize)
		if img == nil {
			fmt.Fprintf(os.Stderr, "mask %s: rasterization returned nil\n", name)
			failures = append(failures, name)
			continue
		}
		if b := img.Bounds(); b.Dx() != maskSize || b.Dy() != maskSize {
			fmt.Fprintf(os.Stderr, "mask %s: got %dx%d, want %dx%d\n", name, b.Dx(), b.Dy(), maskSize, maskSize)
			failures = append(failures, name)
			continue
		}
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		err = png.Encode(f, img)
		cerr := f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, err)
			failures = append(failures, name)
			continue
		}
		if cerr != nil {
			fmt.Fprintf(os.Stderr, "mask %s: %v\n", name, cerr)
			failures = append(failures, name)
			continue
		}
		fmt.Println("mask", name)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d masks failed: %s", len(failures), strings.Join(failures, ", "))
	}
	return nil
}

// camelCase turns a snake_case icon name like "arrow_forward" into the
// exported identifier "ArrowForward". Identifiers that would start with
// a digit get a leading underscore so they remain valid Go.
func camelCase(s string) string {
	parts := strings.Split(s, "_")
	var out strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		out.WriteString(strings.ToUpper(p[:1]))
		out.WriteString(p[1:])
	}
	r := out.String()
	if r == "" {
		return "_"
	}
	if r[0] >= '0' && r[0] <= '9' {
		return "_" + r
	}
	return r
}

func fetch(c *http.Client, url string) ([]byte, error) {
	resp, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxIconBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxIconBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxIconBytes)
	}
	if !hasSVGRoot(body) {
		return nil, fmt.Errorf("response body has no <svg root element")
	}
	return body, nil
}

// sha256Hex returns the lowercase hex SHA-256 of b.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// manifest maps a curated icon name to the lowercase hex SHA-256 of its
// committed SVG for the pinned mirrorVersion.
type manifest map[string]string

// loadManifest reads a manifest of "SHA-256 name" lines. A missing file is
// an empty manifest so a fresh checkout reports its entries as missing
// rather than failing before the download loop.
func loadManifest(path string) (manifest, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return manifest{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := manifest{}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s:%d: want \"SHA-256 name\", got %q", path, i+1, line)
		}
		sum, name := strings.ToLower(fields[0]), fields[1]
		if len(sum) != sha256.Size*2 {
			return nil, fmt.Errorf("%s:%d: invalid SHA-256 %q", path, i+1, fields[0])
		}
		if _, dup := m[name]; dup {
			return nil, fmt.Errorf("%s:%d: duplicate entry for %q", path, i+1, name)
		}
		m[name] = sum
	}
	return m, nil
}

// writeManifest writes m sorted by icon name, one "SHA-256 name" line each.
func writeManifest(path string, m manifest) error {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	for _, name := range names {
		fmt.Fprintf(&buf, "%s  %s\n", m[name], name)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// fetchIcon downloads one icon, verifies it against m and writes it to path.
// A hash mismatch always fails without writing. An entry missing from m
// fails without writing unless update is set, in which case the downloaded
// hash is recorded in m. Nothing is written when the download or check fails.
func fetchIcon(c *http.Client, url, name, path string, m manifest, update bool) error {
	body, err := fetch(c, url)
	if err != nil {
		return err
	}
	sum := sha256Hex(body)
	want, ok := m[name]
	if !ok {
		if !update {
			return fmt.Errorf("missing manifest entry for %s; pass -update-manifest to record it", name)
		}
	} else if want != sum {
		return fmt.Errorf("sha256 mismatch for %s: manifest %s, downloaded %s", name, want, sum)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	if !ok {
		m[name] = sum
	}
	return nil
}

// hasSVGRoot reports whether body's root element is <svg, allowing a BOM,
// leading whitespace, an XML declaration, comments or a DOCTYPE before it.
func hasSVGRoot(body []byte) bool {
	b := bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))
	for {
		b = bytes.TrimSpace(b)
		switch {
		case bytes.HasPrefix(b, []byte("<?xml")):
			end := bytes.Index(b, []byte("?>"))
			if end < 0 {
				return false
			}
			b = b[end+2:]
		case bytes.HasPrefix(b, []byte("<!--")):
			end := bytes.Index(b, []byte("-->"))
			if end < 0 {
				return false
			}
			b = b[end+3:]
		case bytes.HasPrefix(b, []byte("<!DOCTYPE")):
			end := bytes.IndexByte(b, '>')
			if end < 0 {
				return false
			}
			b = b[end+1:]
		default:
			if !bytes.HasPrefix(b, []byte("<svg")) {
				return false
			}
			rest := b[len("<svg"):]
			if len(rest) == 0 {
				return false
			}
			switch rest[0] {
			case ' ', '\t', '\n', '\r', '>', '/':
				return true
			}
			return false
		}
	}
}
