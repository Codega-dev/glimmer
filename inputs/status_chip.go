package inputs

// NewStatusChip returns the one status chip for a value: a small Soft chip
// whose colour role is tone's, with icon (a theme icon name, "" for none) as
// its leading glyph. It is neither Clickable nor Deletable. text is what the
// chip shows; the caller keeps the raw value elsewhere. An unknown icon name
// draws the missing-icon glyph through the theme seam, as every icon does.
func NewStatusChip(id, text, icon string, tone Tone) *Chip {
	c := NewChip(id, text)
	c.ChipVariant = ChipSoft
	c.ChipSize = ChipSizeSmall
	c.Color = tone.WidgetColor()
	c.Icon = icon
	return c
}
