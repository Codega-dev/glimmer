package core

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
)

// modifierText is one modifier's display forms. The table order is macOS
// order (Control, Option, Shift, Command); otherRank gives the off-Mac order
// (Ctrl, Shift, Alt, Meta) without a second table.
type modifierText struct {
	bit       Modifiers
	symbol    string
	macWord   string
	otherWord string
	otherRank int
}

var modifierTable = []modifierText{
	{bit: ModCtrl, symbol: "⌃", macWord: "Ctrl", otherWord: "Ctrl", otherRank: 0},
	{bit: ModAlt, symbol: "⌥", macWord: "Option", otherWord: "Alt", otherRank: 2},
	{bit: ModShift, symbol: "⇧", macWord: "Shift", otherWord: "Shift", otherRank: 1},
	{bit: ModMeta, symbol: "⌘", macWord: "Cmd", otherWord: "Meta", otherRank: 3},
}

// KeyName maps a key to its shortcut display name. On macOS the arrows,
// Enter, Backspace, Delete, Esc and Tab use the symbols macOS keyboards paint;
// every other key keeps the word name used on other platforms.
func KeyName(k Key) string {
	return keyName(k, CurrentPlatform() == PlatformMac)
}

// ChordText gives the display text for a shortcut. Off macOS it joins the
// modifier words and key name with "+", as in "Ctrl+Shift+S". On macOS it
// writes the modifiers as symbols in macOS order (⌃⌥⇧⌘) with no separators, as
// in "⇧⌘Z"; when the UI face lacks one of those glyphs the whole chord falls
// back to words so it never paints a missing-glyph box.
func ChordText(key Key, mods Modifiers) string {
	if CurrentPlatform() != PlatformMac {
		return otherChordText(key, mods)
	}
	m := mods
	if m&ModPrimary != 0 {
		m |= ModMeta
	}
	var b strings.Builder
	for _, mt := range modifierTable {
		if m&mt.bit != 0 {
			b.WriteString(mt.symbol)
		}
	}
	b.WriteString(keyName(key, true))
	symbols := b.String()
	if len(canvas.MissingUIGlyphs(symbols)) == 0 {
		return symbols
	}
	parts := make([]string, 0, len(modifierTable)+1)
	for _, mt := range modifierTable {
		if m&mt.bit != 0 {
			parts = append(parts, mt.macWord)
		}
	}
	if name := keyName(key, false); name != "" {
		parts = append(parts, name)
	}
	return strings.Join(parts, "+")
}

func otherChordText(key Key, mods Modifiers) string {
	m := mods
	if m&ModPrimary != 0 {
		m |= ModCtrl
	}
	slots := make([]string, len(modifierTable))
	for _, mt := range modifierTable {
		if m&mt.bit != 0 {
			slots[mt.otherRank] = mt.otherWord
		}
	}
	parts := make([]string, 0, len(slots)+1)
	for _, s := range slots {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if name := keyName(key, false); name != "" {
		parts = append(parts, name)
	}
	return strings.Join(parts, "+")
}

func keyName(k Key, mac bool) string {
	if mac {
		switch k {
		case KeyArrowLeft:
			return "←"
		case KeyArrowRight:
			return "→"
		case KeyArrowUp:
			return "↑"
		case KeyArrowDown:
			return "↓"
		case KeyEnter, KeyKPEnter:
			return "↩"
		case KeyEscape:
			return "⎋"
		case KeyBackspace:
			return "⌫"
		case KeyDelete:
			return "⌦"
		case KeyTab:
			return "⇥"
		}
	}
	if k >= KeyA && k <= KeyZ {
		return string(rune('A' + int(k-KeyA)))
	}
	if k >= Key0 && k <= Key9 {
		return string(rune('0' + int(k-Key0)))
	}
	switch k {
	case KeyArrowLeft:
		return "Left"
	case KeyArrowRight:
		return "Right"
	case KeyArrowUp:
		return "Up"
	case KeyArrowDown:
		return "Down"
	case KeyEnter, KeyKPEnter:
		return "Enter"
	case KeyEscape:
		return "Esc"
	case KeyBackspace:
		return "Backspace"
	case KeyDelete:
		return "Delete"
	case KeyTab:
		return "Tab"
	case KeySpace:
		return "Space"
	case KeyHome:
		return "Home"
	case KeyEnd:
		return "End"
	case KeySlash:
		return "/"
	case KeyPeriod:
		return "."
	case KeyMinus:
		return "-"
	case KeyEqual:
		return "="
	case KeyShift, KeyShiftLeft, KeyShiftRight:
		return "Shift"
	case KeyControl:
		return "Ctrl"
	case KeyAlt:
		return "Alt"
	case KeyMeta:
		return "Meta"
	case KeyF1:
		return "F1"
	case KeyF2:
		return "F2"
	case KeyF3:
		return "F3"
	case KeyF4:
		return "F4"
	case KeyF5:
		return "F5"
	case KeyF6:
		return "F6"
	case KeyF7:
		return "F7"
	case KeyF8:
		return "F8"
	case KeyF9:
		return "F9"
	case KeyF10:
		return "F10"
	case KeyF11:
		return "F11"
	case KeyF12:
		return "F12"
	case KeyKP0:
		return "KP0"
	case KeyKP1:
		return "KP1"
	case KeyKP2:
		return "KP2"
	case KeyKP3:
		return "KP3"
	case KeyKP4:
		return "KP4"
	case KeyKP5:
		return "KP5"
	case KeyKP6:
		return "KP6"
	case KeyKP7:
		return "KP7"
	case KeyKP8:
		return "KP8"
	case KeyKP9:
		return "KP9"
	case KeyKPAdd:
		return "KP+"
	case KeyKPSubtract:
		return "KP-"
	case KeyKPMultiply:
		return "KP*"
	case KeyKPDivide:
		return "KP/"
	case KeyKPDecimal:
		return "KP."
	case KeyKPEqual:
		return "KP="
	case KeyNone:
		return ""
	}
	if k == KeyPageUp {
		return "PageUp"
	}
	if k == KeyPageDown {
		return "PageDown"
	}
	return fmt.Sprintf("Key%d", int(k))
}
