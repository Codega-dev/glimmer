package inputs

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/theme"
)

// Tone is the status a value or a card shows, drawn through the theme's soft
// container pairs. The zero value is neutral: a value, card or lane that names
// no tone is neutral.
type Tone int

const (
	// ToneNeutral is no status; it is the zero value.
	ToneNeutral Tone = iota
	// ToneInfo is informational status.
	ToneInfo
	// ToneSuccess is a good or completed status.
	ToneSuccess
	// ToneWarning is a status that needs attention.
	ToneWarning
	// ToneError is a failed or blocked status.
	ToneError
	// TonePrimary is the theme's primary accent as a status.
	TonePrimary
)

// WidgetColor returns the colour role that draws t: Neutral is
// WidgetColorDefault, Info, Success, Warning, Error and Primary are the
// roles of the same name. An out-of-range tone maps as Neutral.
func (t Tone) WidgetColor() WidgetColor {
	switch t {
	case ToneInfo:
		return WidgetColorInfo
	case ToneSuccess:
		return WidgetColorSuccess
	case ToneWarning:
		return WidgetColorWarning
	case ToneError:
		return WidgetColorError
	case TonePrimary:
		return WidgetColorPrimary
	default:
		return WidgetColorDefault
	}
}

// String returns the tone's wire word: "" for Neutral (and any out-of-range
// value), else "info", "success", "warning", "error" or "primary". ParseTone
// reads it back.
func (t Tone) String() string {
	switch t {
	case ToneInfo:
		return "info"
	case ToneSuccess:
		return "success"
	case ToneWarning:
		return "warning"
	case ToneError:
		return "error"
	case TonePrimary:
		return "primary"
	default:
		return ""
	}
}

// ParseTone returns the tone whose String is word, compared case-insensitively.
// An empty or unknown word is ToneNeutral.
func ParseTone(word string) Tone {
	w := strings.ToLower(strings.TrimSpace(word))
	for _, t := range Tones() {
		if t != ToneNeutral && t.String() == w {
			return t
		}
	}
	return ToneNeutral
}

// Tones returns every tone in declaration order, Neutral first, for pickers.
// The slice is fresh on every call.
func Tones() []Tone {
	return []Tone{ToneNeutral, ToneInfo, ToneSuccess, ToneWarning, ToneError, TonePrimary}
}

// toneColors resolves t against tok: soft and onSoft are the soft container
// pair statusTones gives t's role, so a Soft chip, a card badge and a lane
// count chip of one tone share colours; solid is the role colour, and
// OutlineVariant for Neutral. It is the only place a tone becomes a colour.
func toneColors(tok theme.Tokens, t Tone) (solid, soft, onSoft color.RGBA) {
	fill, _, soft, onSoft := statusTones(tok, t.WidgetColor())
	if t.WidgetColor() == WidgetColorDefault {
		fill = tok.OutlineVariant
	}
	return fill, soft, onSoft
}
